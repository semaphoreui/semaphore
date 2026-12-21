package projects

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestKeyMiddleware_PassesSharedKeys(t *testing.T) {
	f := newResourceFixture(t)

	reached := false
	handler := KeyMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reached = true
	}))

	r, _ := f.request(http.MethodGet, "", nil, map[string]string{"key_id": strconv.Itoa(f.key.ID)})
	handler.ServeHTTP(httptest.NewRecorder(), r)

	assert.True(t, reached)
}

// A secret used as the token of an MCP server can not be deleted, and its refs
// name the inventory to change first.
func TestRemoveKey_UsedByMcpServer(t *testing.T) {
	f, ctrl := newKeyFixture(t)
	key := f.addMcpTokenKey(t, "github token", mcpTestSecret)

	inv, _, err := f.store.CreateMcpInventory(
		db.Inventory{ProjectID: f.project.ID, Name: "agent mcp", Type: db.InventoryMcp},
		[]db.McpServer{{Name: "github", URL: "https://mcp.example.com/github", TokenKeyID: &key.ID}})
	require.NoError(t, err)

	values := map[string]any{"accessKey": key}

	r, _ := f.request(http.MethodGet, "", values, nil)
	w := httptest.NewRecorder()
	GetKeyRefs(w, r)
	require.Equal(t, http.StatusOK, w.Code)
	var refs db.ObjectReferrers
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &refs))
	assert.Equal(t, []db.ObjectReferrer{{ID: inv.ID, Name: "agent mcp"}}, refs.Inventories)

	r, rec := f.request(http.MethodDelete, "", values, nil)
	w = httptest.NewRecorder()
	ctrl.RemoveKey(w, r)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"Access Key is in use","inUse":true}`, w.Body.String())
	assert.Empty(t, rec.All())

	require.NoError(t, f.store.DeleteInventory(f.project.ID, inv.ID))

	r, _ = f.request(http.MethodDelete, "", values, nil)
	w = httptest.NewRecorder()
	ctrl.RemoveKey(w, r)
	assert.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
}
