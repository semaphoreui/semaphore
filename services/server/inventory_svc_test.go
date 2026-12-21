package server

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mcpServiceFixture is a project whose Key Store holds encrypted secrets, as
// the API stores them.
type mcpServiceFixture struct {
	store      *sql.SqlDb
	encryption AccessKeyEncryptionService
	project    db.Project
}

func newMcpServiceFixture(t *testing.T) mcpServiceFixture {
	t.Helper()

	store := sql.InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "agents"})
	require.NoError(t, err)

	return mcpServiceFixture{
		store:      store,
		encryption: NewAccessKeyEncryptionService(store, store, store, store),
		project:    project,
	}
}

func (f mcpServiceFixture) addSecret(t *testing.T, value string) db.AccessKey {
	t.Helper()

	key := db.AccessKey{Name: "secret " + value, Type: db.AccessKeyString, String: value, ProjectID: &f.project.ID}
	require.NoError(t, f.encryption.SerializeSecret(&key))
	key, err := f.store.CreateAccessKey(key)
	require.NoError(t, err)
	return key
}

// replaceSecret saves a new type and value of a secret, as the Key Store does.
func (f mcpServiceFixture) replaceSecret(t *testing.T, key db.AccessKey) {
	t.Helper()

	key.OverrideSecret = true
	require.NoError(t, f.encryption.SerializeSecret(&key))
	require.NoError(t, f.store.UpdateAccessKey(key))
}

func (f mcpServiceFixture) addInventory(t *testing.T, servers ...db.McpServer) db.Inventory {
	t.Helper()

	inv, _, err := f.store.CreateMcpInventory(
		db.Inventory{ProjectID: f.project.ID, Name: "mcp", Type: db.InventoryMcp}, servers)
	require.NoError(t, err)
	return inv
}

// load reads the inventory the way a task about to start does.
func (f mcpServiceFixture) load(inventoryID int) (db.Inventory, error) {
	return NewInventoryService(f.store, f.store, f.store, f.encryption).GetInventory(f.project.ID, inventoryID)
}

// An mcp inventory for a task run carries its enabled servers with the
// decrypted tokens; disabled servers are left out.
func TestInventoryService_McpServersWithDecryptedTokens(t *testing.T) {
	f := newMcpServiceFixture(t)
	github := f.addSecret(t, "gh-token")
	off := f.addSecret(t, "off-token")

	inv := f.addInventory(t,
		db.McpServer{Name: "github", URL: "https://mcp.example.com/github", Enabled: true, TokenKeyID: &github.ID},
		db.McpServer{Name: "docs", URL: "https://mcp.example.com/docs", Enabled: true},
		db.McpServer{Name: "off", URL: "https://mcp.example.com/off", Enabled: false, TokenKeyID: &off.ID},
	)

	got, err := f.load(inv.ID)
	require.NoError(t, err)

	require.Len(t, got.McpServers, 2)
	assert.Equal(t, "github", got.McpServers[0].Name)
	assert.Equal(t, "gh-token", got.McpServers[0].Token)
	assert.Equal(t, &github.ID, got.McpServers[0].TokenKeyID)
	assert.Equal(t, "docs", got.McpServers[1].Name)
	assert.Empty(t, got.McpServers[1].Token)
	assert.Nil(t, got.McpServers[1].TokenKeyID)
}

// A new value of the secret reaches the next task without an edit of the
// inventory, for every server that uses it.
func TestInventoryService_McpTokenFollowsItsSecret(t *testing.T) {
	f := newMcpServiceFixture(t)
	key := f.addSecret(t, "old-token")
	inv := f.addInventory(t,
		db.McpServer{Name: "a", URL: "https://a", Enabled: true, TokenKeyID: &key.ID},
		db.McpServer{Name: "b", URL: "https://b", Enabled: true, TokenKeyID: &key.ID},
	)

	key.String = "new-token"
	f.replaceSecret(t, key)

	got, err := f.load(inv.ID)
	require.NoError(t, err)
	require.Len(t, got.McpServers, 2)
	assert.Equal(t, "new-token", got.McpServers[0].Token)
	assert.Equal(t, "new-token", got.McpServers[1].Token)
}

// The secret is edited apart from the server, so it can stop being a token. A
// task must fail then instead of calling the server without one.
func TestInventoryService_McpTokenUnusable(t *testing.T) {
	tests := []struct {
		name    string
		replace func(key *db.AccessKey)
	}{
		{"no value", func(key *db.AccessKey) { key.Type = db.AccessKeyNone }},
		{"another type", func(key *db.AccessKey) {
			key.Type = db.AccessKeyLoginPassword
			key.LoginPassword = db.LoginPassword{Login: "admin", Password: "pa55"}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newMcpServiceFixture(t)
			key := f.addSecret(t, "gh-token")
			inv := f.addInventory(t,
				db.McpServer{Name: "github", URL: "https://mcp.example.com/github", Enabled: true, TokenKeyID: &key.ID})

			tt.replace(&key)
			f.replaceSecret(t, key)

			_, err := f.load(inv.ID)
			assert.ErrorContains(t, err, "token of mcp server github")
			assert.NotContains(t, err.Error(), "pa55")
		})
	}
}

// editingMcpRepository changes the URL and the secret of every server right
// after a read of the servers, like an inventory edit landing between two
// reads of a task about to start.
type editingMcpRepository struct {
	*sql.SqlDb
	t        *testing.T
	newKeyID int
}

func (r *editingMcpRepository) edit(projectID int, inventoryID int, servers []db.McpServer) {
	edited := make([]db.McpServer, 0, len(servers))
	for _, server := range servers {
		server.URL += "/v2"
		server.TokenKeyID = &r.newKeyID
		edited = append(edited, server)
	}

	_, err := r.SqlDb.SetMcpServers(projectID, inventoryID, edited)
	require.NoError(r.t, err)
}

func (r *editingMcpRepository) GetMcpServers(projectID int, inventoryID int) ([]db.McpServer, error) {
	servers, err := r.SqlDb.GetMcpServers(projectID, inventoryID)
	if err == nil {
		r.edit(projectID, inventoryID, servers)
	}
	return servers, err
}

func (r *editingMcpRepository) GetMcpServersWithTokens(projectID int, inventoryID int) ([]db.McpServerWithToken, error) {
	items, err := r.SqlDb.GetMcpServersWithTokens(projectID, inventoryID)
	if err == nil {
		servers := make([]db.McpServer, 0, len(items))
		for _, item := range items {
			servers = append(servers, item.Server)
		}
		r.edit(projectID, inventoryID, servers)
	}
	return items, err
}

// A task never gets the new token of a server together with its old URL: an
// edit of the inventory while the task loads it gives either the old pair or
// the new one.
func TestInventoryService_McpServerTokenMatchesItsURL(t *testing.T) {
	f := newMcpServiceFixture(t)

	const oldURL = "https://old.example.com/mcp"

	oldKey := f.addSecret(t, "old-token")
	inv := f.addInventory(t, db.McpServer{Name: "github", URL: oldURL, Enabled: true, TokenKeyID: &oldKey.ID})

	repo := &editingMcpRepository{SqlDb: f.store, t: t, newKeyID: f.addSecret(t, "new-token").ID}

	got, err := NewInventoryService(f.store, f.store, repo, f.encryption).GetInventory(f.project.ID, inv.ID)
	require.NoError(t, err)
	require.Len(t, got.McpServers, 1)

	pairs := map[string]string{oldURL: "old-token", oldURL + "/v2": "new-token"}
	assert.Equal(t, pairs[got.McpServers[0].URL], got.McpServers[0].Token)

	// The edit did land: the next task runs with the new pair.
	next, err := f.load(inv.ID)
	require.NoError(t, err)
	require.Len(t, next.McpServers, 1)
	assert.Equal(t, oldURL+"/v2", next.McpServers[0].URL)
	assert.Equal(t, "new-token", next.McpServers[0].Token)
}
