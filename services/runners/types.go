package runners

import (
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/services/tasks"
)

type JobData struct {
	Username            string
	IncomingVersion     *string
	Alias               string
	Task                db.Task         `json:"task" binding:"required"`
	Template            db.Template     `json:"template" binding:"required"`
	Inventory           db.Inventory    `json:"inventory" binding:"required"`
	InventoryRepository *db.Repository  `json:"inventory_repository" binding:"required"`
	Repository          db.Repository   `json:"repository" binding:"required"`
	Environment         db.Environment  `json:"environment" binding:"required"`
	JWT                 string          `json:"jwt,omitempty"`
	HostConfigs         []db.HostConfig `json:"host_configs,omitempty"`

	// AccessKeys are the decrypted keys that belong to this job alone, by key
	// ID: the tokens of its MCP servers (McpServer.TokenKeyID). A token is a
	// snapshot taken together with the server's URL, and two jobs of one
	// response can hold different tokens under the same key ID, so these keys
	// are never merged into RunnerState.AccessKeys.
	AccessKeys map[int]db.AccessKey `json:"access_keys,omitempty"`
}

type RunnerState struct {
	CurrentJobs []JobState
	NewJobs     []JobData `json:"new_jobs" binding:"required"`
	// AccessKeys are the decrypted keys of all new jobs, by key ID. A key that
	// must stay the snapshot of one job is in JobData.AccessKeys instead.
	AccessKeys map[int]db.AccessKey `json:"access_keys" binding:"required"`

	ClearCache          bool `json:"clear_cache,omitempty"`
	CacheCleanProjectID *int `json:"cache_clean_project_id,omitempty"`
}

type JobState struct {
	ID     int                    `json:"id" binding:"required"`
	Status task_logger.TaskStatus `json:"status" binding:"required"`
}

type LogRecord struct {
	Time    time.Time `json:"time" binding:"required"`
	Message string    `json:"message" binding:"required"`
}

type CommitInfo struct {
	Hash    string `json:"hash" binding:"required"`
	Message string `json:"message" binding:"required"`
}

type RunnerProgress struct {
	Jobs []JobProgress
}

// RunnerProgressResponse is the server's reply to a progress report (PUT).
// TerminatedJobs lists task IDs the server considers finished (e.g. stopped
// while the runner was offline) and whose results it no longer accepts; the
// runner must emergency-stop those jobs. Old servers reply 204 with an empty
// body and old runners ignore the body, so the field is backward compatible
// in both directions.
//
// When the server could not store a reported status it replies 503 with this
// body and Error set: the runner applies TerminatedJobs but keeps the report's
// jobs and log records, and sends them again.
type RunnerProgressResponse struct {
	TerminatedJobs []int  `json:"terminated_jobs,omitempty"`
	Error          string `json:"error,omitempty"`
}

type JobProgress struct {
	ID         int
	Status     task_logger.TaskStatus
	LogRecords []LogRecord
	Commit     *CommitInfo

	// Outputs is the outputs document of a workflow task (the same JSON that
	// ends up in task.artifacts), attached together with the success status so
	// no report carries the terminal status without it. Nil for tasks outside
	// a workflow run, for executors that do not capture outputs and for every
	// status but success. Optional on the wire: an old server ignores it and
	// an old runner never sends it.
	Outputs *string `json:"outputs,omitempty"`

	// Hosts is the host stats document of the task, attached together with
	// the final status whatever it is. Nil for executors that do not capture
	// host stats and while the task runs. Optional on the wire: an old server
	// ignores it and an old runner never sends it.
	Hosts *string `json:"hosts,omitempty"`
}

type RunnerRegistration struct {
	// RegistrationToken is either the shared global registration token (which
	// creates a new runner) or a one-time token issued for a specific unregistered
	// runner (which registers that runner).
	RegistrationToken string   `json:"registration_token" binding:"required"`
	Webhook           string   `json:"webhook,omitempty"`
	Name              string   `json:"name,omitempty"`
	Tags              []string `json:"tags,omitempty"`
	MaxParallelTasks  int      `json:"max_parallel_tasks"`
	Enabled           bool     `json:"enabled,omitempty"`
	ProjectID         *int     `json:"project_id,omitempty"`
}

type jobLogRecord struct {
	taskID int
	record LogRecord
}

type job struct {
	username        string
	incomingVersion *string
	alias           string

	// job is the executor that will run this task on the runner host. The concrete
	// type is selected by the factory at enqueue time (LocalExecutor for local
	// execution, KubernetesExecutor when the runner is configured to dispatch into
	// Pods). Field accesses that need the original db.Task/db.Template/... go
	// through taskID/template — kept here so progress reporting and orphan cleanup
	// don't need to type-assert back to the concrete executor.
	job    tasks.Executor
	taskID int
	status task_logger.TaskStatus

	// workflowTask marks a task that belongs to a workflow run: its outputs are
	// shipped to the server with the success status, and an executor that
	// cannot capture them says so in the task log.
	workflowTask bool
}
