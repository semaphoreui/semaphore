package sql

import (
	"fmt"
	"strings"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// seedOldMcpServer writes a server and its token the way the schema before
// 2.21.17 kept them: the key has the owner "mcp" and refers to the server.
func seedOldMcpServer(t *testing.T, store *SqlDb, projectID, inventoryID int, name string, secret *string) int {
	t.Helper()

	_, err := store.Sql().Exec(store.PrepareQuery(
		"insert into project__inventory_mcp (inventory_id, name, url) values (?, ?, ?)"),
		inventoryID, name, "https://mcp.example.com/"+name)
	require.NoError(t, err)

	id, err := store.Sql().SelectInt(store.PrepareQuery(
		"select id from project__inventory_mcp where inventory_id = ? and name = ?"), inventoryID, name)
	require.NoError(t, err)

	if secret != nil {
		_, err = store.Sql().Exec(store.PrepareQuery(
			"insert into access_key (name, type, project_id, secret, owner, mcp_id) values (?, ?, ?, ?, 'mcp', ?)"),
			name, db.AccessKeyString, projectID, *secret, id)
		require.NoError(t, err)
	}

	return int(id)
}

func TestMigration_2_21_17_TokensBecomeProjectSecrets(t *testing.T) {
	before := "2.21.16"
	store := InitConfigCreateTestStoreAt(&before)

	project, err := store.CreateProject(db.Project{Name: "proj"})
	require.NoError(t, err)
	_, err = store.CreateAccessKey(db.AccessKey{Name: "shared", ProjectID: &project.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)

	tools, err := store.CreateInventory(db.Inventory{ProjectID: project.ID, Name: "tools", Type: db.InventoryMcp})
	require.NoError(t, err)
	more, err := store.CreateInventory(db.Inventory{ProjectID: project.ID, Name: "more", Type: db.InventoryMcp})
	require.NoError(t, err)

	// Two inventories may have a server of the same name.
	first, second := "enc-1", "enc-2"
	githubID := seedOldMcpServer(t, store, project.ID, tools.ID, "github", &first)
	docsID := seedOldMcpServer(t, store, project.ID, tools.ID, "docs", nil)
	otherID := seedOldMcpServer(t, store, project.ID, more.ID, "github", &second)

	target := "2.21.17"
	require.NoError(t, db.Migrate(store, &target))

	servers, err := store.GetMcpServersWithTokens(project.ID, tools.ID)
	require.NoError(t, err)
	require.Len(t, servers, 2)
	assert.Equal(t, githubID, servers[0].Server.ID)
	require.NotNil(t, servers[0].Token)
	assert.Equal(t, first, *servers[0].Token.Secret)
	assert.Equal(t, docsID, servers[1].Server.ID)
	assert.Nil(t, servers[1].Server.TokenKeyID)

	servers, err = store.GetMcpServersWithTokens(project.ID, more.ID)
	require.NoError(t, err)
	require.Len(t, servers, 1)
	require.NotNil(t, servers[0].Token)
	assert.Equal(t, second, *servers[0].Token.Secret)

	// The Key Store lists the tokens, each under a name of its own.
	keys, err := store.GetAccessKeys(project.ID, db.GetAccessKeyOptions{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	names := make([]string, 0, len(keys))
	for _, key := range keys {
		names = append(names, key.Name)
	}
	assert.ElementsMatch(t, []string{
		"shared",
		fmt.Sprintf("github (MCP token %d)", githubID),
		fmt.Sprintf("github (MCP token %d)", otherID),
	}, names)

	_, err = store.Sql().SelectInt("select count(mcp_id) from access_key")
	assert.Error(t, err, "the column is dropped")
}

func TestMigration_2_21_17_Rollback(t *testing.T) {
	target := "2.21.17"
	store := InitConfigCreateTestStoreAt(&target)
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "gateway", "enc-1")

	// One secret for two servers, which the old schema can not express.
	servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "a", URL: "https://a", TokenKeyID: &key.ID},
		{Name: "b", URL: "https://b", TokenKeyID: &key.ID},
		{Name: "c", URL: "https://c"},
	})
	require.NoError(t, err)

	before := "2.21.16"
	require.NoError(t, db.Rollback(store, before))

	var tokens []struct {
		Name   string `db:"name"`
		Secret string `db:"secret"`
		McpID  int    `db:"mcp_id"`
	}
	_, err = store.Sql().Select(&tokens, "select name, secret, mcp_id from access_key where owner = 'mcp' order by name")
	require.NoError(t, err)
	require.Len(t, tokens, 2)
	for i, name := range []string{"a", "b"} {
		assert.Equal(t, name, tokens[i].Name)
		assert.Equal(t, "enc-1", tokens[i].Secret)
		assert.Equal(t, serverByName(t, servers, name).ID, tokens[i].McpID)
	}

	n, err := store.Sql().SelectInt(store.PrepareQuery("select count(*) from access_key where id = ? and owner = ''"), key.ID)
	require.NoError(t, err)
	assert.Equal(t, int64(1), n, "the secret stays in the Key Store")

	_, err = store.Sql().SelectInt("select count(token_key_id) from project__inventory_mcp")
	assert.Error(t, err, "the column is dropped")

	// The migration applies again after a rollback.
	require.NoError(t, db.Migrate(store, &target))
}

func TestMigration_2_21_17_RollbackExternalToken(t *testing.T) {
	for _, source := range []db.AccessKeySourceStorageType{
		db.AccessKeySourceStorageEnv, db.AccessKeySourceStorageFile, db.AccessKeySourceStorageVault,
	} {
		t.Run(string(source), func(t *testing.T) {
			target := "2.21.17"
			store := InitConfigCreateTestStoreAt(&target)
			projectID, inventoryID := newMcpTestInventory(t, store)
			sourceKey := "PRIVATE_TOKEN"
			external := db.AccessKey{
				Name: "external", Type: db.AccessKeyString, ProjectID: &projectID,
				SourceStorageType: &source, SourceStorageKey: &sourceKey,
			}
			switch source {
			case db.AccessKeySourceStorageFile:
				sourceKey = "/secrets/private-token"
			case db.AccessKeySourceStorageVault:
				storage, err := store.CreateSecretStorage(db.SecretStorage{
					ProjectID: projectID, Name: "vault", Type: db.SecretStorageTypeVault,
				})
				require.NoError(t, err)
				external.SourceStorageID = &storage.ID
			}
			key, err := store.CreateAccessKey(external)
			require.NoError(t, err)
			servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
				{Name: "gateway", URL: "https://gateway", TokenKeyID: &key.ID},
			})
			require.NoError(t, err)
			require.Len(t, servers, 1)

			err = db.Rollback(store, "2.21.16")
			require.ErrorContains(t, err, fmt.Sprintf("MCP server %d", servers[0].ID))
			assert.NotContains(t, err.Error(), sourceKey)

			applied, err := store.IsMigrationApplied(db.Migration{Version: target})
			require.NoError(t, err)
			require.True(t, applied)
			rows, err := store.GetMcpServersWithTokens(projectID, inventoryID)
			require.NoError(t, err)
			require.Len(t, rows, 1)
			require.NotNil(t, rows[0].Token)
			assert.Equal(t, key.ID, rows[0].Token.ID)
			assert.Equal(t, &source, rows[0].Token.SourceStorageType)
			assert.Equal(t, &sourceKey, rows[0].Token.SourceStorageKey)

			// An external key left in the Key Store should not block the retry.
			local := newMcpTokenKey(t, store, projectID, "local", "enc-1")
			servers[0].TokenKeyID = &local.ID
			_, err = store.SetMcpServers(projectID, inventoryID, servers)
			require.NoError(t, err)
			require.NoError(t, db.Rollback(store, "2.21.16"))
		})
	}
}

func TestMigration_2_21_17_Dialects(t *testing.T) {
	for _, dialect := range []string{"mysql", util.DbDriverSQLite, "postgres"} {
		t.Run(dialect, func(t *testing.T) {
			up := strings.ToLower(strings.Join(getVersionSQL(dialect, "v2.21.17.sql", false), "\n"))
			assert.Contains(t, up, "drop column `mcp_id`")
			assert.NotContains(t, up, "on delete cascade", "a secret in use can not be deleted")

			down := strings.ToLower(strings.Join(getVersionSQL(dialect, "v2.21.17.err.sql", false), "\n"))
			assert.Contains(t, down, "create unique index `access_key__mcp_id`")
			assert.Contains(t, down, "drop column `token_key_id`")

			// MySQL ignores a reference written inside the column definition.
			const constraint = "add constraint `project__inventory_mcp__token_key_fk`"
			if dialect == util.DbDriverSQLite {
				assert.NotContains(t, up, constraint)
				assert.NotContains(t, up, "drop foreign key")
			} else {
				assert.Contains(t, up, constraint)
				assert.Contains(t, up, "drop foreign key `access_key__mcp_fk`")
			}

			if dialect == "mysql" {
				assert.Contains(t, up, "concat(")
				assert.NotContains(t, up, "||", "a logical or in mysql")
			}
		})
	}
}
