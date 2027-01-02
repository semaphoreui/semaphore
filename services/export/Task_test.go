package export

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportPointsARetryAtTheNewIDOfItsTask(t *testing.T) {
	src := sql.InitConfigCreateTestStore()
	proj, err := src.CreateProject(db.Project{Name: "P"})
	require.NoError(t, err)
	key, err := src.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "none", Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := src.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "Repo", GitURL: "git@example.com:test/test", GitBranch: "master"})
	require.NoError(t, err)
	tpl, err := src.CreateTemplate(db.Template{ProjectID: proj.ID, RepositoryID: repo.ID, Name: "Tpl", Playbook: "test.yml"})
	require.NoError(t, err)
	// A deleted task leaves a gap, so the copy numbers the tasks anew
	gone, err := src.CreateTask(db.Task{ProjectID: proj.ID, TemplateID: tpl.ID}, 0)
	require.NoError(t, err)
	require.NoError(t, src.DeleteTaskWithOutputs(proj.ID, gone.ID))
	source, err := src.CreateTask(db.Task{ProjectID: proj.ID, TemplateID: tpl.ID}, 0)
	require.NoError(t, err)
	_, err = src.CreateTask(db.Task{ProjectID: proj.ID, TemplateID: tpl.ID, Params: db.MapStringAnyField{"retry_failed_task_id": source.ID}}, 0)
	require.NoError(t, err)
	_, err = src.CreateTask(db.Task{ProjectID: proj.ID, TemplateID: tpl.ID, Params: db.MapStringAnyField{"retry_failed_task_id": gone.ID}}, 0)
	require.NoError(t, err)

	dst := sql.InitConfigCreateTestStore()
	chain := InitProjectExporters(NewKeyMapper(), true, false)
	require.NoError(t, chain.Load(src))
	require.NoError(t, chain.Restore(dst, 10))

	projects, err := dst.GetAllProjects()
	require.NoError(t, err)
	require.Len(t, projects, 1)
	tasks, err := dst.GetProjectTasks(projects[0].ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, tasks, 3)
	var params db.AnsibleTaskParams
	require.NoError(t, tasks[1].ExtractParams(&params))
	assert.NotEqual(t, source.ID, tasks[2].ID)
	assert.Equal(t, tasks[2].ID, params.RetryFailedTaskID)
	assert.NotContains(t, tasks[0].Params, "retry_failed_task_id")
}
