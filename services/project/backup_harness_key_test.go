package project

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	proFactory "github.com/semaphoreui/semaphore/pro/db/factory"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An agent template refers to its API key by the name of the secret; the value
// stays out of the backup like that of every other secret.
func TestBackup_AgentTemplateKeepsItsAPIKey(t *testing.T) {
	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	store := sql.InitConfigCreateTestStore()
	util.Config = &util.ConfigType{TmpPath: "/tmp", Apps: map[string]util.App{string(db.AppClaude): {Active: true}}}

	proj, err := store.CreateProject(db.Project{Name: "agents"})
	require.NoError(t, err)
	none, err := store.CreateAccessKey(db.AccessKey{Name: "none", ProjectID: &proj.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{Name: "repo", ProjectID: proj.ID, GitURL: "git@example.com:r.git", GitBranch: "main", SSHKeyID: none.ID})
	require.NoError(t, err)
	ciphertext := "ciphertext-of-llm-key"
	key, err := store.CreateAccessKey(db.AccessKey{Name: "llm key", ProjectID: &proj.ID, Type: db.AccessKeyString, Secret: &ciphertext})
	require.NoError(t, err)
	_, err = store.CreateTemplate(db.Template{
		Name: "agent", App: db.AppClaude, ProjectID: proj.ID, RepositoryID: repo.ID,
		TaskParams: db.MapStringAnyField{"prompt": "hi"}, HarnessKeyID: &key.ID,
	})
	require.NoError(t, err)

	backup, err := GetBackup(proj.ID, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)
	body, err := backup.Marshal()
	require.NoError(t, err)
	assert.NotContains(t, body, ciphertext)
	assert.NotContains(t, body, "harness_key_id", "an ID means nothing in another project")

	parsed := &BackupFormat{}
	require.NoError(t, parsed.Unmarshal(body))
	require.Len(t, parsed.Templates, 1)
	require.NotNil(t, parsed.Templates[0].HarnessKey)
	assert.Equal(t, "llm key", *parsed.Templates[0].HarnessKey)

	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{
		Username: "test", Name: "Test", Email: "test@example.com", Admin: true,
	}})
	require.NoError(t, err)
	parsed.Meta.Name = "agents restored"
	require.NoError(t, parsed.Verify())
	restored, err := parsed.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	require.NotNil(t, templates[0].HarnessKeyID)
	assert.NotEqual(t, key.ID, *templates[0].HarnessKeyID)
	restoredKey, err := store.GetAccessKey(restored.ID, *templates[0].HarnessKeyID)
	require.NoError(t, err)
	assert.Equal(t, "llm key", restoredKey.Name)

	unknown := "no such key"
	parsed.Templates[0].HarnessKey = &unknown
	assert.ErrorContains(t, parsed.Verify(), "harness_key does not exist in keys[].name")
}
