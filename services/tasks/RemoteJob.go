package tasks

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/debuglog"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

// ErrAllRunnersBusy is returned when all available runners are busy. Used for logic
var ErrAllRunnersBusy = errors.New("all runners busy")

type RemoteJob struct {
	RunnerTag *string
	Task      db.Task
	taskPool  *TaskPool
	killed    bool
}

type runnerWebhookPayload struct {
	Action     string `json:"action"`
	ProjectID  int    `json:"project_id"`
	TaskID     int    `json:"task_id"`
	TemplateID int    `json:"template_id"`
	RunnerID   int    `json:"runner_id"`
}

func callRunnerWebhook(runner *db.Runner, tsk *TaskRunner, action string) (err error) {
	if runner.Webhook == "" {
		return
	}

	var jsonBytes []byte
	jsonBytes, err = json.Marshal(runnerWebhookPayload{
		Action:     action,
		ProjectID:  tsk.Task.ProjectID,
		TaskID:     tsk.Task.ID,
		TemplateID: tsk.Template.ID,
		RunnerID:   runner.ID,
	})
	if err != nil {
		return
	}

	// Bound the dispatch: a webhook that connects but never responds would
	// otherwise keep the dispatch goroutine alive forever, hanging the task in
	// "starting" with no runner assigned.
	client := &http.Client{Timeout: 30 * time.Second}

	var req *http.Request
	req, err = http.NewRequest("POST", runner.Webhook, bytes.NewBuffer(jsonBytes))
	if err != nil {
		return
	}

	req.Header.Set("Content-Type", "application/json")

	var resp *http.Response
	resp, err = client.Do(req)
	if err != nil {
		return
	}

	defer resp.Body.Close() //nolint:errcheck

	if resp.StatusCode != 200 && resp.StatusCode != 204 {
		err = fmt.Errorf("webhook returned status %d", resp.StatusCode)
		return
	}

	return
}

func shuffleRunners(rs []db.Runner) []db.Runner {
	if len(rs) < 2 {
		return rs
	}

	// Work on a copy so that if randomness fails, we can safely return the original order.
	shuffled := make([]db.Runner, len(rs))
	copy(shuffled, rs)

	// Fisher–Yates shuffle using crypto/rand: for each i, pick j in [0, i].
	for i := len(shuffled) - 1; i > 0; i-- {
		max := big.NewInt(int64(i + 1))
		j, err := rand.Int(rand.Reader, max)
		if err != nil {
			log.WithError(err).Warn("failed to shuffle runners, using original order")
			return rs
		}

		ji := int(j.Int64())
		shuffled[i], shuffled[ji] = shuffled[ji], shuffled[i]
	}

	return shuffled
}

// selectRunner returns the first runner that is online (see db.Runner.IsOnline)
// and has free capacity, or nil when there is none. Offline runners are
// excluded outright — dispatching to a silent runner is exactly how tasks used
// to hang forever; a task with no online runner stays queued instead and is
// retried by the pool.
func selectRunner(
	runners []db.Runner,
	now time.Time,
	offlineTimeout time.Duration,
	busyTasks func(runnerID int) int,
) *db.Runner {
	for i := range runners {
		r := &runners[i]
		if !r.IsOnline(now, offlineTimeout) {
			continue
		}
		if r.HasFreeCapacity(busyTasks(r.ID)) {
			return r
		}
	}
	return nil
}

func runnerExclusionReason(
	r db.Runner,
	runnerTag *string,
	now time.Time,
	offlineTimeout time.Duration,
	runningTasks int,
) string {
	switch {
	case !r.Active:
		return "inactive"
	case !r.IsRegistered():
		return "not_registered"
	case runnerTag == nil && !r.IsDefault:
		return "not_default"
	case runnerTag != nil && !r.HasTag(*runnerTag):
		return "tag_mismatch"
	case !r.IsOnline(now, offlineTimeout):
		return "offline"
	case !r.HasFreeCapacity(runningTasks):
		return "at_capacity"
	default:
		return ""
	}
}

func (t *RemoteJob) logDispatchFailure(message string) {
	if !debuglog.Enabled(log.StandardLogger(), "runner") {
		return
	}

	fields := log.Fields{
		"context":        "runner",
		"task_id":        t.Task.ID,
		"selection_mode": "default",
	}
	if t.RunnerTag != nil {
		fields["selection_mode"] = "tag"
		fields["runner_tag"] = *t.RunnerTag
	}
	dispatchLog := log.WithFields(fields)

	projectRunners, err := t.taskPool.store.GetRunners(t.Task.ProjectID, false, db.RunnerFilterIgnoreTags, nil)
	if err != nil {
		dispatchLog.WithError(err).Debug("Runner dispatch diagnostics unavailable: failed to load project runners")
		return
	}
	globalRunners, err := t.taskPool.store.GetAllRunners(false, true, db.RunnerFilterIgnoreTags, nil)
	if err != nil {
		dispatchLog.WithError(err).Debug("Runner dispatch diagnostics unavailable: failed to load global runners")
		return
	}

	runners := slices.Concat(projectRunners, globalRunners)
	dispatchLog.WithField("configured_runner_count", len(runners)).Debug(message)

	now := tz.Now()
	offlineTimeout := util.Config.RunnersOfflineTimeout()
	runningTasks := countRunningTasksByRunner(t.taskPool.state.RunningRange())
	for _, r := range runners {
		reason := runnerExclusionReason(r, t.RunnerTag, now, offlineTimeout, runningTasks[r.ID])
		if reason == "" && t.Task.InExecutionEnvironment() && !r.MayRunContainers() {
			reason = "no_container_executor"
		}
		runnerLog := dispatchLog.WithField("runner_id", r.ID)
		if reason == "" {
			runnerLog.Debug("Runner passes dispatch filters")
		} else {
			runnerLog.WithField("exclusion_reason", reason).Debug("Runner excluded from task dispatch")
		}
	}
}

func (t *RemoteJob) Run(username string, incomingVersion *string, alias string) (err error) {
	if t.Task.InExecutionEnvironment() && !t.taskPool.containerExecutors {
		return noContainerExecutorsError(t.Task)
	}

	tsk, err := t.taskPool.GetTask(t.Task.ID)

	if err != nil {
		return
	}

	if tsk == nil {
		return fmt.Errorf("task not found")
	}

	tsk.IncomingVersion = incomingVersion
	tsk.Username = username
	tsk.Alias = alias
	t.taskPool.state.UpdateRuntimeFields(tsk)

	var runners []db.Runner
	tagFilterMode := db.RunnerFilterTagCompleteMatch
	if t.RunnerTag == nil {
		tagFilterMode = db.RunnerFilterIsDefault
	}

	var projectRunners []db.Runner
	projectRunners, err = t.taskPool.store.GetRunners(t.Task.ProjectID, true, tagFilterMode, t.RunnerTag)
	if err != nil {
		return
	}

	var globalRunners []db.Runner
	globalRunners, err = t.taskPool.store.GetAllRunners(true, true, tagFilterMode, t.RunnerTag)
	if err != nil {
		return
	}

	runners = append(runners, shuffleRunners(projectRunners)...)
	runners = append(runners, shuffleRunners(globalRunners)...)

	if t.Task.InExecutionEnvironment() {
		if runners = containerRunners(runners); len(runners) == 0 {
			t.logDispatchFailure("No runner matches the execution environment")
			return noContainerRunnerError(t.Task, t.RunnerTag)
		}
	}

	if len(runners) == 0 {
		t.logDispatchFailure("No runners matched dispatch filters")
		err = fmt.Errorf("no runners available")
		return
	}

	runner := selectRunner(
		runners,
		tz.Now(),
		util.Config.RunnersOfflineTimeout(),
		t.taskPool.GetNumberOfRunningTasksOfRunner)

	if runner == nil {
		t.logDispatchFailure("All matching runners are offline or busy")
		err = ErrAllRunnersBusy
		return
	}

	err = callRunnerWebhook(runner, tsk, "start")

	if err != nil {
		return
	}

	tsk.Task.RunnerID = &runner.ID

	tsk.Logf("Task #%d is assigned to runner #%d", tsk.Task.ID, runner.ID)
	err = t.taskPool.store.UpdateTask(tsk.Task)

	if err != nil {
		return
	}

	t.taskPool.state.UpdateRuntimeFields(tsk)

	// The task now runs on the remote runner. Its completion is reported back
	// via the runner API (PUT /runners) and finalized by
	// TaskPool.FinalizeRemoteTask on whichever node receives the terminal
	// status. Returning here instead of polling means the task survives the
	// death or restart of the node that dispatched it: no node-local goroutine
	// owns its completion.
	t.scheduleTimeout(runner)
	return
}

// scheduleTimeout enforces util.Config.MaxTaskDurationSec for a dispatched
// remote task. The timer runs node-locally; if this node dies before it fires,
// the HA orphan cleaner applies the same limit as a backstop. Firing on an
// already-finished task is a no-op.
func (t *RemoteJob) scheduleTimeout(runner *db.Runner) {
	if util.Config.MaxTaskDurationSec <= 0 {
		return
	}
	d := time.Duration(util.Config.MaxTaskDurationSec) * time.Second
	taskID := t.Task.ID
	pool := t.taskPool
	time.AfterFunc(d, func() {
		tsk, err := pool.GetTask(taskID)
		if err != nil || tsk == nil {
			return
		}
		if util.HAEnabled() {
			pool.refreshTaskStatusFromDB(tsk)
		}
		if tsk.Task.Status.IsFinished() {
			return
		}
		tsk.Log("Task timed out")
		tsk.endReason.Store(audit.EndReasonTimeout)
		tsk.SetStatus(task_logger.TaskFailStatus)
		pool.FinalizeRemoteTask(tsk, runner)
	})
}

func (t *RemoteJob) Kill() {
	t.killed = true
	// Do nothing because you can't kill remote process
}

func (t *RemoteJob) IsKilled() bool {
	return t.killed
}

// Async is true: RemoteJob.Run only dispatches the task to a runner; its
// completion is reported asynchronously via the runner API.
func (t *RemoteJob) Async() bool {
	return true
}
