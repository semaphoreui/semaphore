package pro_interfaces

import (
	"context"

	"github.com/semaphoreui/semaphore/db"
)

// WorkflowService orchestrates workflow runs: starting a run, progressing it as
// upstream tasks finish, resolving approvals and merging run artifacts. It is a
// Pro feature — the open-source build wires a no-op stub
// (pro/services/server/workflow_svc.go); the licensed build provides the real
// implementation (pro_impl/services/server/workflow_svc.go).
type WorkflowService interface {
	// StartWorkflow creates a run of the workflow's current revision. ctx
	// carries the audit actor of whoever started it (audit.WithActor). params
	// carries the answers to the workflow's survey and, for a run started by a
	// webhook, the integration id; the service applies the survey defaults and
	// rejects the start with a validation error when a required variable has
	// no value or a value does not fit its type.
	StartWorkflow(ctx context.Context, workflow db.WorkflowTemplate, params db.WorkflowRunParams, user *db.User) (db.WorkflowRun, error)

	ProgressWorkflowRun(projectID int, runID int, user *db.User) error
	// StopWorkflowRun stops a non-finished run: it signals every in-flight task
	// of the run to stop and marks the run as stopped (terminal).
	StopWorkflowRun(projectID int, runID int, user *db.User) (db.WorkflowRun, error)
	ResolveWorkflowApproval(projectID int, workflowID int, runID int, nodeID int, status db.WorkflowApprovalStatus, user *db.User) (db.WorkflowApproval, error)
	// RerunWorkflowRun repeats a finished run as a new run of the same graph
	// revision with the same survey answers; the repeated run is left as it
	// is. With db.WorkflowRerunAll every node runs again. With
	// db.WorkflowRerunFailed the failed nodes and everything after them run
	// again, and the nodes that succeeded are carried over — except that an
	// approval standing before a node that runs again is requested again. A
	// run that is still in progress, or one with nothing to run again, is
	// rejected with a validation error. ctx carries the audit actor.
	RerunWorkflowRun(ctx context.Context, projectID int, workflowID int, runID int, mode db.WorkflowRerunMode, user *db.User) (db.WorkflowRun, error)
	HandleWorkflowTaskCompletion(task db.Task) error
	GetWorkflowRunArtifacts(projectID int, runID int, currentTaskID *int) (map[string]any, error)
}

// WorkflowInventorySyncer is the slice of the inventory source service an
// inventory sync node needs. It is implemented by
// *services/server.InventorySourceService. Sync must call done from another
// goroutine: the engine calls Sync with its lock held, and done takes that lock.
type WorkflowInventorySyncer interface {
	Sync(source db.InventorySource, done func(db.InventorySyncResult, error)) (bool, error)
}

// WorkflowInventoryStore is the slice of Store an inventory sync node reads
// the inventory and the state of its sources from.
type WorkflowInventoryStore interface {
	GetInventory(projectID int, inventoryID int) (db.Inventory, error)
	GetInventorySources(projectID int, inventoryID int) ([]db.InventorySource, error)
}

// WorkflowTaskEnqueuer is the slice of the task pool the workflow service needs
// to launch a node's task. It is implemented by *services/tasks.TaskPool.
// Declaring it here keeps the pro modules dependent only on pro_interfaces + db,
// avoiding an import of (and a cycle with) the services/tasks package.
type WorkflowTaskEnqueuer interface {
	AddTask(task db.Task, userID *int, username string, projectID int, needAlias bool) (db.Task, error)
	// AddTaskFrom is AddTask with an explicit audit actor (carried by ctx) and
	// audit trigger (a services/audit.Trigger* value, kept a string here so
	// this package does not import audit). The engine uses it for the root
	// task of a run, whose starter is known; later nodes go through AddTask.
	AddTaskFrom(ctx context.Context, trigger string, task db.Task, userID *int, username string, projectID int, needAlias bool) (db.Task, error)
	// AddFailedTask persists a task that can not start — the workflow engine
	// could not resolve its inputs — already finished with the error status
	// and with lines in its log. Nothing is enqueued: the caller is the engine
	// itself, which progresses the run from the stored status.
	AddFailedTask(task db.Task, userID *int, username string, lines []string) (db.Task, error)
	// LogTask appends lines to the log of a task AddTask just returned, so the
	// engine can say where every workflow input of the task came from. The
	// task is passed whole: right after AddTask it may not be registered in the
	// pool yet, and the lines must not depend on that.
	LogTask(task db.Task, lines []string)
	// StopTasksByWorkflowRun stops every active (queued or running) task that
	// belongs to the given workflow run. forceStop kills running tasks
	// immediately instead of letting them stop gracefully.
	StopTasksByWorkflowRun(projectID int, runID int, forceStop bool)
}

// WorkflowRunLocker provides cluster-wide mutual exclusion for workflow run
// progression. In HA mode every progression trigger (task completion, API
// poll, reconciler tick) may fire on any node; the locker ensures only one
// node progresses a given run at a time. The lock is an optimization, not a
// correctness guarantee — conditional DB updates remain the source of truth.
type WorkflowRunLocker interface {
	// TryLockRun acquires the progression lock for a run. Returns ok=false
	// when another holder owns it; release must be called when ok.
	TryLockRun(projectID int, runID int) (release func(), ok bool)
	// TryLockStart acquires a short-lived lock serializing run creation per
	// workflow template (run version minting). Returns ok=false on contention.
	TryLockStart(projectID int, templateID int) (release func(), ok bool)
}

// WorkflowReconciler periodically progresses every non-terminal workflow run
// so approval timeouts fire and run statuses converge without requiring an
// open browser or a task completion (and after a node crash mid-progression).
type WorkflowReconciler interface {
	Start()
	Stop()
}
