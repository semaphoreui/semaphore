package export

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecutionEnvironmentExport(t *testing.T) {
	src := sql.InitConfigCreateTestStore()
	proj, err := src.CreateProject(db.Project{Name: "P"})
	require.NoError(t, err)
	key, err := src.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "registry", Type: db.AccessKeyLoginPassword})
	require.NoError(t, err)
	repo, err := src.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "infra", GitURL: "git@example.com:infra", GitBranch: "main"})
	require.NoError(t, err)
	// The IDs must differ on the other side.
	gone, err := src.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: proj.ID, Name: "gone", Image: "alpine"})
	require.NoError(t, err)
	env, err := src.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: proj.ID, Name: "ansible", Image: "ghcr.io/acme/ansible:1", RegistryKeyID: &key.ID})
	require.NoError(t, err)
	tpl, err := src.CreateTemplate(db.Template{ProjectID: proj.ID, RepositoryID: repo.ID, Name: "deploy", Playbook: "site.yml", ExecutionEnvironmentID: &env.ID})
	require.NoError(t, err)
	require.NoError(t, src.SetDefaultExecutionEnvironment(proj.ID, &env.ID))
	for _, e := range []db.ExecutionEnvironment{gone, env} {
		task := db.Task{ProjectID: proj.ID, TemplateID: tpl.ID}
		task.SetExecutionEnvironment(&e)
		_, err = src.CreateTask(task, 0)
		require.NoError(t, err)
	}
	require.NoError(t, src.DeleteExecutionEnvironment(proj.ID, gone.ID))

	dst := sql.InitConfigCreateTestStore()
	chain := InitProjectExporters(NewKeyMapper(), false, false)
	require.NoError(t, chain.Load(src))
	require.NoError(t, chain.Restore(dst, 10))

	projects, err := dst.GetAllProjects()
	require.NoError(t, err)
	require.Len(t, projects, 1)
	envs, err := dst.GetExecutionEnvironments(projects[0].ID)
	require.NoError(t, err)
	require.Len(t, envs, 1)
	assert.Equal(t, "ghcr.io/acme/ansible:1", envs[0].Image)
	assert.NotNil(t, envs[0].RegistryKeyID)
	assert.True(t, envs[0].ProjectDefault)

	templates, err := dst.GetTemplates(projects[0].ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	assert.Equal(t, envs[0].ID, *templates[0].ExecutionEnvironmentID)

	history, err := dst.GetTemplateTasks(projects[0].ID, templates[0].ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, history, 2)
	for _, task := range history {
		if *task.ExecutionEnvironmentName == "gone" {
			assert.Nil(t, task.ExecutionEnvironmentID)
			assert.Equal(t, "alpine", *task.ExecutionEnvironmentImage)
		} else {
			assert.Equal(t, envs[0].ID, *task.ExecutionEnvironmentID)
		}
	}
}
