package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
	proFeatures "github.com/semaphoreui/semaphore/pro/pkg/features"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	log "github.com/sirupsen/logrus"
)

// userTokenController serves the routes where a user manages their own tokens
// of every type — REST API and MCP — in one list, with the same rights and
// optional expiry. The REST API accepts an MCP token whatever the license, so
// listing and revoking work in every build and state: a user who lost MCP —
// the license, the Pro seat or the switch — still revokes their tokens. Only
// issuing an MCP token needs MCP switched on and allowed by the license.
type userTokenController struct {
	mcpEnabled   bool
	subscription pro_interfaces.SubscriptionService
	// getFeatures is the build's feature table (pro/pkg/features); tests substitute their own.
	getFeatures func(user *db.User, plan string) pro_interfaces.Features
}

func newUserTokenController(mcpEnabled bool, subscription pro_interfaces.SubscriptionService) *userTokenController {
	return &userTokenController{mcpEnabled: mcpEnabled, subscription: subscription, getFeatures: proFeatures.GetFeatures}
}

// requestedTokenType reads a token type from the client; an empty value means
// fallback. It reports false for a type the server does not know.
func requestedTokenType(raw string, fallback db.APITokenType) (db.APITokenType, bool) {
	if raw == "" {
		return fallback, true
	}
	tokenType := db.APITokenType(raw)
	return tokenType, tokenType.IsValid()
}

func userTokenTarget(token db.APIToken) *audit.Target {
	targetType := audit.TargetAPIToken
	if token.Type == db.APITokenTypeMCP {
		targetType = audit.TargetMCPToken
	}
	return &audit.Target{Type: targetType, ID: audit.TokenFingerprint(token.ID), Name: token.Name}
}

// GetTokens lists the user's tokens of every type, newest first, each with its
// type and the first 8 characters of its value.
func (c *userTokenController) GetTokens(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "user").(*db.User)

	tokens, err := helpers.Store(r).GetAPITokens(user.ID, db.APITokenTypeAny)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	for i := range tokens {
		if len(tokens[i].ID) >= 8 {
			tokens[i].ID = tokens[i].ID[:8]
		}
		// If ID is shorter than 8 chars, leave it as-is
	}

	helpers.WriteJSON(w, http.StatusOK, tokens)
}

// CreateToken issues a token of the type in the body, a REST API token when
// the body names none. The token value is returned once, in this response.
func (c *userTokenController) CreateToken(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "user").(*db.User)

	var body struct {
		Name      string     `json:"name"`
		ExpiresAt *time.Time `json:"expires_at"`
		Type      string     `json:"type"`
	}
	// The body is read whatever ContentLength says: a chunked request reports -1 and still has
	// one. An empty body is io.EOF and issues a REST API token.
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil && err != io.EOF {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	tokenType, ok := requestedTokenType(body.Type, db.APITokenTypeAPI)
	if !ok {
		helpers.WriteErrorStatus(w, "Unknown token type", http.StatusBadRequest)
		return
	}
	if tokenType == db.APITokenTypeMCP && !c.mayIssueMCPToken(w, r, user) {
		return
	}

	if body.ExpiresAt != nil && !body.ExpiresAt.After(tz.Now()) {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	tokenID, err := db.NewUserTokenID()
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	token, err := helpers.Store(r).CreateAPIToken(tokenType, db.APIToken{
		ID:        tokenID,
		UserID:    user.ID,
		Expired:   false,
		ExpiresAt: body.ExpiresAt,
		Name:      body.Name,
	})
	if err != nil {
		panic(err)
	}

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:   audit.IAMAPITokenCreate,
		Target: userTokenTarget(token),
	})

	helpers.WriteJSON(w, http.StatusCreated, token)
}

// mayIssueMCPToken checks that MCP is switched on and that the license gives
// it to the user. When it does not, it has answered the request and reports false.
func (c *userTokenController) mayIssueMCPToken(w http.ResponseWriter, r *http.Request, user *db.User) bool {
	// Switched off, the server has no MCP endpoint to issue a token for. A build
	// without MCP passes here when switched on, and the license check refuses.
	if !c.mcpEnabled {
		helpers.WriteErrorStatus(w, "MCP is switched off on this server", http.StatusNotFound)
		return false
	}

	// The plan is read on every request, so a license or a seat that changes
	// takes effect at once and on every node alike.
	plan, err := proFeatures.CurrentPlan(c.subscription)
	if err != nil {
		log.WithError(err).WithField("context", "mcp").Error("Failed to read the subscription plan")
		helpers.WriteErrorStatus(w, "Failed to read the subscription plan", http.StatusInternalServerError)
		return false
	}
	if !c.getFeatures(user, plan).MCP {
		helpers.RecordDenied(r, pro_interfaces.MCPLicenseFeature, 0)
		helpers.WriteErrorStatus(w, pro_interfaces.MCPNeedsLicense, http.StatusForbidden)
		return false
	}
	return true
}

// DeleteToken revokes the user's tokens whose value starts with the prefix in
// the route — of every type, or of the type in the query. A prefix that
// matches nothing answers 204 as well: revoking is idempotent, and the route
// has always answered so.
func (c *userTokenController) DeleteToken(w http.ResponseWriter, r *http.Request) {
	user := helpers.GetFromContext(r, "user").(*db.User)

	tokenType, ok := requestedTokenType(r.URL.Query().Get("type"), db.APITokenTypeAny)
	if !ok {
		helpers.WriteErrorStatus(w, "Unknown token type", http.StatusBadRequest)
		return
	}

	tokens, err := helpers.Store(r).GetAPITokensByPrefix(user.ID, mux.Vars(r)["token_id"], tokenType)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	for _, token := range tokens {
		err = helpers.Store(r).DeleteAPIToken(user.ID, token.ID)
		// Another request deleted it between the lookup and here.
		if errors.Is(err, db.ErrNotFound) {
			continue
		}
		if err != nil {
			helpers.WriteError(w, err)
			return
		}
		helpers.Audit(r).Record(r.Context(), audit.Event{
			Kind:   audit.IAMAPITokenDelete,
			Target: userTokenTarget(token),
		})
	}

	w.WriteHeader(http.StatusNoContent)
}
