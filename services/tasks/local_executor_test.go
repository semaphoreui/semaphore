package tasks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/ssh"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupExecutorConfig(t *testing.T) {
	t.Helper()
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })
	util.Config = &util.ConfigType{
		TmpPath: t.TempDir(),
	}
}

func TestGetPlaybookArgs_UsesRepositoryRootedPaths(t *testing.T) {
	setupExecutorConfig(t)

	repoRoot := t.TempDir()
	wd := "ansible"
	executor := LocalExecutor{
		Template: db.Template{
			Playbook:         "playbooks/site.yml",
			WorkingDirectory: &wd,
		},
		Inventory: db.Inventory{
			Type:      db.InventoryFile,
			Inventory: "inventories/production.ini",
		},
		Repository: db.Repository{GitURL: repoRoot},
	}

	args, _, err := executor.getPlaybookArgs("", nil)

	require.NoError(t, err)
	assert.Equal(t, filepath.Join(repoRoot, "inventories", "production.ini"), args[1])
	assert.Equal(t, filepath.Join(repoRoot, "playbooks", "site.yml"), args[len(args)-1])
}

// TestGetShellArgs_PassesSurveySecretVar verifies that Survey variables of type
// "Secret" (delivered via LocalExecutor.Secret) are passed to Bash/Shell tasks,
// alongside plain survey vars that arrive in Environment.JSON.
func TestGetShellArgs_PassesSurveySecretVar(t *testing.T) {
	setupExecutorConfig(t)

	exec := &LocalExecutor{
		Template: db.Template{
			Type:     db.TemplateTask,
			Playbook: "date.sh",
		},
		Environment: db.Environment{
			JSON: `{"PLAIN_VAR":"hello"}`,
		},
		Secret: `{"MY_VAR":"s3cr3t"}`,
	}

	args, err := exec.getShellArgs("admin", nil)
	require.NoError(t, err)

	assert.Contains(t, args, "PLAIN_VAR=hello", "plain survey var must be passed")
	assert.Contains(t, args, "MY_VAR=s3cr3t", "secret survey var must be passed")
}

// TestGetEnvironmentExtraVars_MergesSecret checks the shared helper merges the
// Secret field into the extra vars map used by Shell and Terraform tasks.
func TestGetEnvironmentExtraVars_MergesSecret(t *testing.T) {
	setupExecutorConfig(t)

	exec := &LocalExecutor{
		Environment: db.Environment{JSON: `{"PLAIN_VAR":"hello"}`},
		Secret:      `{"MY_VAR":"s3cr3t"}`,
	}

	extraVars, err := exec.getEnvironmentExtraVars("admin", nil)
	require.NoError(t, err)

	assert.Equal(t, "hello", extraVars["PLAIN_VAR"])
	assert.Equal(t, "s3cr3t", extraVars["MY_VAR"])
}

// TestGetEnvironmentExtraVars_EmptySecret pins that "" and "{}" are equivalent
// "no survey secrets" values: "" comes from DB-loaded tasks and API clients
// omitting the field, "{}" from the UI and the AddTask sanitization.
func TestGetEnvironmentExtraVars_EmptySecret(t *testing.T) {
	setupExecutorConfig(t)

	for _, secret := range []string{"", "{}"} {
		t.Run("secret "+secret, func(t *testing.T) {
			exec := &LocalExecutor{
				Environment: db.Environment{JSON: `{"PLAIN_VAR":"hello"}`},
				Secret:      secret,
			}

			extraVars, err := exec.getEnvironmentExtraVars("admin", nil)
			require.NoError(t, err)

			assert.Equal(t, "hello", extraVars["PLAIN_VAR"])
			assert.Len(t, extraVars, 2) // PLAIN_VAR + semaphore_vars only
		})
	}
}

// TestGetEnvironmentExtraVars_SkipsEnvTargetVars verifies that survey vars with
// Target "env" are excluded from the extra-vars map (they must not reach
// --extra-vars / -var / shell CLI args).
func TestGetEnvironmentExtraVars_SkipsEnvTargetVars(t *testing.T) {
	setupExecutorConfig(t)

	exec := &LocalExecutor{
		Template: db.Template{
			SurveyVars: []db.SurveyVar{
				{Name: "ENV_VAR", Target: db.SurveyVarTargetEnv},
				{Name: "CLI_VAR"},
			},
		},
		Environment: db.Environment{JSON: `{"ENV_VAR":"via-env","CLI_VAR":"via-cli"}`},
		Secret:      `{"SECRET_ENV_VAR":"s3cr3t"}`,
	}
	exec.Template.SurveyVars = append(exec.Template.SurveyVars,
		db.SurveyVar{Name: "SECRET_ENV_VAR", Type: "secret", Target: db.SurveyVarTargetEnv})

	extraVars, err := exec.getEnvironmentExtraVars("admin", nil)
	require.NoError(t, err)

	assert.NotContains(t, extraVars, "ENV_VAR")
	assert.NotContains(t, extraVars, "SECRET_ENV_VAR")
	assert.Equal(t, "via-cli", extraVars["CLI_VAR"])
}

// TestGetSurveyEnvVars verifies env-target survey vars are collected as
// NAME=value pairs from both Environment.JSON and the Secret field, and that
// CLI-target vars are ignored.
func TestGetSurveyEnvVars(t *testing.T) {
	setupExecutorConfig(t)

	exec := &LocalExecutor{
		Template: db.Template{
			SurveyVars: []db.SurveyVar{
				{Name: "ENV_VAR", Target: db.SurveyVarTargetEnv},
				{Name: "SECRET_ENV_VAR", Type: "secret", Target: db.SurveyVarTargetEnv},
				{Name: "CLI_VAR"},
				{Name: "MISSING_VAR", Target: db.SurveyVarTargetEnv}, // no value provided
			},
		},
		Environment: db.Environment{JSON: `{"ENV_VAR":"via-env","CLI_VAR":"via-cli"}`},
		Secret:      `{"SECRET_ENV_VAR":"s3cr3t"}`,
	}

	envVars, err := exec.getSurveyEnvVars()
	require.NoError(t, err)

	assert.Contains(t, envVars, "ENV_VAR=via-env")
	assert.Contains(t, envVars, "SECRET_ENV_VAR=s3cr3t")
	assert.Len(t, envVars, 2, "CLI-target and valueless vars must not be included")
}

// TestFormatVarValue verifies values from multi-select survey vars (arrays)
// are JSON-encoded instead of degrading to Go's fmt representation.
func TestFormatVarValue(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected string
	}{
		{"string", "hello", "hello"},
		{"array", []any{"1", "2"}, `["1","2"]`},
		{"empty array", []any{}, `[]`},
		{"object", map[string]any{"k": "v"}, `{"k":"v"}`},
		{"number", float64(42), "42"},
		{"bool", true, "true"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, formatVarValue(tt.input))
		})
	}
}

// TestGetSurveyEnvVars_MultiSelect verifies env-target multi-select survey
// vars are delivered as JSON arrays, not Go-formatted slices like "[1 2]".
func TestGetSurveyEnvVars_MultiSelect(t *testing.T) {
	setupExecutorConfig(t)

	exec := &LocalExecutor{
		Template: db.Template{
			SurveyVars: []db.SurveyVar{
				{Name: "MULTI_VAR", Type: db.SurveyVarSelect, Target: db.SurveyVarTargetEnv},
			},
		},
		Environment: db.Environment{JSON: `{"MULTI_VAR":["1","2"]}`},
	}

	envVars, err := exec.getSurveyEnvVars()
	require.NoError(t, err)

	assert.Contains(t, envVars, `MULTI_VAR=["1","2"]`)
}

// TestGetShellArgs_MultiSelect verifies multi-select survey vars reach shell
// tasks as JSON arrays in KEY=value CLI args, not Go's "[1 2]" formatting.
func TestGetShellArgs_MultiSelect(t *testing.T) {
	setupExecutorConfig(t)

	exec := &LocalExecutor{
		Template: db.Template{
			Type:     db.TemplateTask,
			Playbook: "run.sh",
		},
		Environment: db.Environment{JSON: `{"multi_var":["1","2"]}`},
	}

	args, err := exec.getShellArgs("admin", nil)
	require.NoError(t, err)

	assert.Contains(t, args, `multi_var=["1","2"]`)
	assert.NotContains(t, args, "multi_var=[1 2]")
}

// TestGetTerraformArgs_MultiSelect verifies multi-select survey vars reach
// terraform as -var name=<JSON list>, which terraform parses as a list value.
func TestGetTerraformArgs_MultiSelect(t *testing.T) {
	setupExecutorConfig(t)

	exec := &LocalExecutor{
		Template: db.Template{
			Type: db.TemplateTask,
			App:  db.AppTerraform,
		},
		Environment: db.Environment{JSON: `{"multi_var":["1","2"]}`},
	}

	argsMap, err := exec.getTerraformArgs("admin", nil)
	require.NoError(t, err)

	defaultArgs := argsMap["default"]
	found := false
	for i, arg := range defaultArgs {
		if arg == "-var" && i+1 < len(defaultArgs) && defaultArgs[i+1] == `multi_var=["1","2"]` {
			found = true
		}
	}
	assert.True(t, found, "expected -var multi_var=[\"1\",\"2\"] in %v", defaultArgs)
}

// TestGetPlaybookArgs_HideDryRunAndDiff verifies that hide_dry_run / hide_diff
// are enforced when building the ansible-playbook command line.
func TestGetPlaybookArgs_HideDryRunAndDiff(t *testing.T) {
	tests := []struct {
		name           string
		templateParams db.MapStringAnyField
		expectDryRun   bool
		expectDiff     bool
	}{
		{
			name:           "not hidden",
			templateParams: db.MapStringAnyField{},
			expectDryRun:   true,
			expectDiff:     true,
		},
		{
			name:           "legacy template without the keys keeps both",
			templateParams: nil,
			expectDryRun:   true,
			expectDiff:     true,
		},
		{
			name:           "dry run hidden",
			templateParams: db.MapStringAnyField{"hide_dry_run": true},
			expectDryRun:   false,
			expectDiff:     true,
		},
		{
			name:           "diff hidden",
			templateParams: db.MapStringAnyField{"hide_diff": true},
			expectDryRun:   true,
			expectDiff:     false,
		},
		{
			name:           "both hidden",
			templateParams: db.MapStringAnyField{"hide_dry_run": true, "hide_diff": true},
			expectDryRun:   false,
			expectDiff:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupExecutorConfig(t)

			exec := &LocalExecutor{
				Template: db.Template{
					Type:       db.TemplateTask,
					App:        db.AppAnsible,
					Playbook:   "site.yml",
					TaskParams: tt.templateParams,
				},
				Inventory: db.Inventory{Type: db.InventoryStatic},
				Task: db.Task{
					Params: db.MapStringAnyField{"dry_run": true, "diff": true},
				},
			}

			args, _, err := exec.getPlaybookArgs("admin", nil)
			require.NoError(t, err)

			if tt.expectDryRun {
				assert.Contains(t, args, "--check")
			} else {
				assert.NotContains(t, args, "--check")
			}

			if tt.expectDiff {
				assert.Contains(t, args, "--diff")
			} else {
				assert.NotContains(t, args, "--diff")
			}
		})
	}
}

// TestGetArgs_AnsibleForks verifies passing -f / --forks in template and task arguments,
// including invalid JSON error handling and AllowOverrideArgsInTask behavior.
func TestGetArgs_AnsibleForks(t *testing.T) {
	setupExecutorConfig(t)

	tests := []struct {
		name                  string
		templateArgs          *string
		allowOverride         bool
		taskArgs              *string
		expectedEffectiveFork string
		expectedForksSubArgs  []string
		mustNotContain        []string
		expectError           bool
		expectedErrorMsg      string
	}{
		{
			name:                  "Template arguments with --forks 10",
			templateArgs:          new(`["--forks", "10"]`),
			allowOverride:         false,
			taskArgs:              nil,
			expectedEffectiveFork: "10",
			expectedForksSubArgs:  []string{"--forks", "10"},
		},
		{
			name:                  "Template arguments with -f 10",
			templateArgs:          new(`["-f", "10"]`),
			allowOverride:         false,
			taskArgs:              nil,
			expectedEffectiveFork: "10",
			expectedForksSubArgs:  []string{"-f", "10"},
		},
		{
			name:                  "Task level overrides template forks when AllowOverrideArgsInTask is true",
			templateArgs:          new(`["--forks", "5"]`),
			allowOverride:         true,
			taskArgs:              new(`["--forks", "10"]`),
			expectedEffectiveFork: "10",
			expectedForksSubArgs:  []string{"--forks", "5", "--forks", "10"},
		},
		{
			name:                  "Task level ignored when AllowOverrideArgsInTask is false",
			templateArgs:          new(`["--forks", "5"]`),
			allowOverride:         false,
			taskArgs:              new(`["--forks", "10"]`),
			expectedEffectiveFork: "5",
			expectedForksSubArgs:  []string{"--forks", "5"},
			mustNotContain:        []string{"10"},
		},
		{
			name:             "Invalid JSON in template arguments returns descriptive error",
			templateArgs:     new(`--forks 10`),
			allowOverride:    false,
			taskArgs:         nil,
			expectError:      true,
			expectedErrorMsg: "invalid format of the template extra arguments, must be valid JSON",
		},
		{
			name:             "Invalid JSON in task arguments returns descriptive error when AllowOverrideArgsInTask is true",
			templateArgs:     new(`["--forks", "5"]`),
			allowOverride:    true,
			taskArgs:         new(`invalid-json`),
			expectError:      true,
			expectedErrorMsg: "invalid format of the TaskRunner extra arguments, must be valid JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec := &LocalExecutor{
				Logger: task_logger.NopLogger{},
				Template: db.Template{
					Type:                    db.TemplateTask,
					Playbook:                "site.yml",
					Arguments:               tt.templateArgs,
					AllowOverrideArgsInTask: tt.allowOverride,
				},
				Task: db.Task{
					Arguments: tt.taskArgs,
				},
				Inventory: db.Inventory{
					Type: db.InventoryStatic,
				},
			}

			args, _, err := exec.getPlaybookArgs("admin", nil)
			if tt.expectError {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.expectedErrorMsg)
				return
			}

			require.NoError(t, err)

			// Check that expected forks sub-arguments are present in sequence
			if len(tt.expectedForksSubArgs) > 0 {
				found := false
				for i := 0; i <= len(args)-len(tt.expectedForksSubArgs); i++ {
					match := true
					for j := 0; j < len(tt.expectedForksSubArgs); j++ {
						if args[i+j] != tt.expectedForksSubArgs[j] {
							match = false
							break
						}
					}
					if match {
						found = true
						break
					}
				}
				assert.True(t, found, "Expected sequence %v in generated args: %v", tt.expectedForksSubArgs, args)
			}

			// Verify the effective (last) fork argument value matches the expected setting
			if tt.expectedEffectiveFork != "" {
				var lastForkVal string
				for i := 0; i < len(args)-1; i++ {
					if args[i] == "--forks" || args[i] == "-f" {
						lastForkVal = args[i+1]
					}
				}
				assert.Equal(t, tt.expectedEffectiveFork, lastForkVal, "Expected final effective fork value to be %s", tt.expectedEffectiveFork)
			}

			// Verify disqualified values are absent if specified
			for _, prohibited := range tt.mustNotContain {
				assert.NotContains(t, args, prohibited, "Generated args must not contain overridden task arg %q: %v", prohibited, args)
			}

			// Verify playbook is the trailing argument
			assert.Equal(t, exec.resolvePlaybookFile(), args[len(args)-1], "Playbook must be the last argument")
		})
	}
}

// Denis: the mappings must govern how ansible reaches the hosts of the
// inventory, not only how git reaches a server.
func TestGetPlaybookArgs_InventorySSHCommonArgs(t *testing.T) {
	setupExecutorConfig(t)

	newExecutor := func(installation *ssh.HostConfigInstallation) *LocalExecutor {
		return &LocalExecutor{
			Template:               db.Template{App: db.AppAnsible, Playbook: "site.yml"},
			Inventory:              db.Inventory{ID: 1, Type: db.InventoryStatic},
			hostConfigInstallation: installation,
		}
	}

	t.Run("no mappings means no ssh args", func(t *testing.T) {
		args, _, err := newExecutor(nil).getPlaybookArgs("admin", nil)

		require.NoError(t, err)
		assert.NotContains(t, args, "--ssh-common-args")
	})

	t.Run("mappings point ansible at the generated config", func(t *testing.T) {
		installation := &ssh.HostConfigInstallation{ConfigFile: "/tmp/semaphore/project_1/ssh-config-x.conf"}

		args, _, err := newExecutor(installation).getPlaybookArgs("admin", nil)

		require.NoError(t, err)
		require.Contains(t, args, "--ssh-common-args")

		i := indexOfArg(args, "--ssh-common-args")
		require.Less(t, i+1, len(args))
		assert.Equal(t, "-F /tmp/semaphore/project_1/ssh-config-x.conf", args[i+1])
	})
}

func indexOfArg(args []string, value string) int {
	for i, a := range args {
		if a == value {
			return i
		}
	}
	return -1
}

// Ansible reaches the hosts of the inventory through the generated config, so a
// host mapping picks the credential for a playbook the same way it does for git.
func TestGetPlaybookArgs_PassesHostConfigToAnsible(t *testing.T) {
	setupExecutorConfig(t)

	repoRoot := t.TempDir()
	configFile := filepath.Join(repoRoot, "ssh-config-test.conf")

	executor := LocalExecutor{
		Template:   db.Template{Playbook: "site.yml"},
		Inventory:  db.Inventory{Type: db.InventoryFile, Inventory: "hosts.ini"},
		Repository: db.Repository{GitURL: repoRoot},

		hostConfigInstallation: &ssh.HostConfigInstallation{ConfigFile: configFile},
	}

	args, _, err := executor.getPlaybookArgs("", nil)

	require.NoError(t, err)
	assert.Contains(t, args, "--ssh-common-args")
	assert.Contains(t, args, "-F "+configFile)
}

// A project with no ssh mapping generates no config, and ansible must then keep
// the configuration it would otherwise read rather than be given an empty one.
func TestGetPlaybookArgs_NoHostConfigNoSSHArgs(t *testing.T) {
	setupExecutorConfig(t)

	repoRoot := t.TempDir()
	executor := LocalExecutor{
		Template:   db.Template{Playbook: "site.yml"},
		Inventory:  db.Inventory{Type: db.InventoryFile, Inventory: "hosts.ini"},
		Repository: db.Repository{GitURL: repoRoot},

		hostConfigInstallation: &ssh.HostConfigInstallation{},
	}

	args, _, err := executor.getPlaybookArgs("", nil)

	require.NoError(t, err)
	assert.NotContains(t, args, "--ssh-common-args")
}

// The playbook process runs git of its own — the git module, a shelled out
// clone — so it gets the rewrites of the mappings too.
func TestHostConfigEnv_CarriesRewritesToThePlaybook(t *testing.T) {
	setupExecutorConfig(t)

	installation, err := ssh.InstallHostConfigs(1, []db.HostConfig{{
		ID: 1, ProjectID: 1, Type: db.HostConfigURL, Name: "https://test.asdf.ru/",
		SSHKey: db.AccessKey{
			ID: 1, Type: db.AccessKeyLoginPassword,
			LoginPassword: db.LoginPassword{Login: "bob", Password: "s3cr3t"},
		},
	}}, task_logger.NopLogger{})
	require.NoError(t, err)
	defer installation.Destroy()

	executor := LocalExecutor{hostConfigInstallation: installation}

	assert.Contains(t, strings.Join(executor.hostConfigEnv(), "\n"),
		"GIT_CONFIG_PARAMETERS=")
	assert.Contains(t, strings.Join(executor.hostConfigEnv(), "\n"),
		"url.https://bob:s3cr3t@test.asdf.ru/")
}

func TestTaskIdentityEnv(t *testing.T) {
	runID := 42
	workflowID := 7
	version := "1.4.0"
	emptyVersion := ""

	tests := []struct {
		name     string
		webHost  string
		task     db.Task
		expected []string
	}{
		{
			name:    "plain task",
			webHost: "https://semaphore.example.com",
			task:    db.Task{ID: 11, ProjectID: 3},
			expected: []string{
				"SEMAPHORE_PROJECT_ID=3",
				"SEMAPHORE_TASK_ID=11",
			},
		},
		{
			name:    "workflow task",
			webHost: "https://semaphore.example.com",
			task:    db.Task{ID: 11, ProjectID: 3, WorkflowRunID: &runID, WorkflowTemplateID: &workflowID},
			expected: []string{
				"SEMAPHORE_PROJECT_ID=3",
				"SEMAPHORE_TASK_ID=11",
				"SEMAPHORE_WORKFLOW_RUN_ID=42",
				"SEMAPHORE_WORKFLOW_ID=7",
				"SEMAPHORE_WORKFLOW_URL=https://semaphore.example.com/project/3/workflows/7/runs/42",
			},
		},
		{
			name:    "workflow task with version",
			webHost: "https://semaphore.example.com",
			task: db.Task{ID: 11, ProjectID: 3, WorkflowRunID: &runID, WorkflowTemplateID: &workflowID,
				WorkflowVersion: &version},
			expected: []string{
				"SEMAPHORE_PROJECT_ID=3",
				"SEMAPHORE_TASK_ID=11",
				"SEMAPHORE_WORKFLOW_RUN_ID=42",
				"SEMAPHORE_WORKFLOW_ID=7",
				"SEMAPHORE_WORKFLOW_VERSION=1.4.0",
				"SEMAPHORE_WORKFLOW_URL=https://semaphore.example.com/project/3/workflows/7/runs/42",
			},
		},
		{
			name:    "workflow task with empty version",
			webHost: "",
			task: db.Task{ID: 11, ProjectID: 3, WorkflowRunID: &runID, WorkflowTemplateID: &workflowID,
				WorkflowVersion: &emptyVersion},
			expected: []string{
				"SEMAPHORE_PROJECT_ID=3",
				"SEMAPHORE_TASK_ID=11",
				"SEMAPHORE_WORKFLOW_RUN_ID=42",
				"SEMAPHORE_WORKFLOW_ID=7",
			},
		},
		{
			name:    "workflow task without web host",
			webHost: "",
			task:    db.Task{ID: 11, ProjectID: 3, WorkflowRunID: &runID, WorkflowTemplateID: &workflowID},
			expected: []string{
				"SEMAPHORE_PROJECT_ID=3",
				"SEMAPHORE_TASK_ID=11",
				"SEMAPHORE_WORKFLOW_RUN_ID=42",
				"SEMAPHORE_WORKFLOW_ID=7",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			previousConfig := util.Config
			t.Cleanup(func() { util.Config = previousConfig })
			util.Config = &util.ConfigType{WebHost: tt.webHost}

			assert.Equal(t, tt.expected, taskIdentityEnv(tt.task))
		})
	}
}

// A string key can be forced into an inventory through the API; the executor
// must refuse it with a readable error instead of running ansible without
// credentials or panicking on an empty installation.
func TestGetPlaybookArgs_StringKeyInInventoryIsRejected(t *testing.T) {
	setupExecutorConfig(t)
	keyID := 7
	stringKey := db.AccessKey{ID: keyID, Name: "token", Type: db.AccessKeyString}

	tests := []struct {
		name      string
		inventory db.Inventory
		wantErr   string
	}{
		{
			name:      "as ssh key",
			inventory: db.Inventory{ID: 1, Type: db.InventoryStatic, SSHKeyID: &keyID, SSHKey: stringKey},
			wantErr:   "access key does not suite for inventory's user credentials",
		},
		{
			name:      "as become key",
			inventory: db.Inventory{ID: 1, Type: db.InventoryStatic, BecomeKeyID: &keyID, BecomeKey: stringKey},
			wantErr:   "access key does not suite for inventory's sudo user credentials",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := &LocalExecutor{
				Template:  db.Template{App: db.AppAnsible, Playbook: "site.yml"},
				Inventory: tt.inventory,
			}

			args, inputs, err := executor.getPlaybookArgs("admin", nil)

			require.EqualError(t, err, tt.wantErr)
			// getPlaybookArgs returns the partial args it built before failing;
			// what matters is that no password prompt or value was wired in.
			assert.NotContains(t, args, "--ask-pass")
			assert.NotContains(t, args, "--ask-become-pass")
			assert.Empty(t, inputs)
		})
	}
}

// An agent gets only the template and task arguments on its command line:
// secrets and extra vars, which a script gets as arguments, would show in ps.
func TestGetAgentArgs_NoSecretsOnCommandLine(t *testing.T) {
	setupExecutorConfig(t)

	templateArgs := `["--model","m1"]`
	taskArgs := `["--verbose"]`
	exec := &LocalExecutor{
		Template: db.Template{
			App:                     db.AppClaude,
			Arguments:               &templateArgs,
			AllowOverrideArgsInTask: true,
		},
		Task: db.Task{Arguments: &taskArgs},
		Environment: db.Environment{
			JSON:    `{"PLAIN_VAR":"hello"}`,
			Secrets: []db.EnvironmentSecret{{Name: "API_TOKEN", Secret: "s3cr3t", Type: db.EnvironmentSecretVar}},
		},
		Secret: `{"SURVEY_SECRET":"x"}`,
	}

	args, err := exec.getAgentArgs()
	require.NoError(t, err)
	assert.Equal(t, []string{"--model", "m1", "--verbose"}, args)
}

func TestAgentAPIKey(t *testing.T) {
	keyID := 5
	secret := func(keyType db.AccessKeyType, value string) *db.AccessKey {
		return &db.AccessKey{ID: keyID, Name: "llm key", Type: keyType, String: value}
	}

	tests := []struct {
		name    string
		keyID   *int
		key     *db.AccessKey
		want    string
		wantErr string
	}{
		{"decrypted secret", &keyID, secret(db.AccessKeyString, "sk-1"), "sk-1", ""},
		{"template without a key", nil, nil, "", "the template has no API key for claude: choose a secret in the template settings"},
		{"key not sent to the runner", &keyID, nil, "", "the API key of claude was not delivered to the task"},
		{"secret without a value", &keyID, secret(db.AccessKeyString, ""), "", `API key of claude: secret "llm key" is empty or not of type string`},
		{"secret of another type", &keyID, secret(db.AccessKeySSH, "sk-1"), "", `API key of claude, secret "llm key": access key type not supported for agent API key`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			executor := &LocalExecutor{
				Template:     db.Template{App: db.AppClaude, HarnessKeyID: tt.keyID, HarnessKey: tt.key},
				KeyInstaller: ssh.KeyInstaller{},
			}

			got, err := executor.agentAPIKey()

			assert.Equal(t, tt.want, got)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}
		})
	}
}

// A password vault can be saved without a key: the template API does not
// require vault_key_id. The task has to fail instead of dereferencing the
// missing key, which panicked and stopped the server.
func TestInstallVaultKeyFiles_PasswordVaultWithoutKey(t *testing.T) {
	executor := &LocalExecutor{
		Template: db.Template{
			Vaults: []db.TemplateVault{{Type: db.TemplateVaultPassword}},
		},
		KeyInstaller: ssh.KeyInstaller{},
	}

	var err error
	require.NotPanics(t, func() { err = executor.installVaultKeyFiles() })
	assert.EqualError(t, err, `vault "default" has no password key`)
}

func TestLocalExecutor_getPlaybookArgs_LongLimitGoesAsAFile(t *testing.T) {
	executor := newExtraVarsExecutor(t)
	limit := make([]string, 6000)
	for i := range limit {
		limit[i] = fmt.Sprintf("host-%05d.example.com", i)
	}
	executor.Template.TaskParams = db.MapStringAnyField{"limit": limit}

	args, _, err := executor.getPlaybookArgs("denis", nil)
	require.NoError(t, err)

	require.NotEmpty(t, executor.limitFile)
	assert.Contains(t, args, "--limit=@"+executor.limitFile)
	content, err := os.ReadFile(executor.limitFile)
	require.NoError(t, err)
	assert.Equal(t, strings.Join(limit, "\n")+"\n", string(content))
}

func TestLocalExecutor_getPlaybookArgs_ShortLimitStaysAnArgument(t *testing.T) {
	executor := newExtraVarsExecutor(t)
	executor.Template.TaskParams = db.MapStringAnyField{"limit": []string{"web", "db"}}

	args, _, err := executor.getPlaybookArgs("denis", nil)
	require.NoError(t, err)

	assert.Contains(t, args, "--limit=web,db")
	assert.Empty(t, executor.limitFile)
}

func TestLocalExecutor_getPlaybookArgs_LimitOfARetryFollowsTheArguments(t *testing.T) {
	executor := newExtraVarsExecutor(t)
	templateArgs, taskArgs := `["--limit=all"]`, `["-vl","all"]`
	executor.Template.Arguments, executor.Task.Arguments = &templateArgs, &taskArgs
	executor.Template.AllowOverrideArgsInTask = true
	executor.Template.TaskParams = db.MapStringAnyField{"allow_override_limit": true}
	executor.Task.Params = db.MapStringAnyField{"limit": []string{"web", "db"}}

	args, _, err := executor.getPlaybookArgs("denis", nil)
	require.NoError(t, err)

	// An ordinary task keeps the order it had: a limit among its arguments wins
	require.Greater(t, len(args), 5)
	assert.Equal(t, []string{"--limit=all", "--limit=web,db", "-vl", "all"}, args[len(args)-5:len(args)-1])

	executor.Task.Params["retry_failed_task_id"] = 7

	args, _, err = executor.getPlaybookArgs("denis", nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"--limit=all", "-vl", "all", "--limit=web,db"}, args[len(args)-5:len(args)-1])

	// What follows "--" is a playbook for Ansible, so the limit stays before it
	taskArgs = `["-vl","all","--","more.yml"]`

	args, _, err = executor.getPlaybookArgs("denis", nil)
	require.NoError(t, err)

	assert.Equal(t, []string{"-vl", "all", "--limit=web,db", "--", "more.yml"}, args[len(args)-6:len(args)-1])
}
