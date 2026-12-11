package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/services/audit/audittest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const mcpTestToken = "mcptoken1234567890"

type activeLicense struct {
	pro_interfaces.SubscriptionService
}

func (activeLicense) GetToken() (pro_interfaces.SubscriptionToken, error) {
	return pro_interfaces.SubscriptionToken{State: "active", Plan: "pro4"}, nil
}

type failingLicense struct {
	pro_interfaces.SubscriptionService
}

func (failingLicense) GetToken() (pro_interfaces.SubscriptionToken, error) {
	return pro_interfaces.SubscriptionToken{}, errors.New("database is down")
}

type tokensFixture struct {
	store      *sql.SqlDb
	controller *userTokenController
	router     *mux.Router
	alice      db.User
}

// newTokensFixture gives MCP to every user when mcpAllowed is set, and to nobody otherwise.
func newTokensFixture(t *testing.T, mcpEnabled bool, mcpAllowed bool) tokensFixture {
	t.Helper()
	return newTokensFixtureOf(t, mcpEnabled, activeLicense{}, mcpAllowed)
}

func newTokensFixtureOf(t *testing.T, mcpEnabled bool, license pro_interfaces.SubscriptionService, mcpAllowed bool) tokensFixture {
	t.Helper()
	store := sql.InitConfigCreateTestStore()
	alice, err := store.CreateUserWithoutPassword(db.User{Username: "alice", Name: "Alice", Email: "alice@e.st"})
	require.NoError(t, err)

	controller := newUserTokenController(mcpEnabled, license)
	controller.getFeatures = func(*db.User, string) pro_interfaces.Features {
		return pro_interfaces.Features{MCP: mcpAllowed}
	}
	router := mux.NewRouter()
	router.Path("/api/user/tokens").HandlerFunc(controller.GetTokens).Methods(http.MethodGet)
	router.Path("/api/user/tokens").HandlerFunc(controller.CreateToken).Methods(http.MethodPost)
	router.Path("/api/user/tokens/{token_id}").HandlerFunc(controller.DeleteToken).Methods(http.MethodDelete)
	return tokensFixture{store: store, controller: controller, router: router, alice: alice}
}

// send performs the request as alice; authentication is not under test here.
func (f tokensFixture) send(method string, path string, body string) (*httptest.ResponseRecorder, *audittest.Recorder) {
	return f.sendRequest(httptest.NewRequest(method, path, strings.NewReader(body)))
}

func (f tokensFixture) sendRequest(r *http.Request) (*httptest.ResponseRecorder, *audittest.Recorder) {
	r = helpers.SetContextValue(r, "store", f.store)
	r = helpers.SetContextValue(r, "user", &f.alice)
	rec := &audittest.Recorder{}
	r = helpers.SetContextValue(r, "audit", rec)
	w := httptest.NewRecorder()
	f.router.ServeHTTP(w, r)
	return w, rec
}

func (f tokensFixture) tokens(t *testing.T, tokenType db.APITokenType) []db.APIToken {
	t.Helper()
	tokens, err := f.store.GetAPITokens(f.alice.ID, tokenType)
	require.NoError(t, err)
	return tokens
}

func (f tokensFixture) add(t *testing.T, tokenType db.APITokenType, id string, name string) {
	t.Helper()
	_, err := f.store.CreateAPIToken(tokenType, db.APIToken{ID: id, UserID: f.alice.ID, Name: name})
	require.NoError(t, err)
}

func listedTokens(t *testing.T, w *httptest.ResponseRecorder) []db.APIToken {
	t.Helper()
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())
	var listed []db.APIToken
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &listed))
	return listed
}

func TestUserTokens_IssueListRevokeEachType(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		tokenType  db.APITokenType
		targetType string
	}{
		{"REST API token", `{"name":"ci","type":"api"}`, db.APITokenTypeAPI, audit.TargetAPIToken},
		{"MCP token", `{"name":"agent","type":"mcp"}`, db.APITokenTypeMCP, audit.TargetMCPToken},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newTokensFixture(t, true, true)

			w, rec := f.send(http.MethodPost, "/api/user/tokens", tt.body)
			require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
			var issued db.APIToken
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &issued))
			tokenID := issued.ID
			assert.Regexp(t, `^[a-z0-9_-]{43}=$`, tokenID)
			assert.Equal(t, tt.tokenType, issued.Type, "the response says the type")

			stored, err := f.store.GetAPIToken(tokenID)
			require.NoError(t, err)
			assert.Equal(t, tt.tokenType, stored.Type)
			created, err := rec.Only(audit.IAMAPITokenCreate)
			require.NoError(t, err)
			assert.Equal(t, &audit.Target{Type: tt.targetType, ID: audit.TokenFingerprint(tokenID), Name: issued.Name}, created.Event.Target)

			w, _ = f.send(http.MethodGet, "/api/user/tokens", "")
			listed := listedTokens(t, w)
			require.Len(t, listed, 1)
			assert.Equal(t, tokenID[:8], listed[0].ID, "the list shows a prefix only")
			assert.Equal(t, tt.tokenType, listed[0].Type)

			w, rec = f.send(http.MethodDelete, "/api/user/tokens/"+tokenID[:8]+"?type="+string(tt.tokenType), "")
			assert.Equal(t, http.StatusNoContent, w.Code)
			deleted, err := rec.Only(audit.IAMAPITokenDelete)
			require.NoError(t, err)
			assert.Equal(t, &audit.Target{Type: tt.targetType, ID: audit.TokenFingerprint(tokenID), Name: issued.Name}, deleted.Event.Target)
			_, err = f.store.GetAPIToken(tokenID)
			assert.ErrorIs(t, err, db.ErrNotFound)
		})
	}
}

func TestUserTokens_TypeDefaultsToAPI(t *testing.T) {
	f := newTokensFixture(t, false, false)

	w, _ := f.send(http.MethodPost, "/api/user/tokens", `{"name":"ci"}`)

	require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	var issued db.APIToken
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &issued))
	assert.Equal(t, db.APITokenTypeAPI, issued.Type)
	stored, err := f.store.GetAPIToken(issued.ID)
	require.NoError(t, err)
	assert.Equal(t, db.APITokenTypeAPI, stored.Type)
}

// A chunked request has no ContentLength (-1); its body still names the type. With no body
// at all the token is a REST API one.
func TestUserTokens_BodyWithoutContentLength(t *testing.T) {
	tests := []struct {
		name      string
		body      string
		tokenType db.APITokenType
	}{
		{"chunked MCP request", `{"name":"agent","type":"mcp"}`, db.APITokenTypeMCP},
		{"no body", "", db.APITokenTypeAPI},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newTokensFixture(t, true, true)
			r := httptest.NewRequest(http.MethodPost, "/api/user/tokens", strings.NewReader(tt.body))
			r.ContentLength = -1

			w, _ := f.sendRequest(r)

			require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
			var issued db.APIToken
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &issued))
			assert.Equal(t, tt.tokenType, issued.Type)
		})
	}
}

// A REST API token needs neither MCP nor a license: the plan is not even read.
func TestUserTokens_APITokenNeedsNoMCP(t *testing.T) {
	f := newTokensFixtureOf(t, false, failingLicense{}, false)

	w, rec := f.send(http.MethodPost, "/api/user/tokens", `{"name":"ci","type":"api"}`)

	assert.Equal(t, http.StatusCreated, w.Code, w.Body.String())
	_, err := rec.Only(audit.IAMAPITokenCreate)
	assert.NoError(t, err)
	assert.Len(t, f.tokens(t, db.APITokenTypeAPI), 1)
}

func TestUserTokens_UnknownTypeIsRefused(t *testing.T) {
	f := newTokensFixture(t, true, true)
	f.add(t, db.APITokenTypeAPI, "abcdefgh1111", "rest")

	w, rec := f.send(http.MethodPost, "/api/user/tokens", `{"name":"x","type":"ssh"}`)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"Unknown token type"}`, w.Body.String())
	assert.Empty(t, rec.All())
	assert.Len(t, f.tokens(t, db.APITokenTypeAny), 1, "nothing is issued")

	w, rec = f.send(http.MethodDelete, "/api/user/tokens/abcdefgh?type=ssh", "")
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.JSONEq(t, `{"error":"Unknown token type"}`, w.Body.String())
	assert.Empty(t, rec.All())
	assert.Len(t, f.tokens(t, db.APITokenTypeAny), 1, "nothing is revoked")
}

func TestUserTokens_ListsEveryTypeWithItsType(t *testing.T) {
	f := newTokensFixture(t, false, false)
	f.add(t, db.APITokenTypeAPI, "resttoken1234567890", "rest")
	f.add(t, db.APITokenTypeMCP, "mcptoken1234567890", "agent")

	w, _ := f.send(http.MethodGet, "/api/user/tokens", "")

	listed := listedTokens(t, w)
	var got []string
	for _, token := range listed {
		got = append(got, token.ID+" "+token.Name+" "+string(token.Type))
	}
	assert.ElementsMatch(t, []string{"resttoke rest api", "mcptoken agent mcp"}, got)
	for i := 1; i < len(listed); i++ {
		assert.False(t, listed[i].Created.After(listed[i-1].Created), "newest first")
	}
}

// The REST API accepts an MCP token whatever the license, so its owner lists and revokes it
// whatever the license, the seat and the switch say.
func TestUserTokens_MCPTokensListedAndRevokedWithoutMCP(t *testing.T) {
	tests := []struct {
		name       string
		mcpEnabled bool
		mcpAllowed bool
	}{
		{"MCP not allowed by the license", true, false},
		{"MCP switched off", false, true},
		{"both", false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newTokensFixture(t, tt.mcpEnabled, tt.mcpAllowed)
			f.add(t, db.APITokenTypeMCP, mcpTestToken, "agent")

			w, _ := f.send(http.MethodGet, "/api/user/tokens", "")
			listed := listedTokens(t, w)
			require.Len(t, listed, 1)
			assert.Equal(t, mcpTestToken[:8], listed[0].ID)
			assert.Equal(t, db.APITokenTypeMCP, listed[0].Type)

			w, rec := f.send(http.MethodDelete, "/api/user/tokens/"+mcpTestToken[:8]+"?type=mcp", "")
			assert.Equal(t, http.StatusNoContent, w.Code)
			_, err := rec.Only(audit.IAMAPITokenDelete)
			require.NoError(t, err)
			assert.Empty(t, f.tokens(t, db.APITokenTypeAny))
		})
	}
}

func TestUserTokens_MCPTokenNotIssuedWhileMCPIsOff(t *testing.T) {
	f := newTokensFixture(t, false, true)

	w, rec := f.send(http.MethodPost, "/api/user/tokens", `{"name":"agent","type":"mcp"}`)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.JSONEq(t, `{"error":"MCP is switched off on this server"}`, w.Body.String(), "a JSON error, as every other refusal")
	assert.Empty(t, rec.All())
	assert.Empty(t, f.tokens(t, db.APITokenTypeAny))
}

func TestUserTokens_IssuingMCPTokenNeedsMCPInTheLicense(t *testing.T) {
	f := newTokensFixture(t, true, false)

	w, rec := f.send(http.MethodPost, "/api/user/tokens", `{"name":"agent","type":"mcp"}`)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Contains(t, w.Body.String(), pro_interfaces.MCPNeedsLicense)
	assert.Empty(t, f.tokens(t, db.APITokenTypeAny))
	denied, err := rec.Only(audit.AuthAuthorizationDeny)
	require.NoError(t, err)
	assert.Equal(t, audit.ReasonForbidden, denied.Event.Reason)
	assert.Equal(t, audit.DenyMetadata{Method: http.MethodPost, Permission: pro_interfaces.MCPLicenseFeature}, denied.Event.Metadata)
}

// The plan and the user's seat decide; the build's feature table is asked with both.
func TestUserTokens_IssuingMCPTokenAsksTheFeatureTableWithThePlanAndTheUser(t *testing.T) {
	f := newTokensFixture(t, true, true)
	var askedUser string
	var askedPlan string
	f.controller.getFeatures = func(user *db.User, plan string) pro_interfaces.Features {
		askedUser, askedPlan = user.Username, plan
		return pro_interfaces.Features{}
	}

	w, _ := f.send(http.MethodPost, "/api/user/tokens", `{"name":"agent","type":"mcp"}`)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, "alice", askedUser)
	assert.Equal(t, "pro4", askedPlan)
}

func TestUserTokens_FailureToReadTheLicenseIssuesNoMCPToken(t *testing.T) {
	f := newTokensFixtureOf(t, true, failingLicense{}, true)

	w, rec := f.send(http.MethodPost, "/api/user/tokens", `{"name":"agent","type":"mcp"}`)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.JSONEq(t, `{"error":"Failed to read the subscription plan"}`, w.Body.String())
	assert.Empty(t, rec.All())
	assert.Empty(t, f.tokens(t, db.APITokenTypeAny))
}

// Two tokens of two types share a prefix: the type in the query revokes one of them, no type both.
func TestUserTokens_RevokeByPrefixFollowsTheTypeInTheQuery(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		deleted   []string
		surviving []string
	}{
		{"REST API tokens only", "?type=api", []string{"rest"}, []string{"abcdefgh2222"}},
		{"MCP tokens only", "?type=mcp", []string{"agent"}, []string{"abcdefgh1111"}},
		{"every type", "", []string{"rest", "agent"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newTokensFixture(t, true, true)
			f.add(t, db.APITokenTypeAPI, "abcdefgh1111", "rest")
			f.add(t, db.APITokenTypeMCP, "abcdefgh2222", "agent")
			f.add(t, db.APITokenTypeAPI, "zzzzzzzz3333", "other")

			w, rec := f.send(http.MethodDelete, "/api/user/tokens/abcdefgh"+tt.query, "")

			assert.Equal(t, http.StatusNoContent, w.Code)
			var recorded []string
			for _, got := range rec.All() {
				assert.Equal(t, audit.IAMAPITokenDelete, got.Event.Kind)
				recorded = append(recorded, got.Event.Target.Name)
			}
			assert.ElementsMatch(t, tt.deleted, recorded)
			for _, id := range tt.surviving {
				_, err := f.store.GetAPIToken(id)
				assert.NoError(t, err, "%s survives", id)
			}
			_, err := f.store.GetAPIToken("zzzzzzzz3333")
			assert.NoError(t, err, "another prefix is not touched")
		})
	}
}

// The audit tells the revoked tokens apart by type.
func TestUserTokens_RevokeRecordsTheTypeOfEachToken(t *testing.T) {
	f := newTokensFixture(t, true, true)
	f.add(t, db.APITokenTypeAPI, "abcdefgh1111", "rest")
	f.add(t, db.APITokenTypeMCP, "abcdefgh2222", "agent")

	w, rec := f.send(http.MethodDelete, "/api/user/tokens/abcdefgh", "")

	assert.Equal(t, http.StatusNoContent, w.Code)
	var targets []audit.Target
	for _, got := range rec.All() {
		targets = append(targets, *got.Event.Target)
	}
	assert.ElementsMatch(t, []audit.Target{
		{Type: audit.TargetAPIToken, ID: audit.TokenFingerprint("abcdefgh1111"), Name: "rest"},
		{Type: audit.TargetMCPToken, ID: audit.TokenFingerprint("abcdefgh2222"), Name: "agent"},
	}, targets)
}

// Revoking is idempotent: a prefix that matches none of the user's tokens answers 204, as the
// route always has.
func TestUserTokens_NoMatchIsNoContent(t *testing.T) {
	f := newTokensFixture(t, true, true)

	w, rec := f.send(http.MethodDelete, "/api/user/tokens/abcdefgh", "")

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Empty(t, rec.All())
}

func TestUserTokens_AreTheUsersOwn(t *testing.T) {
	f := newTokensFixture(t, true, true)
	bob, err := f.store.CreateUserWithoutPassword(db.User{Username: "bob", Name: "Bob", Email: "bob@e.st"})
	require.NoError(t, err)
	_, err = f.store.CreateAPIToken(db.APITokenTypeMCP, db.APIToken{ID: "abcdefgh3333", UserID: bob.ID, Name: "bob-agent"})
	require.NoError(t, err)
	_, err = f.store.CreateAPIToken(db.APITokenTypeAPI, db.APIToken{ID: "abcdefgh4444", UserID: bob.ID, Name: "bob-rest"})
	require.NoError(t, err)

	w, _ := f.send(http.MethodGet, "/api/user/tokens", "")
	assert.Empty(t, listedTokens(t, w), "alice does not see bob's tokens")

	w, rec := f.send(http.MethodDelete, "/api/user/tokens/abcdefgh", "")
	assert.Equal(t, http.StatusNoContent, w.Code, "none of alice's tokens matches")
	assert.Empty(t, rec.All())
	for _, id := range []string{"abcdefgh3333", "abcdefgh4444"} {
		_, err = f.store.GetAPIToken(id)
		assert.NoError(t, err, "alice cannot revoke bob's token %s", id)
	}
}

func TestUserTokens_RefuseBadInput(t *testing.T) {
	f := newTokensFixture(t, true, true)

	tests := []struct {
		name, method, path, body string
		code                     int
	}{
		{"expiry in the past", http.MethodPost, "/api/user/tokens", `{"name":"ci","expires_at":"2020-01-01T00:00:00Z"}`, http.StatusBadRequest},
		{"expiry in the past, MCP", http.MethodPost, "/api/user/tokens", `{"name":"agent","type":"mcp","expires_at":"2020-01-01T00:00:00Z"}`, http.StatusBadRequest},
		{"body is not JSON", http.MethodPost, "/api/user/tokens", `{"name":`, http.StatusBadRequest},
		// The store refuses a prefix shorter than 8 characters; helpers.WriteError
		// answers an unclassified error with 400.
		{"prefix too short", http.MethodDelete, "/api/user/tokens/abc", "", http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, rec := f.send(tt.method, tt.path, tt.body)
			assert.Equal(t, tt.code, w.Code)
			assert.Empty(t, rec.All())
		})
	}
	assert.Empty(t, f.tokens(t, db.APITokenTypeAny))
}
