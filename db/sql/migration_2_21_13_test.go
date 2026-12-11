package sql

import (
	"strings"
	"testing"

	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The statements each dialect receives after prepareMigration, the way the migrator sends them.
func TestMigration_2_21_13_SQL(t *testing.T) {
	tests := []struct {
		dialect  string
		gorp     gorp.Dialect
		apply    string
		rollback string
	}{
		{"sqlite", gorp.SqliteDialect{},
			"alter table `user__token` add `type` varchar(16) not null default 'api'",
			"alter table `user__token` drop `type`"},
		{"mysql", gorp.MySQLDialect{},
			"alter table `user__token` add `type` varchar(16) not null default 'api'",
			"alter table `user__token` drop `type`"},
		{"postgres", gorp.PostgresDialect{},
			`alter table "user__token" add "type" varchar(16) not null default 'api'`,
			`alter table "user__token" drop "type"`},
	}
	statements := func(d *SqlDb, dialect, name string) (out []string) {
		for _, q := range getVersionSQL(dialect, name, false) {
			var lines []string
			for line := range strings.SplitSeq(d.prepareMigration(q), "\n") {
				if !strings.HasPrefix(line, "--") {
					lines = append(lines, line)
				}
			}
			if s := strings.TrimRight(strings.Join(lines, "\n"), ";"); s != "" {
				out = append(out, s)
			}
		}
		return
	}
	for _, tt := range tests {
		t.Run(tt.dialect, func(t *testing.T) {
			d := &SqlDb{connection: SqlDbConnection{sql: &gorp.DbMap{Dialect: tt.gorp}}}
			assert.Equal(t, []string{tt.apply}, statements(d, tt.dialect, "v2.21.13.sql"))
			assert.Equal(t, []string{tt.rollback}, statements(d, tt.dialect, "v2.21.13.err.sql"))
		})
	}
}

func TestMigration_2_21_13_ExistingTokensBecomeAPITokens(t *testing.T) {
	before := "2.21.12"
	store := InitConfigCreateTestStoreAt(&before)
	user, err := store.CreateUserWithoutPassword(db.User{Username: "a", Name: "A", Email: "a@e.st"})
	require.NoError(t, err)
	_, err = store.exec("insert into user__token (id, created, expired, user_id, name) values (?, ?, false, ?, ?)",
		"existingtoken123", "2026-10-01 00:00:00", user.ID, "old")
	require.NoError(t, err)

	target := "2.21.13"
	require.NoError(t, db.Migrate(store, &target))

	token, err := store.GetAPIToken("existingtoken123")
	require.NoError(t, err, "a token issued before the migration keeps working on the REST API")
	assert.Equal(t, db.APITokenTypeAPI, token.Type)
	mcpTokens, err := store.GetAPITokens(user.ID, db.APITokenTypeMCP)
	require.NoError(t, err)
	assert.Empty(t, mcpTokens, "it is not listed as an MCP token")

	require.NoError(t, db.Rollback(store, "2.21.12"))
	columns, err := store.Sql().SelectInt(store.PrepareQuery(
		"select count(*) from pragma_table_info('user__token') where name='type'"))
	require.NoError(t, err)
	assert.Zero(t, columns, "the rollback drops the column")
}
