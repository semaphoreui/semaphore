package tasks

import (
	"context"
	"errors"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type environmentFixture struct {
	taskRunnerRunFixture
	own        db.ExecutionEnvironment
	projectOne db.ExecutionEnvironment
}

func newEnvironmentFixture(t *testing.T) environmentFixture {
	t.Helper()
	f := environmentFixture{taskRunnerRunFixture: newTaskRunnerRunFixture(t)}
	f.pool.containerExecutors = true
	f.pool.register = make(chan *TaskRunner, 1)
	f.own = f.environment(t, "own", nil)
	f.projectOne = f.environment(t, "project", nil)
	return f
}

func (f environmentFixture) environment(t *testing.T, name string, keyID *int) db.ExecutionEnvironment {
	t.Helper()
	env, err := f.store.CreateExecutionEnvironment(db.ExecutionEnvironment{
		ProjectID: f.template.ProjectID, Name: name, Image: "ghcr.io/acme/" + name + ":1", RegistryKeyID: keyID,
	})
	require.NoError(t, err)
	return env
}

func TestApplyExecutionEnvironment(t *testing.T) {
	tests := []struct {
		name           string
		own            bool
		projectDefault bool
		disabled       bool
		app            db.TemplateApp
		want           string
	}{
		{name: "nothing is set"},
		{name: "the template's own", own: true, want: "own"},
		{name: "the template's own wins", own: true, projectDefault: true, want: "own"},
		{name: "the default of the project", projectDefault: true, want: "project"},
		{name: "the template runs without one", projectDefault: true, disabled: true},
		{name: "an agent does not take the default", projectDefault: true, app: db.AppClaude},
		{name: "an agent takes its own", own: true, app: db.AppClaude, want: "own"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newEnvironmentFixture(t)
			if tt.projectDefault {
				require.NoError(t, f.store.SetDefaultExecutionEnvironment(f.template.ProjectID, &f.projectOne.ID))
			}
			tpl := f.template
			tpl.App = tt.app
			tpl.ExecutionEnvironmentDisabled = tt.disabled
			if tt.own {
				tpl.ExecutionEnvironmentID = &f.own.ID
			}
			task := db.Task{ExecutionEnvironmentImage: new("sent/by-the-client")}

			require.NoError(t, f.pool.applyExecutionEnvironment(&task, tpl))

			if tt.want == "" {
				assert.False(t, task.InExecutionEnvironment(), "what the client sent is dropped")
				return
			}
			assert.Equal(t, tt.want, *task.ExecutionEnvironmentName)
			assert.Equal(t, "ghcr.io/acme/"+tt.want+":1", *task.ExecutionEnvironmentImage)
		})
	}
}

func TestAddTaskFrom_SendsATaskWithAnEnvironmentToARunner(t *testing.T) {
	f := newEnvironmentFixture(t)
	f.template.ExecutionEnvironmentID = &f.own.ID
	require.NoError(t, f.store.UpdateTemplate(f.template))

	created, err := f.pool.AddTaskFrom(context.Background(), audit.TriggerAPI, db.Task{TemplateID: f.template.ID}, nil, "", f.template.ProjectID, false)
	require.NoError(t, err)

	registered := <-f.pool.register
	assert.IsType(t, &RemoteJob{}, registered.job)
	stored, err := f.store.GetTask(f.template.ProjectID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, f.own.ID, *stored.ExecutionEnvironmentID)
	assert.Equal(t, f.own.Image, *stored.ExecutionEnvironmentImage)
}

func TestRemoteJobRun_NeedsAContainerRunner(t *testing.T) {
	runner := func(executor *string) db.Runner {
		touched := tz.Now()
		return db.Runner{Name: "r", Active: true, IsDefault: true, Token: "token", Touched: &touched, Executor: executor}
	}

	tests := []struct {
		name    string
		runners []db.Runner
	}{
		{"no runner at all", nil},
		{"a runner that runs on the host", []db.Runner{runner(new("local"))}},
		{"a runner of an older version", []db.Runner{runner(nil)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newEnvironmentFixture(t)
			for _, r := range tt.runners {
				created, err := f.store.CreateRunner(r)
				require.NoError(t, err)
				created.Executor = r.Executor
				require.NoError(t, f.store.TouchRunner(created))
			}
			task := f.task
			task.SetExecutionEnvironment(&f.own)
			tr := NewTaskRunner(task, &f.pool, "", nil)
			f.pool.state.SetRunning(tr)
			job := &RemoteJob{Task: task, taskPool: &f.pool}

			err := job.Run("", nil, "")

			assert.ErrorContains(t, err, `execution environment "own"`)
			assert.ErrorContains(t, err, "Docker or Kubernetes executor")
		})
	}
}

func TestContainerRunners(t *testing.T) {
	kept := containerRunners([]db.Runner{{ID: 1, Executor: new("local")}, {ID: 2, Executor: new("docker")}, {ID: 3}, {ID: 4, Executor: new("k8s")}})
	require.Len(t, kept, 2)
	assert.Equal(t, 2, kept[0].ID)
	assert.Equal(t, 4, kept[1].ID)
}

func TestNoContainerRunnerError_NamesTheTag(t *testing.T) {
	task := db.Task{}
	task.SetExecutionEnvironment(&db.ExecutionEnvironment{ID: 1, Name: "ansible", Image: "alpine"})
	assert.ErrorContains(t, noContainerRunnerError(task, new("prod")), `a runner with the tag "prod"`)
}

// A move to the open-source edition must not take a task out of its container.
func TestRemoteJobRun_ABuildWithoutContainerExecutors(t *testing.T) {
	f := newEnvironmentFixture(t)
	f.pool.containerExecutors = false
	runner, err := f.store.CreateRunner(db.Runner{Name: "r", Active: true, IsDefault: true, Token: "token"})
	require.NoError(t, err)
	runner.Executor = new("docker")
	require.NoError(t, f.store.TouchRunner(runner))
	task := f.task
	tpl := f.template
	tpl.ExecutionEnvironmentID = &f.own.ID
	require.NoError(t, f.pool.applyExecutionEnvironment(&task, tpl))

	err = (&RemoteJob{Task: task, taskPool: &f.pool}).Run("", nil, "")

	assert.ErrorContains(t, err, `execution environment "own"`)
	assert.ErrorContains(t, err, `"Do not use"`)
}

func TestContainerRunners_PrefersTheKnownOnes(t *testing.T) {
	got := containerRunners([]db.Runner{
		{ID: 1, Webhook: "https://example.com"},
		{ID: 2, Executor: new("local")},
		{ID: 3, Executor: new("k8s")},
		{ID: 4},
	})

	require.Len(t, got, 2)
	assert.Equal(t, 3, got[0].ID)
	assert.Equal(t, 1, got[1].ID)
}

func TestCheckExecutionEnvironmentRunner(t *testing.T) {
	inside := db.Task{}
	inside.SetExecutionEnvironment(&db.ExecutionEnvironment{ID: 1, Name: "ansible", Image: "alpine"})

	tests := []struct {
		name    string
		task    db.Task
		runner  db.Runner
		wantErr string
	}{
		{"a task without an environment", db.Task{}, db.Runner{}, ""},
		{"a container runner", inside, db.Runner{Executor: new("docker")}, ""},
		{"a local runner", inside, db.Runner{ID: 7, Executor: new("local")}, "runner #7"},
		{"a webhook runner that reports no executor", inside, db.Runner{ID: 8, Webhook: "https://example.com"}, "runner #8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CheckExecutionEnvironmentRunner(tt.task, tt.runner)
			if tt.wantErr == "" {
				assert.NoError(t, err)
				return
			}
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}
}

func TestRegistryCredential(t *testing.T) {
	f := newEnvironmentFixture(t)
	key, err := f.store.CreateAccessKey(db.AccessKey{ProjectID: &f.template.ProjectID, Name: "registry", Type: db.AccessKeyLoginPassword})
	require.NoError(t, err)
	private := f.environment(t, "private", &key.ID)

	taskOf := func(env db.ExecutionEnvironment) db.Task {
		task := f.task
		task.SetExecutionEnvironment(&env)
		return task
	}

	t.Run("no environment", func(t *testing.T) {
		got, err := f.pool.RegistryCredential(f.task)
		require.NoError(t, err)
		assert.Nil(t, got)
	})
	t.Run("no credential", func(t *testing.T) {
		got, err := f.pool.RegistryCredential(taskOf(f.own))
		require.NoError(t, err)
		assert.Nil(t, got)
	})
	t.Run("the credential", func(t *testing.T) {
		got, err := f.pool.RegistryCredential(taskOf(private))
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, key.ID, got.ID)
	})
	t.Run("another tag of the same registry", func(t *testing.T) {
		moved := private
		moved.Image = "ghcr.io/acme/private:0"
		got, err := f.pool.RegistryCredential(taskOf(moved))
		require.NoError(t, err)
		assert.NotNil(t, got)
	})
	t.Run("never for another registry", func(t *testing.T) {
		moved := private
		moved.Image = "evil.example.com/acme/private:1"
		got, err := f.pool.RegistryCredential(taskOf(moved))
		assert.ErrorContains(t, err, "another registry")
		assert.Nil(t, got)
	})
	t.Run("a deleted environment", func(t *testing.T) {
		gone := taskOf(private)
		require.NoError(t, f.store.DeleteExecutionEnvironment(private.ProjectID, private.ID))
		_, err := f.pool.RegistryCredential(gone)
		assert.ErrorContains(t, err, "was deleted")
		assert.False(t, errors.Is(err, db.ErrNotFound))
	})
}
