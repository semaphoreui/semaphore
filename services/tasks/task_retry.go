package tasks

import (
	"errors"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

// validateRetry refuses a retry of failed hosts that names a task it cannot be a retry of.
func (p *TaskPool) validateRetry(task db.Task, tpl db.Template) error {
	if _, ok := task.Params["retry_failed_task_id"]; !ok {
		return nil
	}
	if tpl.App != db.AppAnsible {
		return common_errors.NewValidationError("only an Ansible task can be retried on its failed hosts")
	}

	var params db.AnsibleTaskParams
	if err := task.ExtractParams(&params); err != nil {
		return err
	}
	source, err := p.store.GetTask(task.ProjectID, params.RetryFailedTaskID)
	if errors.Is(err, db.ErrNotFound) || (err == nil && source.TemplateID != tpl.ID) {
		return common_errors.NewValidationError("the task to retry is not a task of this template")
	}
	if err != nil {
		return err
	}

	hosts, err := p.store.GetAnsibleTaskFailedHosts(task.ProjectID, source.ID)
	if err != nil {
		return err
	}
	if len(hosts) == 0 {
		return common_errors.NewValidationError("the task to retry has no failed hosts")
	}
	return nil
}
