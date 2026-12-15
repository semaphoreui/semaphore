package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createTestWorkspaceTemplate adds a template to a project; the name keeps
// several of them apart. The store does not look at the app of a template, and
// bash is the one that needs no configuration.
func createTestWorkspaceTemplate(t *testing.T, store *SqlDb, projectID int, name string) int {
	t.Helper()
	key, err := store.CreateAccessKey(db.AccessKey{Name: name, Type: db.AccessKeyNone, ProjectID: &projectID})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{Name: name, ProjectID: projectID, GitURL: "git@example.com:t/t.git", GitBranch: "main", SSHKeyID: key.ID})
	require.NoError(t, err)
	template, err := store.CreateTemplate(db.Template{Name: name, ProjectID: projectID, RepositoryID: repo.ID, Playbook: "t.yml", App: db.AppBash})
	require.NoError(t, err)
	return template.ID
}

func createTestWorkspace(t *testing.T, store *SqlDb, projectID int, name string, templateID *int, shared bool) db.Inventory {
	t.Helper()
	inventory, err := store.CreateInventory(db.Inventory{
		Name: name, ProjectID: projectID, Type: db.InventoryTofuWorkspace, Inventory: name, TemplateID: templateID,
		Shared: shared,
	})
	require.NoError(t, err)
	return inventory
}

func templateInventoryNames(t *testing.T, store *SqlDb, projectID, templateID int) []string {
	t.Helper()
	inventories, err := store.GetInventories(projectID,
		db.RetrieveQueryParams{Ownership: db.OwnershipFilter{TemplateID: &templateID}}, nil)
	require.NoError(t, err)
	names := make([]string, 0, len(inventories))
	for _, inventory := range inventories {
		names = append(names, inventory.Name)
	}
	return names
}

func TestSharedInventory_AttachAndDetach(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)

	require.NoError(t, store.AttachSharedInventory(project.ID, first, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, second, shared.ID))
	// Attaching twice keeps one link.
	require.NoError(t, store.AttachSharedInventory(project.ID, second, shared.ID))

	attached, err := store.IsSharedInventoryAttached(project.ID, first, shared.ID)
	require.NoError(t, err)
	assert.True(t, attached)
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, second))

	require.NoError(t, store.DetachSharedInventory(project.ID, first, shared.ID))

	attached, err = store.IsSharedInventoryAttached(project.ID, first, shared.ID)
	require.NoError(t, err)
	assert.False(t, attached)
	assert.Empty(t, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, second))

	assert.ErrorIs(t, store.DetachSharedInventory(project.ID, first, shared.ID), db.ErrNotFound)
}

func TestSharedInventory_AttachChecksBothEnds(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	other, err := store.CreateProject(db.Project{Name: "other project"})
	require.NoError(t, err)

	template := createTestWorkspaceTemplate(t, store, project.ID, "infra")
	otherTemplate := createTestWorkspaceTemplate(t, store, other.ID, "infra")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	owned := createTestWorkspace(t, store, project.ID, "owned", &template, false)
	free := createTestWorkspace(t, store, project.ID, "free", nil, false)
	otherShared := createTestWorkspace(t, store, other.ID, "shared", nil, true)

	tests := []struct {
		name        string
		templateID  int
		inventoryID int
	}{
		{"a template of another project", otherTemplate, shared.ID},
		{"an inventory of another project", template, otherShared.ID},
		{"a workspace a template owns", template, owned.ID},
		{"a workspace that is not shared", template, free.ID},
		{"an unknown inventory", template, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, store.AttachSharedInventory(project.ID, tt.templateID, tt.inventoryID), db.ErrNotFound)
		})
	}

	count, err := store.Sql().SelectInt("select count(*) from project__template_inventory")
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestSharedInventory_ShareKeepsTheTemplateAttached(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestWorkspaceTemplate(t, store, project.ID, "infra")
	workspace := createTestWorkspace(t, store, project.ID, "tpl.prod", &template, false)

	workspace.Name = "prod"
	require.NoError(t, store.ShareInventory(workspace, template))

	stored, err := store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)
	assert.True(t, stored.Shared)
	assert.Nil(t, stored.TemplateID)
	assert.Equal(t, "prod", stored.Name)
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, template))
}

func TestGetInventories_OfATemplate(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")

	createTestWorkspace(t, store, project.ID, "a-own", &first, false)
	createTestWorkspace(t, store, project.ID, "b-foreign", &second, false)
	attached := createTestWorkspace(t, store, project.ID, "c-attached", nil, true)
	createTestWorkspace(t, store, project.ID, "d-free", nil, false)
	require.NoError(t, store.AttachSharedInventory(project.ID, first, attached.ID))

	assert.Equal(t, []string{"a-own", "c-attached"}, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"b-foreign"}, templateInventoryNames(t, store, project.ID, second))

	// Without an owner: the shared workspaces, attached to a template or not, and the free ones.
	inventories, err := store.GetInventories(project.ID,
		db.RetrieveQueryParams{Ownership: db.OwnershipFilter{WithoutOwnerOnly: true}}, nil)
	require.NoError(t, err)
	require.Len(t, inventories, 2)
	assert.Equal(t, "c-attached", inventories[0].Name)
	assert.Equal(t, "d-free", inventories[1].Name)

	// No filter at all: the backup reads every inventory of the project.
	inventories, err = store.GetInventories(project.ID, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	assert.Len(t, inventories, 4)
}

func TestSharedInventory_LinksGoWithTheirEnds(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	require.NoError(t, store.AttachSharedInventory(project.ID, first, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, second, shared.ID))

	links := func() int64 {
		count, e := store.Sql().SelectInt("select count(*) from project__template_inventory")
		require.NoError(t, e)
		return count
	}

	require.NoError(t, store.DeleteTemplate(project.ID, first))
	assert.Equal(t, int64(1), links())

	require.NoError(t, store.DeleteInventory(project.ID, shared.ID))
	assert.Equal(t, int64(0), links())
}
