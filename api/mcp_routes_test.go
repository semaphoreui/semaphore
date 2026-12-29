package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
)

// The MCP routes as the router mounts them. With MCP switched off — and in a
// build without MCP, whatever the config — every one of them answers 501; the
// tools list is a REST route and asks for a sign-in first.
func TestRoute_MCPSwitchedOff(t *testing.T) {
	store := setupSessionTest(t)
	util.Config.Debugging = &util.DebuggingConfig{}
	util.Config.Galaxy = &util.GalaxyConfig{}
	util.Config.MCP = &util.MCPConfig{Enabled: false}
	user := createUserOptionsTestUser(t, store, "user")
	router := Route(store, fakeGlobalRoleStore{}, nil, nil, fakeRoleMappingStore{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, noLicense{}, nil, nil, nil, nil, nil)

	send := func(method, path string, signedIn bool) *httptest.ResponseRecorder {
		r := helpers.SetContextValue(httptest.NewRequest(method, path, nil), "store", store)
		if signedIn {
			r = addSessionCookie(t, store, r, user, db.SessionVerificationNone)
		}
		w := httptest.NewRecorder()
		router.ServeHTTP(w, r)
		return w
	}

	for _, path := range []string{"/api/mcp/project", "/api/mcp/admin"} {
		w := send(http.MethodPost, path, false)
		assert.Equal(t, http.StatusNotImplemented, w.Code, path)
		assert.Equal(t, "no-store", w.Header().Get("Cache-Control"), path)
	}

	assert.Equal(t, http.StatusUnauthorized, send(http.MethodGet, "/api/mcp/tools", false).Code,
		"the tools list is behind the REST sign-in")
	w := send(http.MethodGet, "/api/mcp/tools", true)
	assert.Equal(t, http.StatusNotImplemented, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json", "a REST error")

	// The tokens of both types are behind the REST sign-in too.
	for _, route := range [][2]string{
		{http.MethodGet, "/api/user/tokens"},
		{http.MethodPost, "/api/user/tokens"},
		{http.MethodDelete, "/api/user/tokens/abcdef"},
	} {
		assert.Equal(t, http.StatusUnauthorized, send(route[0], route[1], false).Code, route)
	}
	assert.Equal(t, http.StatusOK, send(http.MethodGet, "/api/user/tokens", true).Code)
}
