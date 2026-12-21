package db

import (
	"strings"
	"time"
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
