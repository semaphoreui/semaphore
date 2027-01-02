package db

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestExecutionEnvironment_Validate(t *testing.T) {
	never := PullPolicyNever
	unknown := PullPolicy("sometimes")
	empty := PullPolicy("")

	tests := []struct {
		name    string
		env     ExecutionEnvironment
		wantErr string
	}{
		{"minimal", ExecutionEnvironment{Name: "a", Image: "alpine"}, ""},
		{"with a policy", ExecutionEnvironment{Name: "a", Image: "alpine", PullPolicy: &never}, ""},
		{"an empty policy is none", ExecutionEnvironment{Name: "a", Image: "alpine", PullPolicy: &empty}, ""},
		{"no name", ExecutionEnvironment{Name: "  ", Image: "alpine"}, "name can not be empty"},
		{"a long name", ExecutionEnvironment{Name: strings.Repeat("я", 256), Image: "alpine"}, "longer than 255"},
		{"no image", ExecutionEnvironment{Name: "a", Image: " "}, "image can not be empty"},
		{"a long image", ExecutionEnvironment{Name: "a", Image: strings.Repeat("a", 256)}, "longer than 255"},
		{"an image of a template before the upgrade", ExecutionEnvironment{Name: "a", Image: "Not An Image"}, ""},
		{"a long image outside ASCII", ExecutionEnvironment{Name: "a", Image: strings.Repeat("é", 255)}, ""},
		{"an unknown policy", ExecutionEnvironment{Name: "a", Image: "alpine", PullPolicy: &unknown}, "pull policy"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.env.Validate()
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestExecutionEnvironment_ValidateImage(t *testing.T) {
	tests := []struct {
		name    string
		image   string
		wantErr string
	}{
		{"a reference", "alpine:3", ""},
		{"not a reference", "Not An Image", "container image reference"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := ExecutionEnvironment{Image: tt.image}
			err := env.ValidateImage()
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestExecutionEnvironment_Normalize(t *testing.T) {
	empty := PullPolicy("")
	env := ExecutionEnvironment{Name: " ansible ", Image: "\talpine:3 ", PullPolicy: &empty}
	env.Normalize()
	assert.Equal(t, ExecutionEnvironment{Name: "ansible", Image: "alpine:3"}, env)
}

func TestIsImageReference(t *testing.T) {
	tests := map[string]bool{
		"alpine":                                        true,
		"alpine:3.20":                                   true,
		"semaphoreui/job:latest":                        true,
		"registry.example.com:5000/a/b":                 true,
		"localhost:5000/team/ansible_1":                 true,
		"ghcr.io/a/b@sha256:" + strings.Repeat("a", 64): true,
		"":                     false,
		"Alpine":               false,
		"alpine:":              false,
		"a b":                  false,
		"https://ghcr.io/a/b":  false,
		"--privileged":         false,
		"alpine; rm -rf /":     false,
		"alpine:3\nalpine":     false,
		"ghcr.io//ansible":     false,
		"alpine@sha256:abcdef": false,
	}
	for image, want := range tests {
		t.Run(image, func(t *testing.T) {
			assert.Equal(t, want, IsImageReference(image))
		})
	}
}

func TestImageRegistry(t *testing.T) {
	tests := map[string]string{
		"alpine":                         "docker.io",
		"semaphoreui/job:latest":         "docker.io",
		"docker.io/library/alpine":       "docker.io",
		"index.docker.io/library/alpine": "docker.io",
		"ghcr.io/a/b":                    "ghcr.io",
		"GHCR.io/a/b":                    "ghcr.io",
		"localhost/a":                    "localhost",
		"registry:5000/a":                "registry:5000",
		"registry.example.com:443/a:1":   "registry.example.com:443",
	}
	for image, want := range tests {
		t.Run(image, func(t *testing.T) {
			assert.Equal(t, want, ImageRegistry(image))
		})
	}
}

func TestExecutionEnvironmentNameForImage(t *testing.T) {
	long := strings.Repeat("a", 255)

	assert.Equal(t, "alpine:3", ExecutionEnvironmentNameForImage("alpine:3", nil))
	assert.Equal(t, "alpine:RC (3)", ExecutionEnvironmentNameForImage("alpine:RC", []string{"alpine:rc", "alpine:rc (2)"}))

	name := ExecutionEnvironmentNameForImage(long, []string{long})
	assert.Len(t, name, 255)
	assert.True(t, strings.HasSuffix(name, " (2)"))
}

func TestTask_SetExecutionEnvironment(t *testing.T) {
	always := PullPolicyAlways
	env := ExecutionEnvironment{ID: 3, Name: "ansible", Image: "alpine", PullPolicy: &always}
	var task Task

	task.SetExecutionEnvironment(&env)
	env.Image = "changed"
	assert.True(t, task.InExecutionEnvironment())
	assert.Equal(t, 3, *task.ExecutionEnvironmentID)
	assert.Equal(t, "ansible", *task.ExecutionEnvironmentName)
	assert.Equal(t, "alpine", *task.ExecutionEnvironmentImage, "a task keeps the image it was created with")
	assert.Equal(t, PullPolicyAlways, *task.ExecutionEnvironmentPullPolicy)

	task.SetExecutionEnvironment(nil)
	assert.Equal(t, Task{}, task)
}

func TestRunner_RunsContainers(t *testing.T) {
	touched := time.Now()
	tests := []struct {
		name   string
		runner Runner
		runs   bool
		mayRun bool
	}{
		{"docker", Runner{Executor: new("docker"), Touched: &touched}, true, true},
		{"k8s", Runner{Executor: new("k8s"), Touched: &touched}, true, true},
		{"local", Runner{Executor: new("local"), Touched: &touched}, false, false},
		{"an older runner", Runner{Touched: &touched}, false, false},
		{"a webhook runner that never polled", Runner{Webhook: "https://example.com"}, false, true},
		{"a webhook runner that polled before the upgrade", Runner{Webhook: "https://example.com", Touched: &touched}, false, true},
		{"a webhook runner that runs on the host", Runner{Webhook: "https://example.com", Executor: new("local")}, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.runs, tt.runner.RunsContainers())
			assert.Equal(t, tt.mayRun, tt.runner.MayRunContainers())
		})
	}
}
