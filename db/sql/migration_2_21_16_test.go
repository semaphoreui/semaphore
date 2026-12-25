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

// attachedTemplates is the ids of the templates an inventory is attached to,
// in their order.
func attachedTemplates(t *testing.T, store *SqlDb, inventoryID int) []int {
	t.Helper()
	var ids []int
	_, err := store.Sql().Select(&ids,
		"select template_id from project__template_inventory where inventory_id = ? order by template_id", inventoryID)
	require.NoError(t, err)
	return ids
}

func TestMigration_2_21_16_AttachesInventoriesToTheirTemplates(t *testing.T) {
	before := "2.21.15"
	store := InitConfigCreateTestStoreAt(&before)
	projectID, repositoryID := newTemplateTestProject(t, store)
	project, err := store.GetProject(projectID)
	require.NoError(t, err)

	exec := func(query string, args ...any) {
		t.Helper()
		_, e := store.Sql().Exec(query, args...)
		require.NoError(t, e)
	}

	// The templates are created as bash ones, which take no workspace, and
	// made workspace templates in the rows themselves.
	owner := insertTemplateRow(t, store, projectID, repositoryID, "owner").ID
	runner := insertTemplateRow(t, store, projectID, repositoryID, "runner").ID
	script := insertTemplateRow(t, store, projectID, repositoryID, "script").ID
	exec("update project__template set app = 'tofu' where id in (?, ?)", owner, runner)

	// Owned by a template and its default workspace at once.
	owned := insertInventoryRow(t, store, project.ID, "owned", db.InventoryTofuWorkspace)
	exec("update project__inventory set template_id = ? where id = ?", owner, owned.ID)
	exec("update project__template set inventory_id = ? where id = ?", owned.ID, owner)

	// Owned by a template that runs elsewhere by default.
	spare := insertInventoryRow(t, store, project.ID, "spare", db.InventoryTofuWorkspace)
	exec("update project__inventory set template_id = ? where id = ?", owner, spare.ID)

	// The default workspace of a template that does not own it.
	free := insertInventoryRow(t, store, project.ID, "free", db.InventoryTofuWorkspace)
	exec("update project__template set inventory_id = ? where id = ?", free.ID, runner)

	// An inventory no template has anything to do with, and the default
	// inventory of a template that is not a workspace one.
	loose := insertInventoryRow(t, store, project.ID, "loose", db.InventoryTofuWorkspace)
	hosts := insertInventoryRow(t, store, project.ID, "hosts", db.InventoryStatic)
	exec("update project__template set inventory_id = ? where id = ?", hosts.ID, script)

	target := "2.21.16"
	require.NoError(t, db.Migrate(store, &target))

	assert.Equal(t, []int{owner}, attachedTemplates(t, store, owned.ID))
	assert.Equal(t, []int{owner}, attachedTemplates(t, store, spare.ID))
	assert.Equal(t, []int{runner}, attachedTemplates(t, store, free.ID))
	assert.Empty(t, attachedTemplates(t, store, loose.ID))
	assert.Empty(t, attachedTemplates(t, store, hosts.ID))

	_, err = store.Sql().SelectInt("select count(template_id) from project__inventory")
	assert.Error(t, err, "the column is gone")

	// The store reads and writes the inventories of the new schema.
	stored, err := store.GetInventory(project.ID, owned.ID)
	require.NoError(t, err)
	assert.Equal(t, "owned", stored.Name)
	assert.Equal(t, []string{"owned", "spare"}, templateInventoryNames(t, store, project.ID, owner))

	// Attached to a second template, a workspace has no one owner to go back to.
	require.NoError(t, store.AttachTemplateInventory(project.ID, runner, spare.ID))

	require.NoError(t, db.Rollback(store, "2.21.15"))

	_, err = store.Sql().SelectInt("select count(*) from project__template_inventory")
	assert.Error(t, err, "the table is gone")

	owners := func(inventoryID int) any {
		t.Helper()
		id, e := store.Sql().SelectNullInt("select template_id from project__inventory where id = ?", inventoryID)
		require.NoError(t, e)
		if !id.Valid {
			return nil
		}
		return int(id.Int64)
	}

	assert.Equal(t, owner, owners(owned.ID))
	assert.Equal(t, runner, owners(free.ID))
	assert.Nil(t, owners(spare.ID))
	assert.Nil(t, owners(loose.ID))
}
