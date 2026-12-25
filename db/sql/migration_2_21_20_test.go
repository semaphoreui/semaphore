package sql

import (
	"strings"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigration_2_21_20_AppliesAndRollsBack(t *testing.T) {
	config := util.Config
	t.Cleanup(func() { util.Config = config })
	target, before := "2.21.20", "2.21.19"
	store := InitConfigCreateTestStoreAt(&target)
	util.Config.Apps = map[string]util.App{string(db.AppClaude): {Active: true}}

	projectID, repoID := newTemplateTestProject(t, store)
	key := newMcpTokenKey(t, store, projectID, "llm key", "enc")
	tpl, err := store.CreateTemplate(agentTestTemplate(projectID, repoID, &key.ID))
	require.NoError(t, err)

	require.NoError(t, db.Rollback(store, before))

	_, err = store.Sql().SelectInt("select count(harness_key_id) from project__template")
	assert.Error(t, err, "the column is dropped")
	n, err := store.Sql().SelectInt(store.PrepareQuery("select count(*) from project__template where id = ?"), tpl.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n, "the template stays")
	_, err = store.GetAccessKey(projectID, key.ID)
	require.NoError(t, err, "the secret stays")

	require.NoError(t, db.Migrate(store, &target))

	stored, err := store.GetTemplate(projectID, tpl.ID)
	require.NoError(t, err)
	assert.Nil(t, stored.HarnessKeyID)
}

func TestMigration_2_21_20_Dialects(t *testing.T) {
	const constraint = "add constraint `project__template__harness_key_fk`"

	for _, dialect := range []string{"mysql", util.DbDriverSQLite, "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			up := strings.ToLower(strings.Join(getVersionSQL(dialect, "v2.21.20.sql", false), "\n"))
			assert.Contains(t, up, "add `harness_key_id` int null")
			assert.Contains(t, up, "create index `project__template__harness_key_id`")
			assert.NotContains(t, up, "on delete cascade", "a secret in use can not be deleted")

			down := strings.ToLower(strings.Join(getVersionSQL(dialect, "v2.21.20.err.sql", false), "\n"))
			assert.Contains(t, down, "drop column `harness_key_id`")

			// MySQL ignores a reference written inside the column definition.
			if dialect == util.DbDriverSQLite {
				assert.NotContains(t, up, constraint)
				assert.NotContains(t, down, "drop foreign key")
			} else {
				assert.Contains(t, up, constraint)
				assert.Contains(t, down, "drop foreign key `project__template__harness_key_fk`")
			}
		})
	}
}
