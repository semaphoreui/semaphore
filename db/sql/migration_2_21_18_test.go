package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigration_2_21_18_IndexesTaskOutputStage(t *testing.T) {
	for _, scenario := range []struct {
		name     string
		existing bool
	}{
		{name: "index missing"},
		{name: "index already created manually", existing: true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			before := "2.21.17"
			store := InitConfigCreateTestStoreAt(&before)
			t.Cleanup(store.Close)

			if scenario.existing {
				_, err := store.Sql().Exec("create index task__output__stage_id on task__output (stage_id)")
				require.NoError(t, err)
			}

			target := "2.21.18"
			require.NoError(t, db.Migrate(store, &target))

			var columns []string
			_, err := store.Sql().Select(&columns, "select name from pragma_index_info('task__output__stage_id')")
			require.NoError(t, err)
			assert.Equal(t, []string{"stage_id"}, columns)

			require.NoError(t, db.Rollback(store, before))
			count, err := store.Sql().SelectInt("select count(*) from pragma_index_list('task__output') where name = 'task__output__stage_id'")
			require.NoError(t, err)
			assert.Zero(t, count)
		})
	}
}
