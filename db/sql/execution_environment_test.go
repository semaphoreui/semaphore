package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newRegistryKey(t *testing.T, store *SqlDb, projectID int, keyType db.AccessKeyType) db.AccessKey {
	t.Helper()
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &projectID, Name: "registry " + string(keyType), Type: keyType})
	require.NoError(t, err)
	return key
}

func newTestExecutionEnvironment(t *testing.T, store *SqlDb, projectID int, name string) db.ExecutionEnvironment {
	t.Helper()
	env, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: projectID, Name: name, Image: "alpine:3"})
	require.NoError(t, err)
	return env
}

func TestExecutionEnvironment_RoundTrip(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, _ := newTemplateTestProject(t, store)
	key := newRegistryKey(t, store, projectID, db.AccessKeyLoginPassword)
	always := db.PullPolicyAlways

	env, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{
		ProjectID: projectID, Name: " ansible ", Description: "d", Image: " ghcr.io/acme/ansible:3 ", PullPolicy: &always, RegistryKeyID: &key.ID,
	})
	require.NoError(t, err)
	second := newTestExecutionEnvironment(t, store, projectID, "Alpine")

	loaded, err := store.GetExecutionEnvironment(projectID, env.ID)
	require.NoError(t, err)
	assert.Equal(t, env, loaded)
	assert.Equal(t, "ansible", loaded.Name)
	assert.Equal(t, "ghcr.io/acme/ansible:3", loaded.Image)

	loaded.Image = "ghcr.io/acme/ansible:4"
	loaded.PullPolicy = nil
	loaded.RegistryKeyID = nil
	require.NoError(t, store.UpdateExecutionEnvironment(loaded))
	updated, err := store.GetExecutionEnvironment(projectID, env.ID)
	require.NoError(t, err)
	assert.Equal(t, loaded, updated)

	all, err := store.GetExecutionEnvironments(projectID)
	require.NoError(t, err)
	assert.Len(t, all, 2)

	require.NoError(t, store.DeleteExecutionEnvironment(projectID, second.ID))
	_, err = store.GetExecutionEnvironment(projectID, second.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	assert.ErrorIs(t, store.UpdateExecutionEnvironment(second), db.ErrNotFound)
}

func TestExecutionEnvironment_Rejections(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, _ := newTemplateTestProject(t, store)
	other, err := store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)
	newTestExecutionEnvironment(t, store, projectID, "ansible")
	foreignKey := newRegistryKey(t, store, other.ID, db.AccessKeyLoginPassword)
	sshKey := newRegistryKey(t, store, projectID, db.AccessKeySSH)
	variable, err := store.CreateAccessKey(db.AccessKey{ProjectID: &projectID, Name: "v", Type: db.AccessKeyLoginPassword, Owner: db.AccessKeyVariable})
	require.NoError(t, err)

	tests := []struct {
		name string
		env  db.ExecutionEnvironment
		want string
	}{
		{"a taken name, whatever its case", db.ExecutionEnvironment{Name: "ANSIBLE", Image: "alpine"}, "already exists"},
		{"an invalid image", db.ExecutionEnvironment{Name: "b", Image: "A B"}, "container image reference"},
		{"a key of another project", db.ExecutionEnvironment{Name: "b", Image: "alpine", RegistryKeyID: &foreignKey.ID}, "not found in the project"},
		{"a key of another type", db.ExecutionEnvironment{Name: "b", Image: "alpine", RegistryKeyID: &sshKey.ID}, "login with password"},
		{"a secret that is not in the Key Store", db.ExecutionEnvironment{Name: "b", Image: "alpine", RegistryKeyID: &variable.ID}, "not found in the project"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.env.ProjectID = projectID
			_, err := store.CreateExecutionEnvironment(tt.env)
			assert.ErrorContains(t, err, tt.want)
		})
	}

	_, err = store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: other.ID, Name: "ansible", Image: "alpine"})
	assert.NoError(t, err, "another project may use the name")
}

func TestExecutionEnvironment_InUseIsNotDeleted(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	env := newTestExecutionEnvironment(t, store, projectID, "ansible")
	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "deploy", Playbook: "site.yml", ExecutionEnvironmentID: &env.ID})
	require.NoError(t, err)

	refs, err := store.GetExecutionEnvironmentRefs(projectID, env.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: tpl.ID, Name: "deploy"}}, refs.Templates)
	assert.Empty(t, refs.Projects)
	assert.ErrorContains(t, store.DeleteExecutionEnvironment(projectID, env.ID), "in use")

	require.NoError(t, store.DeleteTemplate(projectID, tpl.ID))
	require.NoError(t, store.SetDefaultExecutionEnvironment(projectID, &env.ID))
	refs, err = store.GetExecutionEnvironmentRefs(projectID, env.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: projectID, Name: "proj"}}, refs.Projects)
	assert.ErrorContains(t, store.DeleteExecutionEnvironment(projectID, env.ID), "in use")

	loaded, err := store.GetExecutionEnvironment(projectID, env.ID)
	require.NoError(t, err)
	assert.True(t, loaded.ProjectDefault)

	require.NoError(t, store.SetDefaultExecutionEnvironment(projectID, nil))
	assert.NoError(t, store.DeleteExecutionEnvironment(projectID, env.ID))
}

func TestExecutionEnvironment_StaysInItsProject(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	other, err := store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)
	foreign := newTestExecutionEnvironment(t, store, other.ID, "ansible")

	_, err = store.GetExecutionEnvironment(projectID, foreign.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)

	tpl := db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "deploy", Playbook: "site.yml"}
	tpl.ExecutionEnvironmentID = &foreign.ID
	_, err = store.CreateTemplate(tpl)
	assert.ErrorContains(t, err, "not found in the project")

	tpl.ExecutionEnvironmentID = nil
	tpl, err = store.CreateTemplate(tpl)
	require.NoError(t, err)
	tpl.ExecutionEnvironmentID = &foreign.ID
	assert.ErrorContains(t, store.UpdateTemplate(tpl), "not found in the project")

	assert.ErrorContains(t, store.SetDefaultExecutionEnvironment(projectID, &foreign.ID), "not found in the project")
	assert.ErrorContains(t, store.UpdateProject(db.Project{ID: projectID, Name: "proj", DefaultExecutionEnvironmentID: &foreign.ID}), "not found in the project")
}

func TestTemplateExecutionEnvironment_RoundTrip(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	env := newTestExecutionEnvironment(t, store, projectID, "ansible")

	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "deploy", Playbook: "site.yml", ExecutionEnvironmentID: &env.ID})
	require.NoError(t, err)
	listed, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, &env.ID, listed[0].ExecutionEnvironmentID)

	tpl.ExecutionEnvironmentDisabled = true
	assert.ErrorContains(t, store.UpdateTemplate(tpl), "can not be combined")
	tpl.ExecutionEnvironmentID = nil
	require.NoError(t, store.UpdateTemplate(tpl))

	loaded, err := store.GetTemplate(projectID, tpl.ID)
	require.NoError(t, err)
	assert.Nil(t, loaded.ExecutionEnvironmentID)
	assert.True(t, loaded.ExecutionEnvironmentDisabled)
}

func TestTaskExecutionEnvironment_OutlivesTheEnvironment(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	env := newTestExecutionEnvironment(t, store, projectID, "ansible")
	tpl, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "deploy", Playbook: "site.yml"})
	require.NoError(t, err)
	task := db.Task{ProjectID: projectID, TemplateID: tpl.ID, Created: tz.Now()}
	task.SetExecutionEnvironment(&env)
	task, err = store.CreateTask(task, 0)
	require.NoError(t, err)

	require.NoError(t, store.DeleteExecutionEnvironment(projectID, env.ID))

	stored, err := store.GetTask(projectID, task.ID)
	require.NoError(t, err)
	assert.Equal(t, "ansible", *stored.ExecutionEnvironmentName)
	assert.Equal(t, "alpine:3", *stored.ExecutionEnvironmentImage)
}

func TestRegistryKeyOfAnExecutionEnvironment(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, _ := newTemplateTestProject(t, store)
	key := newRegistryKey(t, store, projectID, db.AccessKeyLoginPassword)
	env, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: projectID, Name: "ansible", Image: "alpine", RegistryKeyID: &key.ID})
	require.NoError(t, err)

	refs, err := store.GetAccessKeyRefs(projectID, key.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: env.ID, Name: "ansible"}}, refs.ExecutionEnvironments)

	assert.Error(t, store.DeleteAccessKey(projectID, key.ID))
	key.Type = db.AccessKeySSH
	key.OverrideSecret = true
	assert.ErrorContains(t, store.UpdateAccessKey(key), "ansible")
}

func TestDeleteProject_WithExecutionEnvironments(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	key := newRegistryKey(t, store, projectID, db.AccessKeyLoginPassword)
	env, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{ProjectID: projectID, Name: "ansible", Image: "alpine", RegistryKeyID: &key.ID})
	require.NoError(t, err)
	_, err = store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "deploy", Playbook: "site.yml", ExecutionEnvironmentID: &env.ID})
	require.NoError(t, err)
	require.NoError(t, store.SetDefaultExecutionEnvironment(projectID, &env.ID))

	require.NoError(t, store.DeleteProject(projectID))

	left, err := store.Sql().SelectInt("select count(*) from project__execution_environment")
	require.NoError(t, err)
	assert.Zero(t, left)
}

func TestTouchRunner_KeepsTheReportedExecutor(t *testing.T) {
	store := InitConfigCreateTestStore()
	runner, err := store.CreateRunner(db.Runner{Name: "r", Active: true})
	require.NoError(t, err)

	runner.Executor = new("docker")
	require.NoError(t, store.TouchRunner(runner))
	loaded, err := store.GetGlobalRunner(runner.ID)
	require.NoError(t, err)
	assert.Equal(t, "docker", *loaded.Executor)

	runner.Executor = nil
	require.NoError(t, store.TouchRunner(runner))
	loaded, err = store.GetGlobalRunner(runner.ID)
	require.NoError(t, err)
	assert.Nil(t, loaded.Executor)
}
