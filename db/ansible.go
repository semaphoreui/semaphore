package db

import (
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

type AnsibleTaskHost struct {
	ID          int       `json:"id" db:"id"`
	TaskID      int       `json:"task_id" db:"task_id"`
	ProjectID   int       `json:"project_id" db:"project_id"`
	Host        string    `json:"host" db:"host"`
	Changed     int       `json:"changed" db:"changed"`
	Failed      int       `json:"failed" db:"failed"`
	Ignored     int       `json:"ignored" db:"ignored"`
	Ok          int       `json:"ok" db:"ok"`
	Rescued     int       `json:"rescued" db:"rescued"`
	Skipped     int       `json:"skipped" db:"skipped"`
	Unreachable int       `json:"unreachable" db:"unreachable"`
	Created     time.Time `db:"created" json:"created"`
}

type AnsibleTaskError struct {
	ID        int       `json:"id" db:"id"`
	TaskID    int       `json:"task_id" db:"task_id"`
	ProjectID int       `json:"project_id" db:"project_id"`
	Host      string    `json:"host" db:"host"`
	Task      string    `json:"task" db:"task"`
	Error     string    `json:"error" db:"error"`
	Created   time.Time `db:"created" json:"created"`
}

// AnsibleRunFilter is the part of the inventory and of the playbook a task runs on.
type AnsibleRunFilter struct {
	Limit    []string
	Tags     []string
	SkipTags []string
}

// RunFilter gives what a task of the template runs on: the task's own choice where the template allows one.
func (p AnsibleTemplateParams) RunFilter(task AnsibleTaskParams) AnsibleRunFilter {
	filter := AnsibleRunFilter{Limit: p.Limit, Tags: p.Tags, SkipTags: p.SkipTags}
	if p.AllowOverrideLimit && task.Limit != nil {
		filter.Limit = task.Limit
	}
	if p.AllowOverrideTags && task.Tags != nil {
		filter.Tags = task.Tags
	}
	if p.AllowOverrideSkipTags && task.SkipTags != nil {
		filter.SkipTags = task.SkipTags
	}
	return filter
}

// CheckDryRun refuses a dry run the template does not allow. Dropping --check instead would turn a
// run that must change nothing into a real one.
func (p AnsibleTemplateParams) CheckDryRun(task AnsibleTaskParams) error {
	if p.HideDryRun && task.DryRun {
		return common_errors.NewValidationError(
			"the template does not allow Dry Run; the task is refused, because without it the playbook would change the hosts")
	}
	return nil
}

// CheckDryRun is AnsibleTemplateParams.CheckDryRun for a task of the template. It passes a task of
// any app but Ansible.
func (tpl *Template) CheckDryRun(task Task) error {
	if tpl.App != AppAnsible {
		return nil
	}
	var tplParams AnsibleTemplateParams
	if err := tpl.FillParams(&tplParams); err != nil {
		return err
	}
	var params AnsibleTaskParams
	if err := task.ExtractParams(&params); err != nil {
		return err
	}
	return tplParams.CheckDryRun(params)
}

// ansibleLimitArgMax is half of what one argument of a command holds on Linux.
const ansibleLimitArgMax = 64 << 10

// LimitFile gives the content of the file Ansible reads the limit from when the limit is too long for an argument.
func (f AnsibleRunFilter) LimitFile() ([]byte, bool) {
	limit := strings.Join(f.Limit, ",")
	if len(limit) <= ansibleLimitArgMax {
		return nil, false
	}
	// Ansible splits an argument on commas and reads a file line as one pattern
	return []byte(strings.ReplaceAll(limit, ",", "\n") + "\n"), true
}
