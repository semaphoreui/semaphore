package export

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The copy gives the secrets new IDs, so an agent template has to follow its
// API key.
func TestCopyKeepsTheAPIKeyOfAnAgentTemplate(t *testing.T) {
	config := util.Config
	t.Cleanup(func() { util.Config = config })
	apps := map[string]util.App{string(db.AppClaude): {Active: true}}

	src := sql.InitConfigCreateTestStore()
	util.Config.Apps = apps
	secret := "encrypted"

	// A project of its own shifts the IDs in the source.
	shift, err := src.CreateProject(db.Project{Name: "shift"})
	require.NoError(t, err)
	gone, err := src.CreateAccessKey(db.AccessKey{ProjectID: &shift.ID, Name: "gone", Type: db.AccessKeyNone})
	require.NoError(t, err)
	proj, err := src.CreateProject(db.Project{Name: "P"})
	require.NoError(t, err)
	none, err := src.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "none", Type: db.AccessKeyNone})
	require.NoError(t, err)
	key, err := src.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "llm key", Type: db.AccessKeyString, Secret: &secret})
	require.NoError(t, err)
	repo, err := src.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: none.ID, Name: "Repo", GitURL: "git@example.com:t/t", GitBranch: "master"})
	require.NoError(t, err)
	_, err = src.CreateTemplate(db.Template{
		Name: "agent", App: db.AppClaude, ProjectID: proj.ID, RepositoryID: repo.ID,
		TaskParams: db.MapStringAnyField{"prompt": "hi"}, HarnessKeyID: &key.ID,
	})
	require.NoError(t, err)
	require.NoError(t, src.DeleteAccessKey(shift.ID, gone.ID))
	require.NoError(t, src.DeleteProject(shift.ID))

	dst := sql.InitConfigCreateTestStore()
	util.Config.Apps = apps
	chain := InitProjectExporters(NewKeyMapper(), true, false)
	require.NoError(t, chain.Load(src))
	require.NoError(t, chain.Restore(dst, 10))

	projects, err := dst.GetAllProjects()
	require.NoError(t, err)
	require.Len(t, projects, 1)
	templates, err := dst.GetTemplates(projects[0].ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	require.NotNil(t, templates[0].HarnessKeyID)
	assert.NotEqual(t, key.ID, *templates[0].HarnessKeyID)

	copied, err := dst.GetAccessKey(projects[0].ID, *templates[0].HarnessKeyID)
	require.NoError(t, err)
	assert.Equal(t, "llm key", copied.Name)
	assert.Equal(t, &secret, copied.Secret)
}
