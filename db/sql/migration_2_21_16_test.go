package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// insertInventoryRow adds an inventory to a store stopped at an older schema.
// CreateInventory writes the columns of the newest schema, which such a store
// does not have yet; this insert uses only the columns every version has.
func insertInventoryRow(t *testing.T, store *SqlDb, projectID int, name string, inventoryType db.InventoryType) db.Inventory {
	t.Helper()
	_, err := store.Sql().Exec(
		"insert into project__inventory (project_id, name, type, inventory) values (?, ?, ?, '')",
		projectID, name, string(inventoryType))
	require.NoError(t, err)
	id, err := store.Sql().SelectInt(
		"select id from project__inventory where project_id = ? and name = ?", projectID, name)
	require.NoError(t, err)
	return db.Inventory{ID: int(id), ProjectID: projectID, Name: name, Type: inventoryType}
}

func TestMigration_2_21_16_AddsSharedWorkspaces(t *testing.T) {
	before := "2.21.15"
	store := InitConfigCreateTestStoreAt(&before)
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestWorkspaceTemplate(t, store, project.ID, "infra")
	workspace := insertInventoryRow(t, store, project.ID, "ws", db.InventoryTofuWorkspace)
	// A workspace without an owner that is the default of a template.
	_, err = store.Sql().Exec("update project__template set inventory_id = ? where id = ?", workspace.ID, template)
	require.NoError(t, err)

	target := "2.21.16"
	require.NoError(t, db.Migrate(store, &target))

	// A workspace that existed before the upgrade is not shared, whatever uses it: sharing can
	// not be undone, so only a person shares one.
	stored, err := store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)
	assert.False(t, stored.Shared)
	assert.Nil(t, stored.TemplateID)

	links, err := store.Sql().SelectInt("select count(*) from project__template_inventory")
	require.NoError(t, err)
	assert.Equal(t, int64(0), links)

	// The new schema takes a shared workspace and the templates attached to it.
	stored.Shared = true
	require.NoError(t, store.UpdateInventory(stored))
	require.NoError(t, store.AttachSharedInventory(project.ID, template, workspace.ID))

	require.NoError(t, db.Rollback(store, "2.21.15"))

	_, err = store.Sql().SelectInt("select count(*) from project__template_inventory")
	assert.Error(t, err)
	_, err = store.Sql().SelectInt("select count(shared) from project__inventory")
	assert.Error(t, err)
}
