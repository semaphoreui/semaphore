package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newUserOptionsRequest(t *testing.T, store db.Store, user *db.User, method, body string) *http.Request {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, "/api/user/options", nil)
	} else {
		r = httptest.NewRequest(method, "/api/user/options", bytes.NewBufferString(body))
	}
	r = helpers.SetContextValue(r, "store", store)
	r = helpers.SetContextValue(r, "user", user)
	return r
}

func createUserOptionsTestUser(t *testing.T, store db.Store, username string) db.User {
	t.Helper()
	user, err := store.CreateUser(db.UserWithPwd{
		Pwd: "verystrongpassword1",
		User: db.User{
			Username: username,
			Name:     username,
			Email:    username + "@example.com",
		},
	})
	require.NoError(t, err)
	return user
}

func TestSetUserOption_AllowedKey(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "alice")

	r := newUserOptionsRequest(t, store, &user, http.MethodPost,
		`{"key":"nav.unpinnedItems","value":"[\"dashboard\"]"}`)
	w := httptest.NewRecorder()

	setUserOption(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	val, err := store.GetOption(db.UserOptionKey(user.ID, "nav.unpinnedItems"))
	require.NoError(t, err)
	assert.Equal(t, `["dashboard"]`, val)
}

func TestSetUserOption_LanguageKey(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "alice-lang")

	r := newUserOptionsRequest(t, store, &user, http.MethodPost,
		`{"key":"lang","value":"\"de\""}`,
	)
	w := httptest.NewRecorder()

	setUserOption(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	val, err := store.GetOption(db.UserOptionKey(user.ID, "lang"))
	require.NoError(t, err)
	assert.Equal(t, `"de"`, val)
}

func TestSetUserOption_LanguageSystemDefault(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "alice-system-lang")

	r := newUserOptionsRequest(t, store, &user, http.MethodPost,
		`{"key":"lang","value":"\"\""}`,
	)
	w := httptest.NewRecorder()

	setUserOption(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	val, err := store.GetOption(db.UserOptionKey(user.ID, "lang"))
	require.NoError(t, err)
	assert.Equal(t, `""`, val)
}

func TestSetUserOption_UnknownKey(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "bob")

	r := newUserOptionsRequest(t, store, &user, http.MethodPost,
		`{"key":"some.evil.key","value":"x"}`)
	w := httptest.NewRecorder()

	setUserOption(w, r)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	val, err := store.GetOption(db.UserOptionKey(user.ID, "some.evil.key"))
	require.NoError(t, err)
	assert.Empty(t, val)

	// nothing leaked into the global key either
	val, err = store.GetOption("some.evil.key")
	require.NoError(t, err)
	assert.Empty(t, val)
}

func TestGetUserOptions_StripsPrefix(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "carol")

	require.NoError(t, store.SetOption(db.UserOptionKey(user.ID, "nav.unpinnedItems"), `["history"]`))
	require.NoError(t, store.SetOption(db.UserOptionKey(user.ID, "lang"), `"fr"`))

	r := newUserOptionsRequest(t, store, &user, http.MethodGet, "")
	w := httptest.NewRecorder()

	getUserOptions(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	var res map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.Equal(t, map[string]string{
		"lang":              `"fr"`,
		"nav.unpinnedItems": `["history"]`,
	}, res)
}

func TestGetUserOptions_Isolation(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user1 := createUserOptionsTestUser(t, store, "dave")
	user2 := createUserOptionsTestUser(t, store, "erin")

	require.NoError(t, store.SetOption(db.UserOptionKey(user1.ID, "nav.unpinnedItems"), `["one"]`))
	require.NoError(t, store.SetOption(db.UserOptionKey(user2.ID, "nav.unpinnedItems"), `["two"]`))

	r := newUserOptionsRequest(t, store, &user1, http.MethodGet, "")
	w := httptest.NewRecorder()

	getUserOptions(w, r)

	var res map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
	assert.Equal(t, map[string]string{"nav.unpinnedItems": `["one"]`}, res)
}

func TestDeleteUser_RemovesOptions(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	admin := createUserOptionsTestUser(t, store, "admin")
	admin.Admin = true

	target := createUserOptionsTestUser(t, store, "frank")
	require.NoError(t, store.SetOption(db.UserOptionKey(target.ID, "nav.unpinnedItems"), `["x"]`))
	require.NoError(t, store.SetOption(db.UserOptionKey(target.ID, "lang"), `"uk"`))

	r := httptest.NewRequest(http.MethodDelete, "/api/users/1", nil)
	r = helpers.SetContextValue(r, "store", store)
	r = helpers.SetContextValue(r, "user", &admin)
	r = helpers.SetContextValue(r, "_user", target)
	w := httptest.NewRecorder()

	NewUsersController(nil).DeleteUser(w, r)

	assert.Equal(t, http.StatusNoContent, w.Code)

	val, err := store.GetOption(db.UserOptionKey(target.ID, "nav.unpinnedItems"))
	require.NoError(t, err)
	assert.Empty(t, val)

	val, err = store.GetOption(db.UserOptionKey(target.ID, "lang"))
	require.NoError(t, err)
	assert.Empty(t, val)
}

func TestSetUserOption_WhatsNewSeen(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "grace")

	r := newUserOptionsRequest(t, store, &user, http.MethodPost,
		`{"key":"whatsNew.seenVersion","value":"\"2.21\""}`)
	w := httptest.NewRecorder()

	setUserOption(w, r)

	assert.Equal(t, http.StatusOK, w.Code)

	val, err := store.GetOption(db.UserOptionKey(user.ID, db.UserOptionWhatsNewSeen))
	require.NoError(t, err)
	assert.Equal(t, `"2.21"`, val)
}

func TestSetUserOption_WhatsNewSeenRejectsOtherValues(t *testing.T) {
	const formatError = `whatsNew.seenVersion must be a release as a JSON string, for example "2.21"`
	const jsonError = "user option value must be valid JSON"

	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"text", `"abc"`, formatError},
		{"number", `2.21`, formatError},
		{"with patch", `"2.21.1"`, formatError},
		{"empty string", `""`, formatError},
		{"object", `{"version":"2.21"}`, formatError},
		{"array", `["2.21"]`, formatError},
		{"null", `null`, formatError},
		{"with v", `"v2.21"`, formatError},
		{"spaces", `" 2.21"`, formatError},
		{"too long number", `"2.12345"`, formatError},
		{"trailing newline", "\"2.21\"\n", formatError},
		{"markup", `"<b>2.21</b>"`, formatError},
		{"not JSON", `2.21.1`, jsonError},
	}

	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "heidi")
	other := createUserOptionsTestUser(t, store, "ivan")
	require.NoError(t, store.SetOption(db.UserOptionKey(user.ID, db.UserOptionWhatsNewSeen), `"2.20"`))
	require.NoError(t, store.SetOption(db.UserOptionKey(other.ID, db.UserOptionWhatsNewSeen), `"2.19"`))

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(db.Option{Key: db.UserOptionWhatsNewSeen, Value: tt.value})
			require.NoError(t, err)

			r := newUserOptionsRequest(t, store, &user, http.MethodPost, string(body))
			w := httptest.NewRecorder()

			setUserOption(w, r)

			assert.Equal(t, http.StatusBadRequest, w.Code)

			var res map[string]string
			require.NoError(t, json.Unmarshal(w.Body.Bytes(), &res))
			assert.Equal(t, tt.want, res["error"])

			val, err := store.GetOption(db.UserOptionKey(user.ID, db.UserOptionWhatsNewSeen))
			require.NoError(t, err)
			assert.Equal(t, `"2.20"`, val, "a refused value must not replace the stored one")
		})
	}

	val, err := store.GetOption(db.UserOptionKey(other.ID, db.UserOptionWhatsNewSeen))
	require.NoError(t, err)
	assert.Equal(t, `"2.19"`, val, "another user's value must stay as it was")
}

func TestSetUserOption_WhatsNewSeenIsPerUser(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	user := createUserOptionsTestUser(t, store, "judy")
	other := createUserOptionsTestUser(t, store, "mallory")

	r := newUserOptionsRequest(t, store, &user, http.MethodPost,
		`{"key":"whatsNew.seenVersion","value":"\"2.21\""}`)
	w := httptest.NewRecorder()

	setUserOption(w, r)

	require.Equal(t, http.StatusOK, w.Code)

	val, err := store.GetOption(db.UserOptionKey(other.ID, db.UserOptionWhatsNewSeen))
	require.NoError(t, err)
	assert.Empty(t, val)

	// The suffix alone is not a key anyone can write: the global option stays empty.
	val, err = store.GetOption(db.UserOptionWhatsNewSeen)
	require.NoError(t, err)
	assert.Empty(t, val)
}

func TestDeleteUser_RemovesWhatsNewSeen(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	admin := createUserOptionsTestUser(t, store, "admin-whats-new")
	admin.Admin = true

	target := createUserOptionsTestUser(t, store, "niaj")
	require.NoError(t, store.SetOption(db.UserOptionKey(target.ID, db.UserOptionWhatsNewSeen), `"2.21"`))

	r := httptest.NewRequest(http.MethodDelete, "/api/users/1", nil)
	r = helpers.SetContextValue(r, "store", store)
	r = helpers.SetContextValue(r, "user", &admin)
	r = helpers.SetContextValue(r, "_user", target)
	w := httptest.NewRecorder()

	NewUsersController(nil).DeleteUser(w, r)

	require.Equal(t, http.StatusNoContent, w.Code)

	val, err := store.GetOption(db.UserOptionKey(target.ID, db.UserOptionWhatsNewSeen))
	require.NoError(t, err)
	assert.Empty(t, val)
}
