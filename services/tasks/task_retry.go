package tasks

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strings"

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

// ApplyRetry narrows the task an executor is about to get to the hosts that failed in the task it retries.
// The list goes as the limit of the task, in copies, so every executor reads it and the stored task stays small.
func (p *TaskPool) ApplyRetry(task *db.Task, tpl *db.Template) error {
	if tpl.App != db.AppAnsible {
		return nil
	}
	var params db.AnsibleTaskParams
	if err := task.ExtractParams(&params); err != nil {
		return err
	}
	if params.RetryFailedTaskID == 0 {
		return nil
	}

	// A node of an older version stores the task without the check made when a task is created
	source, err := p.store.GetTask(task.ProjectID, params.RetryFailedTaskID)
	if err != nil {
		return err
	}
	if source.TemplateID != tpl.ID {
		return fmt.Errorf("task #%d is not a task of this template", source.ID)
	}

	hosts, err := p.store.GetAnsibleTaskFailedHosts(task.ProjectID, source.ID)
	if err != nil {
		return err
	}
	// Without a limit the task would run on every host of the inventory
	if len(hosts) == 0 {
		return fmt.Errorf("the host results of task #%d are gone, run the task without the retry", params.RetryFailedTaskID)
	}
	limit := make([]string, len(hosts))
	for i, h := range hosts {
		limit[i] = h.Host
	}

	task.Params = maps.Clone(task.Params)
	task.Params["limit"] = limit

	// The arguments of the task follow the limit in the command, and Ansible takes the last limit it gets
	var args []string
	if task.Arguments != nil && json.Unmarshal([]byte(*task.Arguments), &args) == nil {
		kept := []string{}
		for i := 0; i < len(args); i++ {
			arg := args[i]
			long, _, _ := strings.Cut(arg, "=")
			// Like Ansible, read "-vl" as "-v -l" only when the letters before the "l" are flags without a value
			short := -1
			if rest := strings.TrimLeft(strings.TrimPrefix(arg, "-"), "vbCDkKJ"); strings.HasPrefix(arg, "-") && strings.HasPrefix(rest, "l") {
				short = len(arg) - len(rest)
			}
			// Like Ansible, do not take the flag that follows for the value
			valueFollows := i+1 < len(args) && !strings.HasPrefix(args[i+1], "-")
			switch {
			case len(long) > len("--li") && strings.HasPrefix("--limit", long):
				if long == arg && valueFollows {
					i++
				}
			case short > 0:
				if short > 1 {
					kept = append(kept, arg[:short])
				}
				if short == len(arg)-1 && valueFollows {
					i++
				}
			default:
				kept = append(kept, arg)
			}
		}
		arguments, err := json.Marshal(kept)
		if err != nil {
			return err
		}
		task.Arguments = new(string)
		*task.Arguments = string(arguments)
	}
	tpl.TaskParams = maps.Clone(tpl.TaskParams)
	if tpl.TaskParams == nil {
		tpl.TaskParams = db.MapStringAnyField{}
	}
	tpl.TaskParams["allow_override_limit"] = true
	return nil
}
