package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/semaphoreui/semaphore/api/sockets"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var errDBTimeout = errors.New("dial tcp: i/o timeout")

// timeoutStore wraps a real store and fails selected calls the way a database
// that stopped answering does.
type timeoutStore struct {
	db.Store
	failGetProject bool
	failUpdateTask bool
}

func (s *timeoutStore) GetProject(projectID int) (db.Project, error) {
	if s.failGetProject {
		return db.Project{}, errDBTimeout
	}
	return s.Store.GetProject(projectID)
}

func (s *timeoutStore) UpdateTask(task db.Task) error {
	if s.failUpdateTask {
		return errDBTimeout
	}
	return s.Store.UpdateTask(task)
}

// A database timeout while a new task is being prepared used to panic after
// the row was stored as "waiting": the task was never queued and never
// marked failed, so it stayed "waiting" forever.
func TestAddTaskFrom_DBTimeoutDuringPreparationFailsTheTask(t *testing.T) {
	fixture := newTaskRunnerRunFixture(t)
	fixture.pool.register = make(chan *TaskRunner, 1)
	fixture.pool.store = &timeoutStore{Store: fixture.store, failGetProject: true}

	var newTask db.Task
	var err error
	require.NotPanics(t, func() {
		newTask, err = fixture.pool.AddTaskFrom(context.Background(), audit.TriggerAPI,
			db.Task{TemplateID: fixture.template.ID}, nil, "", fixture.template.ProjectID, false)
	})
	require.ErrorIs(t, err, errDBTimeout)
	require.NotZero(t, newTask.ID)

	stored, err := fixture.store.GetTask(fixture.template.ProjectID, newTask.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskFailStatus, stored.Status)
	assert.NotNil(t, stored.End)
	assert.Empty(t, fixture.pool.register, "a failed task is not queued")
}

// When the database also rejects the status update, the request must still
// return an error instead of panicking.
func TestAddTaskFrom_DBTimeoutOnStatusUpdateReturnsAnError(t *testing.T) {
	fixture := newTaskRunnerRunFixture(t)
	fixture.pool.register = make(chan *TaskRunner, 1)
	fixture.pool.store = &timeoutStore{Store: fixture.store, failGetProject: true, failUpdateTask: true}

	var err error
	require.NotPanics(t, func() {
		_, err = fixture.pool.AddTaskFrom(context.Background(), audit.TriggerAPI,
			db.Task{TemplateID: fixture.template.ID}, nil, "", fixture.template.ProjectID, false)
	})
	require.ErrorIs(t, err, errDBTimeout)
	assert.Empty(t, fixture.pool.register)
}

// A status write that times out must not take the pool goroutine down.
func TestSaveStatus_DBTimeoutDoesNotPanic(t *testing.T) {
	fixture := newTaskRunnerRunFixture(t)
	fixture.pool.store = &timeoutStore{Store: fixture.store, failUpdateTask: true}
	taskRunner := TaskRunner{Task: fixture.task, Template: fixture.template, pool: &fixture.pool}

	var err error
	assert.NotPanics(t, func() { err = taskRunner.saveStatus(false) })
	assert.ErrorIs(t, err, errDBTimeout)
}

// A runner's status that cannot be stored must not be taken as applied: the
// task keeps its previous status and no listener sees the new one, so the
// runner can report it again.
func TestApplyRunnerStatus_DBTimeoutKeepsPreviousStatus(t *testing.T) {
	fixture := newTaskRunnerRunFixture(t)
	fixture.pool.store = &timeoutStore{Store: fixture.store, failUpdateTask: true}
	task := fixture.task
	task.Status = task_logger.TaskRunningStatus
	taskRunner := TaskRunner{Task: task, Template: fixture.template, pool: &fixture.pool}

	var heard []task_logger.TaskStatus
	taskRunner.AddStatusListener(func(status task_logger.TaskStatus) {
		heard = append(heard, status)
	})

	err := taskRunner.ApplyRunnerStatus(task_logger.TaskSuccessStatus)

	require.ErrorIs(t, err, errDBTimeout)
	assert.Equal(t, task_logger.TaskRunningStatus, taskRunner.Task.Status)
	assert.Empty(t, heard)
}

func TestApplyRunnerStatus_StoresTheStatus(t *testing.T) {
	fixture := newTaskRunnerRunFixture(t)
	taskRunner := TaskRunner{Task: fixture.task, Template: fixture.template, pool: &fixture.pool}

	require.NoError(t, taskRunner.ApplyRunnerStatus(task_logger.TaskSuccessStatus))

	stored, err := fixture.store.GetTaskByID(fixture.task.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskSuccessStatus, stored.Status)
	assert.Equal(t, task_logger.TaskSuccessStatus, taskRunner.Task.Status)
}

// In HA, finalizing refreshes the task from the database. When the write of
// the terminal status failed, the row still says "running"; the refresh must
// not replace the result, or the task ends as "running" with an end time.
func TestFinalizeRemoteTask_HAKeepsTerminalStatusTheRowLacks(t *testing.T) {
	fixture := newTaskRunnerRunFixture(t)
	prevHA := util.Config.HA
	t.Cleanup(func() { util.Config.HA = prevHA })
	util.Config.HA = &util.HAConfig{Enabled: true}

	task := fixture.task
	task.Status = task_logger.TaskRunningStatus
	require.NoError(t, fixture.store.UpdateTask(task))

	task.Status = task_logger.TaskFailStatus // reported, but never stored
	taskRunner := &TaskRunner{Task: task, Template: fixture.template, pool: &fixture.pool}

	fixture.pool.FinalizeRemoteTask(taskRunner, nil)

	stored, err := fixture.store.GetTaskByID(task.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskFailStatus, stored.Status)
	assert.NotNil(t, stored.End)
}

// recordingBroadcaster captures the statuses sent to task viewers.
type recordingBroadcaster struct {
	statuses []task_logger.TaskStatus
}

func (b *recordingBroadcaster) Start() {}
func (b *recordingBroadcaster) Stop()  {}
func (b *recordingBroadcaster) Publish(_ int, msg []byte) {
	var update struct {
		Status task_logger.TaskStatus `json:"status"`
	}
	if json.Unmarshal(msg, &update) == nil {
		b.statuses = append(b.statuses, update.Status)
	}
}

// A status that was not stored is shown to viewers only when the task keeps
// it: a runner's status is restored, so viewers must not see it.
func TestSaveStatus_DBTimeoutPublishesOnlyAKeptStatus(t *testing.T) {
	tests := []struct {
		name           string
		requirePersist bool
		expected       []task_logger.TaskStatus
	}{
		{"status kept in memory", false, []task_logger.TaskStatus{task_logger.TaskSuccessStatus}},
		{"status restored", true, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			broadcaster := &recordingBroadcaster{}
			sockets.SetBroadcaster(broadcaster)
			t.Cleanup(func() { sockets.SetBroadcaster(nil) })

			fixture := newTaskRunnerRunFixture(t)
			fixture.pool.store = &timeoutStore{Store: fixture.store, failUpdateTask: true}
			task := fixture.task
			task.Status = task_logger.TaskSuccessStatus
			taskRunner := TaskRunner{Task: task, Template: fixture.template, pool: &fixture.pool, users: []int{1}}

			err := taskRunner.saveStatus(tt.requirePersist)

			require.ErrorIs(t, err, errDBTimeout)
			assert.Equal(t, tt.expected, broadcaster.statuses)
		})
	}
}

// stopDuringWriteStore fails the first task write after running onFirstWrite,
// which stands in for a request handled while the write is in flight.
type stopDuringWriteStore struct {
	db.Store
	onFirstWrite func()
	written      bool
}

func (s *stopDuringWriteStore) UpdateTask(task db.Task) error {
	if !s.written {
		s.written = true
		s.onFirstWrite()
		return errDBTimeout
	}
	return s.Store.UpdateTask(task)
}

// A stop accepted while a runner's status is being written must survive the
// failure of that write: restoring the old status would let the runner's next
// "running" report through and the job would keep running.
func TestApplyRunnerStatus_FailedWriteKeepsAStopAcceptedMeanwhile(t *testing.T) {
	fixture := newTaskRunnerRunFixture(t)
	task := fixture.task
	task.Status = task_logger.TaskStartingStatus
	taskRunner := TaskRunner{Task: task, Template: fixture.template, pool: &fixture.pool}

	fixture.pool.store = &stopDuringWriteStore{
		Store: fixture.store,
		onFirstWrite: func() {
			taskRunner.SetStatus(task_logger.TaskStoppingStatus)
		},
	}

	err := taskRunner.ApplyRunnerStatus(task_logger.TaskRunningStatus)

	require.ErrorIs(t, err, errDBTimeout)
	assert.Equal(t, task_logger.TaskStoppingStatus, taskRunner.Task.Status)

	// The runner reports "running" again; the stop still holds.
	require.NoError(t, taskRunner.ApplyRunnerStatus(task_logger.TaskRunningStatus))
	assert.Equal(t, task_logger.TaskStoppingStatus, taskRunner.Task.Status)
	stored, err := fixture.store.GetTaskByID(task.ID)
	require.NoError(t, err)
	assert.Equal(t, task_logger.TaskStoppingStatus, stored.Status)
}
