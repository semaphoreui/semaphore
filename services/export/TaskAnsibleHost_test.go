package export

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportKeepsTaskHostResults(t *testing.T) {
	src := sql.InitConfigCreateTestStore()
	proj, err := src.CreateProject(db.Project{Name: "P"})
	require.NoError(t, err)
	key, err := src.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "none", Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := src.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "Repo", GitURL: "git@example.com:test/test", GitBranch: "master"})
	require.NoError(t, err)
	tpl, err := src.CreateTemplate(db.Template{ProjectID: proj.ID, RepositoryID: repo.ID, Name: "Tpl", Playbook: "test.yml"})
	require.NoError(t, err)
	task, err := src.CreateTask(db.Task{ProjectID: proj.ID, TemplateID: tpl.ID}, 0)
	require.NoError(t, err)
	require.NoError(t, src.ReplaceAnsibleTaskHosts(proj.ID, task.ID, []db.AnsibleTaskHost{
		{ProjectID: proj.ID, TaskID: task.ID, Host: "web1", Ok: 2},
		{ProjectID: proj.ID, TaskID: task.ID, Host: "web2", Failed: 1, Unreachable: 1},
	}, nil))

	dst := sql.InitConfigCreateTestStore()
	chain := InitProjectExporters(NewKeyMapper(), true, false)
	require.NoError(t, chain.Load(src))
	require.NoError(t, chain.Restore(dst, 10))

	projects, err := dst.GetAllProjects()
	require.NoError(t, err)
	require.Len(t, projects, 1)
	tasks, err := dst.GetProjectTasks(projects[0].ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	hosts, err := dst.GetAnsibleTaskHosts(projects[0].ID, tasks[0].ID)
	require.NoError(t, err)
	require.Len(t, hosts, 2)
	byName := map[string]db.AnsibleTaskHost{}
	for _, h := range hosts {
		byName[h.Host] = h
	}
	assert.Equal(t, 2, byName["web1"].Ok)
	assert.Equal(t, 1, byName["web2"].Failed)
	assert.Equal(t, 1, byName["web2"].Unreachable)
}
