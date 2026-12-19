package sql

import (
	"reflect"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newMcpTestInventory(t *testing.T, store *SqlDb) (projectID int, inventoryID int) {
	t.Helper()

	project, err := store.CreateProject(db.Project{Name: "agents"})
	require.NoError(t, err)

	inv, err := store.CreateInventory(db.Inventory{ProjectID: project.ID, Name: "mcp", Type: db.InventoryMcp})
	require.NoError(t, err)

	return project.ID, inv.ID
}

// newMcpTokenKey stores a string secret of the project, as the Key Store does.
// The store keeps what it is given, so the secret stands for the ciphertext.
func newMcpTokenKey(t *testing.T, store *SqlDb, projectID int, name string, secret string) db.AccessKey {
	t.Helper()

	key, err := store.CreateAccessKey(db.AccessKey{
		Name: name, Type: db.AccessKeyString, ProjectID: &projectID, Secret: &secret,
	})
	require.NoError(t, err)
	return key
}

func serverByName(t *testing.T, servers []db.McpServer, name string) db.McpServer {
	t.Helper()

	for _, s := range servers {
		if s.Name == name {
			return s
		}
	}

	require.Failf(t, "server not found", "no server %q in %v", name, servers)
	return db.McpServer{}
}

func countInventories(t *testing.T, store *SqlDb, projectID int) int64 {
	t.Helper()

	n, err := store.Sql().SelectInt(store.PrepareQuery("select count(*) from project__inventory where project_id = ?"), projectID)
	require.NoError(t, err)
	return n
}

func TestSetMcpServers_CreateWithAndWithoutToken(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "github token", "enc-1")

	servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "github", URL: "https://api.githubcopilot.com/mcp/", Enabled: true, TokenKeyID: &key.ID},
		{Name: "docs", URL: "https://mcp.example.com/sse", Enabled: false},
	})
	require.NoError(t, err)
	require.Len(t, servers, 2)

	github := serverByName(t, servers, "github")
	assert.Equal(t, &key.ID, github.TokenKeyID)
	assert.True(t, github.Enabled)
	assert.Equal(t, inventoryID, github.InventoryID)

	docs := serverByName(t, servers, "docs")
	assert.Nil(t, docs.TokenKeyID)
	assert.False(t, docs.Enabled)

	read, err := store.GetMcpServers(projectID, inventoryID)
	require.NoError(t, err)
	assert.Equal(t, servers, read)
}

func TestSetMcpServers_ChangesAndClearsToken(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	first := newMcpTokenKey(t, store, projectID, "first", "enc-1")
	second := newMcpTokenKey(t, store, projectID, "second", "enc-2")

	servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "a", URL: "https://a", TokenKeyID: &first.ID},
	})
	require.NoError(t, err)
	a := servers[0]

	a.TokenKeyID = &second.ID
	servers, err = store.SetMcpServers(projectID, inventoryID, []db.McpServer{a})
	require.NoError(t, err)
	require.Len(t, servers, 1)
	assert.Equal(t, a.ID, servers[0].ID)
	assert.Equal(t, &second.ID, servers[0].TokenKeyID)

	a.TokenKeyID = nil
	servers, err = store.SetMcpServers(projectID, inventoryID, []db.McpServer{a})
	require.NoError(t, err)
	assert.Nil(t, servers[0].TokenKeyID)

	// The secrets are not touched by any of it.
	for _, key := range []db.AccessKey{first, second} {
		stored, err := store.GetAccessKey(projectID, key.ID)
		require.NoError(t, err)
		assert.Equal(t, key.Name, stored.Name)
		assert.Equal(t, key.Secret, stored.Secret)
	}
}

func TestSetMcpServers_ServersShareOneSecret(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "gateway", "enc-1")

	servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "a", URL: "https://a", TokenKeyID: &key.ID},
		{Name: "b", URL: "https://b", TokenKeyID: &key.ID},
	})
	require.NoError(t, err)
	assert.Equal(t, &key.ID, serverByName(t, servers, "a").TokenKeyID)
	assert.Equal(t, &key.ID, serverByName(t, servers, "b").TokenKeyID)
}

// The foreign key accepts any access key, so the store itself must refuse the
// ones that are not a string secret from the Key Store of the project.
func TestSetMcpServers_RejectsWrongTokenKeys(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "github token", "enc-1")

	other, err := store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)

	stored, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "a", URL: "https://a", TokenKeyID: &key.ID},
	})
	require.NoError(t, err)

	secret := "enc"
	newKey := func(projectID int, keyType db.AccessKeyType, owner db.AccessKeyOwner) int {
		k, err := store.CreateAccessKey(db.AccessKey{
			Name: "k", Type: keyType, Owner: owner, ProjectID: &projectID, Secret: &secret,
		})
		require.NoError(t, err)
		return k.ID
	}

	tests := []struct {
		name    string
		keyID   int
		errText string
	}{
		{"missing", 9999, "secret 9999 not found in the project"},
		{"another project", newKey(other.ID, db.AccessKeyString, db.AccessKeyShared), "not found in the project"},
		{"environment secret", newKey(projectID, db.AccessKeyString, db.AccessKeyEnvironment), "not found in the project"},
		{"variable secret", newKey(projectID, db.AccessKeyString, db.AccessKeyVariable), "not found in the project"},
		{"storage credential", newKey(projectID, db.AccessKeyString, db.AccessKeySecretStorage), "not found in the project"},
		{"task secret", newKey(projectID, db.AccessKeyString, db.AccessKeyTaskSecret), "not found in the project"},
		{"login and password", newKey(projectID, db.AccessKeyLoginPassword, db.AccessKeyShared), "must be a secret of type string"},
		{"ssh key", newKey(projectID, db.AccessKeySSH, db.AccessKeyShared), "must be a secret of type string"},
		{"none", newKey(projectID, db.AccessKeyNone, db.AccessKeyShared), "must be a secret of type string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
				{Name: "b", URL: "https://b", TokenKeyID: &tt.keyID},
			})
			var validationErr *common_errors.ValidationError
			require.ErrorAs(t, err, &validationErr)
			assert.ErrorContains(t, err, "mcp server b: ")
			assert.ErrorContains(t, err, tt.errText)

			// The failed request changed nothing.
			read, err := store.GetMcpServers(projectID, inventoryID)
			require.NoError(t, err)
			assert.Equal(t, stored, read)
		})
	}
}

func TestSetMcpServers_MissingServerIsDeletedWithoutItsSecret(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "drop token", "enc-1")

	servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "keep", URL: "https://a"},
		{Name: "drop", URL: "https://b", TokenKeyID: &key.ID},
	})
	require.NoError(t, err)

	servers, err = store.SetMcpServers(projectID, inventoryID, []db.McpServer{serverByName(t, servers, "keep")})
	require.NoError(t, err)
	require.Len(t, servers, 1)
	assert.Equal(t, "keep", servers[0].Name)

	_, err = store.GetAccessKey(projectID, key.ID)
	assert.NoError(t, err)
}

func TestSetMcpServers_SwapNames(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)

	servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "a", URL: "https://a"},
		{Name: "b", URL: "https://b"},
	})
	require.NoError(t, err)
	a := serverByName(t, servers, "a")
	b := serverByName(t, servers, "b")

	a.Name, b.Name = "b", "a"
	servers, err = store.SetMcpServers(projectID, inventoryID, []db.McpServer{a, b})
	require.NoError(t, err)

	assert.Equal(t, a.ID, serverByName(t, servers, "b").ID)
	assert.Equal(t, b.ID, serverByName(t, servers, "a").ID)
}

func TestSetMcpServers_RejectsInvalidLists(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)

	servers, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{{Name: "a", URL: "https://a"}})
	require.NoError(t, err)
	a := servers[0]

	// A server of another inventory of the same project.
	otherInv, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "other", Type: db.InventoryMcp})
	require.NoError(t, err)
	otherServers, err := store.SetMcpServers(projectID, otherInv.ID, []db.McpServer{{Name: "x", URL: "https://x"}})
	require.NoError(t, err)

	tests := []struct {
		name    string
		servers []db.McpServer
		errText string
	}{
		{"duplicate name", []db.McpServer{a, {Name: "a", URL: "https://b"}}, "not unique"},
		{"invalid url", []db.McpServer{{Name: "b", URL: "ftp://b"}}, "http or https"},
		{"server of another inventory", []db.McpServer{otherServers[0]}, "does not belong to the inventory"},
		{"same server twice", []db.McpServer{a, {ID: a.ID, Name: "a2", URL: "https://a"}}, "listed twice"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := store.SetMcpServers(projectID, inventoryID, tt.servers)
			assert.ErrorContains(t, err, tt.errText)

			read, err := store.GetMcpServers(projectID, inventoryID)
			require.NoError(t, err)
			assert.Equal(t, servers, read)
		})
	}
}

func TestSetMcpServers_ScopedByProjectAndType(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)

	_, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{{Name: "a", URL: "https://a"}})
	require.NoError(t, err)

	otherProject, err := store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)

	// The inventory read through another project is not there.
	_, err = store.SetMcpServers(otherProject.ID, inventoryID, nil)
	assert.ErrorIs(t, err, db.ErrNotFound)

	servers, err := store.GetMcpServers(otherProject.ID, inventoryID)
	require.NoError(t, err)
	assert.Empty(t, servers)

	// An inventory of another type takes no MCP servers.
	static, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "hosts", Type: db.InventoryStatic})
	require.NoError(t, err)
	_, err = store.SetMcpServers(projectID, static.ID, []db.McpServer{{Name: "a", URL: "https://a"}})
	assert.ErrorIs(t, err, db.ErrNotFound)
}

// A secret in use is held by its servers and names their inventories; without
// them it can be deleted.
func TestDeleteAccessKey_HeldByMcpServers(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "github token", "enc-1")

	refs, err := store.GetAccessKeyRefs(projectID, key.ID)
	require.NoError(t, err)
	assert.Empty(t, refs.Inventories)

	_, err = store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "a", URL: "https://a", TokenKeyID: &key.ID},
		{Name: "b", URL: "https://b", TokenKeyID: &key.ID},
	})
	require.NoError(t, err)

	refs, err = store.GetAccessKeyRefs(projectID, key.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: inventoryID, Name: "mcp"}}, refs.Inventories, "once, however many servers use it")

	assert.ErrorIs(t, store.DeleteAccessKey(projectID, key.ID), db.ErrInvalidOperation)

	require.NoError(t, store.DeleteInventory(projectID, inventoryID))

	n, err := store.Sql().SelectInt("select count(*) from project__inventory_mcp")
	require.NoError(t, err)
	assert.Equal(t, int64(0), n, "the servers go with the inventory")

	_, err = store.GetAccessKey(projectID, key.ID)
	require.NoError(t, err, "the secret stays")
	assert.NoError(t, store.DeleteAccessKey(projectID, key.ID))
}

// The reference from a server to its secret must not hold up the project.
func TestDeleteProject_WithMcpServerTokens(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "github token", "enc-1")

	_, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "a", URL: "https://a", TokenKeyID: &key.ID},
	})
	require.NoError(t, err)

	require.NoError(t, store.DeleteProject(projectID))

	_, err = store.GetAccessKey(projectID, key.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}

func TestCreateMcpInventory_StoresInventoryAndServers(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "agents"})
	require.NoError(t, err)
	key := newMcpTokenKey(t, store, project.ID, "github token", "enc-1")

	inv, servers, err := store.CreateMcpInventory(
		db.Inventory{ProjectID: project.ID, Name: "agent mcp", Type: db.InventoryMcp},
		[]db.McpServer{
			{Name: "github", URL: "https://mcp.example.com/github", Enabled: true, TokenKeyID: &key.ID},
			{Name: "docs", URL: "https://mcp.example.com/docs", Enabled: true},
		})
	require.NoError(t, err)
	require.NotZero(t, inv.ID)
	require.Len(t, servers, 2)
	assert.Equal(t, &key.ID, serverByName(t, servers, "github").TokenKeyID)
	assert.Nil(t, serverByName(t, servers, "docs").TokenKeyID)

	read, err := store.GetInventory(project.ID, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, db.InventoryMcp, read.Type)
	assert.Equal(t, "agent mcp", read.Name)
}

// A failure on the servers leaves nothing behind, not even the inventory row.
func TestCreateMcpInventory_RollsBackOnFailure(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "agents"})
	require.NoError(t, err)

	missing := 9999
	inv, servers, err := store.CreateMcpInventory(
		db.Inventory{ProjectID: project.ID, Name: "agent mcp", Type: db.InventoryMcp},
		[]db.McpServer{
			{Name: "github", URL: "https://mcp.example.com/github", Enabled: true},
			{Name: "docs", URL: "https://mcp.example.com/docs", TokenKeyID: &missing},
		})
	require.Error(t, err)
	var validationErr *common_errors.ValidationError
	assert.ErrorAs(t, err, &validationErr)
	assert.Zero(t, inv.ID)
	assert.Nil(t, servers)

	assert.Equal(t, int64(0), countInventories(t, store, project.ID))
}

func TestCreateMcpInventory_RejectsOtherTypes(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "agents"})
	require.NoError(t, err)

	_, _, err = store.CreateMcpInventory(db.Inventory{ProjectID: project.ID, Name: "x", Type: db.InventoryStatic}, nil)
	require.Error(t, err)
	assert.Equal(t, int64(0), countInventories(t, store, project.ID))
}

func TestUpdateMcpInventory_UpdatesRowAndServers(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "github token", "enc-1")

	created, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "github", URL: "https://mcp.example.com/github", Enabled: true, TokenKeyID: &key.ID},
		{Name: "docs", URL: "https://mcp.example.com/docs", Enabled: true},
	})
	require.NoError(t, err)
	github := serverByName(t, created, "github")

	servers, err := store.UpdateMcpInventory(
		db.Inventory{ID: inventoryID, ProjectID: projectID, Name: "renamed", Type: db.InventoryMcp},
		[]db.McpServer{{ID: github.ID, Name: "github", URL: github.URL, Enabled: false}})
	require.NoError(t, err)
	require.Len(t, servers, 1)
	assert.False(t, servers[0].Enabled)
	assert.Nil(t, servers[0].TokenKeyID)

	read, err := store.GetInventory(projectID, inventoryID)
	require.NoError(t, err)
	assert.Equal(t, "renamed", read.Name)
}

// An edit of the servers alone leaves the inventory row as it is. MySQL
// reports no affected rows for such an update, which must not be taken for a
// missing inventory.
func TestUpdateMcpInventory_UnchangedRowIsNotMissing(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)

	created, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "github", URL: "https://mcp.example.com/github", Enabled: true},
	})
	require.NoError(t, err)

	unchanged, err := store.GetInventory(projectID, inventoryID)
	require.NoError(t, err)

	servers, err := store.UpdateMcpInventory(unchanged, []db.McpServer{
		{ID: created[0].ID, Name: "github", URL: "https://mcp.example.com/v2", Enabled: true},
	})
	require.NoError(t, err)
	require.Len(t, servers, 1)
	assert.Equal(t, "https://mcp.example.com/v2", servers[0].URL)
}

func TestUpdateMcpInventory_MissingInventory(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)

	_, err := store.UpdateMcpInventory(
		db.Inventory{ID: inventoryID + 1000, ProjectID: projectID, Name: "ghost", Type: db.InventoryMcp},
		[]db.McpServer{{Name: "docs", URL: "https://mcp.example.com/docs"}})
	assert.ErrorIs(t, err, db.ErrNotFound)
	assert.Equal(t, int64(1), countInventories(t, store, projectID))
}

// A failing server leaves the inventory row as it was, not renamed.
func TestUpdateMcpInventory_RollsBackOnFailure(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)

	created, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "github", URL: "https://mcp.example.com/github", Enabled: true},
	})
	require.NoError(t, err)

	missing := 9999
	_, err = store.UpdateMcpInventory(
		db.Inventory{ID: inventoryID, ProjectID: projectID, Name: "renamed", Type: db.InventoryMcp},
		[]db.McpServer{
			{Name: "docs", URL: "https://mcp.example.com/docs"},
			{ID: created[0].ID, Name: "github", URL: created[0].URL, TokenKeyID: &missing},
		})
	require.Error(t, err)

	read, err := store.GetInventory(projectID, inventoryID)
	require.NoError(t, err)
	assert.Equal(t, "mcp", read.Name)

	servers, err := store.GetMcpServers(projectID, inventoryID)
	require.NoError(t, err)
	assert.Equal(t, created, servers)
}

func TestUpdateMcpInventory_TypeAndProjectScoped(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)

	static, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "hosts", Type: db.InventoryStatic})
	require.NoError(t, err)

	other, err := store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)

	t.Run("static inventory can not become mcp", func(t *testing.T) {
		_, err := store.UpdateMcpInventory(db.Inventory{ID: static.ID, ProjectID: projectID, Name: "hosts", Type: db.InventoryMcp}, nil)
		assert.ErrorIs(t, err, db.ErrNotFound)

		read, err := store.GetInventory(projectID, static.ID)
		require.NoError(t, err)
		assert.Equal(t, db.InventoryStatic, read.Type)
	})

	t.Run("inventory of another project", func(t *testing.T) {
		_, err := store.UpdateMcpInventory(db.Inventory{ID: inventoryID, ProjectID: other.ID, Name: "stolen", Type: db.InventoryMcp}, nil)
		assert.ErrorIs(t, err, db.ErrNotFound)

		read, err := store.GetInventory(projectID, inventoryID)
		require.NoError(t, err)
		assert.Equal(t, "mcp", read.Name)
	})
}

func TestGetMcpServersWithTokens(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, inventoryID := newMcpTestInventory(t, store)
	key := newMcpTokenKey(t, store, projectID, "github token", "enc-1")

	plain, err := store.SetMcpServers(projectID, inventoryID, []db.McpServer{
		{Name: "github", URL: "https://mcp.example.com/github", Enabled: true, TokenKeyID: &key.ID},
		{Name: "docs", URL: "https://mcp.example.com/docs", Enabled: false},
	})
	require.NoError(t, err)

	servers, err := store.GetMcpServersWithTokens(projectID, inventoryID)
	require.NoError(t, err)
	require.Len(t, servers, 2)

	// The same key a read of the Key Store gives.
	stored, err := store.GetAccessKey(projectID, key.ID)
	require.NoError(t, err)

	assert.Equal(t, plain[0], servers[0].Server)
	require.NotNil(t, servers[0].Token)
	assert.Equal(t, stored, *servers[0].Token)

	assert.Equal(t, plain[1], servers[1].Server)
	assert.Nil(t, servers[1].Token)

	t.Run("scoped by project", func(t *testing.T) {
		other, err := store.CreateProject(db.Project{Name: "other"})
		require.NoError(t, err)

		servers, err := store.GetMcpServersWithTokens(other.ID, inventoryID)
		require.NoError(t, err)
		assert.Empty(t, servers)
	})
}

// A column added to access_key must be added to mcpServerWithTokenSelect and
// its row too, or the token key of a task would silently come without it.
func TestMcpServerWithTokenRow_CoversAccessKeyColumns(t *testing.T) {
	rowColumns := make(map[string]struct{})
	rowType := reflect.TypeOf(mcpServerWithTokenRow{})
	for i := 0; i < rowType.NumField(); i++ {
		rowColumns[rowType.Field(i).Tag.Get("db")] = struct{}{}
	}

	keyType := reflect.TypeOf(db.AccessKey{})
	for i := 0; i < keyType.NumField(); i++ {
		column := keyType.Field(i).Tag.Get("db")
		if column == "" || column == "-" {
			continue
		}

		assert.Contains(t, rowColumns, "key_"+column)
		assert.Contains(t, mcpServerWithTokenSelect, "k."+column+" as key_"+column)
	}
}
