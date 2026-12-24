package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A template saved with a variable group which was deleted in the meantime is
// refused before anything is written: the template keeps its old fields and
// variable groups, and a refused create leaves no template behind.
func TestTemplateWithDeletedEnvironmentIsNotSaved(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)

	kept, err := store.CreateEnvironment(db.Environment{
		ProjectID: projectID,
		Name:      "web-vars",
		JSON:      "{}",
	})
	require.NoError(t, err)

	env, err := store.CreateEnvironment(db.Environment{
		ProjectID: projectID,
		Name:      "shared-vars",
		JSON:      "{}",
	})
	require.NoError(t, err)

	tmpl, err := store.CreateTemplate(db.Template{
		ProjectID:      projectID,
		RepositoryID:   repositoryID,
		Name:           "Deploy web",
		Playbook:       "site.yml",
		EnvironmentIDs: []int{kept.ID, env.ID},
	})
	require.NoError(t, err)

	require.NoError(t, store.DeleteEnvironment(projectID, env.ID))

	tmpl.Name = "Deploy web v2"
	tmpl.EnvironmentIDs = []int{env.ID, kept.ID}
	err = store.UpdateTemplate(tmpl)
	assert.ErrorContains(t, err, "variable group")

	loaded, err := store.GetTemplate(projectID, tmpl.ID)
	require.NoError(t, err)
	assert.Equal(t, "Deploy web", loaded.Name)
	assert.Equal(t, []int{kept.ID}, loaded.EnvironmentIDs)

	_, err = store.CreateTemplate(db.Template{
		ProjectID:      projectID,
		RepositoryID:   repositoryID,
		Name:           "Deploy api",
		Playbook:       "site.yml",
		EnvironmentIDs: []int{env.ID},
	})
	assert.ErrorContains(t, err, "variable group")

	templates, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	assert.Len(t, templates, 1)
}
