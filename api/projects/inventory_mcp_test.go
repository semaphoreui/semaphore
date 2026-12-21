package projects

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const mcpTestSecret = "mcp-s3cr3t-token"

// addMcpTokenKey stores an encrypted string secret, as the Key Store does.
func (f resourceFixture) addMcpTokenKey(t *testing.T, name string, value string) db.AccessKey {
	t.Helper()

	key := db.AccessKey{Name: name, Type: db.AccessKeyString, String: value, ProjectID: &f.project.ID}
	require.NoError(t, server.NewAccessKeyEncryptionService(f.store, f.store, f.store, f.store).SerializeSecret(&key))
	key, err := f.store.CreateAccessKey(key)
	require.NoError(t, err)
	return key
}

// addMcpInventory posts an mcp inventory and returns the response.
func (f resourceFixture) addMcpInventory(t *testing.T, servers string) (*httptest.ResponseRecorder, db.Inventory) {
	t.Helper()

	body := fmt.Sprintf(`{"name":"agent mcp","project_id":%d,"type":"mcp","mcp_servers":%s}`, f.project.ID, servers)
	r, _ := f.request(http.MethodPost, body, nil, nil)
	w := httptest.NewRecorder()
	AddInventory(w, r)

	var inv db.Inventory
	if w.Code == http.StatusCreated {
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &inv))
	}
	return w, inv
}

// putInventory sends PUT for an existing inventory with the given body.
func (f resourceFixture) putInventory(t *testing.T, inv db.Inventory, body string) *httptest.ResponseRecorder {
	t.Helper()

	stored, err := f.store.GetInventory(f.project.ID, inv.ID)
	require.NoError(t, err)

	r, _ := f.request(http.MethodPut, body, map[string]any{"inventory": stored}, nil)
	w := httptest.NewRecorder()
	UpdateInventory(w, r)
	return w
}

func mcpPutBody(f resourceFixture, inv db.Inventory, servers string) string {
	return fmt.Sprintf(`{"id":%d,"name":"agent mcp","project_id":%d,"type":"mcp","mcp_servers":%s}`, inv.ID, f.project.ID, servers)
}

func mcpServer(t *testing.T, servers []db.McpServer, name string) db.McpServer {
	t.Helper()
	for _, s := range servers {
		if s.Name == name {
			return s
		}
	}
	require.Failf(t, "server not found", "no server %q", name)
	return db.McpServer{}
}

func TestAddInventory_McpStoresServersWithTheirSecrets(t *testing.T) {
	f := newResourceFixture(t)
	key := f.addMcpTokenKey(t, "github token", mcpTestSecret)

	body := fmt.Sprintf(`{"name":"agent mcp","project_id":%d,"type":"mcp","mcp_servers":[
		{"name":"github","url":"https://mcp.example.com/github","enabled":true,"token_key_id":%d},
		{"name":"docs","url":"https://mcp.example.com/docs","enabled":false}]}`, f.project.ID, key.ID)
	r, rec := f.request(http.MethodPost, body, nil, nil)
	w := httptest.NewRecorder()
	AddInventory(w, r)

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	var inv db.Inventory
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &inv))
	assert.Equal(t, db.InventoryMcp, inv.Type)
	require.Len(t, inv.McpServers, 2)
	assert.Equal(t, &key.ID, mcpServer(t, inv.McpServers, "github").TokenKeyID)
	assert.Nil(t, mcpServer(t, inv.McpServers, "docs").TokenKeyID)
	assert.False(t, mcpServer(t, inv.McpServers, "docs").Enabled)

	created := only(t, rec, audit.ResourceInventoryCreate)
	assert.Equal(t, audit.InventoryMetadata{Type: "mcp", McpServers: 2}, created.Event.Metadata)
}

func TestGetInventory_McpListsServersWithoutTokenValues(t *testing.T) {
	f := newResourceFixture(t)
	key := f.addMcpTokenKey(t, "github token", mcpTestSecret)
	w, inv := f.addMcpInventory(t, fmt.Sprintf(`[
		{"name":"github","url":"https://mcp.example.com/github","enabled":true,"token_key_id":%d},
		{"name":"docs","url":"https://mcp.example.com/docs","enabled":true}]`, key.ID))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	stored, err := f.store.GetInventory(f.project.ID, inv.ID)
	require.NoError(t, err)

	r, _ := f.request(http.MethodGet, "", map[string]any{"inventory": stored}, nil)
	w = httptest.NewRecorder()
	GetInventory(w, r)

	require.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, w.Body.String(), mcpTestSecret)
	assert.NotContains(t, w.Body.String(), *key.Secret, "nor the encrypted value")
	assert.Contains(t, w.Body.String(), `"token_key_id":null`)

	var got db.Inventory
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, inv.McpServers, got.McpServers)
	assert.Equal(t, &key.ID, mcpServer(t, got.McpServers, "github").TokenKeyID)
}

func TestUpdateInventory_McpTokenAndServerChanges(t *testing.T) {
	f := newResourceFixture(t)
	first := f.addMcpTokenKey(t, "first", "a")
	second := f.addMcpTokenKey(t, "second", "b")

	w, inv := f.addMcpInventory(t, fmt.Sprintf(`[
		{"name":"github","url":"https://mcp.example.com/github","enabled":true,"token_key_id":%d},
		{"name":"docs","url":"https://mcp.example.com/docs","enabled":true,"token_key_id":%d},
		{"name":"jira","url":"https://mcp.example.com/jira","enabled":true,"token_key_id":%d}]`,
		first.ID, first.ID, first.ID))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	github := mcpServer(t, inv.McpServers, "github")
	docs := mcpServer(t, inv.McpServers, "docs")

	// github: another secret; docs: no token and disabled; jira: left out of
	// the list, so deleted.
	stored, err := f.store.GetInventory(f.project.ID, inv.ID)
	require.NoError(t, err)
	r, rec := f.request(http.MethodPut, mcpPutBody(f, inv, fmt.Sprintf(`[
		{"id":%d,"name":"github","url":"https://mcp.example.com/github","enabled":true,"token_key_id":%d},
		{"id":%d,"name":"docs","url":"https://mcp.example.com/docs","enabled":false,"token_key_id":null}]`,
		github.ID, second.ID, docs.ID)),
		map[string]any{"inventory": stored}, nil)
	w = httptest.NewRecorder()
	UpdateInventory(w, r)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	servers, err := f.store.GetMcpServers(f.project.ID, inv.ID)
	require.NoError(t, err)
	require.Len(t, servers, 2)
	assert.Equal(t, github.ID, mcpServer(t, servers, "github").ID)
	assert.Equal(t, &second.ID, mcpServer(t, servers, "github").TokenKeyID)
	assert.Nil(t, mcpServer(t, servers, "docs").TokenKeyID)
	assert.False(t, mcpServer(t, servers, "docs").Enabled)

	// The secrets belong to the project and stay.
	_, err = f.store.GetAccessKey(f.project.ID, first.ID)
	assert.NoError(t, err)

	updated := only(t, rec, audit.ResourceInventoryUpdate)
	assert.Equal(t, audit.InventoryMetadata{Type: "mcp", McpServers: 2}, updated.Event.Metadata)
}

func TestUpdateInventory_McpWithoutServersKeepsThem(t *testing.T) {
	f := newResourceFixture(t)
	key := f.addMcpTokenKey(t, "github token", "x")
	w, inv := f.addMcpInventory(t, fmt.Sprintf(
		`[{"name":"github","url":"https://mcp.example.com/github","enabled":true,"token_key_id":%d}]`, key.ID))
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	w = f.putInventory(t, inv, fmt.Sprintf(`{"id":%d,"name":"renamed","project_id":%d,"type":"mcp"}`, inv.ID, f.project.ID))
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	read, err := f.store.GetInventory(f.project.ID, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, "renamed", read.Name)

	servers, err := f.store.GetMcpServers(f.project.ID, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, inv.McpServers, servers)

	// An empty list, unlike no list, removes them.
	w = f.putInventory(t, inv, mcpPutBody(f, inv, `[]`))
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	servers, err = f.store.GetMcpServers(f.project.ID, inv.ID)
	require.NoError(t, err)
	assert.Empty(t, servers)
}

// A server of another inventory can not be taken over by naming its ID, and
// the failed request changes nothing.
func TestUpdateInventory_McpForeignServerIDIsRejected(t *testing.T) {
	f := newResourceFixture(t)
	w, own := f.addMcpInventory(t, `[{"name":"github","url":"https://mcp.example.com/github","enabled":true}]`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	w, foreign := f.addMcpInventory(t, `[{"name":"secret","url":"https://mcp.example.com/secret","enabled":true}]`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	w = f.putInventory(t, own, mcpPutBody(f, own, fmt.Sprintf(
		`[{"id":%d,"name":"stolen","url":"https://evil.example.com","enabled":true}]`, foreign.McpServers[0].ID)))
	assert.Equal(t, http.StatusBadRequest, w.Code)

	servers, err := f.store.GetMcpServers(f.project.ID, own.ID)
	require.NoError(t, err)
	assert.Equal(t, own.McpServers, servers)

	servers, err = f.store.GetMcpServers(f.project.ID, foreign.ID)
	require.NoError(t, err)
	assert.Equal(t, foreign.McpServers, servers)
}

// Only a string secret from the Key Store of the project may be a token: the
// API must not send anything else to a URL the caller picks. The refused
// request changes nothing and is not audited.
func TestInventory_McpRejectsWrongTokenKeys(t *testing.T) {
	f := newResourceFixture(t)
	other, err := f.store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)

	newKey := func(projectID int, keyType db.AccessKeyType, owner db.AccessKeyOwner) int {
		secret := "encrypted"
		key, err := f.store.CreateAccessKey(db.AccessKey{
			Name: "k", Type: keyType, Owner: owner, ProjectID: &projectID, Secret: &secret,
		})
		require.NoError(t, err)
		return key.ID
	}

	w, inv := f.addMcpInventory(t, `[{"name":"github","url":"https://mcp.example.com/github","enabled":true}]`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	tests := []struct {
		name    string
		keyID   int
		errText string
	}{
		{"missing", 9999, "secret 9999 not found in the project"},
		{"another project", newKey(other.ID, db.AccessKeyString, db.AccessKeyShared), "not found in the project"},
		{"environment", newKey(f.project.ID, db.AccessKeyString, db.AccessKeyEnvironment), "not found in the project"},
		{"variable", newKey(f.project.ID, db.AccessKeyString, db.AccessKeyVariable), "not found in the project"},
		{"storage", newKey(f.project.ID, db.AccessKeyString, db.AccessKeySecretStorage), "not found in the project"},
		{"task", newKey(f.project.ID, db.AccessKeyString, db.AccessKeyTaskSecret), "not found in the project"},
		{"ssh", newKey(f.project.ID, db.AccessKeySSH, db.AccessKeyShared), "must be a secret of type string"},
		{"login and password", newKey(f.project.ID, db.AccessKeyLoginPassword, db.AccessKeyShared), "must be a secret of type string"},
		{"none", f.key.ID, "must be a secret of type string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			servers := fmt.Sprintf(`[{"name":"docs","url":"https://evil.example.com","enabled":true,"token_key_id":%d}]`, tt.keyID)

			body := fmt.Sprintf(`{"name":"m","project_id":%d,"type":"mcp","mcp_servers":%s}`, f.project.ID, servers)
			r, rec := f.request(http.MethodPost, body, nil, nil)
			w := httptest.NewRecorder()
			AddInventory(w, r)
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), tt.errText)
			assert.Empty(t, rec.All())

			w = f.putInventory(t, inv, mcpPutBody(f, inv, servers))
			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.Contains(t, w.Body.String(), tt.errText)
		})
	}

	inventories, err := f.store.GetInventories(f.project.ID, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	assert.Len(t, inventories, 1, "no inventory is left behind")

	stored, err := f.store.GetMcpServers(f.project.ID, inv.ID)
	require.NoError(t, err)
	assert.Equal(t, inv.McpServers, stored)
}

func TestAddInventory_McpRejectsInvalidRequests(t *testing.T) {
	f := newResourceFixture(t)
	pid := f.project.ID

	tests := []struct {
		name string
		body string
	}{
		{"inventory text", fmt.Sprintf(`{"name":"m","project_id":%d,"type":"mcp","inventory":"[all]"}`, pid)},
		{"ssh key", fmt.Sprintf(`{"name":"m","project_id":%d,"type":"mcp","ssh_key_id":%d}`, pid, f.key.ID)},
		{"servers on static", fmt.Sprintf(`{"name":"m","project_id":%d,"type":"static","inventory":"[all]","mcp_servers":[{"name":"x","url":"https://mcp.example.com","enabled":true}]}`, pid)},
		{"stdio url", fmt.Sprintf(`{"name":"m","project_id":%d,"type":"mcp","mcp_servers":[{"name":"x","url":"file:///bin/sh","enabled":true}]}`, pid)},
		{"credentials in url", fmt.Sprintf(`{"name":"m","project_id":%d,"type":"mcp","mcp_servers":[{"name":"x","url":"https://u:p@mcp.example.com","enabled":true}]}`, pid)},
		{"bad name", fmt.Sprintf(`{"name":"m","project_id":%d,"type":"mcp","mcp_servers":[{"name":"a b","url":"https://mcp.example.com","enabled":true}]}`, pid)},
		{"duplicate names", fmt.Sprintf(`{"name":"m","project_id":%d,"type":"mcp","mcp_servers":[{"name":"x","url":"https://a.example.com","enabled":true},{"name":"x","url":"https://b.example.com","enabled":true}]}`, pid)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, rec := f.request(http.MethodPost, tt.body, nil, nil)
			w := httptest.NewRecorder()
			AddInventory(w, r)

			assert.Equal(t, http.StatusBadRequest, w.Code, w.Body.String())
			assert.Empty(t, rec.All())
		})
	}

	inventories, err := f.store.GetInventories(pid, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	assert.Empty(t, inventories)
}

func TestUpdateInventory_TypeCanNotSwitchToOrFromMcp(t *testing.T) {
	f := newResourceFixture(t)

	w, mcp := f.addMcpInventory(t, `[{"name":"github","url":"https://mcp.example.com/github","enabled":true}]`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	static, err := f.store.CreateInventory(db.Inventory{ProjectID: f.project.ID, Name: "hosts", Type: db.InventoryStatic, Inventory: "[all]"})
	require.NoError(t, err)

	t.Run("mcp to static", func(t *testing.T) {
		w := f.putInventory(t, mcp, fmt.Sprintf(`{"id":%d,"name":"x","project_id":%d,"type":"static","inventory":"[all]"}`, mcp.ID, f.project.ID))
		assert.Equal(t, http.StatusBadRequest, w.Code)

		read, err := f.store.GetInventory(f.project.ID, mcp.ID)
		require.NoError(t, err)
		assert.Equal(t, db.InventoryMcp, read.Type)
	})

	t.Run("static to mcp", func(t *testing.T) {
		w := f.putInventory(t, static, fmt.Sprintf(`{"id":%d,"name":"x","project_id":%d,"type":"mcp","mcp_servers":[]}`, static.ID, f.project.ID))
		assert.Equal(t, http.StatusBadRequest, w.Code)

		read, err := f.store.GetInventory(f.project.ID, static.ID)
		require.NoError(t, err)
		assert.Equal(t, db.InventoryStatic, read.Type)
	})
}

func TestUpdateInventory_McpIDMustMatchURL(t *testing.T) {
	f := newResourceFixture(t)
	w, inv := f.addMcpInventory(t, `[]`)
	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())

	w = f.putInventory(t, inv, fmt.Sprintf(`{"id":%d,"name":"x","project_id":%d,"type":"mcp","mcp_servers":[]}`, inv.ID+100, f.project.ID))
	assert.Equal(t, http.StatusBadRequest, w.Code)
}
