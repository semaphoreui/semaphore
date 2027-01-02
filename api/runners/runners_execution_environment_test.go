package runners

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/runners"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetRunner_KeepsTheExecutorItReportsNow(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })
	store := sql.InitConfigCreateTestStore()
	pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, nil, nil, nil, nil, nil)
	ctrl := NewRunnerController(store, &pool, nil, nil)
	runner, err := store.CreateRunner(db.Runner{Name: "r", Active: true})
	require.NoError(t, err)

	for _, tt := range []struct {
		header string
		want   *string
	}{
		{"docker", new("docker")},
		{"k8s", new("k8s")},
		{"local", new("local")},
		{"docker", new("docker")},
		{"something-else", nil},
		{"docker", new("docker")},
		{"", nil},
	} {
		runner, err = store.GetGlobalRunner(runner.ID)
		require.NoError(t, err)
		r := httptest.NewRequest(http.MethodGet, "/api/internal/runners", nil)
		if tt.header != "" {
			r.Header.Set("X-Runner-Executor", tt.header)
		}
		w := httptest.NewRecorder()
		ctrl.GetRunner(w, helpers.SetContextValue(r, "runner", runner))
		require.Equal(t, http.StatusOK, w.Code)

		stored, err := store.GetGlobalRunner(runner.ID)
		require.NoError(t, err)
		assert.Equal(t, tt.want, stored.Executor, "header %q", tt.header)
	}
}

func TestPrepareRemoteJob_ExecutionEnvironment(t *testing.T) {
	tests := []struct {
		name     string
		executor *string
		sent     bool
	}{
		{"a container runner gets the image and the credential", new("docker"), true},
		{"a runner on the host gets nothing", new("local"), false},
		{"an older runner gets nothing", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prevCfg := util.Config
			t.Cleanup(func() { util.Config = prevCfg })
			store := sql.InitConfigCreateTestStore()
			encryption := server.NewAccessKeyEncryptionService(store, store, store, store)
			pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, encryption, nil, nopLogWriteService{}, nil, nil)
			// Finalizing a refused task reports it to the queue of the pool.
			go pool.Run()
			t.Cleanup(pool.Stop)
			c := &RunnerController{taskPool: &pool, encryptionService: encryption}
			project, err := store.CreateProject(db.Project{Name: "p"})
			require.NoError(t, err)
			none, err := store.CreateAccessKey(db.AccessKey{ProjectID: &project.ID, Type: db.AccessKeyNone})
			require.NoError(t, err)
			registry := db.AccessKey{ProjectID: &project.ID, Name: "registry", Type: db.AccessKeyLoginPassword, LoginPassword: db.LoginPassword{Login: "robot", Password: "secret"}}
			require.NoError(t, encryption.SerializeSecret(&registry))
			registry, err = store.CreateAccessKey(registry)
			require.NoError(t, err)
			env, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: project.ID, Name: "ansible", Image: "ghcr.io/acme/ansible:1", RegistryKeyID: &registry.ID})
			require.NoError(t, err)
			repo, err := store.CreateRepository(db.Repository{ProjectID: project.ID, SSHKeyID: none.ID, Name: "repo", GitURL: "https://example.com/r.git", GitBranch: "main"})
			require.NoError(t, err)
			tpl, err := store.CreateTemplate(db.Template{Name: "t", Playbook: "t.sh", App: db.AppBash, ProjectID: project.ID, RepositoryID: repo.ID})
			require.NoError(t, err)
			runner, err := store.CreateRunner(db.Runner{Name: "r", Active: true})
			require.NoError(t, err)
			runner.Executor = tt.executor
			task := db.Task{ProjectID: project.ID, TemplateID: tpl.ID, Status: task_logger.TaskStartingStatus, RunnerID: &runner.ID}
			task.SetExecutionEnvironment(&env)
			task, err = store.CreateTask(task, 0)
			require.NoError(t, err)
			tr := tasks.NewTaskRunner(task, &pool, "", nil)
			tr.Template = tpl
			pool.StateStore().SetRunning(tr)
			state := runners.RunnerState{AccessKeys: make(map[int]db.AccessKey)}

			c.prepareRemoteJob(tr, &runner, &state)

			assert.NotContains(t, state.AccessKeys, registry.ID, "the credential belongs to the job, not to the runner")
			if !tt.sent {
				assert.Empty(t, state.NewJobs)
				stored, err := store.GetTask(project.ID, task.ID)
				require.NoError(t, err)
				assert.Equal(t, task_logger.TaskFailStatus, stored.Status)
				return
			}
			require.Len(t, state.NewJobs, 1)
			job := state.NewJobs[0]
			assert.Equal(t, "ghcr.io/acme/ansible:1", *job.Task.ExecutionEnvironmentImage)
			require.Equal(t, registry.ID, *job.RegistryKeyID)
			assert.Equal(t, db.LoginPassword{Login: "robot", Password: "secret"}, job.AccessKeys[registry.ID].LoginPassword)
		})
	}
}
