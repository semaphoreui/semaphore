package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMigration_2_21_15_AddsWorkflowNodeName(t *testing.T) {
	before := "2.21.14"
	store := InitConfigCreateTestStoreAt(&before)
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	_, err = store.Sql().Exec(
		"insert into project__workflow_template (project_id, name) values (?, ?)", project.ID, "wf")
	require.NoError(t, err)
	workflowID, err := store.Sql().SelectInt("select id from project__workflow_template where name = 'wf'")
	require.NoError(t, err)
	_, err = store.Sql().Exec(
		"insert into project__workflow_node (workflow_template_id, template_id) values (?, ?)", workflowID, 0)
	require.NoError(t, err)

	target := "2.21.15"
	require.NoError(t, db.Migrate(store, &target))

	count, err := store.Sql().SelectInt("select count(*) from project__workflow_node where name = ''")
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)

	require.NoError(t, db.Rollback(store, "2.21.14"))

	_, err = store.Sql().SelectInt("select count(name) from project__workflow_node")
	assert.Error(t, err)
}
