package runners

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/runners"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterRunner_InvalidTokenReturnsBadRequest(t *testing.T) {
	store := sql.InitConfigCreateTestStore()

	body, err := json.Marshal(map[string]any{
		"registration_token": "not-a-valid-token",
		"name":               "test-runner",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/internal/runners", bytes.NewReader(body))
	req = helpers.SetContextValue(req, "store", store)

	w := httptest.NewRecorder()
	RegisterRunner(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var res map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.Equal(t, "Invalid registration token", res["error"])
}

func newProgressRequest(t *testing.T, store db.Store, runner db.Runner, progress runners.RunnerProgress) *http.Request {
	t.Helper()

	body, err := json.Marshal(progress)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPut, "/api/internal/runners", bytes.NewReader(body))
	req = helpers.SetContextValue(req, "store", store)
	req = helpers.SetContextValue(req, "runner", runner)
	return req
}

func decodeProgressResponse(t *testing.T, w *httptest.ResponseRecorder) runners.RunnerProgressResponse {
	t.Helper()

	var res runners.RunnerProgressResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	return res
}

func TestUpdateRunner_StoppedTaskReportedAsTerminated(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	store := sql.InitConfigCreateTestStore() // also initializes util.Config

	pool := tasks.CreateTaskPool(
		store,
		tasks.NewMemoryTaskStateStore(),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	ctrl := NewRunnerController(nil, &pool, nil, nil)

	runnerID := 1

	// The task was stopped on the server while the runner was offline.
	tr := tasks.NewTaskRunner(db.Task{
		ID:        5,
		ProjectID: 1,
		RunnerID:  &runnerID,
		Status:    task_logger.TaskStoppedStatus,
	}, &pool, "", nil)
	pool.StateStore().SetRunning(tr)

	req := newProgressRequest(t, store, db.Runner{ID: runnerID}, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     5,
			Status: task_logger.TaskRunningStatus,
			LogRecords: []runners.LogRecord{
				{Time: tz.Now(), Message: "late output"},
			},
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []int{5}, decodeProgressResponse(t, w).TerminatedJobs)

	// The late report must not overwrite the terminal status.
	assert.Equal(t, task_logger.TaskStoppedStatus, tr.Task.Status)
}

func TestUpdateRunner_UnknownTaskReportedAsTerminated(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	store := sql.InitConfigCreateTestStore()

	pool := tasks.CreateTaskPool(
		store,
		tasks.NewMemoryTaskStateStore(),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	ctrl := NewRunnerController(nil, &pool, nil, nil)

	req := newProgressRequest(t, store, db.Runner{ID: 1}, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     999, // neither in the pool nor in the database
			Status: task_logger.TaskRunningStatus,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []int{999}, decodeProgressResponse(t, w).TerminatedJobs)
}

func TestUpdateRunner_ReassignedTaskReportedAsTerminated(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	store := sql.InitConfigCreateTestStore()

	pool := tasks.CreateTaskPool(
		store,
		tasks.NewMemoryTaskStateStore(),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	ctrl := NewRunnerController(nil, &pool, nil, nil)

	oldRunnerID := 1
	newRunnerID := 2

	// Task was reassigned from runner 1 to runner 2 while runner 1 still had
	// the job in its local pool (e.g. after requeueTaskRunnerOffline).
	tr := tasks.NewTaskRunner(db.Task{
		ID:        8,
		ProjectID: 1,
		RunnerID:  &newRunnerID,
		Status:    task_logger.TaskStartingStatus,
	}, &pool, "", nil)
	pool.StateStore().SetRunning(tr)

	req := newProgressRequest(t, store, db.Runner{ID: oldRunnerID}, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     8,
			Status: task_logger.TaskRunningStatus,
			LogRecords: []runners.LogRecord{
				{Time: tz.Now(), Message: "stale runner output"},
			},
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, []int{8}, decodeProgressResponse(t, w).TerminatedJobs)

	// The late report must not overwrite status or assignee.
	assert.Equal(t, task_logger.TaskStartingStatus, tr.Task.Status)
	assert.Equal(t, newRunnerID, *tr.Task.RunnerID)
}

func TestUpdateRunner_RunningTaskAcceptedWithoutTermination(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	store := sql.InitConfigCreateTestStore()

	pool := tasks.CreateTaskPool(
		store,
		tasks.NewMemoryTaskStateStore(),
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)
	ctrl := NewRunnerController(nil, &pool, nil, nil)

	runnerID := 1

	tr := tasks.NewTaskRunner(db.Task{
		ID:        7,
		ProjectID: 1,
		RunnerID:  &runnerID,
		Status:    task_logger.TaskRunningStatus,
	}, &pool, "", nil)
	pool.StateStore().SetRunning(tr)

	req := newProgressRequest(t, store, db.Runner{ID: runnerID}, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     7,
			Status: task_logger.TaskRunningStatus,
			LogRecords: []runners.LogRecord{
				{Time: tz.Now(), Message: "normal output"},
			},
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, decodeProgressResponse(t, w).TerminatedJobs)
	assert.Equal(t, task_logger.TaskRunningStatus, tr.Task.Status)
}

func TestRegisterRunner_NonSmrsTokenWithoutGlobalMatchReturnsBadRequest(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })
	util.Config = &util.ConfigType{
		RunnerRegistrationToken: "global-reg-token",
	}

	store := sql.InitConfigCreateTestStore()

	body, err := json.Marshal(map[string]any{
		"registration_token": "legacy-one-time-token-without-smrs-prefix",
		"name":               "test-runner",
	})
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/internal/runners", bytes.NewReader(body))
	req = helpers.SetContextValue(req, "store", store)

	w := httptest.NewRecorder()
	RegisterRunner(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUnregisterRunner_AlreadyRemovedRunnerIsNoContent(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	runner, err := store.CreateRunner(db.Runner{Name: "r"})
	require.NoError(t, err)
	require.NoError(t, store.DeleteGlobalRunner(runner.ID))

	req := httptest.NewRequest(http.MethodDelete, "/api/internal/runners", nil)
	req = helpers.SetContextValue(req, "store", store)
	req = helpers.SetContextValue(req, "runner", runner)
	w := httptest.NewRecorder()
	UnregisterRunner(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
}

// outputsCollectorFake stands in for the pro outputs collector on the server:
// it records what the handler asked it to validate and answers as told.
type outputsCollectorFake struct {
	err       error
	validated []string
}

func (c *outputsCollectorFake) Begin(string, int) (pro_interfaces.TaskOutputsCapture, error) {
	return nil, nil
}

func (c *outputsCollectorFake) Validate(document string) (*string, error) {
	c.validated = append(c.validated, document)
	if c.err != nil {
		return nil, c.err
	}
	return &document, nil
}

// ansibleTaskRepoFake records the host stats the handler stores.
type ansibleTaskRepoFake struct {
	db.AnsibleTaskRepository
	calls     int
	projectID int
	taskID    int
}

func (f *ansibleTaskRepoFake) RecordTaskHosts(projectID int, taskID int, hosts []db.AnsibleTaskHost) (map[string]int, error) {
	f.calls++
	f.projectID = projectID
	f.taskID = taskID
	return nil, nil
}

func (f *ansibleTaskRepoFake) LinkInventoryHosts(projectID int, taskID int, inventoryID int, hosts []db.AnsibleTaskHost, hostIDs map[string]int) error {
	return nil
}

type nopLogWriteService struct{}

func (nopLogWriteService) WriteEventLog(pro_interfaces.EventLogRecord) error { return nil }
func (nopLogWriteService) WriteTaskLog(pro_interfaces.TaskLogRecord) error   { return nil }
func (nopLogWriteService) WriteResult(any) error                             { return nil }

// remoteWorkflowTaskFixture is a workflow task assigned to a remote runner,
// persisted so terminal statuses and outputs can be written to the store.
type remoteWorkflowTaskFixture struct {
	store     db.Store
	pool      *tasks.TaskPool
	collector *outputsCollectorFake
	hostsRepo *ansibleTaskRepoFake
	runner    db.Runner
	task      *tasks.TaskRunner
}

func newRemoteWorkflowTaskFixture(t *testing.T) remoteWorkflowTaskFixture {
	t.Helper()

	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	store := sql.InitConfigCreateTestStore()
	hostsRepo := &ansibleTaskRepoFake{}

	// Finalizing a terminal status writes the task event through the log
	// write service, so the fixture needs one.
	pool := tasks.CreateTaskPool(
		store,
		tasks.NewMemoryTaskStateStore(),
		hostsRepo,
		nil,
		nil,
		nil,
		nopLogWriteService{},
		nil,
		nil,
	)
	collector := &outputsCollectorFake{}
	pool.SetTaskOutputsCollector(collector)

	proj, err := store.CreateProject(db.Project{})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{
		ProjectID: proj.ID,
		SSHKeyID:  key.ID,
		Name:      "Test",
		GitURL:    "git@example.com:test/test",
		GitBranch: "master",
	})
	require.NoError(t, err)
	inv, err := store.CreateInventory(db.Inventory{ProjectID: proj.ID})
	require.NoError(t, err)
	tpl, err := store.CreateTemplate(db.Template{
		Name:         "Test",
		Playbook:     "test.yml",
		ProjectID:    proj.ID,
		RepositoryID: repo.ID,
		InventoryID:  &inv.ID,
	})
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: proj.ID, TemplateID: tpl.ID}, 0)
	require.NoError(t, err)

	// UpdateTask persists runner_id, which references the runner table.
	runner, err := store.CreateRunner(db.Runner{Name: "remote", Token: "test-token", Active: true})
	require.NoError(t, err)
	runID := 11
	task.RunnerID = &runner.ID
	task.WorkflowRunID = &runID
	task.Status = task_logger.TaskRunningStatus

	tr := tasks.NewTaskRunner(task, &pool, "", nil)
	tr.Template = tpl
	pool.StateStore().SetRunning(tr)

	return remoteWorkflowTaskFixture{
		store:     store,
		pool:      &pool,
		collector: collector,
		hostsRepo: hostsRepo,
		runner:    runner,
		task:      tr,
	}
}

func TestUpdateRunner_OutputsIgnoredWhileRunning(t *testing.T) {
	fixture := newRemoteWorkflowTaskFixture(t)
	ctrl := NewRunnerController(nil, fixture.pool, nil, nil)
	document := `{"values":{"image_tag":"1.4.2"}}`

	req := newProgressRequest(t, fixture.store, fixture.runner, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:      fixture.task.Task.ID,
			Status:  task_logger.TaskRunningStatus,
			Outputs: &document,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, fixture.collector.validated)
	assert.Nil(t, fixture.task.Task.Artifacts)
	assert.Equal(t, task_logger.TaskRunningStatus, fixture.task.Task.Status)
}

// A workflow run may be progressed by any HA node as soon as the terminal
// status is in the database, so the outputs must be stored before it.
func TestUpdateRunner_SuccessStoresOutputsBeforeStatus(t *testing.T) {
	fixture := newRemoteWorkflowTaskFixture(t)
	ctrl := NewRunnerController(nil, fixture.pool, nil, nil)
	document := `{"values":{"image_tag":"1.4.2"}}`

	var storedAtSuccess *string
	fixture.task.AddStatusListener(func(status task_logger.TaskStatus) {
		if status != task_logger.TaskSuccessStatus {
			return
		}
		persisted, err := fixture.store.GetTaskByID(fixture.task.Task.ID)
		require.NoError(t, err)
		storedAtSuccess = persisted.Artifacts
	})

	req := newProgressRequest(t, fixture.store, fixture.runner, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:      fixture.task.Task.ID,
			Status:  task_logger.TaskSuccessStatus,
			Outputs: &document,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, decodeProgressResponse(t, w).TerminatedJobs)
	assert.Equal(t, []string{document}, fixture.collector.validated)
	assert.Equal(t, task_logger.TaskSuccessStatus, fixture.task.Task.Status)
	require.NotNil(t, storedAtSuccess)
	assert.Equal(t, document, *storedAtSuccess)
	require.NotNil(t, fixture.task.Task.Artifacts)
	assert.Equal(t, document, *fixture.task.Task.Artifacts)
}

func TestUpdateRunner_InvalidOutputsFailTheTask(t *testing.T) {
	fixture := newRemoteWorkflowTaskFixture(t)
	fixture.collector.err = errors.New("output name \"bad name\" is not valid")
	ctrl := NewRunnerController(nil, fixture.pool, nil, nil)
	document := `{"values":{"bad name":1}}`

	req := newProgressRequest(t, fixture.store, fixture.runner, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:      fixture.task.Task.ID,
			Status:  task_logger.TaskSuccessStatus,
			Outputs: &document,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, task_logger.TaskFailStatus, fixture.task.Task.Status)
	assert.Nil(t, fixture.task.Task.Artifacts)
	persisted, err := fixture.store.GetTaskByID(fixture.task.Task.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskFailStatus, persisted.Status)
	assert.Nil(t, persisted.Artifacts)
}

func TestUpdateRunner_SuccessWithoutOutputs(t *testing.T) {
	fixture := newRemoteWorkflowTaskFixture(t)
	ctrl := NewRunnerController(nil, fixture.pool, nil, nil)

	req := newProgressRequest(t, fixture.store, fixture.runner, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     fixture.task.Task.ID,
			Status: task_logger.TaskSuccessStatus,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, fixture.collector.validated)
	assert.Equal(t, task_logger.TaskSuccessStatus, fixture.task.Task.Status)
	assert.Nil(t, fixture.task.Task.Artifacts)
}

func TestUpdateRunner_FailedStatusStoresHosts(t *testing.T) {
	fixture := newRemoteWorkflowTaskFixture(t)
	ctrl := NewRunnerController(nil, fixture.pool, nil, nil)
	document := `{"version":1,"hosts":{"web-01":{"ok":2,"failed":1}}}`

	req := newProgressRequest(t, fixture.store, fixture.runner, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     fixture.task.Task.ID,
			Status: task_logger.TaskFailStatus,
			Hosts:  &document,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 1, fixture.hostsRepo.calls)
	assert.Equal(t, fixture.task.Task.ProjectID, fixture.hostsRepo.projectID)
	assert.Equal(t, fixture.task.Task.ID, fixture.hostsRepo.taskID)
	persisted, err := fixture.store.GetTaskByID(fixture.task.Task.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskFailStatus, persisted.Status)
}

func TestUpdateRunner_HostsIgnoredWhileRunning(t *testing.T) {
	fixture := newRemoteWorkflowTaskFixture(t)
	ctrl := NewRunnerController(nil, fixture.pool, nil, nil)
	document := `{"version":1,"hosts":{"web-01":{"ok":2}}}`

	req := newProgressRequest(t, fixture.store, fixture.runner, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     fixture.task.Task.ID,
			Status: task_logger.TaskRunningStatus,
			Hosts:  &document,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 0, fixture.hostsRepo.calls)
	assert.Equal(t, task_logger.TaskRunningStatus, fixture.task.Task.Status)
}

func TestUpdateRunner_InvalidHostsKeepStatus(t *testing.T) {
	fixture := newRemoteWorkflowTaskFixture(t)
	ctrl := NewRunnerController(nil, fixture.pool, nil, nil)
	document := `{`
	var output strings.Builder
	fixture.task.AddLogListener(func(_ time.Time, msg string) {
		output.WriteString(msg)
	})

	req := newProgressRequest(t, fixture.store, fixture.runner, runners.RunnerProgress{
		Jobs: []runners.JobProgress{{
			ID:     fixture.task.Task.ID,
			Status: task_logger.TaskSuccessStatus,
			Hosts:  &document,
		}},
	})
	w := httptest.NewRecorder()

	ctrl.UpdateRunner(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, 0, fixture.hostsRepo.calls)
	assert.Contains(t, output.String(), "Invalid host stats")
	persisted, err := fixture.store.GetTaskByID(fixture.task.Task.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskSuccessStatus, persisted.Status)
}

type pollEncryptionFake struct {
	server.AccessKeyEncryptionService
}

func (pollEncryptionFake) GetTaskSurveySecrets(int, int) (string, error) { return "", nil }
func (pollEncryptionFake) DeserializeSecret(*db.AccessKey) error         { return nil }

// The runner gets the poll node's copy of the task, which may resolve another
// inventory than the one recorded, for example after the template was switched
// while the task waited.
func TestGetRunner_RecordsInventoryOfSentJob(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })
	store := sql.InitConfigCreateTestStore()
	pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, nil, nil, nil, nil, nil)
	proj, err := store.CreateProject(db.Project{})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{
		ProjectID: proj.ID, SSHKeyID: key.ID, Name: "Test", GitURL: "git@example.com:test/test", GitBranch: "master",
	})
	require.NoError(t, err)
	recordedInventory, err := store.CreateInventory(db.Inventory{ProjectID: proj.ID})
	require.NoError(t, err)
	sentInventory, err := store.CreateInventory(db.Inventory{ProjectID: proj.ID})
	require.NoError(t, err)
	tpl, err := store.CreateTemplate(db.Template{
		Name: "Test", Playbook: "test.yml", ProjectID: proj.ID, RepositoryID: repo.ID, InventoryID: &sentInventory.ID,
	})
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: proj.ID, TemplateID: tpl.ID, EffectiveInventoryID: &recordedInventory.ID}, 0)
	require.NoError(t, err)
	runner := db.Runner{ID: 1}
	tr := tasks.NewTaskRunner(task, &pool, "", nil)
	tr.Task.RunnerID = &runner.ID
	tr.Task.Status = task_logger.TaskStartingStatus
	tr.Inventory = db.Inventory{ID: sentInventory.ID, ProjectID: proj.ID}
	pool.StateStore().SetRunning(tr)
	ctrl := NewRunnerController(&countingTouchRepo{RunnerManager: store}, &pool, pollEncryptionFake{}, nil)
	r := helpers.SetContextValue(httptest.NewRequest(http.MethodGet, "/api/internal/runners", nil), "runner", runner)
	w := httptest.NewRecorder()

	ctrl.GetRunner(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	var state runners.RunnerState
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &state))
	require.Len(t, state.NewJobs, 1)
	assert.Equal(t, sentInventory.ID, state.NewJobs[0].Inventory.ID)
	persisted, err := store.GetTaskByID(task.ID)
	require.NoError(t, err)
	require.NotNil(t, persisted.EffectiveInventoryID)
	assert.Equal(t, sentInventory.ID, *persisted.EffectiveInventoryID)
	require.NotNil(t, tr.Task.EffectiveInventoryID)
	assert.Equal(t, sentInventory.ID, *tr.Task.EffectiveInventoryID)
}

func TestPrepareRemoteJob_ARetryGoesToTheRunnerWithTheFailedHosts(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, nil, nil, nil, nil, nil)
	c := &RunnerController{taskPool: &pool, encryptionService: server.NewAccessKeyEncryptionService(store, store, store, store)}
	project, err := store.CreateProject(db.Project{Name: "retry"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &project.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: project.ID, SSHKeyID: key.ID, Name: "repo", GitURL: "git@example.com:test/test", GitBranch: "main"})
	require.NoError(t, err)
	inventory, err := store.CreateInventory(db.Inventory{ProjectID: project.ID})
	require.NoError(t, err)
	template, err := store.CreateTemplate(db.Template{Name: "play", Playbook: "site.yml", App: db.AppAnsible, ProjectID: project.ID, RepositoryID: repo.ID, InventoryID: &inventory.ID})
	require.NoError(t, err)
	source, err := store.CreateTask(db.Task{ProjectID: project.ID, TemplateID: template.ID}, 0)
	require.NoError(t, err)
	require.NoError(t, store.ReplaceAnsibleTaskHosts(project.ID, source.ID, []db.AnsibleTaskHost{
		{ProjectID: project.ID, TaskID: source.ID, Host: "web-01", Ok: 1},
		{ProjectID: project.ID, TaskID: source.ID, Host: "web-02", Failed: 1},
	}, nil))
	tr := tasks.NewTaskRunner(db.Task{ID: 77, ProjectID: project.ID, TemplateID: template.ID, Params: db.MapStringAnyField{"retry_failed_task_id": source.ID}}, &pool, "", nil)
	tr.Template = template
	state := runners.RunnerState{AccessKeys: make(map[int]db.AccessKey)}

	c.prepareRemoteJob(tr, &db.Runner{ID: 1}, &state)

	require.Len(t, state.NewJobs, 1)
	assert.Equal(t, []string{"web-02"}, state.NewJobs[0].Task.Params["limit"])
	assert.Equal(t, true, state.NewJobs[0].Template.TaskParams["allow_override_limit"])
	assert.NotContains(t, tr.Task.Params, "limit")
}

// The template may hide the dry run after the task was queued, and an older runner would then run
// the playbook for real.
func TestPrepareRemoteJob_ADryRunTheTemplateHidesIsNotDispatched(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	pool := tasks.CreateTaskPool(store, tasks.NewMemoryTaskStateStore(), nil, nil, nil, nil, nopLogWriteService{}, nil, nil)
	go pool.Run()
	t.Cleanup(pool.Stop)
	c := &RunnerController{taskPool: &pool, encryptionService: server.NewAccessKeyEncryptionService(store, store, store, store)}
	project, err := store.CreateProject(db.Project{Name: "dry run"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &project.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: project.ID, SSHKeyID: key.ID, Name: "repo", GitURL: "git@example.com:test/test", GitBranch: "main"})
	require.NoError(t, err)
	inventory, err := store.CreateInventory(db.Inventory{ProjectID: project.ID})
	require.NoError(t, err)
	template, err := store.CreateTemplate(db.Template{Name: "play", Playbook: "site.yml", App: db.AppAnsible, ProjectID: project.ID,
		RepositoryID: repo.ID, InventoryID: &inventory.ID, TaskParams: db.MapStringAnyField{"hide_dry_run": true}})
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: project.ID, TemplateID: template.ID, Params: db.MapStringAnyField{"dry_run": true}}, 0)
	require.NoError(t, err)
	tr := tasks.NewTaskRunner(task, &pool, "", nil)
	tr.Template = template
	state := runners.RunnerState{AccessKeys: make(map[int]db.AccessKey)}

	c.prepareRemoteJob(tr, &db.Runner{ID: 1}, &state)

	assert.Empty(t, state.NewJobs)
	assert.Equal(t, task_logger.TaskFailStatus, tr.Task.Status)
}
