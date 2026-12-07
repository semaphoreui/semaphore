package tasks

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync/atomic"

	"github.com/semaphoreui/semaphore/db_lib"
	"github.com/semaphoreui/semaphore/pkg/jwt"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/semaphoreui/semaphore/services/tasks/hooks"

	"github.com/semaphoreui/semaphore/api/sockets"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
)

type Job interface {
	Run(username string, incomingVersion *string, alias string) error
	Kill()
	IsKilled() bool
	// Async reports whether the job completes asynchronously after Run returns.
	// Remote runner jobs return true: Run only dispatches the task to a runner,
	// and completion is reported back via the runner API and finalized by
	// TaskPool.FinalizeRemoteTask. When true, TaskRunner.run must NOT finalize
	// the task when Run returns. Local jobs return false (synchronous).
	Async() bool
}

type TaskRunner struct {
	Task        db.Task
	Template    db.Template
	Inventory   db.Inventory
	Repository  db.Repository
	Environment db.Environment

	// HostConfigs are the credential mappings of the project. They are resolved
	// here, on the server, because a remote runner has no database.
	HostConfigs []db.HostConfig

	currentStage  *db.TaskStage
	currentOutput *db.TaskOutput
	currentState  any

	users        []int
	alert        bool
	alertChat    *string
	pool         *TaskPool
	keyInstaller db_lib.AccessKeyInstaller

	// endReason holds a string: audit.EndReasonTimeout or audit.EndReasonRunnerLost, set by the server.
	// It is atomic because the timeout timer writes it while a runner report may read it.
	endReason atomic.Value

	// dispatchFailed marks a task the server failed before handing it to the runner that polled it.
	dispatchFailed bool

	// job executes Ansible and returns stdout to Semaphore logs
	job Job

	Username        string
	IncomingVersion *string

	statusListeners []task_logger.StatusListener
	logListeners    []task_logger.LogListener

	// Alias uses if task require an alias for run.
	// For example, terraform task require an alias for run.
	Alias string

	// dispatching is true while this process owns a live goroutine that is
	// dispatching/running the task (set in runTask). A TaskRunner restored from
	// Redis after a node restart (getOrHydrate / RedisTaskStateStore.Start) is an
	// inert stub with no goroutine and leaves this false. The runner-task
	// reconciler uses it to tell a task it is actively dispatching from a stale
	// "starting" task whose dispatch goroutine died with a previous process.
	dispatching atomic.Bool
}

// isDispatching reports whether this process has a live goroutine
// dispatching/running the task. See the dispatching field.
func (t *TaskRunner) isDispatching() bool {
	return t.dispatching.Load()
}

func NewTaskRunner(
	newTask db.Task,
	p *TaskPool,
	username string,
	keyInstaller db_lib.AccessKeyInstaller,
) *TaskRunner {
	return &TaskRunner{
		Task:         newTask,
		pool:         p,
		Username:     username,
		keyInstaller: keyInstaller,
	}
}

func (t *TaskRunner) AddStatusListener(l task_logger.StatusListener) {
	t.statusListeners = append(t.statusListeners, l)
}

func (t *TaskRunner) AddLogListener(l task_logger.LogListener) {
	t.logListeners = append(t.logListeners, l)
}

// saveStatus persists the status and pushes it to subscribed users. It
// returns the write error instead of raising it, so each caller decides what a
// lost write means for it. When requirePersist is set, a status that was not
// stored is not published either: the caller restores the previous one.
func (t *TaskRunner) saveStatus(requirePersist bool) error {
	// A failed write is logged, not raised: saveStatus runs on the pool loop,
	// task goroutines and request handlers, and a database timeout in any of
	// them must not crash the server or abandon the task half-registered.
	if err := t.pool.store.UpdateTask(t.Task); err != nil {
		log.WithError(err).WithFields(log.Fields{
			"task_id": t.Task.ID,
			"status":  t.Task.Status,
		}).Error("Failed to update task status")
		if !requirePersist {
			// The task keeps the status in memory, so its viewers see it too.
			t.publishStatus()
		}
		// The runtime store must not get ahead of the database: in HA another
		// node would see a status that was never persisted.
		return err
	}

	t.publishStatus()
	t.pool.state.UpdateRuntimeFields(t)
	return nil
}

// publishStatus sends the task's current status to its subscribed users.
func (t *TaskRunner) publishStatus() {
	for _, user := range t.users {
		b, err := json.Marshal(&map[string]any{
			"type":        "update",
			"start":       t.Task.Start,
			"end":         t.Task.End,
			"status":      t.Task.Status,
			"task_id":     t.Task.ID,
			"template_id": t.Task.TemplateID,
			"project_id":  t.Task.ProjectID,
			"version":     t.Task.Version,
		})

		util.LogPanic(err)

		sockets.Message(user, b)
	}
}

func (t *TaskRunner) kill() {
	t.job.Kill()
}

func (t *TaskRunner) createTaskEvent() {

	desc := "Task ID " + strconv.Itoa(t.Task.ID) + " (" + t.Template.Name + ")"

	if t.Task.Status.IsFinished() {
		desc += " finished with status " + strings.ToUpper(string(t.Task.Status))

		hook := hooks.GetHook(t.Template.App)
		if hook != nil {
			go hook.End(t.pool.store, t.Task.ProjectID, t.Task.ID)
		}
	} else {
		desc += " " + strings.ToUpper(string(t.Task.Status))
	}

	objType := db.EventTask
	event := db.Event{
		UserID:      t.Task.UserID,
		ProjectID:   &t.Task.ProjectID,
		ObjectType:  &objType,
		ObjectID:    &t.Task.ID,
		Description: &desc,
	}

	if err := t.pool.logWriteService.WriteTaskLog(pro_interfaces.TaskLogRecord{
		ProjectID:    t.Task.ProjectID,
		TemplateID:   t.Template.ID,
		TemplateName: t.Template.Name,
		TaskID:       t.Task.ID,
		UserID:       t.Task.UserID,
		Description:  &desc,
		Username:     t.Username,
		RunnerID:     t.Task.RunnerID,
		Status:       t.Task.Status,
	}); err != nil {
		log.Error(err)
	}

	_, err := t.pool.store.CreateEvent(event)

	if err != nil {
		msg := "Fatal error inserting an event"
		t.Log(msg)
		log.WithError(err).Error(msg)
	}
}

func (t *TaskRunner) run() {

	// requeued indicates task should go back to waiting state (e.g., all runners busy)
	requeued := false

	// handedOff indicates the task was dispatched to a remote runner and will be
	// finalized asynchronously when the runner reports completion (see
	// TaskPool.FinalizeRemoteTask). In that case run() must not finalize it here.
	handedOff := false

	defer func() {
		if requeued {
			// Task is being re-queued, don't mark as finished
			log.Info("Task " + strconv.Itoa(t.Task.ID) + " re-queued (waiting for available runner)")
			t.pool.queueEvents <- PoolEvent{EventTypeRequeued, t}
			return
		}

		if handedOff {
			// Task is now running on a remote runner. Completion is driven by the
			// runner's status report, not by this goroutine, so do not finalize.
			l := log.WithField("task_id", t.Task.ID).WithField("status", t.Task.Status)

			if t.Task.RunnerID != nil {
				l = l.WithField("runner_id", *t.Task.RunnerID)
			}

			l.Info("Task dispatched to runner; awaiting remote completion")
			return
		}

		log.WithFields(log.Fields{
			"task_id": t.Task.ID,
		}).Info("Stopped running task " + t.Template.Name)

		t.finishRun(audit.SystemActor(audit.ComponentTaskRunner))
	}()

	// Mark task as stopped if user stopped task during preparation (before task run).
	if t.Task.Status == task_logger.TaskStoppingStatus {
		t.SetStatus(task_logger.TaskStoppedStatus)
		return
	}

	t.SetStatus(task_logger.TaskStartingStatus)
	t.createTaskEvent()

	t.Log("Started task #" + strconv.Itoa(t.Task.ID) + " of template '" + t.Template.Name + "'\n")

	var err error
	var username string
	var incomingVersion *string

	if t.Task.UserID != nil {
		var user db.User
		user, err = t.pool.store.GetUser(*t.Task.UserID)
		if err == nil {
			username = user.Username
		}
	}

	if t.Template.Type != db.TemplateTask {
		incomingVersion = t.Task.GetIncomingVersion(t.pool.store)

	}

	// For locally-executed tasks, mint a JWT and pass it to the LocalJob so it
	// can be exposed to the playbook as SEMAPHORE_JWT. Remote runners receive
	// the JWT inside the JobData payload returned by the API.
	if localJob, ok := t.job.(*LocalExecutor); ok {

		secret, sErr := t.pool.encryptionService.GetTaskSurveySecrets(t.Task.ProjectID, t.Task.ID)
		if sErr != nil {
			logger := log.WithError(sErr).WithFields(log.Fields{
				"task_id":     t.Task.ID,
				"template_id": t.Template.ID,
				"context":     "survey_secrets",
			})
			if errors.Is(sErr, server.ErrAccessKeyExpired) {
				logger.Warn("task survey secrets expired before start")
				t.Log("Survey secrets expired before the task started. Please run the task again.")
			} else {
				logger.Error("failed to read task survey secrets")
				t.Log("Failed to read survey secrets. More details in the server logs.")
			}
			t.SetStatus(task_logger.TaskFailStatus)
			return
		}

		localJob.Secret = secret

		if t.pool.signer != nil && t.Template.JWTParams != nil && t.Template.JWTParams.Enabled {
			ttl, terr := t.Template.JWTParams.ParsedTTL()
			if terr != nil {
				log.WithError(terr).WithFields(log.Fields{
					"task_id":     t.Task.ID,
					"template_id": t.Template.ID,
					"context":     "jwt",
				}).Warn("invalid template jwt_params.ttl")
				t.Log("Invalid JWT token lifetime in the template settings: " + terr.Error())
				t.SetStatus(task_logger.TaskFailStatus)
				return
			}

			token, jerr := t.pool.signer.Sign(jwt.TaskInfo{
				TaskID:     t.Task.ID,
				ProjectID:  t.Task.ProjectID,
				TemplateID: t.Template.ID,
				UserID:     t.Task.UserID,
				Audience:   t.Template.JWTParams.Audience,
				TTL:        ttl,
			})

			if jerr != nil {
				log.WithError(jerr).WithFields(log.Fields{
					"task_id": t.Task.ID,
					"context": "jwt",
				}).Error("failed to sign task JWT")
				t.Log("Failed to sign the task JWT. More details in the server logs.")
				t.SetStatus(task_logger.TaskFailStatus)
				return
			}

			localJob.JWT = token
		}
	}

	t.RecordInventory()

	err = t.job.Run(username, incomingVersion, t.Alias)

	// Remote jobs only dispatch the task to a runner; their completion is
	// reported asynchronously via the runner API and finalized there. Hand off
	// and let the deferred cleanup skip finalization.
	if err == nil && t.job.Async() {
		handedOff = true
		return
	}

	t.saveHosts()

	// A SIGTERM handler may exit successfully, so cancellation is independent
	// of whether Run returns a nil or non-nil error.
	if t.job.IsKilled() {
		t.SetStatus(task_logger.TaskStoppedStatus)
		return
	}

	switch {
	case errors.Is(err, ErrAllRunnersBusy):
		// No runners available right now, put task back in waiting state
		t.SetStatus(task_logger.TaskWaitingStatus)
		t.pool.state.Enqueue(t)
		requeued = true
		return

	case err != nil:
		log.WithError(err).WithFields(log.Fields{
			"task_id":     t.Task.ID,
			"context":     "task_runner",
			"task_status": t.Task.Status,
		}).Warn("Failed to run task")
		t.Log("Failed to run task: " + err.Error())
		t.SetStatus(task_logger.TaskFailStatus)
		return
	}

	if t.Task.Status == task_logger.TaskRunningStatus {
		if err = t.saveOutputs(); err != nil {
			log.WithError(err).WithFields(log.Fields{
				"task_id": t.Task.ID,
				"context": "task_outputs",
			}).Error("failed to save task outputs")
			t.Log("Failed to save task outputs. More details in the server logs.")
			t.SetStatus(task_logger.TaskFailStatus)
			return
		}

		t.SetStatus(task_logger.TaskSuccessStatus)
	}

	t.startAutorunTasks()
}

// RecordInventory stores the inventory this copy of the task hands to execution, the template may change later.
func (t *TaskRunner) RecordInventory() {
	var inventoryID *int
	if t.Inventory.ID != 0 {
		id := t.Inventory.ID
		inventoryID = &id
	}

	recorded := t.Task.EffectiveInventoryID
	if recorded == nil && inventoryID == nil {
		return
	}
	if recorded != nil && inventoryID != nil && *recorded == *inventoryID {
		return
	}

	if err := t.pool.store.UpdateTaskEffectiveInventory(t.Task.ProjectID, t.Task.ID, inventoryID); err != nil {
		log.WithError(err).WithField("task_id", t.Task.ID).Error("failed to record the task inventory")
		return
	}

	t.Task.EffectiveInventoryID = inventoryID
}

// saveOutputs stores the outputs of a locally run workflow task on its row.
// It runs before the task is marked successful: in HA mode any node may
// progress the workflow run as soon as it sees the terminal status in the
// database, and a downstream node must find the outputs there by then.
func (t *TaskRunner) saveOutputs() error {
	localJob, ok := t.job.(*LocalExecutor)
	if !ok {
		return nil
	}

	outputs := localJob.Outputs()
	if outputs == nil {
		return nil
	}

	if err := t.pool.store.UpdateTaskArtifacts(t.Task.ProjectID, t.Task.ID, outputs); err != nil {
		return err
	}

	t.Task.Artifacts = outputs

	return nil
}

// saveHosts stores the host stats of a locally run task. It runs for every
// outcome, and a failure to store them never changes the task status.
func (t *TaskRunner) saveHosts() {
	provider, ok := t.job.(HostsProvider)
	if !ok {
		return
	}

	hosts := provider.Hosts()
	if hosts == nil {
		return
	}

	if err := t.pool.StoreTaskHosts(t, *hosts); err != nil {
		log.WithError(err).WithFields(log.Fields{
			"task_id": t.Task.ID,
			"context": "task_hosts",
		}).Error("failed to save task hosts")
		t.Log("Host stats were not saved. More details in the server logs.")
	}
}

// finishRun records the end of a task run, persists it, and notifies the pool
// to release the task's resources (EventTypeFinished -> onTaskStop). It is used
// by the synchronous local path and by FinalizeRemoteTask for remote tasks.
func (t *TaskRunner) finishRun(actor audit.Actor) {
	if !t.Task.Status.IsFinished() {
		log.WithFields(log.Fields{
			"task_id":     t.Task.ID,
			"task_status": t.Task.Status,
		}).Error("finalizing task with non-terminal status")
	}

	now := tz.Now()
	t.Task.End = &now
	_ = t.saveStatus(false) // a failed write is logged there

	// The task-bound survey-secret key is only needed until dispatch; drop it
	// as soon as the task is terminal. Failure is non-fatal: the expired-key
	// sweep and the task_id cascade remain as backstops.
	if t.pool.encryptionService != nil {
		if err := t.pool.encryptionService.DeleteTaskSurveySecrets(t.Task.ProjectID, t.Task.ID); err != nil {
			log.WithError(err).WithField("task_id", t.Task.ID).Warn("failed to delete task survey secrets")
		}
	}

	t.createTaskEvent()
	t.recordComplete(actor)
	t.pool.queueEvents <- PoolEvent{EventTypeFinished, t}

	// Notify the workflow service that this task finished so it can progress the
	// run (launch downstream nodes, create the next approval, or finalize the
	// run). This is the single completion point shared by the local (deferred
	// run()) and remote (FinalizeRemoteTask) paths and fires for every terminal
	// status — success and failure drive different edges, so progression must
	// not be limited to success or to tasks that have autorun children. It is a
	// no-op for non-workflow tasks. Done after the EventTypeFinished event so the
	// finished task's pool slot is released before any downstream node is queued.
	if err := t.pool.HandleWorkflowTaskCompletion(t.Task); err != nil {
		t.Log("Workflow progression failed: " + err.Error())
	}
}

// FailDispatch fails a task the server could not hand to its runner, so the runner is not the audit actor.
func (t *TaskRunner) FailDispatch() {
	t.dispatchFailed = true
	t.SetStatus(task_logger.TaskFailStatus)
}

// recordComplete is shared by finishRun and the paths that end a task without it.
func (t *TaskRunner) recordComplete(actor audit.Actor) {
	endReason, _ := t.endReason.Load().(string)
	meta := audit.TaskCompleteMetadata{Result: string(t.Task.Status), EndReason: endReason, TemplateID: t.Task.TemplateID}
	if t.Task.UserID != nil {
		meta.InitiatorID = *t.Task.UserID
	}
	if t.Task.Start != nil && t.Task.End != nil {
		meta.DurationMS = t.Task.End.Sub(*t.Task.Start).Milliseconds()
	}
	t.pool.recorder().Record(audit.WithActor(context.Background(), actor), audit.Event{
		Kind:      audit.TaskExecutionComplete,
		Target:    audit.ResourceTarget(audit.TargetTask, t.Task.ID, t.Template.Name),
		ProjectID: t.Task.ProjectID,
		Metadata:  meta,
	})
}

// startAutorunTasks queues the autorun child templates of a successfully
// finished build task. It is a no-op unless the task succeeded.
func (t *TaskRunner) startAutorunTasks() {
	if t.Task.Status != task_logger.TaskSuccessStatus {
		return
	}

	tpls, err := t.pool.store.GetTemplates(t.Task.ProjectID, db.TemplateFilter{
		BuildTemplateID: &t.Task.TemplateID,
		AutorunOnly:     true,
	}, db.RetrieveQueryParams{})

	if err != nil {
		t.Log("Running app failed: " + err.Error())
		return
	}

	for _, tpl := range tpls {
		task := db.Task{
			TemplateID:  tpl.ID,
			ProjectID:   tpl.ProjectID,
			BuildTaskID: &t.Task.ID,
		}
		_, err = t.pool.AddTaskFrom(
			audit.WithActor(context.Background(), audit.SystemActor(audit.ComponentTaskRunner)),
			audit.TriggerAutorun,
			task,
			nil,
			"",
			tpl.ProjectID,
			tpl.App.NeedTaskAlias(),
		)
		if err != nil {
			t.Log("Running app failed: " + err.Error())
			continue
		}
	}
}

// prepareError logs errMsg and returns err. It never panics: populateDetails
// runs after the task row is stored, and a database error here (a timeout,
// say) must reach the caller so it can fail the task. A panic would leave the
// row "waiting" with nothing queued to run it.
func (t *TaskRunner) prepareError(err error, errMsg string) error {
	if err == nil {
		return nil
	}

	t.Log(errMsg)
	return err
}

// failBeforeQueue ends a task that was stored but could not be prepared for
// the queue, so it shows as failed rather than waiting forever.
func (t *TaskRunner) failBeforeQueue(msg string) {
	t.Log(msg)
	now := tz.Now()
	t.Task.End = &now
	t.SetStatus(task_logger.TaskFailStatus)
	t.recordComplete(audit.SystemActor(audit.ComponentTaskRunner))
}

func (t *TaskRunner) populateTaskEnvironment() (err error) {

	if t.Task.Environment == "" {
		return
	}

	tplEnvironment := make(map[string]any)

	if t.Environment.JSON != "" {
		err = json.Unmarshal([]byte(t.Environment.JSON), &tplEnvironment)
	}

	if err != nil {
		return
	}

	taskEnvironment := make(map[string]any)
	if t.Task.Environment != "" {
		err = json.Unmarshal([]byte(t.Task.Environment), &taskEnvironment)
	}

	if err != nil {
		return
	}

	for k, v := range taskEnvironment {
		tplEnvironment[k] = v
	}

	var ev []byte
	ev, err = json.Marshal(tplEnvironment)
	if err != nil {
		return err
	}

	t.Environment.JSON = string(ev)

	return
}

// nolint: gocyclo
// populateWorkflowDetails resolves the workflow template of the run the task
// belongs to. The task row stores only the run id; the template id is what the
// task environment and the workflow run URL are built from, on this server or
// on a remote runner that has no database of its own.
func (t *TaskRunner) populateWorkflowDetails() error {
	if t.Task.WorkflowRunID == nil || t.pool.workflowRepo == nil {
		return nil
	}

	run, err := t.pool.workflowRepo.GetWorkflowRunByID(t.Task.ProjectID, *t.Task.WorkflowRunID)
	if err != nil {
		return t.prepareError(err, "Workflow run not found!")
	}

	if run.WorkflowTemplateID != 0 {
		t.Task.WorkflowTemplateID = &run.WorkflowTemplateID
	}

	if run.Version != nil && *run.Version != "" {
		t.Task.WorkflowVersion = run.Version
	}

	return nil
}

// nolint: gocyclo
func (t *TaskRunner) populateDetails() error {
	// get template
	var err error

	t.Template, err = t.pool.store.GetTemplate(t.Task.ProjectID, t.Task.TemplateID)
	if err != nil {
		return t.prepareError(err, "Template not found!")
	}

	if err = t.populateWorkflowDetails(); err != nil {
		return err
	}

	// get project alert setting
	project, err := t.pool.store.GetProject(t.Template.ProjectID)
	if err != nil {
		return t.prepareError(err, "Project not found!")
	}

	t.alert = project.Alert
	t.alertChat = project.AlertChat

	// Live updates and alerts go to whoever may see the task.
	t.users, err = t.pool.store.GetTaskViewers(t.Template.ProjectID, t.Template.ID, t.Task.WorkflowRunID)
	if err != nil {
		return t.prepareError(err, "Users not found!")
	}

	// get inventory
	canOverrideInventory, err := t.Template.CanOverrideInventory()
	if err != nil {
		return err
	}

	if canOverrideInventory && t.Task.InventoryID != nil {
		t.Inventory, err = t.pool.inventoryService.GetInventory(t.Template.ProjectID, *t.Task.InventoryID)
		if err != nil {
			if t.Template.InventoryID != nil {
				t.Inventory, err = t.pool.inventoryService.GetInventory(t.Template.ProjectID, *t.Template.InventoryID)
				if err != nil {
					return t.prepareError(err, "Template Inventory not found!")
				}
			}
		}
	} else {
		if t.Template.InventoryID != nil {
			t.Inventory, err = t.pool.inventoryService.GetInventory(t.Template.ProjectID, *t.Template.InventoryID)
			if err != nil {
				return t.prepareError(err, "Template Inventory not found!")
			}
		}
	}

	if t.Inventory.Type == db.InventoryManaged {
		var hosts []db.InventoryHost
		hosts, err = t.pool.store.GetEnabledInventoryHosts(t.Inventory.ProjectID, t.Inventory.ID)
		if err != nil {
			return err
		}

		var groups []db.InventoryGroup
		groups, err = t.pool.store.GetInventoryGroups(t.Inventory.ProjectID, t.Inventory.ID)
		if err != nil {
			return err
		}

		var members []db.InventoryGroupHost
		members, err = t.pool.store.GetInventoryGroupHosts(t.Inventory.ProjectID, t.Inventory.ID)
		if err != nil {
			return err
		}

		t.Inventory.Inventory, err = buildManagedInventory(t.Inventory.VariablesText(), hosts, groups, members)
		if err != nil {
			t.Log("Managed inventory is invalid: " + err.Error())
			return err
		}
		t.Inventory.Type = db.InventoryStaticYaml
		t.Inventory.Variables = nil
	}

	// get repository
	t.Repository, err = t.pool.store.GetRepository(t.Template.ProjectID, t.Template.RepositoryID)

	if err != nil {
		return err
	}

	if err = t.pool.encryptionService.DeserializeSecret(&t.Repository.SSHKey); err != nil {
		return err
	}

	t.Repository = withEffectiveBranch(t.Repository, t.Template, t.Task)

	if err = t.loadHostConfigs(); err != nil {
		return err
	}

	// load and merge all configured environments
	err = t.loadEnvironments()
	if err != nil {
		return err
	}

	err = t.populateTaskEnvironment()

	return err
}

// loadEnvironments loads all Variable Groups configured on the template
// (Template.EnvironmentIDs) and merges their JSON, ENV vars, and secrets
// into t.Environment. Later entries override earlier ones on key conflicts.
func (t *TaskRunner) loadEnvironments() error {
	if len(t.Template.EnvironmentIDs) == 0 {
		return nil
	}

	seen := make(map[int]bool)

	mergedJSON := make(map[string]any)
	mergedENV := make(map[string]string)
	var mergedSecrets []db.EnvironmentSecret
	secretIndex := make(map[string]int)

	var lastEnv db.Environment

	for _, envID := range t.Template.EnvironmentIDs {
		if seen[envID] {
			continue
		}
		seen[envID] = true

		env, err := t.pool.store.GetEnvironment(t.Template.ProjectID, envID)
		if err != nil {
			return err
		}

		err = t.pool.encryptionService.FillEnvironmentSecrets(&env, true)
		if err != nil {
			return err
		}

		if env.JSON != "" {
			partial := make(map[string]any)
			if err := json.Unmarshal([]byte(env.JSON), &partial); err != nil {
				return err
			}
			for k, v := range partial {
				mergedJSON[k] = v
			}
		}

		if env.ENV != nil && *env.ENV != "" {
			partial := make(map[string]string)
			if err := json.Unmarshal([]byte(*env.ENV), &partial); err != nil {
				return err
			}
			for k, v := range partial {
				mergedENV[k] = v
			}
		}

		for _, s := range env.Secrets {
			key := string(s.Type) + ":" + s.Name
			if idx, ok := secretIndex[key]; ok {
				mergedSecrets[idx] = s
			} else {
				mergedSecrets = append(mergedSecrets, s)
				secretIndex[key] = len(mergedSecrets) - 1
			}
		}

		lastEnv = env
	}

	t.Environment = lastEnv

	if len(mergedJSON) > 0 {
		b, err := json.Marshal(mergedJSON)
		if err != nil {
			return err
		}
		t.Environment.JSON = string(b)
	} else {
		t.Environment.JSON = ""
	}

	if len(mergedENV) > 0 {
		b, err := json.Marshal(mergedENV)
		if err != nil {
			return err
		}
		s := string(b)
		t.Environment.ENV = &s
	} else {
		t.Environment.ENV = nil
	}

	t.Environment.Secrets = mergedSecrets

	return nil
}

// checkTmpDir checks to see if the temporary directory exists
// and if it does not attempts to create it
func checkTmpDir(path string) error {
	var err error
	if _, err = os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return os.MkdirAll(path, 0755)
		}
	}
	return err
}

// loadHostConfigs reads the credential mappings of the project together with
// their keys, decrypted the same way the key of the repository is.
func (t *TaskRunner) loadHostConfigs() (err error) {
	t.HostConfigs, err = t.pool.store.GetHostConfigs(t.Template.ProjectID, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	for i := range t.HostConfigs {
		t.HostConfigs[i].SSHKey, err = t.pool.store.GetAccessKey(
			t.Template.ProjectID, t.HostConfigs[i].SSHKeyID)
		if err != nil {
			return
		}

		if err = t.pool.encryptionService.DeserializeSecret(&t.HostConfigs[i].SSHKey); err != nil {
			return
		}
	}

	return
}
