package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newTemplateTestProject creates the project + repository a template needs to
// satisfy its foreign keys, and returns the repository id to attach templates to.
func newTemplateTestProject(t *testing.T, store *SqlDb) (projectID int, repositoryID int) {
	t.Helper()

	project, err := store.CreateProject(db.Project{Name: "proj"})
	require.NoError(t, err)

	key, err := store.CreateAccessKey(db.AccessKey{
		ProjectID: &project.ID,
		Type:      db.AccessKeyNone,
	})
	require.NoError(t, err)

	repo, err := store.CreateRepository(db.Repository{
		ProjectID: project.ID,
		Name:      "repo",
		GitURL:    "https://example.com/repo.git",
		GitBranch: "main",
		SSHKeyID:  key.ID,
	})
	require.NoError(t, err)

	return project.ID, repo.ID
}

func TestCreateTemplateReturnsPersistedVaultIDs(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)

	script := "vault-client.py"
	created, err := store.CreateTemplate(db.Template{
		ProjectID:    projectID,
		RepositoryID: repositoryID,
		Name:         "with-vault",
		Playbook:     "site.yml",
		Vaults: []db.TemplateVault{
			{
				Type:   db.TemplateVaultScript,
				Script: &script,
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, created.Vaults, 1)
	assert.NotZero(t, created.Vaults[0].ID)
	assert.Equal(t, projectID, created.Vaults[0].ProjectID)
	assert.Equal(t, created.ID, created.Vaults[0].TemplateID)
}

// TestTemplateExecutorImageRoundTrip checks project__template.executor_image is
// written, read back, updated and cleared through the store.
func TestTemplateExecutorImageRoundTrip(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)

	image := "my-registry/job:1.2"
	created, err := store.CreateTemplate(db.Template{
		ProjectID:     projectID,
		RepositoryID:  repositoryID,
		Name:          "with-image",
		Playbook:      "site.yml",
		ExecutorImage: &image,
	})
	require.NoError(t, err)

	loaded, err := store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, image, *loaded.ExecutorImage)

	// getTemplates() builds its own column list, so it needs asserting separately.
	listed, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, image, *listed[0].ExecutorImage)

	newImage := "my-registry/job:2.0"
	loaded.ExecutorImage = &newImage
	require.NoError(t, store.UpdateTemplate(loaded))

	loaded, err = store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, newImage, *loaded.NormalizedExecutorImage())

	// Clearing the field in the WebUI sends "", which must be stored as NULL.
	blank := ""
	loaded.ExecutorImage = &blank
	require.NoError(t, store.UpdateTemplate(loaded))

	loaded, err = store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.Nil(t, loaded.NormalizedExecutorImage())
	assert.Empty(t, loaded.ExecutorImage)
}

// TestTemplateWithoutExecutorImage guards the common case: a template that does
// not override the image reads back as nil rather than failing to scan NULL.
func TestTemplateWithoutExecutorImage(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)

	created, err := store.CreateTemplate(db.Template{
		ProjectID:    projectID,
		RepositoryID: repositoryID,
		Name:         "no-image",
		Playbook:     "site.yml",
	})
	require.NoError(t, err)

	loaded, err := store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.Nil(t, loaded.ExecutorImage)
}

// TestTemplateNameUniqueness covers the check which lets a template be referred
// to by name: a name may be reused across projects, but not inside one.
func TestTemplateNameUniqueness(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)

	newTemplate := func(name string) db.Template {
		return db.Template{
			ProjectID:    projectID,
			RepositoryID: repositoryID,
			Name:         name,
			Playbook:     "site.yml",
		}
	}

	build, err := store.CreateTemplate(newTemplate("Build website"))
	require.NoError(t, err)

	t.Run("a duplicate name is rejected", func(t *testing.T) {
		_, err := store.CreateTemplate(newTemplate("Build website"))

		require.Error(t, err)
		assert.ErrorContains(t, err, "already exists")
	})

	t.Run("a free name is accepted", func(t *testing.T) {
		_, err := store.CreateTemplate(newTemplate("Deploy website"))

		assert.NoError(t, err)
	})

	t.Run("the same name in another project is accepted", func(t *testing.T) {
		otherProjectID, otherRepositoryID := newTemplateTestProject(t, store)

		_, err := store.CreateTemplate(db.Template{
			ProjectID:    otherProjectID,
			RepositoryID: otherRepositoryID,
			Name:         "Build website",
			Playbook:     "site.yml",
		})

		assert.NoError(t, err)
	})

	t.Run("a template keeps its own name on update", func(t *testing.T) {
		description := "edited"
		build.Description = &description

		assert.NoError(t, store.UpdateTemplate(build))
	})

	t.Run("renaming onto another template is rejected", func(t *testing.T) {
		renamed := build
		renamed.Name = "Deploy website"

		err := store.UpdateTemplate(renamed)

		require.Error(t, err)
		assert.ErrorContains(t, err, "already exists")
	})
}

// TestTemplate_WorkingDirectoryRoundTrip checks
// project__template.working_directory is written, read back, updated, and
// cleared through the store.
func TestTemplate_WorkingDirectoryRoundTrip(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)

	inventory, err := store.CreateInventory(db.Inventory{
		ProjectID: projectID,
		Name:      "inventory",
		Type:      db.InventoryStatic,
	})
	require.NoError(t, err)

	wd := "deploy/ansible"
	created, err := store.CreateTemplate(db.Template{
		ProjectID:        projectID,
		InventoryID:      &inventory.ID,
		RepositoryID:     repositoryID,
		Name:             "with-working-directory",
		Playbook:         "site.yml",
		WorkingDirectory: &wd,
		App:              db.AppAnsible,
	})
	require.NoError(t, err)

	loaded, err := store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	require.NotNil(t, loaded.WorkingDirectory)
	assert.Equal(t, "deploy/ansible", *loaded.WorkingDirectory)

	listed, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, listed, 1)
	require.NotNil(t, listed[0].WorkingDirectory)
	assert.Equal(t, "deploy/ansible", *listed[0].WorkingDirectory)

	*loaded.WorkingDirectory = "deploy/production"
	require.NoError(t, store.UpdateTemplate(loaded))

	loaded, err = store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	require.NotNil(t, loaded.WorkingDirectory)
	assert.Equal(t, "deploy/production", *loaded.WorkingDirectory)

	loaded.WorkingDirectory = nil
	require.NoError(t, store.UpdateTemplate(loaded))

	loaded, err = store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.Nil(t, loaded.WorkingDirectory)
}

// TestTemplateSuppressAlertsRoundTrip checks both suppress_*_alerts flags are
// written, returned by GetTemplate and GetTemplates (own column list), and
// updated independently.
func TestTemplateSuppressAlertsRoundTrip(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)

	created, err := store.CreateTemplate(db.Template{
		ProjectID:             projectID,
		RepositoryID:          repositoryID,
		Name:                  "suppress-alerts",
		Playbook:              "site.yml",
		SuppressSuccessAlerts: true,
		SuppressErrorAlerts:   true,
	})
	require.NoError(t, err)
	assert.True(t, created.SuppressSuccessAlerts)
	assert.True(t, created.SuppressErrorAlerts)

	loaded, err := store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.True(t, loaded.SuppressSuccessAlerts)
	assert.True(t, loaded.SuppressErrorAlerts)

	listed, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.True(t, listed[0].SuppressSuccessAlerts)
	assert.True(t, listed[0].SuppressErrorAlerts)

	loaded.SuppressErrorAlerts = false
	require.NoError(t, store.UpdateTemplate(loaded))

	loaded, err = store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.True(t, loaded.SuppressSuccessAlerts)
	assert.False(t, loaded.SuppressErrorAlerts)
}

func TestTemplateOutputsRoundTrip(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	created, err := store.CreateTemplate(db.Template{
		ProjectID: projectID, RepositoryID: repositoryID,
		Name: "producer", Playbook: "produce.sh", Outputs: db.StringArrayField{"version", "image-tag"},
	})
	require.NoError(t, err)
	list, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, created.Outputs, list[0].Outputs)

	for _, names := range []db.StringArrayField{{"version"}, nil} {
		created.Outputs = names
		require.NoError(t, store.UpdateTemplate(created))
		got, err := store.GetTemplate(projectID, created.ID)
		require.NoError(t, err)
		assert.Equal(t, names, got.Outputs)
	}
}

func TestTemplateOutputsMigration(t *testing.T) {
	store := InitConfigCreateTestStoreAt(new("2.21.20"))
	projectID, repositoryID := newTemplateTestProject(t, store)
	created, err := store.CreateTemplate(db.Template{
		ProjectID: projectID, RepositoryID: repositoryID,
		Name: "producer", Playbook: "produce.sh", Outputs: db.StringArrayField{"image_tag"},
	})
	require.NoError(t, err)

	require.NoError(t, db.Rollback(store, "2.21.19"))
	columns, err := store.Sql().SelectInt("select count(*) from pragma_table_info('project__template') where name='outputs'")
	require.NoError(t, err)
	assert.Zero(t, columns)

	require.NoError(t, db.Migrate(store, new("2.21.20")))
	loaded, err := store.GetTemplate(projectID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.Name, loaded.Name)
	assert.Empty(t, loaded.Outputs)
	assert.False(t, loaded.CapturesOutputs(db.Task{}))
	assert.True(t, loaded.CapturesOutputs(db.Task{WorkflowRunID: new(1)}))
}
