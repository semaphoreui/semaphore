package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigration_2_21_11_AddsSourceSchedule(t *testing.T) {
	before := "2.21.10"
	store := InitConfigCreateTestStoreAt(&before)
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	inventory := insertInventoryRow(t, store, project.ID, "managed", db.InventoryManaged)
	_, err = store.Sql().Exec(
		"insert into project__inventory_source (inventory_id, project_id, name, type, created) values (?, ?, 'git', 'git', ?)",
		inventory.ID, project.ID, tz.Now())
	require.NoError(t, err)

	target := "2.21.11"
	require.NoError(t, db.Migrate(store, &target))

	count, err := store.Sql().SelectInt("select count(*) from project__inventory_source where sync_enabled = ? and sync_interval = 0", false)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	require.NoError(t, db.Rollback(store, "2.21.10"))

	_, err = store.Sql().SelectInt("select count(sync_interval) from project__inventory_source")
	assert.Error(t, err)
	_, err = store.Sql().SelectInt("select count(sync_enabled) from project__inventory_source")
	assert.Error(t, err)
}
