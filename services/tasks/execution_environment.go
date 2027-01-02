package tasks

import (
	"errors"
	"fmt"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
)

// applyExecutionEnvironment records on a new task the environment it runs in: the one of its
// template, otherwise the default of the project, otherwise none. Every way to start a task comes
// through here, and what the caller put into these fields is dropped.
func (p *TaskPool) applyExecutionEnvironment(task *db.Task, tpl db.Template) error {
	task.SetExecutionEnvironment(nil)

	if tpl.ExecutionEnvironmentDisabled {
		return nil
	}

	id := tpl.ExecutionEnvironmentID

	// An agent needs its command line tool in the image, which the image of the other templates
	// does not have, so it runs in an environment only when its template names one.
	if id == nil && !tpl.App.IsAgent() {
		project, err := p.store.GetProject(tpl.ProjectID)
		if err != nil {
			return err
		}
		id = project.DefaultExecutionEnvironmentID
	}

	if id == nil {
		return nil
	}

	env, err := p.store.GetExecutionEnvironment(tpl.ProjectID, *id)
	if err != nil {
		return fmt.Errorf("execution environment %d: %w", *id, err)
	}

	task.SetExecutionEnvironment(&env)
	return nil
}

// remoteRunner reports whether the task goes to a runner, and the tag the runner must have. A task
// with an execution environment always does: the server has no container executor.
func (t *TaskRunner) remoteRunner() (tag *string, remote bool) {
	tag = t.Template.RunnerTag
	if tag == nil {
		tag = t.Inventory.RunnerTag
	}

	return tag, util.Config.IsUseRemoteRunner() || tag != nil || t.Task.InExecutionEnvironment()
}

// containerRunners keeps the runners an environment can be given to, those that are known to run
// containers first.
func containerRunners(runners []db.Runner) []db.Runner {
	kept := make([]db.Runner, 0, len(runners))
	var unknown []db.Runner
	for _, r := range runners {
		switch {
		case r.RunsContainers():
			kept = append(kept, r)
		case r.MayRunContainers():
			unknown = append(unknown, r)
		}
	}
	return append(kept, unknown...)
}

// executionEnvironmentName is how messages call the environment of a task.
func executionEnvironmentName(task db.Task) string {
	if task.ExecutionEnvironmentName == nil {
		return ""
	}
	return *task.ExecutionEnvironmentName
}

// noContainerRunnerError says what to set up for the task to run. It never runs on the host
// instead: the environment is there for the isolation too.
func noContainerRunnerError(task db.Task, tag *string) error {
	runner := "a default runner"
	if tag != nil {
		runner = fmt.Sprintf("a runner with the tag %q", *tag)
	}

	return fmt.Errorf("no runner can run the task in the execution environment %q: "+
		"it needs %s that is active and has the Docker or Kubernetes executor. "+
		"A runner of an older version does not report its executor and has to be upgraded",
		executionEnvironmentName(task), runner)
}

// noContainerExecutorsError is for a build that has no container executors at all, for example after
// a move from Pro to the open-source edition.
func noContainerExecutorsError(task db.Task) error {
	return fmt.Errorf("the task needs the execution environment %q, and this edition of Semaphore can not run tasks in containers. "+
		"Choose \"Do not use\" in the field Execution environment of the template to run it without one",
		executionEnvironmentName(task))
}

// CheckExecutionEnvironmentRunner is the last check before a job is handed out: the runner that
// asks for it may have been reconfigured, or have polled for the first time, after it was chosen.
func CheckExecutionEnvironmentRunner(task db.Task, runner db.Runner) error {
	if !task.InExecutionEnvironment() || runner.RunsContainers() {
		return nil
	}

	return fmt.Errorf("runner #%d can not run the task in the execution environment %q: "+
		"its executor is not Docker or Kubernetes, or its version is too old to report it",
		runner.ID, executionEnvironmentName(task))
}

// RegistryCredential returns the decrypted credential the image of the task is pulled with, or nil
// when the environment has none. The image is fixed when the task is created and the credential is
// read when the job is handed out, so both are compared again: a credential goes only to the
// registry it was chosen for.
func (p *TaskPool) RegistryCredential(task db.Task) (*db.AccessKey, error) {
	if task.ExecutionEnvironmentID == nil || task.ExecutionEnvironmentImage == nil {
		return nil, nil
	}

	name := executionEnvironmentName(task)

	env, err := p.store.GetExecutionEnvironment(task.ProjectID, *task.ExecutionEnvironmentID)
	if errors.Is(err, db.ErrNotFound) {
		return nil, fmt.Errorf("the execution environment %q was deleted after the task was created", name)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read the execution environment %q: %w", name, err)
	}

	if env.RegistryKeyID == nil {
		return nil, nil
	}

	if db.ImageRegistry(env.Image) != db.ImageRegistry(*task.ExecutionEnvironmentImage) {
		return nil, fmt.Errorf("the execution environment %q was moved to another registry after the task was created, "+
			"so its credential is not for the image of the task. Run the task again", name)
	}

	key, err := p.store.GetAccessKey(task.ProjectID, *env.RegistryKeyID)
	if err != nil {
		return nil, fmt.Errorf("failed to read the registry credential of the execution environment %q: %w", name, err)
	}

	if err = env.ValidateRegistryKey(key); err != nil {
		return nil, err
	}

	if err = p.encryptionService.DeserializeSecret(&key); err != nil {
		return nil, fmt.Errorf("failed to decrypt the registry credential of the execution environment %q: %w", name, err)
	}

	return &key, nil
}
