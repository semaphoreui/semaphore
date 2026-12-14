package runners

import (
	"fmt"
	"os/exec"
	"sync"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/tasks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTestRunningJob wires a runningJob to a LocalJob whose Logger points back at
// the runningJob, mirroring production. This matters because LocalJob.SetStatus
// calls Logger.SetStatus, so runningJob.SetStatus re-enters itself; the test
// exercises that path.
func newTestRunningJob(id int) *runningJob {
	lj := &tasks.LocalExecutor{Task: db.Task{ID: id}}
	rj := &runningJob{job: lj}
	lj.Logger = rj
	return rj
}

func TestRunningJob_SetStatusReentrant(t *testing.T) {
	rj := newTestRunningJob(1)

	rj.SetStatus(task_logger.TaskRunningStatus)
	assert.Equal(t, task_logger.TaskRunningStatus, rj.getStatus())

	// Setting the same status again must be a no-op and must not deadlock.
	rj.SetStatus(task_logger.TaskRunningStatus)
	assert.Equal(t, task_logger.TaskRunningStatus, rj.getStatus())

	rj.SetStatus(task_logger.TaskSuccessStatus)
	assert.Equal(t, task_logger.TaskSuccessStatus, rj.getStatus())
}

func TestRunningJob_StatusListenerInvoked(t *testing.T) {
	rj := newTestRunningJob(1)

	var got []task_logger.TaskStatus
	rj.AddStatusListener(func(s task_logger.TaskStatus) {
		got = append(got, s)
	})

	rj.SetStatus(task_logger.TaskRunningStatus)
	rj.SetStatus(task_logger.TaskRunningStatus) // duplicate, must not notify
	rj.SetStatus(task_logger.TaskSuccessStatus)

	assert.Equal(t, []task_logger.TaskStatus{
		task_logger.TaskRunningStatus,
		task_logger.TaskSuccessStatus,
	}, got)
}

func TestRunningJob_AckLogRecords(t *testing.T) {
	tests := []struct {
		name        string
		records     int
		sent        int
		wantPending int
	}{
		{"ack subset", 5, 3, 2},
		{"ack all", 4, 4, 0},
		{"ack more than present", 2, 5, 0},
		{"ack none", 3, 0, 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rj := newTestRunningJob(1)
			for i := 0; i < tt.records; i++ {
				rj.Log(fmt.Sprintf("line %d", i))
			}

			pending := rj.ackLogRecords(tt.sent)
			assert.Equal(t, tt.wantPending, pending)

			_, logs, _, _, _ := rj.getProgress()
			assert.Len(t, logs, tt.wantPending)
		})
	}
}

func TestRunningJob_LogCmdUsesWaitDelayForInheritedPipes(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is not available")
	}

	rj := newTestRunningJob(1)
	cmd := exec.Command("bash", "-c", "printf 'stdout'; printf 'stderr' >&2; sleep 2 &")
	cmd.WaitDelay = 50 * time.Millisecond
	finishLog := rj.LogCmd(cmd)
	defer finishLog()

	startedAt := time.Now()
	err := cmd.Run()
	finishLog()

	require.ErrorIs(t, err, exec.ErrWaitDelay)
	assert.Less(t, time.Since(startedAt), 1500*time.Millisecond)

	_, logs, _, _, _ := rj.getProgress()
	require.Len(t, logs, 2)
	assert.ElementsMatch(t, []string{"stdout", "stderr"}, []string{logs[0].Message, logs[1].Message})
}

func TestRunningJob_GetProgressReturnsCopy(t *testing.T) {
	rj := newTestRunningJob(1)
	rj.Log("a")
	rj.Log("b")

	_, logs, _, _, _ := rj.getProgress()
	assert.Len(t, logs, 2)

	// Mutating the returned slice must not corrupt the internal state.
	logs[0].Message = "mutated"

	_, logs2, _, _, _ := rj.getProgress()
	assert.Equal(t, "a", logs2[0].Message)
}

// TestRunningJob_ConcurrentAccess hammers every mutator and reader of a single
// runningJob from many goroutines. Run with -race to catch data races on
// status, logRecords, commit and the listener slices.
func TestRunningJob_ConcurrentAccess(t *testing.T) {
	rj := newTestRunningJob(1)

	const workers = 8
	const iterations = 500

	statuses := []task_logger.TaskStatus{
		task_logger.TaskStartingStatus,
		task_logger.TaskRunningStatus,
		task_logger.TaskStoppingStatus,
	}

	var wg sync.WaitGroup
	start := make(chan struct{})

	spawn := func(fn func(i int)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < iterations; i++ {
				fn(i)
			}
		}()
	}

	for w := 0; w < workers; w++ {
		spawn(func(i int) { rj.SetStatus(statuses[i%len(statuses)]) })
		spawn(func(i int) { rj.Log(fmt.Sprintf("line %d", i)) })
		spawn(func(i int) { rj.SetCommit(fmt.Sprintf("hash%d", i), "msg") })
		spawn(func(i int) {
			rj.getStatus()
			_, logs, _, _, _ := rj.getProgress()
			if len(logs) > 0 {
				rj.ackLogRecords(1)
			}
		})
	}

	// Listener registration races with log/status emission.
	for w := 0; w < 2; w++ {
		spawn(func(i int) {
			rj.AddLogListener(func(time.Time, string) {})
			rj.AddStatusListener(func(task_logger.TaskStatus) {})
		})
	}

	close(start)
	wg.Wait()
}

// The outputs of a workflow task travel with the success status: a progress
// snapshot must never see success without them, and no other status may carry
// them.
func TestRunningJob_FinishAttachesOutputsToSuccess(t *testing.T) {
	rj := newTestRunningJob(1)
	document := `{"values":{"image_tag":"1.4.2"}}`

	rj.finish(task_logger.TaskSuccessStatus, &document)

	status, _, _, outputs, _ := rj.getProgress()
	assert.Equal(t, task_logger.TaskSuccessStatus, status)
	require.NotNil(t, outputs)
	assert.Equal(t, document, *outputs)
}

func TestRunningJob_FinishDropsOutputsForOtherStatuses(t *testing.T) {
	tests := []struct {
		name   string
		status task_logger.TaskStatus
	}{
		{"failed", task_logger.TaskFailStatus},
		{"stopped", task_logger.TaskStoppedStatus},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rj := newTestRunningJob(1)
			document := `{"values":{"image_tag":"1.4.2"}}`

			rj.finish(tt.status, &document)

			status, _, _, outputs, _ := rj.getProgress()
			assert.Equal(t, tt.status, status)
			assert.Nil(t, outputs)
		})
	}
}

func TestRunningJob_FinishWithoutOutputs(t *testing.T) {
	rj := newTestRunningJob(1)

	rj.finish(task_logger.TaskSuccessStatus, nil)

	status, _, _, outputs, _ := rj.getProgress()
	assert.Equal(t, task_logger.TaskSuccessStatus, status)
	assert.Nil(t, outputs)
}

// transitionUnless checks and sets under one lock so running cannot overwrite
// a stop that landed between a separate getStatus and SetStatus.
func TestRunningJob_TransitionUnlessBlocksStopStatuses(t *testing.T) {
	for _, blocked := range []task_logger.TaskStatus{
		task_logger.TaskStoppingStatus,
		task_logger.TaskStoppedStatus,
	} {
		t.Run(string(blocked), func(t *testing.T) {
			rj := newTestRunningJob(1)
			rj.SetStatus(blocked)

			ok := rj.transitionUnless(
				task_logger.TaskRunningStatus,
				task_logger.TaskStoppingStatus,
				task_logger.TaskStoppedStatus,
			)
			assert.False(t, ok)
			assert.Equal(t, blocked, rj.getStatus())
		})
	}
}

func TestRunningJob_TransitionUnlessSetsRunningFromStarting(t *testing.T) {
	rj := newTestRunningJob(1)
	rj.SetStatus(task_logger.TaskStartingStatus)

	ok := rj.transitionUnless(
		task_logger.TaskRunningStatus,
		task_logger.TaskStoppingStatus,
		task_logger.TaskStoppedStatus,
	)
	assert.True(t, ok)
	assert.Equal(t, task_logger.TaskRunningStatus, rj.getStatus())
}

// Concurrent stop and try-running must leave the job on running or stopping,
// never running after a stop that already won the lock.
func TestRunningJob_TransitionToRunningDoesNotOverwriteStop(t *testing.T) {
	const rounds = 500

	for range rounds {
		rj := newTestRunningJob(1)
		rj.SetStatus(task_logger.TaskStartingStatus)

		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			rj.transitionUnless(
				task_logger.TaskRunningStatus,
				task_logger.TaskStoppingStatus,
				task_logger.TaskStoppedStatus,
			)
		}()
		go func() {
			defer wg.Done()
			rj.transitionUnlessFinished(task_logger.TaskStoppingStatus)
		}()
		wg.Wait()

		status := rj.getStatus()
		assert.Contains(t, []task_logger.TaskStatus{
			task_logger.TaskRunningStatus,
			task_logger.TaskStoppingStatus,
		}, status)
	}
}

// interleaveExecutor records a stop at the moment the runningJob forwards a
// status to it, which is after transitionStatus released its lock and before
// the executor re-enters runningJob.SetStatus.
type interleaveExecutor struct {
	tasks.Executor
	rj   *runningJob
	done bool
}

func (e *interleaveExecutor) SetStatus(status task_logger.TaskStatus) {
	if !e.done {
		e.done = true
		e.rj.transitionUnlessFinished(task_logger.TaskStoppingStatus)
	}
	e.rj.SetStatus(status)
}

func TestRunningJob_DelayedRunningCallbackKeepsStopping(t *testing.T) {
	ex := &interleaveExecutor{}
	rj := &runningJob{job: ex, status: task_logger.TaskStartingStatus}
	ex.rj = rj

	assert.True(t, rj.transitionUnless(task_logger.TaskRunningStatus, task_logger.TaskStoppingStatus, task_logger.TaskStoppedStatus))
	assert.Equal(t, task_logger.TaskStoppingStatus, rj.getStatus())

	// stopped still lands after stopping.
	rj.SetStatus(task_logger.TaskStoppedStatus)
	assert.Equal(t, task_logger.TaskStoppedStatus, rj.getStatus())
}
