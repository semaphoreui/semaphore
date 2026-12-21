package tasks

import (
	"context"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newRetryFixture gives a pool with an Ansible template whose task failed on web-02 and could not reach web-03.
func newRetryFixture(t *testing.T) (taskRunnerRunFixture, db.Task) {
	t.Helper()
	fixture := newTaskRunnerRunFixture(t)
	fixture.pool.register = make(chan *TaskRunner, 1)
	fixture.template.App = db.AppAnsible
	require.NoError(t, fixture.store.UpdateTemplate(fixture.template))
	source, err := fixture.store.CreateTask(db.Task{ProjectID: fixture.template.ProjectID, TemplateID: fixture.template.ID}, 0)
	require.NoError(t, err)
	require.NoError(t, fixture.store.ReplaceAnsibleTaskHosts(source.ProjectID, source.ID, []db.AnsibleTaskHost{
		{ProjectID: source.ProjectID, TaskID: source.ID, Host: "web-01", Ok: 1},
		{ProjectID: source.ProjectID, TaskID: source.ID, Host: "web-02", Failed: 1},
		{ProjectID: source.ProjectID, TaskID: source.ID, Host: "web-03", Unreachable: 1},
	}, nil))
	return fixture, source
}

func TestAddTaskFrom_AcceptsARetryOfFailedHosts(t *testing.T) {
	fixture, source := newRetryFixture(t)
	task := db.Task{TemplateID: fixture.template.ID, Params: db.MapStringAnyField{"retry_failed_task_id": source.ID}}

	created, err := fixture.pool.AddTaskFrom(context.Background(), audit.TriggerAPI, task, nil, "", fixture.template.ProjectID, false)

	require.NoError(t, err)
	assert.EqualValues(t, source.ID, created.Params["retry_failed_task_id"])
}

func TestAddTaskFrom_RefusesARetryItCannotRun(t *testing.T) {
	fixture, source := newRetryFixture(t)
	projectID := fixture.template.ProjectID
	clean, err := fixture.store.CreateTask(db.Task{ProjectID: projectID, TemplateID: fixture.template.ID}, 0)
	require.NoError(t, err)
	require.NoError(t, fixture.store.ReplaceAnsibleTaskHosts(projectID, clean.ID, []db.AnsibleTaskHost{{ProjectID: projectID, TaskID: clean.ID, Host: "web-01", Ok: 1}}, nil))
	other := fixture.template
	other.ID = 0
	other.Name = "Other"
	other, err = fixture.store.CreateTemplate(other)
	require.NoError(t, err)
	shell := fixture.template
	shell.ID = 0
	shell.Name = "Shell"
	shell.App = db.AppBash
	shell, err = fixture.store.CreateTemplate(shell)
	require.NoError(t, err)

	tests := []struct {
		name       string
		templateID int
		projectID  int
		retryOf    int
		message    string
	}{
		{"task without failed hosts", fixture.template.ID, projectID, clean.ID, "the task to retry has no failed hosts"},
		{"task of another template", other.ID, projectID, source.ID, "the task to retry is not a task of this template"},
		{"task that does not exist", fixture.template.ID, projectID, 9999, "the task to retry is not a task of this template"},
		{"template that is not Ansible", shell.ID, projectID, source.ID, "only an Ansible task can be retried on its failed hosts"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			task := db.Task{TemplateID: tt.templateID, Params: db.MapStringAnyField{"retry_failed_task_id": tt.retryOf}}

			_, err := fixture.pool.AddTaskFrom(context.Background(), audit.TriggerAPI, task, nil, "", tt.projectID, false)

			var validation *common_errors.ValidationError
			require.ErrorAs(t, err, &validation)
			assert.Equal(t, tt.message, validation.Message)
		})
	}
}
