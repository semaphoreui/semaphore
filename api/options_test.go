package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// optionsTest adds to globalRolesTest the two callers /options tells apart: a system manager and a system
// manager who also manages the subscription.
type optionsTest struct {
	globalRolesTest
	operator db.User // manages the system
	owner    db.User // manages the system and the subscription
}

func newOptionsTest(t *testing.T) optionsTest {
	t.Helper()
	f := optionsTest{globalRolesTest: newGlobalRolesTest(t)}
	f.operator = createUserOptionsTestUser(t, f.store, "operator")
	f.roles.permissions[f.operator.ID] = db.CanManageGlobalSystem
	f.owner = createUserOptionsTestUser(t, f.store, "owner")
	f.roles.permissions[f.owner.ID] = db.CanManageGlobalSystem | db.CanManageGlobalSubscription
	require.NoError(t, f.store.SetOption(db.OptionSubscriptionKey, "old-key"))
	require.NoError(t, f.store.SetOption(db.OptionSubscriptionToken, "old-token"))
	return f
}

func TestSetOption_SubscriptionOptionsNeedTheSubscriptionPermission(t *testing.T) {
	tests := []struct {
		name     string
		actor    func(f optionsTest) db.User
		key      string
		stored   string // the option that must hold the value afterwards
		wantCode int
		want     string
	}{
		{"system manager, the key", func(f optionsTest) db.User { return f.operator }, "subscription_key", db.OptionSubscriptionKey, http.StatusForbidden, "old-key"},
		{"system manager, the token", func(f optionsTest) db.User { return f.operator }, "subscription_token", db.OptionSubscriptionToken, http.StatusForbidden, "old-token"},
		{"system manager, another case", func(f optionsTest) db.User { return f.operator }, "Subscription_Key", db.OptionSubscriptionKey, http.StatusForbidden, "old-key"},
		{"subscription manager", func(f optionsTest) db.User { return f.owner }, "subscription_key", db.OptionSubscriptionKey, http.StatusOK, "new"},
		{"admin", func(f optionsTest) db.User { return f.root }, "subscription_token", db.OptionSubscriptionToken, http.StatusOK, "new"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOptionsTest(t)
			body, err := json.Marshal(db.Option{Key: tt.key, Value: "new"})
			require.NoError(t, err)
			r, rec := withAuditRecorder(f.request(http.MethodPost, "/api/options", string(body), tt.actor(f)))
			w := httptest.NewRecorder()

			setOption(w, r)

			assert.Equal(t, tt.wantCode, w.Code)
			value, err := f.store.GetOption(tt.stored)
			require.NoError(t, err)
			assert.Equal(t, tt.want, value)
			if tt.wantCode != http.StatusForbidden {
				assert.Empty(t, denials(rec))
				return
			}
			assert.Empty(t, w.Body.String())
			denied := denials(rec)
			require.Len(t, denied, 1)
			assert.Equal(t, audit.DenyMetadata{Method: http.MethodPost, Permission: "global.subscription.manage"}, denied[0].Event.Metadata)
		})
	}
}

func TestSetOption_OtherOptionsNeedNoSubscriptionPermission(t *testing.T) {
	f := newOptionsTest(t)
	r, rec := withAuditRecorder(f.request(http.MethodPost, "/api/options", `{"key":"some.option","value":"1"}`, f.operator))
	w := httptest.NewRecorder()

	setOption(w, r)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Empty(t, denials(rec))
	value, err := f.store.GetOption("some.option")
	require.NoError(t, err)
	assert.Equal(t, "1", value)
}

// MySQL ignores trailing spaces and accents when it compares keys, so such a key could be the subscription row.
func TestSetOption_RefusesKeysOutsideTheFormat(t *testing.T) {
	for _, key := range []string{"subscription_key ", "sübscription_key", "some key", ""} {
		t.Run(key, func(t *testing.T) {
			f := newOptionsTest(t)
			body, err := json.Marshal(db.Option{Key: key, Value: "new"})
			require.NoError(t, err)
			r, rec := withAuditRecorder(f.request(http.MethodPost, "/api/options", string(body), f.root))
			w := httptest.NewRecorder()

			setOption(w, r)

			assert.Equal(t, http.StatusBadRequest, w.Code)
			assert.JSONEq(t, `{"error":"Invalid option key"}`, w.Body.String())
			assert.Empty(t, rec.All())
			value, err := f.store.GetOption(db.OptionSubscriptionKey)
			require.NoError(t, err)
			assert.Equal(t, "old-key", value)
		})
	}
}

func TestGetOptions_HidesSubscriptionOptionsWithoutThePermission(t *testing.T) {
	tests := []struct {
		name     string
		actor    func(f optionsTest) db.User
		wantSeen bool
	}{
		{"system manager", func(f optionsTest) db.User { return f.operator }, false},
		{"subscription manager", func(f optionsTest) db.User { return f.owner }, true},
		{"admin", func(f optionsTest) db.User { return f.root }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newOptionsTest(t)
			require.NoError(t, f.store.SetOption("some.option", "1"))
			w := httptest.NewRecorder()

			getOptions(w, f.request(http.MethodGet, "/api/options", "", tt.actor(f)))

			require.Equal(t, http.StatusOK, w.Code)
			var options map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &options))
			assert.Equal(t, "1", options["some.option"])
			_, hasKey := options[db.OptionSubscriptionKey]
			_, hasToken := options[db.OptionSubscriptionToken]
			assert.Equal(t, tt.wantSeen, hasKey)
			assert.Equal(t, tt.wantSeen, hasToken)
		})
	}
}
