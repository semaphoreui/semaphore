package runners

import (
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestJob(id int) *job {
	return &job{
		job:    &tasks.LocalExecutor{Task: db.Task{ID: id}},
		taskID: id,
	}
}

func initConfig(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	util.Config = &util.ConfigType{
		Runner: &util.RunnerConfig{
			Executor:   &util.ExecutorConfig{},
			Connection: &util.RunnerConnectionConfig{},
		},
	}

}

func TestJobPool_QueueOrder(t *testing.T) {
	initConfig(t)

	p := NewJobPool(nil)

	assert.Equal(t, 0, p.queueLen())

	p.enqueue(newTestJob(1))
	p.enqueue(newTestJob(2))
	p.enqueue(newTestJob(3))

	assert.Equal(t, 3, p.queueLen())
	assert.True(t, p.existsInQueue(2))
	assert.False(t, p.existsInQueue(99))

	// FIFO order.
	j, ok := p.dequeue()
	require.True(t, ok)
	assert.Equal(t, 1, j.taskID)

	j, ok = p.dequeue()
	require.True(t, ok)
	assert.Equal(t, 2, j.taskID)

	j, ok = p.dequeue()
	require.True(t, ok)
	assert.Equal(t, 3, j.taskID)

	_, ok = p.dequeue()
	assert.False(t, ok)
}

func TestJobPool_RunningJobsLifecycle(t *testing.T) {
	initConfig(t)

	p := NewJobPool(nil)

	assert.Equal(t, 0, p.runningJobsCount())
	assert.Nil(t, p.getRunningJob(1))

	rj := &runningJob{
		job:    &tasks.LocalExecutor{Task: db.Task{ID: 1}},
		status: task_logger.TaskRunningStatus,
	}
	p.addRunningJob(1, rj)

	assert.Equal(t, 1, p.runningJobsCount())
	assert.Same(t, rj, p.getRunningJob(1))

	snapshot := p.snapshotRunningJobs()
	assert.Len(t, snapshot, 1)
	// Snapshot is a copy: deleting from it must not affect the pool.
	delete(snapshot, 1)
	assert.Equal(t, 1, p.runningJobsCount())

	p.deleteRunningJob(1)
	assert.Equal(t, 0, p.runningJobsCount())
	assert.Nil(t, p.getRunningJob(1))
}

func TestJobPool_HasRunningJobs(t *testing.T) {
	initConfig(t)

	p := NewJobPool(nil)
	assert.False(t, p.hasRunningJobs())

	p.addRunningJob(1, &runningJob{
		job:    &tasks.LocalExecutor{Task: db.Task{ID: 1}},
		status: task_logger.TaskSuccessStatus, // finished
	})
	assert.False(t, p.hasRunningJobs())

	p.addRunningJob(2, &runningJob{
		job:    &tasks.LocalExecutor{Task: db.Task{ID: 2}},
		status: task_logger.TaskRunningStatus, // not finished
	})
	assert.True(t, p.hasRunningJobs())
}

func TestJobPool_ApplyTerminatedJobs(t *testing.T) {
	initConfig(t)

	p := NewJobPool(nil)

	// Running job: must be emergency stopped and removed.
	lj := &tasks.LocalExecutor{Task: db.Task{ID: 1}}
	rj := &runningJob{job: lj, status: task_logger.TaskRunningStatus}
	lj.Logger = rj
	p.addRunningJob(1, rj)

	// Already finished job: must be removed without a status change or kill.
	lj2 := &tasks.LocalExecutor{Task: db.Task{ID: 2}}
	rj2 := &runningJob{job: lj2, status: task_logger.TaskSuccessStatus}
	lj2.Logger = rj2
	p.addRunningJob(2, rj2)

	// Unknown task ID (99) must be a no-op.
	p.applyTerminatedJobs([]int{1, 2, 99})

	assert.Equal(t, task_logger.TaskStoppedStatus, rj.getStatus())
	assert.True(t, lj.IsKilled())

	assert.Equal(t, task_logger.TaskSuccessStatus, rj2.getStatus())
	assert.False(t, lj2.IsKilled())

	assert.Equal(t, 0, p.runningJobsCount())
}

func TestJobPool_UnregisterSendsRunnerToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodDelete, r.Method)
		assert.Equal(t, "/api/internal/runners", r.URL.Path)
		assert.Equal(t, "runner-token", r.Header.Get("X-Runner-Token"))
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)

	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Token:      "runner-token",
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := &JobPool{client: newHTTPClient()}

	require.NoError(t, p.Unregister())
}

func TestJobPool_UnregisterDoesNotFollowRedirect(t *testing.T) {
	var redirectedRequests atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectedRequests.Add(1)
		assert.Empty(t, r.Header.Get("X-Runner-Token"))
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(target.Close)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Location", target.URL+"/api/internal/runners")
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	t.Cleanup(server.Close)

	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	util.Config = &util.ConfigType{
		WebHost: server.URL,
		Runner: &util.RunnerConfig{
			Token:      "runner-token",
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := &JobPool{client: newHTTPClient()}

	assert.Error(t, p.Unregister())
	assert.Zero(t, redirectedRequests.Load())
}

func TestJobPool_CheckNewJobsExecutorErrorUsesTaskProjectID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		err := json.NewEncoder(w).Encode(RunnerState{
			NewJobs: []JobData{{
				Task: db.Task{
					ID:        42,
					ProjectID: 7,
				},
			}},
		})
		require.NoError(t, err)
	}))
	defer server.Close()

	previousConfig := util.Config
	util.Config = &util.ConfigType{
		WebHost: server.URL,
		Runner: &util.RunnerConfig{
			Token:      "test-token",
			Connection: &util.RunnerConnectionConfig{},
		},
	}
	defer func() {
		util.Config = previousConfig
	}()

	p := &JobPool{
		runningJobs: make(map[int]*runningJob),
		queue:       make([]*job, 0),
		startedAt:   time.Now(),
		client:      newHTTPClient(),
	}

	require.NotPanics(t, p.checkNewJobs)
	assert.Equal(t, 0, p.queueLen())
}

func TestJobPool_CheckNewJobsKillsJobStoppedByServer(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status task_logger.TaskStatus
	}{
		{name: "stopped", status: task_logger.TaskStoppedStatus},
		{name: "stopping", status: task_logger.TaskStoppingStatus},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				err := json.NewEncoder(w).Encode(RunnerState{
					CurrentJobs: []JobState{{ID: 1, Status: tc.status}},
				})
				require.NoError(t, err)
			}))
			defer server.Close()

			previousConfig := util.Config
			util.Config = &util.ConfigType{
				WebHost: server.URL,
				Runner: &util.RunnerConfig{
					Token:      "test-token",
					Connection: &util.RunnerConnectionConfig{},
				},
			}
			defer func() {
				util.Config = previousConfig
			}()

			p := &JobPool{
				runningJobs: map[int]*runningJob{},
				queue:       []*job{},
				startedAt:   time.Now(),
				client:      newHTTPClient(),
			}

			lj := &tasks.LocalExecutor{Task: db.Task{ID: 1}}
			rj := &runningJob{job: lj, status: task_logger.TaskRunningStatus}
			lj.Logger = rj
			p.addRunningJob(1, rj)

			p.checkNewJobs()

			assert.True(t, lj.IsKilled())
			assert.Equal(t, tc.status, rj.getStatus())
		})
	}

	t.Run("locally succeeded", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			err := json.NewEncoder(w).Encode(RunnerState{
				CurrentJobs: []JobState{{ID: 1, Status: task_logger.TaskStoppedStatus}},
			})
			require.NoError(t, err)
		}))
		defer server.Close()

		previousConfig := util.Config
		util.Config = &util.ConfigType{
			WebHost: server.URL,
			Runner: &util.RunnerConfig{
				Token:      "test-token",
				Connection: &util.RunnerConnectionConfig{},
			},
		}
		defer func() {
			util.Config = previousConfig
		}()

		p := &JobPool{
			runningJobs: map[int]*runningJob{},
			queue:       []*job{},
			startedAt:   time.Now(),
			client:      newHTTPClient(),
		}

		lj := &tasks.LocalExecutor{Task: db.Task{ID: 1}}
		rj := &runningJob{job: lj, status: task_logger.TaskSuccessStatus}
		lj.Logger = rj
		p.addRunningJob(1, rj)

		p.checkNewJobs()

		assert.False(t, lj.IsKilled())
		assert.Equal(t, task_logger.TaskSuccessStatus, rj.getStatus())
	})
}

// gateExecutor blocks in Run until release is closed. Kill can finish the job
// on the poll goroutine, which is the cancellation race in checkNewJobs.
type gateExecutor struct {
	started      chan struct{}
	release      chan struct{}
	runErr       error
	onKill       func()
	statusAtKill task_logger.TaskStatus
	killed       atomic.Bool
}

func (e *gateExecutor) Run(string, *string, string) error {
	if e.started != nil {
		close(e.started)
	}
	if e.release != nil {
		<-e.release
	}
	return e.runErr
}

func (e *gateExecutor) Kill() {
	e.killed.Store(true)
	if e.onKill != nil {
		e.onKill()
	}
}

func (e *gateExecutor) IsKilled() bool { return e.killed.Load() }

func (e *gateExecutor) Async() bool { return false }

func (e *gateExecutor) Prepare(string, *string, string) error { return nil }

func (e *gateExecutor) Cleanup() {}

func (e *gateExecutor) SetLogger(task_logger.Logger) {}

func (e *gateExecutor) SetStatus(task_logger.TaskStatus) {}

// The job reaches a finished result inside Kill, before the poll applies the
// server status. That result must stay, and the stop must already be recorded
// when Kill runs, or the job is left on stopping with nothing to move it on.
func TestJobPool_CheckNewJobsKeepsFinishedResultDuringCancel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		require.NoError(t, json.NewEncoder(w).Encode(RunnerState{
			CurrentJobs: []JobState{{ID: 1, Status: task_logger.TaskStoppingStatus}},
		}))
	}))
	t.Cleanup(server.Close)

	prev := util.Config
	t.Cleanup(func() { util.Config = prev })
	util.Config = &util.ConfigType{
		WebHost: server.URL,
		Runner: &util.RunnerConfig{
			Token:      "test-token",
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := &JobPool{
		runningJobs: map[int]*runningJob{},
		queue:       []*job{},
		startedAt:   time.Now(),
		client:      newHTTPClient(),
	}

	ex := &gateExecutor{}
	rj := &runningJob{job: ex, taskID: 1, status: task_logger.TaskRunningStatus}
	ex.onKill = func() {
		ex.statusAtKill = rj.getStatus()
		rj.finish(task_logger.TaskSuccessStatus, nil)
	}
	p.addRunningJob(1, rj)

	p.checkNewJobs()

	assert.True(t, ex.IsKilled())
	assert.Equal(t, task_logger.TaskStoppingStatus, ex.statusAtKill)
	assert.Equal(t, task_logger.TaskSuccessStatus, rj.getStatus())
}

// A job registered in Run has executing set before its goroutine starts. A
// server stop in that gap must not drop it from the pool.
func TestJobPool_RegisteredJobStaysUntilExecutingClears(t *testing.T) {
	var reports []RunnerProgress
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPut, r.Method)
		var body RunnerProgress
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		reports = append(reports, body)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)

	prev := util.Config
	t.Cleanup(func() { util.Config = prev })
	util.Config = &util.ConfigType{
		WebHost: server.URL,
		Runner: &util.RunnerConfig{
			Token:      "test-token",
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := &JobPool{
		runningJobs: map[int]*runningJob{},
		queue:       []*job{},
		startedAt:   time.Now(),
		client:      newHTTPClient(),
	}

	// Mirrors the JobPool.Run registration path: executing is true before
	// runJob runs, and a stop can land while status is still starting.
	rj := &runningJob{
		job:       &gateExecutor{},
		taskID:    1,
		status:    task_logger.TaskStartingStatus,
		executing: true,
	}
	p.addRunningJob(1, rj)
	rj.SetStatus(task_logger.TaskStoppedStatus)

	require.True(t, p.sendProgress())
	require.Len(t, reports, 1)
	require.Len(t, reports[0].Jobs, 1)
	assert.Equal(t, task_logger.TaskStoppingStatus, reports[0].Jobs[0].Status)
	assert.NotNil(t, p.getRunningJob(1))

	rj.setExecuting(false)
	require.True(t, p.sendProgress())
	require.Len(t, reports, 2)
	require.Len(t, reports[1].Jobs, 1)
	assert.Equal(t, task_logger.TaskStoppedStatus, reports[1].Jobs[0].Status)
	assert.Nil(t, p.getRunningJob(1))
}

// A server stop must not publish a terminal status or drop the job while Run
// is still unwinding. The job leaves the pool only after Run returns.
func TestJobPool_StoppingJobStaysUntilRunReturns(t *testing.T) {
	for _, tc := range []struct {
		name   string
		runErr error
	}{
		{name: "run succeeds", runErr: nil},
		{name: "run returns error", runErr: errors.New("killed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			release := make(chan struct{})
			var releaseOnce sync.Once
			releaseRun := func() { releaseOnce.Do(func() { close(release) }) }
			t.Cleanup(releaseRun)

			var mu sync.Mutex
			var reports []RunnerProgress
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method {
				case http.MethodGet:
					require.NoError(t, json.NewEncoder(w).Encode(RunnerState{
						CurrentJobs: []JobState{{ID: 1, Status: task_logger.TaskStoppedStatus}},
					}))
				case http.MethodPut:
					var body RunnerProgress
					require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					mu.Lock()
					reports = append(reports, body)
					mu.Unlock()
					_, _ = w.Write([]byte(`{"terminated_jobs":[1]}`))
				default:
					w.WriteHeader(http.StatusMethodNotAllowed)
				}
			}))
			t.Cleanup(server.Close)

			prev := util.Config
			t.Cleanup(func() { util.Config = prev })
			util.Config = &util.ConfigType{
				WebHost: server.URL,
				Runner: &util.RunnerConfig{
					Token:      "test-token",
					Connection: &util.RunnerConnectionConfig{},
				},
			}

			p := &JobPool{
				runningJobs: map[int]*runningJob{},
				queue:       []*job{},
				startedAt:   time.Now(),
				client:      newHTTPClient(),
			}

			ex := &gateExecutor{
				started: make(chan struct{}),
				release: release,
				runErr:  tc.runErr,
			}
			rj := &runningJob{job: ex, taskID: 1, status: task_logger.TaskStartingStatus}
			p.addRunningJob(1, rj)

			done := make(chan struct{})
			go func() {
				p.runJob(&job{job: ex, taskID: 1}, rj)
				close(done)
			}()

			select {
			case <-ex.started:
			case <-time.After(5 * time.Second):
				require.Fail(t, "run did not start")
			}

			p.checkNewJobs()

			assert.True(t, ex.IsKilled())
			assert.Equal(t, task_logger.TaskStoppingStatus, rj.getStatus())
			require.True(t, p.sendProgress())

			mu.Lock()
			require.Len(t, reports, 1)
			require.Len(t, reports[0].Jobs, 1)
			assert.Equal(t, task_logger.TaskStoppingStatus, reports[0].Jobs[0].Status)
			assert.False(t, reports[0].Jobs[0].Status.IsFinished())
			mu.Unlock()
			assert.NotNil(t, p.getRunningJob(1))

			releaseRun()
			select {
			case <-done:
			case <-time.After(5 * time.Second):
				require.Fail(t, "run did not return")
			}

			assert.Equal(t, task_logger.TaskStoppedStatus, rj.getStatus())
			require.True(t, p.sendProgress())

			mu.Lock()
			require.Len(t, reports, 2)
			require.Len(t, reports[1].Jobs, 1)
			assert.Equal(t, task_logger.TaskStoppedStatus, reports[1].Jobs[0].Status)
			mu.Unlock()
			assert.Nil(t, p.getRunningJob(1))
		})
	}
}

// Run's error branch must not replace a stop with failure. stopping and
// stopped both mean the job was cancelled.
func TestJobPool_RunErrorPreservesStopStatus(t *testing.T) {
	for _, status := range []task_logger.TaskStatus{
		task_logger.TaskStoppingStatus,
		task_logger.TaskStoppedStatus,
	} {
		t.Run(string(status), func(t *testing.T) {
			release := make(chan struct{})
			var releaseOnce sync.Once
			releaseRun := func() { releaseOnce.Do(func() { close(release) }) }
			t.Cleanup(releaseRun)

			ex := &gateExecutor{
				started: make(chan struct{}),
				release: release,
				runErr:  errors.New("killed"),
			}
			rj := &runningJob{job: ex, taskID: 1, status: task_logger.TaskStartingStatus}
			p := &JobPool{}

			done := make(chan struct{})
			go func() {
				p.runJob(&job{job: ex, taskID: 1}, rj)
				close(done)
			}()

			select {
			case <-ex.started:
			case <-time.After(5 * time.Second):
				require.Fail(t, "run did not start")
			}

			rj.SetStatus(status)
			releaseRun()

			select {
			case <-done:
			case <-time.After(5 * time.Second):
				require.Fail(t, "run did not return")
			}

			assert.Equal(t, task_logger.TaskStoppedStatus, rj.getStatus())
		})
	}
}

// TestJobPool_ConcurrentAccess models the three actors that touch the pool
// concurrently in production: the Run loop (dequeue + addRunningJob), the poll
// goroutine (snapshot + delete + enqueue) and status readers. Run with -race to
// catch concurrent map/slice access, which otherwise aborts the process with
// "fatal error: concurrent map read and map write".
func TestJobPool_ConcurrentAccess(t *testing.T) {
	initConfig(t)

	p := NewJobPool(nil)

	const workers = 8
	const iterations = 300

	var wg sync.WaitGroup
	start := make(chan struct{})

	// Running-jobs map mutators/readers.
	for w := range workers {
		base := w
		wg.Go(func() {
			<-start
			for i := range iterations {
				id := base*iterations + i
				p.addRunningJob(id, &runningJob{
					job:    &tasks.LocalExecutor{Task: db.Task{ID: id}},
					status: task_logger.TaskRunningStatus,
				})
				p.getRunningJob(id)
				p.runningJobsCount()
				p.snapshotRunningJobs()
				p.hasRunningJobs()
				p.deleteRunningJob(id)
			}
		})
	}

	// Queue mutators/readers.
	for w := range workers {
		base := w
		wg.Go(func() {
			<-start
			for i := range iterations {
				id := base*iterations + i
				p.enqueue(newTestJob(id))
				p.existsInQueue(id)
				p.queueLen()
				p.dequeue()
			}
		})
	}

	close(start)
	wg.Wait()
}

// TestJobPool_ReusesConnections guards against the TCP connection leak from
// issue #3941: creating a new http.Client (and transport) per poll cycle left
// one ESTABLISHED connection behind per request until ephemeral ports ran out.
// With the shared client, many poll cycles must reuse a single connection.
func TestJobPool_ReusesConnections(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	var newConns int32
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("{}"))
	}))
	srv.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			atomic.AddInt32(&newConns, 1)
		}
	}
	srv.Start()
	t.Cleanup(srv.Close)

	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Token:      "test-token",
			Executor:   &util.ExecutorConfig{},
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := NewJobPool(nil)

	for range 10 {
		require.True(t, p.sendProgress())
		p.checkNewJobs()
	}

	assert.Equal(t, int32(1), atomic.LoadInt32(&newConns))
}

func TestJobPool_checkNewJobs_ExecutorErrorWithoutCacheCleanProjectID(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state := RunnerState{
			NewJobs: []JobData{
				{
					Task:        db.Task{ID: 1, ProjectID: 42, TemplateID: 1},
					Template:    db.Template{ID: 1, App: db.AppAnsible},
					Inventory:   db.Inventory{ID: 1},
					Repository:  db.Repository{ID: 1},
					Environment: db.Environment{ID: 1},
				},
			},
			AccessKeys: map[int]db.AccessKey{},
		}
		require.NoError(t, json.NewEncoder(w).Encode(state))
	}))
	t.Cleanup(srv.Close)

	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Token:      "test-token",
			Executor:   &util.ExecutorConfig{},
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := NewJobPool(nil)
	p.provider = nil // simulate OSS k8s/docker stub or failed provider init

	require.NotPanics(t, func() {
		p.checkNewJobs()
	})
	assert.Equal(t, 0, p.queueLen())
}

// outputsCollectorStub is the pro collector seen from the runner: the job pool
// only has to hand it to the executor provider.
type outputsCollectorStub struct{}

func (outputsCollectorStub) Begin(string, int) (pro_interfaces.TaskOutputsCapture, error) {
	return nil, nil
}

func (outputsCollectorStub) Validate(document string) (*string, error) {
	return &document, nil
}

func TestJobPool_SetTaskOutputsCollectorReachesLocalExecutor(t *testing.T) {
	initConfig(t)

	p := NewJobPool(nil)
	collector := outputsCollectorStub{}
	p.SetTaskOutputsCollector(collector)

	executor, err := p.provider.NewExecutor(db.Task{ID: 1}, db.Template{App: db.AppBash}, db.Inventory{}, db.Repository{}, db.Environment{}, "", nil)
	require.NoError(t, err)

	local, ok := executor.(*tasks.LocalExecutor)
	require.True(t, ok)
	assert.Equal(t, collector, local.OutputsCollector)
}

func TestJobPool_SetTaskOutputsCollectorWithoutProvider(t *testing.T) {
	initConfig(t)

	p := &JobPool{}

	assert.NotPanics(t, func() {
		p.SetTaskOutputsCollector(outputsCollectorStub{})
	})
}

// outputsExecutor is an executor that captured an outputs document, as the
// local executor does after a successful run.
type outputsExecutor struct {
	*tasks.LocalExecutor
	outputs *string
}

func (e *outputsExecutor) Outputs() *string { return e.outputs }

func TestJobPool_TaskOutputs(t *testing.T) {
	initConfig(t)
	p := NewJobPool(nil)
	document := `{"values":{"image_tag":"1.4.2"}}`

	t.Run("workflow task on an executor with outputs", func(t *testing.T) {
		rj := &runningJob{job: &outputsExecutor{LocalExecutor: &tasks.LocalExecutor{}, outputs: &document}}

		outputs := p.taskOutputs(&job{workflowTask: true}, rj)

		require.NotNil(t, outputs)
		assert.Equal(t, document, *outputs)
	})

	t.Run("local executor without outputs", func(t *testing.T) {
		rj := newTestRunningJob(1)

		assert.Nil(t, p.taskOutputs(&job{workflowTask: true}, rj))
		_, logs, _, _, _ := rj.getProgress()
		assert.Empty(t, logs)
	})

	t.Run("task outside a workflow run", func(t *testing.T) {
		rj := &runningJob{job: &outputsExecutor{LocalExecutor: &tasks.LocalExecutor{}, outputs: &document}}

		assert.Nil(t, p.taskOutputs(&job{workflowTask: false}, rj))
	})

	t.Run("executor without outputs support leaves a log line", func(t *testing.T) {
		rj := &runningJob{job: &MockDockerExecutor{}}

		assert.Nil(t, p.taskOutputs(&job{workflowTask: true}, rj))

		_, logs, _, _, _ := rj.getProgress()
		require.Len(t, logs, 1)
		assert.Contains(t, logs[0].Message, "not captured by this runner's executor")
	})
}

// The outputs document rides in the progress report next to the status.
func TestJobPool_SendProgressIncludesOutputs(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	var mu sync.Mutex
	var received RunnerProgress
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			mu.Lock()
			defer mu.Unlock()
			require.NoError(t, json.NewDecoder(r.Body).Decode(&received))
		}
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(srv.Close)

	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Token:      "test-token",
			Executor:   &util.ExecutorConfig{},
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := NewJobPool(nil)
	document := `{"values":{"image_tag":"1.4.2"}}`
	rj := newTestRunningJob(7)
	rj.finish(task_logger.TaskSuccessStatus, &document)
	p.addRunningJob(7, rj)

	require.True(t, p.sendProgress())

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, received.Jobs, 1)
	assert.Equal(t, 7, received.Jobs[0].ID)
	assert.Equal(t, task_logger.TaskSuccessStatus, received.Jobs[0].Status)
	require.NotNil(t, received.Jobs[0].Outputs)
	assert.Equal(t, document, *received.Jobs[0].Outputs)
	// The terminal report was accepted, so the job leaves the running list.
	assert.Nil(t, p.getRunningJob(7))
}

// hostsExecutor is an executor that captured a host stats document and then
// failed, as the local executor does when a playbook fails on some hosts.
type hostsExecutor struct {
	*tasks.LocalExecutor
	hosts *string
}

func (e *hostsExecutor) Run(string, *string, string) error { return errors.New("playbook failed") }

func (e *hostsExecutor) Hosts() *string { return e.hosts }

func TestJobPool_ProgressIncludesHostsOfFailedJob(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	var mu sync.Mutex
	var received RunnerProgress
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			mu.Lock()
			defer mu.Unlock()
			require.NoError(t, json.NewDecoder(r.Body).Decode(&received))
		}
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(srv.Close)

	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Token:      "test-token",
			Executor:   &util.ExecutorConfig{},
			Connection: &util.RunnerConnectionConfig{},
		},
	}

	p := NewJobPool(nil)
	document := `{"version":1,"hosts":{"web1":{"ok":3,"failed":1}}}`
	executor := &hostsExecutor{LocalExecutor: &tasks.LocalExecutor{Task: db.Task{ID: 7}}, hosts: &document}
	rj := &runningJob{job: executor, taskID: 7, status: task_logger.TaskStartingStatus}
	executor.SetLogger(rj)
	p.addRunningJob(7, rj)

	p.runJob(&job{job: executor, taskID: 7}, rj)
	require.True(t, p.sendProgress())

	mu.Lock()
	defer mu.Unlock()
	require.Len(t, received.Jobs, 1)
	assert.Equal(t, task_logger.TaskFailStatus, received.Jobs[0].Status)
	require.NotNil(t, received.Jobs[0].Hosts)
	assert.Equal(t, document, *received.Jobs[0].Hosts)
}

func TestJobProgress_OutputsOmittedWhenAbsent(t *testing.T) {
	raw, err := json.Marshal(JobProgress{ID: 1, Status: task_logger.TaskRunningStatus})
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "outputs")
}

// Every phase that waits on the server must carry the configured budget: a
// custom Transport starts from the zero value, so an unset field means "wait
// forever", not the http.DefaultTransport value.
func TestNewHTTPClientAppliesConnectionTimeout(t *testing.T) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	util.Config = &util.ConfigType{
		Runner: &util.RunnerConfig{
			Connection: &util.RunnerConnectionConfig{TimeoutSeconds: 7},
		},
	}

	client := newHTTPClient()

	transport, ok := client.Transport.(*http.Transport)
	require.True(t, ok)
	assert.Equal(t, 7*time.Second, transport.TLSHandshakeTimeout)
	assert.Equal(t, 7*time.Second, transport.ResponseHeaderTimeout)
	assert.NotNil(t, transport.DialContext)
}

// A server that accepts the connection and then goes silent used to hang the
// poll goroutine forever; the processing guard then skipped every later cycle,
// so the heartbeat stopped and the server declared the runner offline.
func TestJobPoolSendProgressGivesUpOnSilentServer(t *testing.T) {
	released := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		<-released
	}))
	// Cleanups run last-registered-first: the handler must be released before
	// srv.Close, which blocks until every in-flight request returns.
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(released) })

	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })
	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Token:      "runner-token",
			Connection: &util.RunnerConnectionConfig{TimeoutSeconds: 1},
		},
	}

	p := &JobPool{
		runningJobs: make(map[int]*runningJob),
		client:      newHTTPClient(),
	}

	done := make(chan bool, 1)
	go func() { done <- p.sendProgress() }()

	select {
	case ok := <-done:
		assert.False(t, ok, "a silent server must not count as a delivered report")
	case <-time.After(10 * time.Second):
		t.Fatal("sendProgress never returned: the request has no deadline")
	}
}

// stalledBodyServer replies with the headers at once and then never finishes
// the body, so the transport's ResponseHeaderTimeout does not fire. The handler
// returns when the test ends.
func stalledBodyServer(t *testing.T) *httptest.Server {
	released := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{"))
		w.(http.Flusher).Flush()
		<-released
	}))
	// Cleanups run last-registered-first: the handler must be released before
	// srv.Close, which blocks until every in-flight request returns.
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(released) })

	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })
	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Token:      "runner-token",
			Connection: &util.RunnerConnectionConfig{TimeoutSeconds: 1},
		},
	}

	return srv
}

// A server that sends the headers and then stalls the body is not covered by
// ResponseHeaderTimeout. The body read must still give up within the connection
// timeout, or the poll goroutine — and the heartbeat with it — hangs forever.
func TestJobPoolSendProgressGivesUpOnStalledBody(t *testing.T) {
	stalledBodyServer(t)

	p := &JobPool{
		runningJobs: make(map[int]*runningJob),
		client:      newHTTPClient(),
	}

	done := make(chan bool, 1)
	go func() { done <- p.sendProgress() }()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("sendProgress never returned: the response body read has no deadline")
	}
}

func TestJobPoolCheckNewJobsGivesUpOnStalledBody(t *testing.T) {
	stalledBodyServer(t)

	p := &JobPool{
		runningJobs: make(map[int]*runningJob),
		client:      newHTTPClient(),
	}

	done := make(chan struct{})
	go func() {
		p.checkNewJobs()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("checkNewJobs never returned: the response body read has no deadline")
	}
}

// The response-body deadline is armed only once the headers arrive, so a slow
// upload of a progress report (task logs) is never cut by it.
func TestJobPoolDoRequestDoesNotBoundUpload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		_, _ = w.Write([]byte("{}"))
	}))
	t.Cleanup(srv.Close)

	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })
	util.Config = &util.ConfigType{
		WebHost: srv.URL,
		Runner: &util.RunnerConfig{
			Connection: &util.RunnerConnectionConfig{TimeoutSeconds: 1},
		},
	}

	p := &JobPool{client: newHTTPClient()}

	// The upload takes longer than the connection timeout.
	pr, pw := io.Pipe()
	go func() {
		for range 3 {
			time.Sleep(500 * time.Millisecond)
			_, _ = pw.Write([]byte("x"))
		}
		_ = pw.Close()
	}()

	req, err := http.NewRequest(http.MethodPut, srv.URL, pr)
	require.NoError(t, err)

	resp, release, err := p.doRequest(req)
	require.NoError(t, err)
	defer release()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	assert.Equal(t, "{}", string(body))
}

func newRegistrationServer(t *testing.T, body string) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/internal/runners", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func setRegistrationConfig(t *testing.T, webHost string, tokenFile string) {
	prevCfg := util.Config
	t.Cleanup(func() { util.Config = prevCfg })

	util.Config = &util.ConfigType{
		WebHost: webHost,
		Runner: &util.RunnerConfig{
			RegistrationToken: "registration-token",
			TokenFile:         tokenFile,
			Connection:        &util.RunnerConnectionConfig{},
		},
	}
}

func TestJobPool_RegisterKeepsTokenInMemory_TokenFile(t *testing.T) {
	srv := newRegistrationServer(t, `{"token":"runner-token"}`)
	tokenFile := filepath.Join(t.TempDir(), "runner_token.txt")
	setRegistrationConfig(t, srv.URL, tokenFile)

	p := &JobPool{client: newHTTPClient()}

	require.NoError(t, p.Register(nil))

	assert.Equal(t, "runner-token", util.Config.Runner.Token)

	saved, err := os.ReadFile(tokenFile)
	require.NoError(t, err)
	assert.Equal(t, "runner-token", string(saved))
}

func TestJobPool_RegisterKeepsTokenInMemory_ConfigFile(t *testing.T) {
	srv := newRegistrationServer(t, `{"token":"runner-token"}`)
	configFile := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(configFile, []byte(`{"web_host":"`+srv.URL+`","runner":{}}`), 0600))
	setRegistrationConfig(t, srv.URL, "")

	p := &JobPool{client: newHTTPClient()}

	require.NoError(t, p.Register(&configFile))

	assert.Equal(t, "runner-token", util.Config.Runner.Token)

	saved, err := os.ReadFile(configFile)
	require.NoError(t, err)
	assert.Contains(t, string(saved), `"token": "runner-token"`)
}

func TestJobPool_RegisterRejectsEmptyToken(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"no token field", `{}`},
		{"empty token", `{"token":""}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newRegistrationServer(t, tt.body)
			tokenFile := filepath.Join(t.TempDir(), "runner_token.txt")
			setRegistrationConfig(t, srv.URL, tokenFile)

			p := &JobPool{client: newHTTPClient()}

			require.Error(t, p.Register(nil))

			assert.Empty(t, util.Config.Runner.Token)
			assert.NoFileExists(t, tokenFile)
		})
	}
}
