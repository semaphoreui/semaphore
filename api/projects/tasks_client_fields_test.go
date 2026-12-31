package projects

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A client may not bind its task to a workflow run, pre-fill outputs or pick
// a runner: those fields are set by the engine, the task's own run and the
// pool. Everything else of the request survives.
func TestSanitizeClientTask(t *testing.T) {
	runID, nodeID, runnerID := 7, 3, 2
	outputs := `{"values":{"image_tag":"evil"}}`
	branch := "main"

	got := sanitizeClientTask(db.Task{
		TemplateID:     5,
		Environment:    `{"image_tag":"1.0"}`,
		GitBranch:      &branch,
		Message:        "hello",
		WorkflowRunID:  &runID,
		WorkflowNodeID: &nodeID,
		Artifacts:      &outputs,
		RunnerID:       &runnerID,
	})

	assert.Nil(t, got.WorkflowRunID)
	assert.Nil(t, got.WorkflowNodeID)
	assert.Nil(t, got.Artifacts)
	assert.Nil(t, got.RunnerID)
	assert.Equal(t, 5, got.TemplateID)
	assert.Equal(t, `{"image_tag":"1.0"}`, got.Environment)
	assert.Equal(t, &branch, got.GitBranch)
	assert.Equal(t, "hello", got.Message)
}

// Without the refusal the playbook would run without --check and change the hosts.
func TestAddTask_DryRunTheTemplateHidesIsRefused(t *testing.T) {
	f := newTaskControlFixture(t)
	tpl, err := f.store.CreateTemplate(db.Template{
		Name: "play", App: db.AppAnsible, Playbook: "site.yml",
		ProjectID: f.project.ID, RepositoryID: f.template.RepositoryID, InventoryID: f.template.InventoryID,
		TaskParams: db.MapStringAnyField{"hide_dry_run": true},
	})
	require.NoError(t, err)
	admin, err := f.store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "admin", Name: "admin", Email: "admin@example.com", Admin: true}})
	require.NoError(t, err)
	r, _ := f.request("", admin, db.Task{ProjectID: f.project.ID, TemplateID: tpl.ID, Params: db.MapStringAnyField{"dry_run": true}})
	w := httptest.NewRecorder()

	NewTaskController(f.store, nil).AddTask(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
	assert.Contains(t, w.Body.String(), "does not allow Dry Run")
	tasks, err := f.store.GetTemplateTasks(f.project.ID, tpl.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	assert.Empty(t, tasks, "a refused task is not stored")
}
