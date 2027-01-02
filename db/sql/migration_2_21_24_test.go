package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedOldTemplate writes a template the way the schema before 2.21.24 kept it.
func seedOldTemplate(t *testing.T, store *SqlDb, projectID, repositoryID int, name string, image *string) int {
	t.Helper()
	_, err := store.Sql().Exec(store.PrepareQuery(
		"insert into project__template (project_id, repository_id, name, playbook, app, executor_image) values (?, ?, ?, 'site.yml', 'ansible', ?)"),
		projectID, repositoryID, name, image)
	require.NoError(t, err)
	id, err := store.Sql().SelectInt(store.PrepareQuery(
		"select id from project__template where project_id = ? and name = ?"), projectID, name)
	require.NoError(t, err)
	return int(id)
}

func seedOldProject(t *testing.T, store *SqlDb, name string) (projectID, repositoryID int) {
	t.Helper()
	ids := make([]int, 0, 3)
	for _, row := range []struct {
		insert, find string
		args         func() []any
	}{
		{"insert into project (name, created) values (?, '2026-01-01 00:00:00')", "select max(id) from project", func() []any { return []any{name} }},
		{"insert into access_key (name, type, project_id) values ('none', 'none', ?)", "select max(id) from access_key", func() []any { return []any{ids[0]} }},
		{"insert into project__repository (name, project_id, git_url, git_branch, ssh_key_id) values ('repo', ?, 'https://example.com/r.git', 'main', ?)", "select max(id) from project__repository", func() []any { return []any{ids[0], ids[1]} }},
	} {
		_, err := store.Sql().Exec(store.PrepareQuery(row.insert), row.args()...)
		require.NoError(t, err)
		id, err := store.Sql().SelectInt(row.find)
		require.NoError(t, err)
		ids = append(ids, int(id))
	}
	return ids[0], ids[2]
}

func TestMigration_2_21_24_ImagesBecomeExecutionEnvironments(t *testing.T) {
	before := "2.21.22"
	checkExecutorImageMigration(t, InitConfigCreateTestStoreAt(&before))
}

func checkExecutorImageMigration(t *testing.T, store *SqlDb) {
	t.Helper()

	first, firstRepo := seedOldProject(t, store, "first")
	second, secondRepo := seedOldProject(t, store, "second")
	a := seedOldTemplate(t, store, first, firstRepo, "a", new("alpine:RC"))
	b := seedOldTemplate(t, store, first, firstRepo, "b", new(" alpine:RC "))
	c := seedOldTemplate(t, store, first, firstRepo, "c", new("alpine:rc"))
	d := seedOldTemplate(t, store, first, firstRepo, "d", new("  "))
	e := seedOldTemplate(t, store, first, firstRepo, "e", nil)
	f := seedOldTemplate(t, store, second, secondRepo, "f", new("alpine:RC"))

	target := "2.21.24"
	require.NoError(t, db.Migrate(store, &target))

	check := func() {
		envs, err := store.GetExecutionEnvironments(first)
		require.NoError(t, err)
		require.Len(t, envs, 2, "one environment for an image, and the case of a tag matters")
		byImage := map[string]db.ExecutionEnvironment{}
		for _, env := range envs {
			byImage[env.Image] = env
			assert.Nil(t, env.PullPolicy)
			assert.Nil(t, env.RegistryKeyID)
		}
		assert.Equal(t, "alpine:RC", byImage["alpine:RC"].Name)
		assert.Equal(t, "alpine:rc (2)", byImage["alpine:rc"].Name)

		others, err := store.GetExecutionEnvironments(second)
		require.NoError(t, err)
		require.Len(t, others, 1)

		rc, lower := byImage["alpine:RC"].ID, byImage["alpine:rc"].ID
		for id, want := range map[int]*int{a: &rc, b: &rc, c: &lower, d: nil, e: nil, f: &others[0].ID} {
			var got *int
			require.NoError(t, store.Sql().SelectOne(&got, store.PrepareQuery(
				"select execution_environment_id from project__template where id = ?"), id))
			assert.Equal(t, want, got)
		}
		_, err = store.Sql().SelectInt("select count(executor_image) from project__template")
		assert.Error(t, err, "the column is dropped")
	}
	check()

	require.NoError(t, db.Rollback(store, "2.21.23"))
	for id, want := range map[int]*string{a: new("alpine:RC"), c: new("alpine:rc"), e: nil, f: new("alpine:RC")} {
		var got *string
		require.NoError(t, store.Sql().SelectOne(&got, store.PrepareQuery(
			"select executor_image from project__template where id = ?"), id))
		assert.Equal(t, want, got)
	}

	// Applied again over the environments the rollback of the last step left behind.
	_, err := store.Sql().Exec("update project__template set execution_environment_id = null")
	require.NoError(t, err)
	require.NoError(t, db.Migrate(store, &target))
	check()

	// Down to the old schema, where the environments are gone, and up again.
	require.NoError(t, db.Rollback(store, "2.21.22"))
	_, err = store.Sql().SelectInt("select count(*) from project__execution_environment")
	assert.Error(t, err, "the table is dropped")
	require.NoError(t, db.Migrate(store, &target))
	check()
}
