package runners

import (
	"bufio"
	"fmt"
	"io"
	"os/exec"
	"sync"
	"time"

	"github.com/semaphoreui/semaphore/pkg/tz"

	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/tasks"
	log "github.com/sirupsen/logrus"
)

type runningJob struct {
	// mu guards status, executing, logRecords, commit and the listener slices.
	// All of these are touched concurrently by the job's own goroutine, the
	// log-pipe goroutines and the runner's progress/poll goroutine, so every
	// access must hold the lock. Listener callbacks are invoked WITHOUT the
	// lock held because they re-enter this type (e.g. LocalJob.SetStatus ->
	// SetStatus and the Terraform log listener calls SetStatus); Go mutexes
	// are not reentrant.
	mu     sync.Mutex
	status task_logger.TaskStatus
	// executing is set when the job is added to the pool and cleared only after
	// runJob finishes its status update. Stopping and stopped are not published
	// and the job stays in the pool until this is false: Kill returns before Run does.
	executing  bool
	logRecords []LogRecord

	// taskID is captured at enqueue time so log/error paths don't need to reach into
	// the executor for it. Necessary because executor is now an interface and the
	// id-bearing db.Task is owned by the concrete type.
	taskID int
	job    tasks.Executor
	commit *CommitInfo

	// outputs is the outputs document of a finished workflow task. It is set
	// in the same critical section as the success status (see finish), so a
	// progress snapshot never sees success without the outputs that go with it.
	outputs *string

	// hosts is the host stats document of a finished task, set before its final status.
	hosts *string

	statusListeners []task_logger.StatusListener
	logListeners    []task_logger.LogListener
}

func (p *runningJob) AddStatusListener(l task_logger.StatusListener) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.statusListeners = append(p.statusListeners, l)
}

func (p *runningJob) AddLogListener(l task_logger.LogListener) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.logListeners = append(p.logListeners, l)
}

func (p *runningJob) Log(msg string) {
	p.LogWithTime(tz.Now(), msg)
}

func (p *runningJob) Logf(format string, a ...any) {
	p.LogfWithTime(tz.Now(), format, a...)
}

func (p *runningJob) LogWithTime(now time.Time, msg string) {
	p.mu.Lock()
	p.logRecords = append(
		p.logRecords,
		LogRecord{
			Time:    now,
			Message: msg,
		},
	)
	listeners := make([]task_logger.LogListener, len(p.logListeners))
	copy(listeners, p.logListeners)
	p.mu.Unlock()

	for _, l := range listeners {
		l(now, msg)
	}
}

func (p *runningJob) LogfWithTime(now time.Time, format string, a ...any) {
	p.LogWithTime(now, fmt.Sprintf(format, a...))
}

func (p *runningJob) LogCmd(cmd *exec.Cmd) func() {
	// io.PipeWriter is not *os.File, so os/exec owns and waits for output copying.
	stderr, stderrWriter := io.Pipe()
	stdout, stdoutWriter := io.Pipe()
	cmd.Stderr = stderrWriter
	cmd.Stdout = stdoutWriter

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		p.logPipe(stderr)
	}()
	go func() {
		defer wg.Done()
		p.logPipe(stdout)
	}()

	var once sync.Once
	return func() {
		once.Do(func() {
			_ = stderrWriter.Close()
			_ = stdoutWriter.Close()
			wg.Wait()
		})
	}
}

func (p *runningJob) SetCommit(hash, message string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.commit = &CommitInfo{
		Hash:    hash,
		Message: message,
	}
}

// SetStatus is also the re-entrant path of every executor: transitionStatus
// forwards each status to p.job.SetStatus, which calls back into here. A stop
// recorded between the lock release and that callback must survive, so a
// non-terminal status never replaces stopping or stopped.
func (p *runningJob) SetStatus(status task_logger.TaskStatus) {
	if status.IsFinished() {
		p.transition(status, nil)
		return
	}
	p.transitionUnless(status, task_logger.TaskStoppingStatus, task_logger.TaskStoppedStatus)
}

// finish moves the job to a terminal status and, for success, attaches the
// outputs the task produced. Both change under one lock so getProgress reports
// them together.
func (p *runningJob) finish(status task_logger.TaskStatus, outputs *string) {
	if status != task_logger.TaskSuccessStatus {
		outputs = nil
	}
	p.transition(status, outputs)
}

// transitionUnlessFinished records status unless the job already has a
// finished result. A later stop must not replace success or failure.
func (p *runningJob) transitionUnlessFinished(status task_logger.TaskStatus) bool {
	return p.transitionStatus(status, nil, true, nil)
}

// transitionUnless records status under one lock unless the current status is
// one of blocked. Used so running cannot overwrite a concurrent stop.
func (p *runningJob) transitionUnless(status task_logger.TaskStatus, blocked ...task_logger.TaskStatus) bool {
	return p.transitionStatus(status, nil, false, blocked)
}

func (p *runningJob) transition(status task_logger.TaskStatus, outputs *string) {
	p.transitionStatus(status, outputs, false, nil)
}

func (p *runningJob) transitionStatus(status task_logger.TaskStatus, outputs *string, keepFinished bool, blocked []task_logger.TaskStatus) bool {
	p.mu.Lock()
	if keepFinished && p.status.IsFinished() {
		p.mu.Unlock()
		return false
	}
	for _, b := range blocked {
		if p.status == b {
			p.mu.Unlock()
			return false
		}
	}
	if p.status == status {
		p.mu.Unlock()
		return true
	}
	p.status = status
	if outputs != nil {
		p.outputs = outputs
	}
	listeners := make([]task_logger.StatusListener, len(p.statusListeners))
	copy(listeners, p.statusListeners)
	p.mu.Unlock()

	// Invoked without the lock: p.job.SetStatus re-enters SetStatus (via
	// LocalJob.SetStatus -> Logger.SetStatus) and the listeners may do the same.
	p.job.SetStatus(status)

	for _, l := range listeners {
		l(status)
	}
	return true
}

func (p *runningJob) setExecuting(executing bool) {
	p.mu.Lock()
	p.executing = executing
	p.mu.Unlock()
}

// runInProgress reports whether Run has not returned yet.
func (p *runningJob) runInProgress() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.executing
}

func (p *runningJob) setHosts(hosts *string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.hosts = hosts
}

// getStatus returns the current status under the lock.
func (p *runningJob) getStatus() task_logger.TaskStatus {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.status
}

// getProgress atomically snapshots the data needed to report progress to the
// server. The returned slice is a copy, so the caller can read it freely while
// the job keeps appending records.
func (p *runningJob) getProgress() (status task_logger.TaskStatus, logRecords []LogRecord, commit *CommitInfo, outputs *string, hosts *string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	status = p.status
	logRecords = make([]LogRecord, len(p.logRecords))
	copy(logRecords, p.logRecords)
	commit = p.commit
	outputs = p.outputs
	hosts = p.hosts
	return
}

// ackLogRecords drops the first sent records (those the server acknowledged),
// keeping any appended in the meantime, and returns the number still pending.
func (p *runningJob) ackLogRecords(sent int) (pending int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if sent <= len(p.logRecords) {
		p.logRecords = p.logRecords[sent:]
	} else {
		p.logRecords = nil
	}
	return len(p.logRecords)
}

func (p *runningJob) logPipe(reader io.Reader) {
	if closer, ok := reader.(io.Closer); ok {
		defer closer.Close() //nolint:errcheck
	}

	scanner := bufio.NewScanner(reader)
	const maxCapacity = 10 * 1024 * 1024 // 10 MB
	buf := make([]byte, maxCapacity)
	scanner.Buffer(buf, maxCapacity)

	for scanner.Scan() {
		line := scanner.Text()
		p.Log(line)
	}

	err := scanner.Err()

	if err != nil {
		msg := "Failed to read TaskRunner output"

		switch err.Error() {
		case "EOF",
			"os: process already finished",
			"read |0: file already closed":
			return // it is ok
		case "bufio.Scanner: token too long":
			msg = "TaskRunner output exceeds the maximum allowed size of 10MB"
		}

		p.job.Kill() // kill the job because stdout cannot be read.

		log.WithError(err).WithFields(log.Fields{
			"task_id": p.taskID,
			"context": "task_logger",
		}).Error(msg)

		p.Log("Fatal error: " + msg)
	}
}
