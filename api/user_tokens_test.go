package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The tests here check the tokens the route issues against REST authentication; the route itself
// is covered in user_tokens_controller_test.go.

func TestCreateToken_APITokenSignsInToREST(t *testing.T) {
	store := setupSessionTest(t)
	user := createUserOptionsTestUser(t, store, "alice")

	r, _ := userRequest(store, http.MethodPost, "/api/user/tokens", `{"name":"ci"}`, user, user)
	w := httptest.NewRecorder()
	newUserTokenController(false, nil).CreateToken(w, r)

	require.Equal(t, http.StatusCreated, w.Code)
	var token db.APIToken
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &token))
	assert.Regexp(t, `^[a-z0-9_-]{43}=$`, token.ID)

	ok, req := authenticationHandler(httptest.NewRecorder(), bearerRequest(store, token.ID))
	require.True(t, ok)
	assert.Equal(t, user.ID, helpers.UserFromContext(req).ID)
	assert.Equal(t, audit.UserActor(user.ID, "alice", audit.AuthAPIToken, audit.TokenFingerprint(token.ID)), audit.ActorFrom(req.Context()))
}

// MCP tools call REST with the token of the MCP request, so REST takes the MCP tokens the route
// issues as well; the audit tells them apart.
func TestCreateToken_MCPTokenSignsInToREST(t *testing.T) {
	store := setupSessionTest(t)
	user := createUserOptionsTestUser(t, store, "alice")
	controller := newUserTokenController(true, activeLicense{})
	controller.getFeatures = func(*db.User, string) pro_interfaces.Features { return pro_interfaces.Features{MCP: true} }

	r, _ := userRequest(store, http.MethodPost, "/api/user/tokens", `{"name":"agent","type":"mcp"}`, user, user)
	w := httptest.NewRecorder()
	controller.CreateToken(w, r)

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var token db.APIToken
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &token))
	assert.Equal(t, db.APITokenTypeMCP, token.Type)

	ok, req := authenticationHandler(httptest.NewRecorder(), bearerRequest(store, token.ID))
	require.True(t, ok)
	assert.Equal(t, audit.UserActor(user.ID, "alice", audit.AuthMCPToken, audit.TokenFingerprint(token.ID)), audit.ActorFrom(req.Context()))
}

func TestAuthentication_MCPTokenActor(t *testing.T) {
	store := setupSessionTest(t)
	user := createUserOptionsTestUser(t, store, "alice")
	_, err := store.CreateAPIToken(db.APITokenTypeMCP, db.APIToken{ID: "mcptoken1234567890", UserID: user.ID, Name: "agent"})
	require.NoError(t, err)

	r, rec := withAuditRecorder(bearerRequest(store, "mcptoken1234567890"))
	ok, req := authenticationHandler(httptest.NewRecorder(), r)

	require.True(t, ok)
	assert.Empty(t, rec.All())
	assert.Equal(t, audit.UserActor(user.ID, "alice", audit.AuthMCPToken, audit.TokenFingerprint("mcptoken1234567890")), audit.ActorFrom(req.Context()))
}

func TestAuthentication_ExpiredMCPTokenIsRefused(t *testing.T) {
	store := setupSessionTest(t)
	user := createUserOptionsTestUser(t, store, "alice")
	past := time.Now().Add(-time.Hour)
	_, err := store.CreateAPIToken(db.APITokenTypeMCP, db.APIToken{ID: "mcptoken1234567890", UserID: user.ID, ExpiresAt: &past, Name: "agent"})
	require.NoError(t, err)

	r, rec := withAuditRecorder(bearerRequest(store, "mcptoken1234567890"))
	w := httptest.NewRecorder()
	ok, _ := authenticationHandler(w, r)

	assert.False(t, ok)
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	rejected := onlyEvent(t, rec, audit.AuthAPITokenReject)
	assert.Equal(t, audit.ReasonTokenExpired, rejected.Event.Reason)
	assert.Equal(t, &audit.Target{Type: audit.TargetMCPToken, ID: audit.TokenFingerprint("mcptoken1234567890")}, rejected.Event.Target)
}
