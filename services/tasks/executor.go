package tasks

import (
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
)

// ExecutorProvider is the long-lived factory that produces per-task Executors. One
// Provider is built at runner startup and owns whatever shared, expensive state its
// strategy needs (the K8s clientset for Kubernetes, the AccessKey installer for
// local, a Docker client for the future Docker provider). The JobPool holds a single
// ExecutorProvider regardless of strategy — adding a new executor type means writing
// a new Provider, not threading another field through the pool.
//
// NewExecutor receives only per-task data because everything cross-task is already
// inside the Provider. It returns an Executor or a wiring error; transient runtime
// failures are surfaced later via Executor.Run.
type ExecutorProvider interface {
	NewExecutor(
		task db.Task,
		template db.Template,
		inventory db.Inventory,
		repository db.Repository,
		environment db.Environment,
		jwt string,
		hostConfigs []db.HostConfig,
	) (Executor, error)
}

// Executor encapsulates the strategy used to run a single task. The job pool dispatches
// every queued task to an Executor, which orchestrates the full lifecycle: preparation
// of the working environment, execution of the underlying tool (ansible-playbook,
// terraform, shell, ...), and cleanup of any resources it allocated.
//
// Today the only implementation is LocalExecutor, which runs the tool as a subprocess
// on the runner host. The interface exists so future implementations (e.g. a Kubernetes
// executor that runs each task in an ephemeral Pod, GitLab-runner-style) can plug into
// the same job pool without changes to TaskRunner / job_pool.
//
// Execution model:
//   - Run is the single entry point used by the job pool. Implementations are free to
//     organize the work internally; LocalExecutor calls Prepare → run-the-app → Cleanup.
//   - Prepare and Cleanup are exposed so that callers that want to observe the lifecycle
//     (status updates, phased progress reporting) can do so. Run remains the default
//     orchestrator and must call them itself when invoked directly.
//   - Kill is invoked from a different goroutine when a stop is requested by the user.
//
// OutputsProvider is implemented by executors that capture the outputs of a
// workflow task (see pro_interfaces.TaskOutputsCollector). The runner reads it
// after Run returned without an error and ships the document to the server
// together with the terminal status.
type OutputsProvider interface {
	// Outputs returns the outputs document of the task, or nil when the task
	// produced none.
	Outputs() *string
}

// HostsProvider is implemented by executors that capture the host stats of
// an Ansible task.
type HostsProvider interface {
	// Hosts returns the host stats document of the task, or nil when the
	// playbook did not reach its stats.
	Hosts() *string
}

// EnvironmentExecutor is implemented by executors that run a task in the container image of its
// execution environment (db.Task.ExecutionEnvironmentImage). Any other executor is refused a task
// that has one.
type EnvironmentExecutor interface {
	// SetRegistryCredential gives the login and the password the image is pulled with, nil for an
	// anonymous pull. Called once, before Run.
	SetRegistryCredential(credential *db.LoginPassword)
}

type Executor interface {
	Job

	// Prepare materializes everything required before the underlying tool can start:
	// project tmp dir, repository checkout, inventory file, installed access keys and
	// vault password files. The alias is needed for Terraform tasks (it shapes the
	// TF_HTTP_ADDRESS env var); pass "" for non-Terraform apps. Calling Prepare twice
	// on the same executor is a no-op.
	Prepare(username string, incomingVersion *string, alias string) error

	// Cleanup releases every resource Prepare allocated. It is invoked unconditionally
	// at the end of Run (via defer); implementations must tolerate being called even
	// when Prepare failed partway through.
	Cleanup()

	// SetLogger wires the per-task log sink into the executor. Called by the job
	// pool after the executor is constructed but before Run is invoked. For local
	// execution this also flows the logger into the underlying App (Ansible /
	// Terraform / shell); for K8s execution the logger captures Pod log output.
	SetLogger(logger task_logger.Logger)

	// SetStatus forwards the task status transition into the executor. Most
	// implementations simply re-dispatch to their bound Logger, but exposing it
	// on the interface lets observers downstream (TaskRunner_logging) propagate
	// status without type-asserting back to the concrete executor.
	SetStatus(status task_logger.TaskStatus)
}
