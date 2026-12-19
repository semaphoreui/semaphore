package api

import (
	"errors"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupIdentityTest(t *testing.T, emailMatching string) db.Store {
	t.Helper()
	// setupSessionTest replaces util.Config, so the option must be set AFTER it.
	store := setupSessionTest(t)
	util.Config.ExternalAuthEmailMatching = emailMatching
	return store
}

func ldapProfile(uid string, email string) externalUserProfile {
	return externalUserProfile{
		Type:            db.IdentityTypeLdap,
		Provider:        "ldap",
		ExternalUID:     uid,
		Username:        "jdoe",
		Name:            "John Doe",
		Email:           email,
		MatchByUsername: true,
		EmailVerified:   true,
	}
}

func TestResolveExternalUser_CreatesUserAndIdentity(t *testing.T) {
	store := setupIdentityTest(t, "auto")

	user, _, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
	require.NoError(t, err)
	assert.True(t, user.External)

	ids, err := store.GetUserExternalIdentities(user.ID)
	require.NoError(t, err)
	require.Len(t, ids, 1)
	assert.Equal(t, "cn=jdoe,dc=x", ids[0].ExternalUID)
}

func TestResolveExternalUser_FindsByIdentityAfterEmailChange(t *testing.T) {
	store := setupIdentityTest(t, "auto")

	first, _, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
	require.NoError(t, err)

	// Email changed at the IdP: same identity, attributes synced, no new user.
	second, _, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "john@example.com"))
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID)
	assert.Equal(t, "john@example.com", second.Email)
}

func TestResolveExternalUser_AutoAdoptsLegacyExternalUser(t *testing.T) {
	store := setupIdentityTest(t, "auto")

	// Pre-2.20 external user: no identity rows.
	legacy, err := store.CreateUserWithoutPassword(db.User{
		Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com", External: true,
	})
	require.NoError(t, err)

	user, _, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
	require.NoError(t, err)
	assert.Equal(t, legacy.ID, user.ID)

	ids, err := store.GetUserExternalIdentities(legacy.ID)
	require.NoError(t, err)
	assert.Len(t, ids, 1)
}

func TestResolveExternalUser_AutoDoesNotAdoptPinnedUser(t *testing.T) {
	store := setupIdentityTest(t, "auto")

	// User already pinned to a different provider identity.
	pinned, _, err := resolveExternalUser(store, externalUserProfile{
		Type: db.IdentityTypeOidc, Provider: "keycloak", ExternalUID: "sub-1",
		Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com", EmailVerified: true,
	})
	require.NoError(t, err)

	// Same email arrives from another provider: must NOT reuse the account.
	other, _, err := resolveExternalUser(store, externalUserProfile{
		Type: db.IdentityTypeOidc, Provider: "okta", ExternalUID: "sub-2",
		Username: "jdoe2", Name: "John Doe", Email: "jdoe@example.com", EmailVerified: true,
	})
	if err == nil {
		assert.NotEqual(t, pinned.ID, other.ID)
	} else {
		// Unique email constraint may forbid the second user - also acceptable,
		// but it must NOT be a silent merge.
		assert.Error(t, err)
	}
}

func TestResolveExternalUser_AlwaysLinksSecondProvider(t *testing.T) {
	store := setupIdentityTest(t, "always")

	first, _, err := resolveExternalUser(store, externalUserProfile{
		Type: db.IdentityTypeOidc, Provider: "keycloak", ExternalUID: "sub-1",
		Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com", EmailVerified: true,
	})
	require.NoError(t, err)

	second, _, err := resolveExternalUser(store, externalUserProfile{
		Type: db.IdentityTypeOidc, Provider: "okta", ExternalUID: "sub-2",
		Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com", EmailVerified: true,
	})
	require.NoError(t, err)
	assert.Equal(t, first.ID, second.ID)

	ids, err := store.GetUserExternalIdentities(first.ID)
	require.NoError(t, err)
	assert.Len(t, ids, 2)
}

func TestResolveExternalUser_UnverifiedEmailNotMatched(t *testing.T) {
	store := setupIdentityTest(t, "always")

	// Existing external user owns this email.
	victim, err := store.CreateUserWithoutPassword(db.User{
		Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com", External: true,
	})
	require.NoError(t, err)

	// IdP asserts the same email but email_verified=false: must NOT adopt.
	res, _, err := resolveExternalUser(store, externalUserProfile{
		Type: db.IdentityTypeOidc, Provider: "keycloak", ExternalUID: "sub-attacker",
		Username: "attacker", Name: "Attacker", Email: "jdoe@example.com",
	})
	if err == nil {
		assert.NotEqual(t, victim.ID, res.ID)
	} else {
		// Unique email constraint may forbid creating the second user -
		// also acceptable, but it must NOT be a silent merge.
		assert.Error(t, err)
	}

	ids, err := store.GetUserExternalIdentities(victim.ID)
	require.NoError(t, err)
	assert.Empty(t, ids)
}

// failingIdentityStore makes CreateExternalIdentity fail to simulate the
// user-created-but-identity-insert-failed window.
type failingIdentityStore struct {
	db.Store
}

func (s failingIdentityStore) CreateExternalIdentity(db.UserExternalIdentity) (db.UserExternalIdentity, error) {
	return db.UserExternalIdentity{}, errors.New("identity insert failed")
}

func TestResolveExternalUser_RollsBackUserOnIdentityFailure(t *testing.T) {
	store := setupIdentityTest(t, "never")

	_, _, err := resolveExternalUser(failingIdentityStore{store}, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
	require.Error(t, err)

	// The half-created user must be rolled back...
	_, err = store.GetUserByLoginOrEmail("jdoe", "jdoe@example.com")
	assert.ErrorIs(t, err, db.ErrNotFound)

	// ...so a retry against a healthy store succeeds instead of dying on
	// a duplicate username.
	user, _, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
	require.NoError(t, err)
	assert.True(t, user.External)
}

func TestResolveExternalUser_NeverSkipsEmailMatching(t *testing.T) {
	store := setupIdentityTest(t, "never")

	_, err := store.CreateUserWithoutPassword(db.User{
		Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com", External: true,
	})
	require.NoError(t, err)

	// Legacy user is NOT adopted; creation of a duplicate-email user must fail
	// rather than silently merge.
	_, _, err = resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
	assert.Error(t, err)
}

func TestResolveExternalUser_NeverAdoptsLocalUser(t *testing.T) {
	store := setupIdentityTest(t, "always")

	local, err := store.CreateUser(db.UserWithPwd{
		Pwd: "verystrongpassword1",
		User: db.User{
			Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com",
		},
	})
	require.NoError(t, err)

	res, _, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
	if err == nil {
		assert.NotEqual(t, local.ID, res.ID)
	} else {
		assert.Error(t, err)
	}

	// The local account must remain identity-free.
	ids, err := store.GetUserExternalIdentities(local.ID)
	require.NoError(t, err)
	assert.Empty(t, ids)
}

func TestLinkExternalIdentity_LocalUser(t *testing.T) {
	store := setupIdentityTest(t, "never")

	local, err := store.CreateUser(db.UserWithPwd{
		Pwd:  "verystrongpassword1",
		User: db.User{Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com"},
	})
	require.NoError(t, err)

	_, err = linkExternalIdentity(store, local, db.IdentityTypeOidc, "keycloak", "sub-1")
	require.NoError(t, err)

	// Idempotent for the same user.
	_, err = linkExternalIdentity(store, local, db.IdentityTypeOidc, "keycloak", "sub-1")
	require.NoError(t, err)

	ids, err := store.GetUserExternalIdentities(local.ID)
	require.NoError(t, err)
	require.Len(t, ids, 1)

	// User stays local: password login must still work.
	fresh, err := store.GetUser(local.ID)
	require.NoError(t, err)
	assert.False(t, fresh.External)

	// After linking, SSO login resolves to the local user...
	resolved, _, err := resolveExternalUser(store, externalUserProfile{
		Type: db.IdentityTypeOidc, Provider: "keycloak", ExternalUID: "sub-1",
		Username: "x", Name: "IdP Name", Email: "idp@example.com",
	})
	require.NoError(t, err)
	assert.Equal(t, local.ID, resolved.ID)

	// ...and the IdP does NOT overwrite the local profile.
	fresh, err = store.GetUser(local.ID)
	require.NoError(t, err)
	assert.Equal(t, "jdoe@example.com", fresh.Email)
	assert.Equal(t, "John Doe", fresh.Name)
}

func TestLinkExternalIdentity_Conflicts(t *testing.T) {
	store := setupIdentityTest(t, "never")

	alice, err := store.CreateUserWithoutPassword(db.User{
		Username: "alice", Name: "Alice", Email: "alice@example.com", External: true,
	})
	require.NoError(t, err)
	bob, err := store.CreateUserWithoutPassword(db.User{
		Username: "bob", Name: "Bob", Email: "bob@example.com", External: true,
	})
	require.NoError(t, err)

	_, err = linkExternalIdentity(store, alice, db.IdentityTypeOidc, "keycloak", "sub-a")
	require.NoError(t, err)

	// UID owned by another user. The sentinel is what oidcRedirect maps
	// to the user-visible "link_conflict" error code.
	_, err = linkExternalIdentity(store, bob, db.IdentityTypeOidc, "keycloak", "sub-a")
	assert.ErrorIs(t, err, errIdentityLinkedToAnother)

	// Second identity for the same provider → "link_provider_exists".
	_, err = linkExternalIdentity(store, alice, db.IdentityTypeOidc, "keycloak", "sub-a2")
	assert.ErrorIs(t, err, errProviderAlreadyLinked)
}

func TestLinkExternalIdentity_SameProviderNameDifferentType(t *testing.T) {
	store := setupIdentityTest(t, "never")

	user, err := store.CreateUserWithoutPassword(db.User{
		Username: "alice", Name: "Alice", Email: "alice@example.com", External: true,
	})
	require.NoError(t, err)

	// "corp" LDAP and "corp" OIDC are different providers.
	_, err = linkExternalIdentity(store, user, db.IdentityTypeLdap, "corp", "cn=alice,dc=example,dc=org")
	require.NoError(t, err)
	_, err = linkExternalIdentity(store, user, db.IdentityTypeOidc, "corp", "sub-alice")
	require.NoError(t, err)

	ids, err := store.GetUserExternalIdentities(user.ID)
	require.NoError(t, err)
	assert.Len(t, ids, 2)
}

func TestSyncExternalUserAttrs_SkipsLocalUsers(t *testing.T) {
	store := setupIdentityTest(t, "never")

	local, err := store.CreateUser(db.UserWithPwd{
		Pwd:  "verystrongpassword1",
		User: db.User{Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com"},
	})
	require.NoError(t, err)

	synced, err := syncExternalUserAttrs(store, local, externalUserProfile{
		Type: db.IdentityTypeOidc, Provider: "keycloak", ExternalUID: "sub-1",
		Email: "idp@example.com", Name: "IdP Name",
	})
	require.NoError(t, err)
	assert.Equal(t, "jdoe@example.com", synced.Email)
}

// The provider accepted the user, but the username or email belongs to an
// account that may not be adopted: the login is rejected (401 through
// loginError), never a failed INSERT on the unique index.
func TestResolveExternalUser_TakenAccountIsRejected(t *testing.T) {
	tests := []struct {
		name     string
		mode     string
		external bool // the account that already holds the username and email
		pinned   bool // it is bound to another identity
		profile  externalUserProfile
	}{
		{"local account, same email", "auto", false, false, externalUserProfile{
			Type: db.IdentityTypeLdap, Provider: "ldap", ExternalUID: "cn=other,dc=x",
			Username: "other", Name: "Other", Email: "jdoe@example.com", MatchByUsername: true, EmailVerified: true,
		}},
		{"local account, same username", "auto", false, false, externalUserProfile{
			Type: db.IdentityTypeLdap, Provider: "ldap", ExternalUID: "cn=jdoe,dc=x",
			Username: "jdoe", Name: "Other", Email: "other@example.com", MatchByUsername: true, EmailVerified: true,
		}},
		{"local account, matching always", "always", false, false, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com")},
		{"external account, matching never", "never", true, false, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com")},
		{"external account pinned to another identity", "auto", true, true, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com")},
		{"external account, unverified email", "always", true, false, externalUserProfile{
			Type: db.IdentityTypeOidc, Provider: "keycloak", ExternalUID: "sub-attacker",
			Username: "attacker", Name: "Attacker", Email: "jdoe@example.com",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := setupIdentityTest(t, tt.mode)

			var owner db.User
			var err error
			if tt.external {
				owner, err = store.CreateUserWithoutPassword(db.User{
					Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com", External: true,
				})
			} else {
				owner, err = store.CreateUser(db.UserWithPwd{
					Pwd:  "verystrongpassword1",
					User: db.User{Username: "jdoe", Name: "John Doe", Email: "jdoe@example.com"},
				})
			}
			require.NoError(t, err)

			wantIdentities := 0
			if tt.pinned {
				_, err = store.CreateExternalIdentity(db.UserExternalIdentity{
					UserID: owner.ID, Type: db.IdentityTypeOidc, Provider: "keycloak", ExternalUID: "sub-1",
				})
				require.NoError(t, err)
				wantIdentities = 1
			}

			_, resolution, err := resolveExternalUser(store, tt.profile)

			assert.Equal(t, loginError{reason: audit.ReasonAccountConflict}, err)
			assert.ErrorIs(t, err, db.ErrNotFound, "the login handler answers 401")
			assert.Equal(t, resolvedExisting, resolution)

			// Nothing was created or linked, the owner is untouched.
			_, err = store.GetExternalIdentity(tt.profile.Type, tt.profile.Provider, tt.profile.ExternalUID)
			assert.ErrorIs(t, err, db.ErrNotFound)
			ids, err := store.GetUserExternalIdentities(owner.ID)
			require.NoError(t, err)
			assert.Len(t, ids, wantIdentities)
			fresh, err := store.GetUser(owner.ID)
			require.NoError(t, err)
			assert.Equal(t, tt.external, fresh.External)
			assert.Equal(t, "jdoe@example.com", fresh.Email)
			assert.Equal(t, "John Doe", fresh.Name)
			count, err := store.GetUserCount()
			require.NoError(t, err)
			assert.Equal(t, 1, count)
		})
	}
}

// The username belongs to one account and the email to another: one lookup
// for both would return two rows. The login is rejected in every mode.
func TestResolveExternalUser_TwoOwnersAreRejected(t *testing.T) {
	tests := []struct {
		name     string
		mode     string
		external bool
	}{
		{"never, local owners", "never", false},
		{"never, external owners", "never", true},
		{"auto, external owners", "auto", true},
		{"always, external owners", "always", true},
		{"auto, local owners", "auto", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := setupIdentityTest(t, tt.mode)

			byUsername, err := store.CreateUserWithoutPassword(db.User{
				Username: "jdoe", Name: "Username Owner", Email: "first@example.com", External: tt.external,
			})
			require.NoError(t, err)
			byEmail, err := store.CreateUserWithoutPassword(db.User{
				Username: "second", Name: "Email Owner", Email: "jdoe@example.com", External: tt.external,
			})
			require.NoError(t, err)

			_, resolution, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))

			assert.Equal(t, loginError{reason: audit.ReasonAccountConflict}, err)
			assert.Equal(t, resolvedExisting, resolution)

			for _, owner := range []db.User{byUsername, byEmail} {
				ids, idErr := store.GetUserExternalIdentities(owner.ID)
				require.NoError(t, idErr)
				assert.Empty(t, ids)
			}
			count, err := store.GetUserCount()
			require.NoError(t, err)
			assert.Equal(t, 2, count)
		})
	}
}

func TestUsersByUsernameOrEmail(t *testing.T) {
	store := setupIdentityTest(t, "auto")
	first, err := store.CreateUserWithoutPassword(db.User{Username: "jdoe", Name: "A", Email: "first@example.com"})
	require.NoError(t, err)
	second, err := store.CreateUserWithoutPassword(db.User{Username: "second", Name: "B", Email: "jdoe@example.com"})
	require.NoError(t, err)

	tests := []struct {
		name     string
		username string
		email    string
		want     []int
	}{
		{"nobody", "nobody", "nobody@example.com", nil},
		{"one account holds both", "jdoe", "first@example.com", []int{first.ID}},
		{"username only", "jdoe", "", []int{first.ID}},
		{"email only", "", "jdoe@example.com", []int{second.ID}},
		{"two owners", "jdoe", "jdoe@example.com", []int{first.ID, second.ID}},
		{"empty fields match nothing", "", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owners, err := usersByUsernameOrEmail(store, tt.username, tt.email)
			require.NoError(t, err)
			var got []int
			for _, owner := range owners {
				got = append(got, owner.ID)
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

// An account whose email was blanked by an update is nobody's match: it must
// neither block another user's login nor turn it into a conflict.
func TestResolveExternalUser_BlankEmailAccountIsIgnored(t *testing.T) {
	for _, mode := range []string{"auto", "always", "never"} {
		t.Run(mode, func(t *testing.T) {
			store := setupIdentityTest(t, mode)

			blank, err := store.CreateUserWithoutPassword(db.User{
				Username: "blank", Name: "Blank", Email: "blank@example.com", External: true,
			})
			require.NoError(t, err)
			blank.Email = ""
			require.NoError(t, store.UpdateUser(db.UserWithPwd{User: blank}))

			user, resolution, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
			require.NoError(t, err)
			assert.Equal(t, resolvedProvisioned, resolution)
			assert.NotEqual(t, blank.ID, user.ID)

			// With the user's own account in place the lookup still finds one row.
			again, resolution, err := resolveExternalUser(store, ldapProfile("cn=jdoe,dc=x", "jdoe@example.com"))
			require.NoError(t, err)
			assert.Equal(t, resolvedExisting, resolution)
			assert.Equal(t, user.ID, again.ID)

			ids, err := store.GetUserExternalIdentities(blank.ID)
			require.NoError(t, err)
			assert.Empty(t, ids)
		})
	}
}
