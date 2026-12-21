package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"text/template"
	"time"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pkg/tz"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/go-ldap/ldap/v3"
	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/random"
	"github.com/semaphoreui/semaphore/pro_interfaces"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/oauth2"
)

func convertEntryToMap(entity *ldap.Entry) map[string]any {
	res := map[string]any{}
	for _, attr := range entity.Attributes {
		if len(attr.Values) == 0 {
			continue
		}
		res[attr.Name] = attr.Values[0]
	}

	return res
}

var errLdapGroups = errors.New("could not read the LDAP groups")

func ldapGroupFilter(tpl, dn, username string) (string, error) {
	t, err := template.New("group_search_filter").Option("missingkey=error").Parse(tpl)
	if err != nil {
		return "", err
	}
	var filter bytes.Buffer
	err = t.Execute(&filter, map[string]string{
		"dn":       ldap.EscapeFilter(dn),
		"username": ldap.EscapeFilter(username),
	})
	return filter.String(), err
}

func ldapGroupName(value string) string {
	dn, err := ldap.ParseDN(value)
	if err != nil || len(dn.RDNs) < 2 {
		return value
	}
	for _, attr := range dn.RDNs[0].Attributes {
		if strings.EqualFold(attr.Type, "cn") {
			return attr.Value
		}
	}
	return value
}

func ldapGroupNames(entries []*ldap.Entry, attr string) []string {
	names := []string{}
	seen := map[string]bool{}
	for _, entry := range entries {
		for _, value := range entry.GetEqualFoldAttributeValues(attr) {
			name := ldapGroupName(value)
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			names = append(names, name)
		}
	}
	return names
}

// ldapGroups reads the names of the user's groups, a group DN gives the value of its cn.
func ldapGroups(l *ldap.Conn, provider util.LdapProvider, userDN, username string) ([]string, error) {
	if provider.GroupSearchDN == "" {
		return nil, nil
	}
	filter, err := ldapGroupFilter(provider.GetGroupSearchFilter(), userDN, username)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errLdapGroups, err)
	}
	attr := provider.GetGroupNameAttribute()
	sr, err := l.SearchWithPaging(ldap.NewSearchRequest(
		provider.GroupSearchDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		filter,
		[]string{attr},
		nil,
	), 1000)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errLdapGroups, err)
	}
	return ldapGroupNames(sr.Entries, attr), nil
}

func tryFindLDAPUser(provider util.LdapProvider, username, password string) (*db.User, string, []string, error) {
	var l *ldap.Conn
	var err error
	if provider.NeedTLS {
		// Verify the LDAP server certificate by default so a network attacker
		// cannot impersonate the server to capture the bind credentials or a
		// user's cleartext password. Verification can be disabled per provider
		// via tls_skip_verify (default false) for trusted networks with
		// self-signed certificates.
		l, err = ldap.DialURL("ldaps://"+provider.Server, ldap.DialWithTLSConfig(&tls.Config{
			InsecureSkipVerify: provider.TLSSkipVerify, //nolint:gosec // opt-in via tls_skip_verify, defaults to false
		}))
	} else {
		l, err = ldap.DialURL("ldap://" + provider.Server)
	}

	if err != nil {
		return nil, "", nil, err
	}
	defer l.Close() //nolint:errcheck

	// First bind with a read only user
	if err = l.Bind(provider.BindDN, provider.BindPassword); err != nil {
		return nil, "", nil, err
	}

	mappings := provider.GetMappings()

	// Filter for the given username
	searchRequest := ldap.NewSearchRequest(
		provider.SearchDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		fmt.Sprintf(provider.SearchFilter, ldap.EscapeFilter(username)),
		[]string{mappings.DN},
		nil,
	)

	sr, err := l.Search(searchRequest)
	if err != nil {
		return nil, "", nil, err
	}

	if len(sr.Entries) < 1 {
		return nil, "", nil, nil
	}

	if len(sr.Entries) > 1 {
		return nil, "", nil, fmt.Errorf("too many entries returned")
	}

	// Bind as the user
	userDN := sr.Entries[0].DN
	if err = l.Bind(userDN, password); err != nil {
		return nil, "", nil, ldapUserBindError(err)
	}

	// Second time bind as read only user
	if err = l.Bind(provider.BindDN, provider.BindPassword); err != nil {
		return nil, "", nil, err
	}

	// Get user info
	searchRequest = ldap.NewSearchRequest(
		provider.SearchDN,
		ldap.ScopeWholeSubtree, ldap.NeverDerefAliases, 0, 0, false,
		fmt.Sprintf(provider.SearchFilter, ldap.EscapeFilter(username)),
		[]string{mappings.DN, mappings.Mail, mappings.UID, mappings.CN, "uid"},
		nil,
	)

	sr, err = l.Search(searchRequest)
	if err != nil {
		return nil, "", nil, err
	}

	if len(sr.Entries) <= 0 {
		return nil, "", nil, fmt.Errorf("ldap search returned no entries")
	}

	entry := convertEntryToMap(sr.Entries[0])
	// memberUid holds the uid of the directory, which the login may not be.
	uid := sr.Entries[0].GetEqualFoldAttributeValue("uid")

	prepareClaims(entry)

	claims, err := parseClaims(entry, mappings)
	if err != nil {
		return nil, "", nil, err
	}

	ldapUser := db.User{
		Username: strings.ToLower(claims.username),
		Created:  tz.Now(),
		Name:     claims.name,
		Email:    strings.ToLower(claims.email),
		External: true,
		Alert:    false,
	}

	err = db.ValidateUser(ldapUser)
	if err != nil {
		jsonBytes, _ := json.Marshal(ldapUser)
		log.Error("LDAP returned incorrect user data: " + string(jsonBytes))
		return nil, "", nil, err
	}

	if uid == "" {
		uid = claims.username
	}
	groups, err := ldapGroups(l, provider, userDN, uid)
	if err != nil {
		return nil, "", nil, err
	}

	log.Info("User " + ldapUser.Name + " with email " + ldapUser.Email + " authorized via LDAP correctly")
	return &ldapUser, userDN, groups, nil
}

// createSession creates session for passed user and stores session details
// in cookies. It reports whether the session is usable without a second factor.
func createSession(w http.ResponseWriter, r *http.Request, user db.User, meta audit.AuthMethodMetadata) (bool, error) {
	var err error
	var verificationMethod db.SessionVerificationMethod
	verified := false

	switch {
	case user.Totp != nil && util.Config.Mfa.Totp.Enabled:
		verificationMethod = db.SessionVerificationTotp
	default:
		verificationMethod = db.SessionVerificationNone
		verified = true
	}

	newSession, err := helpers.Store(r).CreateSession(db.Session{
		UserID:             user.ID,
		Created:            tz.Now(),
		LastActive:         tz.Now(),
		IP:                 r.Header.Get("X-Real-IP"),
		UserAgent:          r.Header.Get("user-agent"),
		Expired:            false,
		VerificationMethod: verificationMethod,
		Verified:           verified,
	})

	if err != nil {
		log.WithError(err).WithFields(log.Fields{
			"user_id": user.ID,
			"context": "session",
		}).Error("Failed to create session")
		helpers.WriteErrorStatus(w, "Failed to create session", http.StatusInternalServerError)
		return false, err
	}

	// The MFA step records the login with the method of the first step.
	encoded, err := util.Cookie.Encode("semaphore", map[string]any{
		"user":     user.ID,
		"session":  newSession.ID,
		"method":   meta.Method,
		"provider": meta.Provider,
	})
	if err != nil {
		log.WithError(err).WithFields(log.Fields{
			"user_id": user.ID,
			"context": "session",
		}).Error("Failed to encode session cookie")
		helpers.WriteErrorStatus(w, "Failed to create session", http.StatusInternalServerError)
		return false, err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "semaphore",
		Value:    encoded,
		Path:     "/",
		HttpOnly: true,
		// SameSite=Lax prevents the session cookie from being attached to
		// cross-site POST requests, which mitigates CSRF (e.g. the password
		// change endpoint). Top-level GET navigations still carry the cookie
		// so following a link into Semaphore keeps the user logged in.
		SameSite: http.SameSiteLaxMode,
		// Secure is only enforced when Semaphore is served over HTTPS, so that
		// it can still be used without TLS inside private networks.
		Secure: isSecureWebHost(),
	})
	return verified, nil
}

// isSecureWebHost reports whether Semaphore's public web host uses HTTPS, in
// which case cookies should carry the Secure attribute.
func isSecureWebHost() bool {
	return util.WebHostURL != nil && util.WebHostURL.Scheme == "https"
}

func loginByPassword(store db.Store, login string, password string) (user db.User, err error) {
	user, err = store.GetUserByLoginOrEmail(login, login)
	if errors.Is(err, db.ErrNotFound) {
		err = loginError{reason: audit.ReasonUserNotFound}
		return
	}
	if err != nil {
		return
	}

	if user.External {
		err = loginError{reason: audit.ReasonInvalidCredentials}
		return
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		err = loginError{reason: audit.ReasonInvalidCredentials}
	}
	return
}

func loginByLDAP(store db.Store, ldapUser db.User, userDN string, providerID string) (db.User, externalResolution, error) {
	return resolveExternalUser(store, externalUserProfile{
		Type:            db.IdentityTypeLdap,
		Provider:        providerID,
		ExternalUID:     userDN,
		Username:        ldapUser.Username,
		Name:            ldapUser.Name,
		Email:           ldapUser.Email,
		MatchByUsername: true,
		// The email comes from the directory, not the user - authoritative.
		EmailVerified: true,
	})
}

// Unwraps to db.ErrNotFound, so the handler answers 401.
type loginError struct {
	reason audit.Reason
}

func (e loginError) Error() string { return "login rejected: " + string(e.reason) }

func (e loginError) Unwrap() error { return db.ErrNotFound }

func ldapUserBindError(err error) error {
	if ldap.IsErrorWithCode(err, ldap.LDAPResultInvalidCredentials) {
		return loginError{reason: audit.ReasonInvalidCredentials}
	}
	return err
}

func ldapFailureReason(err error) audit.Reason {
	var rejected loginError
	switch {
	case err == nil:
		return audit.ReasonUserNotFound
	case errors.As(err, &rejected):
		return rejected.reason
	default:
		return audit.ReasonProviderError
	}
}

func loginFailureReason(err error) audit.Reason {
	var rejected loginError
	switch {
	case errors.As(err, &rejected):
		return rejected.reason
	case errors.Is(err, db.ErrNotFound):
		return audit.ReasonInvalidCredentials
	default:
		return audit.ReasonInternalError
	}
}

func recordLoginFailure(r *http.Request, loginName string, meta audit.AuthMethodMetadata, reason audit.Reason) {
	event := audit.Event{Kind: audit.AuthLogin, Outcome: audit.OutcomeFailure, Reason: reason, Metadata: meta}
	if loginName != "" {
		event.Target = &audit.Target{Type: audit.TargetUser, Name: audit.TruncateName(loginName, audit.MaxLoginNameBytes)}
	}
	helpers.Audit(r).Record(r.Context(), event)
}

func recordExternalResolution(r *http.Request, user db.User, resolution externalResolution, meta audit.AuthMethodMetadata) {
	var kind audit.Kind
	switch resolution {
	case resolvedProvisioned:
		// The identity link is part of this event.
		kind = audit.IAMUserAutoProvision
	case resolvedLinked:
		kind = audit.IAMExternalIdentityLink
	default:
		return
	}
	ctx := audit.WithActor(r.Context(), audit.UserActor(user.ID, user.Username, audit.AuthSession, ""))
	helpers.Audit(r).Record(ctx, audit.Event{
		Kind:     kind,
		Target:   audit.UserTarget(user.ID, user.Username),
		Metadata: meta,
	})
}

type loginMetadataOidcProvider struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
	Icon  string `json:"icon"`
}

type LoginTotpAuthMethod struct {
	AllowRecovery bool `json:"allow_recovery"`
}

type LoginEmailAuthMethod struct {
}

type LoginAuthMethods struct {
	Totp  *LoginTotpAuthMethod  `json:"totp,omitempty"`
	Email *LoginEmailAuthMethod `json:"email,omitempty"`
}

type loginMetadataLdapProvider struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
	Icon  string `json:"icon,omitempty"`
}

type loginMetadata struct {
	OidcProviders     []loginMetadataOidcProvider `json:"oidc_providers"`
	LdapProviders     []loginMetadataLdapProvider `json:"ldap_providers"`
	LoginWithPassword bool                        `json:"login_with_password"`
	LoginWithLdap     bool                        `json:"login_with_ldap"`
	AuthMethods       LoginAuthMethods            `json:"auth_methods"`
}

// nolint: gocyclo
func login(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		config := &loginMetadata{
			OidcProviders:     make([]loginMetadataOidcProvider, len(util.Config.OidcProviders)),
			LoginWithPassword: !util.Config.PasswordLoginDisable,
		}

		ldapProviders := util.Config.ActiveLdapProviders()
		config.LdapProviders = make([]loginMetadataLdapProvider, 0, len(ldapProviders))
		for _, entry := range ldapProviders {
			name := entry.Provider.DisplayName
			if name == "" {
				name = entry.ID
			}
			config.LdapProviders = append(config.LdapProviders, loginMetadataLdapProvider{
				ID:    entry.ID,
				Name:  name,
				Color: entry.Provider.Color,
				Icon:  entry.Provider.Icon,
			})
		}
		config.LoginWithLdap = len(ldapProviders) > 0

		i := 0

		for k, v := range util.Config.OidcProviders {
			config.OidcProviders[i] = loginMetadataOidcProvider{
				ID:    k,
				Name:  v.DisplayName,
				Color: v.Color,
				Icon:  v.Icon,
			}
			i++
		}

		sort.Slice(config.OidcProviders, func(i, j int) bool {
			a := util.Config.OidcProviders[config.OidcProviders[i].ID]
			b := util.Config.OidcProviders[config.OidcProviders[j].ID]
			return a.Order < b.Order
		})

		if util.Config.Mfa.Totp.Enabled {
			config.AuthMethods.Totp = &LoginTotpAuthMethod{
				AllowRecovery: util.Config.Mfa.Totp.AllowRecovery,
			}
		}

		helpers.WriteJSON(w, http.StatusOK, config)
		return
	}

	var login struct {
		Auth     string `json:"auth" binding:"required"`
		Password string `json:"password" binding:"required"`
		Method   string `json:"method"`   // "", "password" or "ldap"
		Provider string `json:"provider"` // LDAP provider ID when method == "ldap"
	}
	if !helpers.Bind(w, r, &login) {
		return
	}

	login.Auth = strings.ToLower(login.Auth)

	var err error
	var user db.User
	var resolution externalResolution
	var ldapProviderID string
	// A password sign-in brings no groups, so its mapped roles go.
	providerGroups := []string{}
	meta := audit.AuthMethodMetadata{Method: audit.LoginMethodPassword}

	switch login.Method {
	case "password":
		if util.Config.PasswordLoginDisable {
			recordLoginFailure(r, login.Auth, meta, audit.ReasonMethodDisabled)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		user, err = loginByPassword(helpers.Store(r), login.Auth, login.Password)

	case "ldap":
		providerID := login.Provider
		if providerID == "" {
			providerID = "ldap"
		}
		provider, ok := util.Config.GetLdapProvider(providerID)
		if !ok {
			// The provider name is attacker input, only configured names are recorded.
			recordLoginFailure(r, login.Auth, audit.AuthMethodMetadata{Method: audit.LoginMethodLDAP}, audit.ReasonMethodDisabled)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		meta = audit.AuthMethodMetadata{Method: audit.LoginMethodLDAP, Provider: providerID}

		ldapUser, ldapUserDN, groups, ldapErr := tryFindLDAPUser(provider, login.Auth, login.Password)
		if errors.Is(ldapErr, errLdapGroups) {
			log.WithError(ldapErr).WithFields(log.Fields{
				"context":  "ldap",
				"provider": providerID,
				"auth":     login.Auth,
			}).Error("Failed to read the user's groups from LDAP")
			recordLoginFailure(r, login.Auth, meta, audit.ReasonProviderError)
			helpers.WriteErrorStatus(w, "LDAP sign-in failed: could not read the groups. Contact your administrator.", http.StatusBadGateway)
			return
		}
		if ldapErr != nil || ldapUser == nil {
			if ldapErr != nil {
				log.WithError(ldapErr).WithFields(log.Fields{
					"context":  "ldap",
					"provider": providerID,
					"auth":     login.Auth,
				}).Warn("Failed to find user in LDAP")
			}
			recordLoginFailure(r, login.Auth, meta, ldapFailureReason(ldapErr))
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		ldapProviderID, providerGroups = providerID, groups
		user, resolution, err = loginByLDAP(helpers.Store(r), *ldapUser, ldapUserDN, providerID)

	default:
		// Legacy clients without the method field: previous behavior —
		// try the legacy flat LDAP first, fall back to password.
		var ldapUser *db.User
		var ldapUserDN string
		var groups []string

		if legacy, ok := util.Config.GetLdapProvider("ldap"); ok {
			meta = audit.AuthMethodMetadata{Method: audit.LoginMethodLDAP, Provider: "ldap"}
			ldapUser, ldapUserDN, groups, err = tryFindLDAPUser(legacy, login.Auth, login.Password)
			if errors.Is(err, errLdapGroups) {
				log.WithError(err).WithFields(log.Fields{
					"context":  "ldap",
					"provider": "ldap",
					"auth":     login.Auth,
				}).Error("Failed to read the user's groups from LDAP")
				recordLoginFailure(r, login.Auth, meta, audit.ReasonProviderError)
				helpers.WriteErrorStatus(w, "LDAP sign-in failed: could not read the groups. Contact your administrator.", http.StatusBadGateway)
				return
			}
			if err != nil {
				log.WithError(err).WithFields(log.Fields{
					"context": "ldap",
					"auth":    login.Auth,
				}).Warn("Failed to find user in LDAP")
				recordLoginFailure(r, login.Auth, meta, ldapFailureReason(err))
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
		}

		if ldapUser == nil {
			meta = audit.AuthMethodMetadata{Method: audit.LoginMethodPassword}
			if util.Config.PasswordLoginDisable {
				recordLoginFailure(r, login.Auth, meta, audit.ReasonMethodDisabled)
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			user, err = loginByPassword(helpers.Store(r), login.Auth, login.Password)
		} else {
			ldapProviderID, providerGroups = "ldap", groups
			user, resolution, err = loginByLDAP(helpers.Store(r), *ldapUser, ldapUserDN, "ldap")
		}
	}

	// A link stored before a failed attribute sync is still recorded.
	recordExternalResolution(r, user, resolution, meta)

	if err != nil {
		recordLoginFailure(r, login.Auth, meta, loginFailureReason(err))

		if errors.Is(err, db.ErrNotFound) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		var validationError *common_errors.ValidationError
		switch {
		case errors.As(err, &validationError):
			// TODO: Return more informative error code.
		}

		log.Error(err.Error())
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	service := helpers.GetFromContext(r, "role_sync").(pro_interfaces.RoleSyncService)
	added, removed, err := service.SyncGroupRoles(user.ID, ldapProviderID, providerGroups)
	if err != nil {
		log.WithError(err).WithField("user_id", user.ID).Error("Failed to apply group role mappings")
		recordLoginFailure(r, login.Auth, meta, audit.ReasonInternalError)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	recordMappedRoles(r, added, removed)

	verified, err := createSession(w, r, user, meta)
	if err != nil {
		recordLoginFailure(r, login.Auth, meta, audit.ReasonInternalError)
		return
	}

	// With a second factor pending the login is recorded when it is accepted.
	if verified {
		ctx := audit.WithActor(r.Context(), audit.UserActor(user.ID, user.Username, audit.AuthSession, ""))
		helpers.Audit(r).Record(ctx, audit.Event{
			Kind:     audit.AuthLogin,
			Target:   audit.UserTarget(user.ID, user.Username),
			Metadata: meta,
		})
	}
	w.WriteHeader(http.StatusNoContent)
}

// logout handles the user logout process by expiring the current session
// and clearing the session cookie.
//
// Behavior:
//   - If a valid session exists, it is expired in the database.
//   - The session cookie is cleared by setting its value to an empty string
//     and its expiration date to a past time.
//
// Responses:
// - 204 No Content: Logout successful.
// - 500 Internal Server Error: An error occurred while expiring the session.
func logout(w http.ResponseWriter, r *http.Request) {
	if session, ok := getSession(r); ok {
		err := helpers.Store(r).ExpireSession(session.UserID, session.ID)
		if err != nil {
			log.Error(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		// The session stores only the user ID, so the name is best-effort.
		user := db.User{ID: session.UserID}
		if stored, getErr := helpers.Store(r).GetUser(session.UserID); getErr == nil {
			user = stored
		}
		ctx := audit.WithActor(r.Context(), audit.UserActor(user.ID, user.Username, audit.AuthSession, ""))
		helpers.Audit(r).Record(ctx, audit.Event{
			Kind:   audit.AuthLogout,
			Target: audit.UserTarget(user.ID, user.Username),
		})
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "semaphore",
		Value:    "",
		Expires:  tz.Now().Add(24 * 7 * time.Hour * -1),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecureWebHost(),
	})

	w.WriteHeader(http.StatusNoContent)
}

func getOidcProvider(id string, ctx context.Context, redirectPath string) (*oidc.Provider, *oauth2.Config, error) {
	provider, ok := util.Config.OidcProviders[id]
	if !ok {
		return nil, nil, fmt.Errorf("no such provider: %s", id)
	}
	config := oidc.ProviderConfig{
		IssuerURL:   provider.Endpoint.IssuerURL,
		AuthURL:     provider.Endpoint.AuthURL,
		TokenURL:    provider.Endpoint.TokenURL,
		UserInfoURL: provider.Endpoint.UserInfoURL,
		JWKSURL:     provider.Endpoint.JWKSURL,
		Algorithms:  provider.Endpoint.Algorithms,
	}
	oidcProvider := config.NewProvider(ctx)
	var err error
	if provider.AutoDiscovery != "" {
		oidcProvider, err = oidc.NewProvider(ctx, provider.AutoDiscovery)
		if err != nil {
			return nil, nil, err
		}
	}

	clientID := provider.ClientID
	if provider.ClientIDFile != "" {
		if clientID, err = getSecretFromFile(provider.ClientIDFile); err != nil {
			return nil, nil, err
		}
	}

	clientSecret := provider.ClientSecret
	if provider.ClientSecretFile != "" {
		if clientSecret, err = getSecretFromFile(provider.ClientSecretFile); err != nil {
			return nil, nil, err
		}
	}

	if redirectPath != "" {
		redirectPath = strings.TrimRight(redirectPath, "/")

		providerUrl, err2 := url.Parse(provider.RedirectURL)

		if err2 != nil {
			return nil, nil, err2
		}

		providerPath := strings.TrimRight(providerUrl.Path, "/")

		if redirectPath == providerPath {
			redirectPath = ""
		} else if strings.HasPrefix(redirectPath, providerPath+"/") {
			redirectPath = redirectPath[len(providerPath):]
		}
	}

	oauthConfig := oauth2.Config{
		Endpoint:     oidcProvider.Endpoint(),
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  provider.RedirectURL + redirectPath,
		Scopes:       provider.Scopes,
	}
	if len(oauthConfig.RedirectURL) == 0 {
		redirectURL, err := url.JoinPath(util.Config.WebHost, "api/auth/oidc", id, "redirect")
		if err != nil {
			return nil, nil, err
		}

		oauthConfig.RedirectURL = redirectURL

		if redirectURL != redirectPath {
			oauthConfig.RedirectURL += redirectPath
		}
	}
	if len(oauthConfig.Scopes) == 0 {
		oauthConfig.Scopes = []string{"openid", "profile", "email"}
	}
	return oidcProvider, &oauthConfig, nil
}

func oidcLogin(w http.ResponseWriter, r *http.Request) {
	pid := mux.Vars(r)["provider"]
	ctx := context.Background()

	returnPath := ""
	redirectPath := ""

	config, ok := util.Config.OidcProviders[pid]
	if !ok {
		log.Error(fmt.Errorf("no such provider: %s", pid))
		http.Error(w, "Unknown OIDC provider.", http.StatusNotFound)
		return
	}

	linkMode := r.URL.Query().Get("link") != ""

	if linkMode {
		// POST-only: SameSite=Lax attaches the session cookie to top-level
		// cross-site GET navigations, so a GET here would let an attacker
		// initiate linking (CSRF) and attach their IdP identity to the
		// victim's account. Lax never sends the cookie on cross-site POST.
		if r.Method != http.MethodPost {
			http.Error(w, "Account linking must be initiated with a POST request.", http.StatusMethodNotAllowed)
			return
		}
		session, ok := getSession(r)
		if !ok || !session.IsVerified() {
			http.Error(w, "You must be signed in to link an external account.", http.StatusUnauthorized)
			return
		}
	}

	returnValue := r.URL.Query().Get("return")
	if returnValue != "" {
		if config.ReturnViaState {
			returnPath = returnValue
		} else {
			redirectPath = returnValue
		}
	}

	_, oauth, err := getOidcProvider(pid, ctx, redirectPath)
	if err != nil {
		log.Error(err.Error())
		http.Error(w, "Failed to initialize OIDC provider. Contact your administrator.", http.StatusInternalServerError)
		return
	}
	state := generateStateOauthCookie(w, returnPath, linkMode)
	u := oauth.AuthCodeURL(state)
	status := http.StatusTemporaryRedirect
	if r.Method == http.MethodPost {
		// 303 turns the form POST into a GET on the IdP authorize URL.
		status = http.StatusSeeOther
	}
	http.Redirect(w, r, u, status)
}

type oAuthState struct {
	Csrf   string `json:"csrf"`
	Return string `json:"return"`
	Link   bool   `json:"link,omitempty"`
}

func generateStateOauthCookie(w http.ResponseWriter, returnPath string, link bool) string {

	expiration := tz.Now().Add(365 * 24 * time.Hour)

	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}

	state := oAuthState{
		Csrf:   base64.URLEncoding.EncodeToString(b),
		Return: returnPath,
		Link:   link,
	}

	// Secure flag is not set to allow Semaphore to be used without HTTPS inside private networks
	cookie := http.Cookie{
		Name:     "oauthstate",
		Value:    state.Csrf,
		Expires:  expiration,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
	http.SetCookie(w, &cookie)

	stateBytes, err := json.Marshal(state)
	if err != nil {
		panic(err)
	}

	return base64.URLEncoding.EncodeToString(stateBytes)
}

type claimResult struct {
	sub           string
	username      string
	name          string
	email         string
	emailVerified bool
	raw           map[string]any
}

// emailVerifiedClaim reads the standard OIDC email_verified claim as a
// tri-state: value is whether it is true, present is whether the provider sent
// it at all. Some providers (e.g. AWS Cognito) send it as the string
// "true"/"false".
func emailVerifiedClaim(claims map[string]any) (value bool, present bool) {
	switch v := claims["email_verified"].(type) {
	case bool:
		return v, true
	case string:
		return v == "true", true
	default:
		return false, false
	}
}

// resolveEmailVerified decides whether the provider's email may be trusted to
// match an existing account. An explicit email_verified=false is NEVER trusted,
// regardless of require_verified_email — otherwise an IdP that lets users type
// any email could adopt someone else's account (Grafana CVE-2023-3128 class).
// When require_verified_email is off, an absent claim is treated as verified to
// accommodate providers (e.g. Okta) that omit it entirely; when on, the claim
// must be explicitly present and true.
func resolveEmailVerified(claims map[string]any, provider util.OidcProvider) bool {
	value, present := emailVerifiedClaim(claims)

	if provider.RequireVerifiedEmail {
		return present && value
	}

	if present {
		return value
	}

	return true
}

func parseClaim(str string, claims map[string]any) (string, bool) {
	for _, s := range strings.Split(str, "|") {
		s = strings.TrimSpace(s)

		if s == "" {
			continue
		}

		if strings.Contains(s, "{{") {
			tpl, err := template.New("").Parse(s)
			if err != nil {
				return "", false
			}

			buff := bytes.NewBufferString("")

			if err = tpl.Execute(buff, claims); err != nil {
				return "", false
			}

			res := buff.String()

			return res, res != ""
		}

		res, ok := claims[s].(string)
		if res != "" && ok {
			return res, ok
		}
	}

	return "", false
}

func prepareClaims(claims map[string]any) {
	for k, v := range claims {
		switch v := v.(type) {
		case float64:
			f := v
			i := int64(f)
			if float64(i) == f {
				claims[k] = i
			}
		case float32:
			f := v
			i := int64(f)
			if float32(i) == f {
				claims[k] = i
			}
		}
	}
}

func parseClaims(claims map[string]any, provider util.ClaimsProvider) (res claimResult, err error) {
	var ok bool
	res.email, ok = parseClaim(provider.GetEmailClaim(), claims)

	if !ok {
		err = fmt.Errorf("claim '%s' missing or has bad format", provider.GetEmailClaim())
		return
	}

	res.username, ok = parseClaim(provider.GetUsernameClaim(), claims)
	if !ok {
		res.username = getRandomUsername()
	}

	res.name, ok = parseClaim(provider.GetNameClaim(), claims)
	if !ok {
		res.name = getRandomProfileName()
	}

	return
}

// oidcEmailVerified reports whether the userinfo email may be used to match
// existing accounts. Always true unless the provider opted into
// require_verified_email; then the email_verified claim must be true.
func oidcEmailVerified(userInfo *oidc.UserInfo, provider util.OidcProvider) bool {
	rawClaims := make(map[string]any)
	if err := userInfo.Claims(&rawClaims); err != nil {
		return false
	}

	return resolveEmailVerified(rawClaims, provider)
}

func claimOidcUserInfo(userInfo *oidc.UserInfo, provider util.OidcProvider) (res claimResult, err error) {
	claims := make(map[string]any)
	if err = userInfo.Claims(&claims); err != nil {
		return
	}

	prepareClaims(claims)

	res, err = parseClaims(claims, &provider)
	res.sub = userInfo.Subject
	res.emailVerified = resolveEmailVerified(claims, provider)
	res.raw = claims
	return
}

func claimOidcToken(idToken *oidc.IDToken, provider util.OidcProvider) (res claimResult, err error) {
	claims := make(map[string]any)
	if err = idToken.Claims(&claims); err != nil {
		return
	}

	prepareClaims(claims)

	res, err = parseClaims(claims, &provider)
	res.sub = idToken.Subject
	res.emailVerified = resolveEmailVerified(claims, provider)
	res.raw = claims
	return
}

// syncLoginRoles applies the group role mappings of the OIDC provider and records each change.
func syncLoginRoles(r *http.Request, user db.User, provider string, claims map[string]any) error {
	service := helpers.GetFromContext(r, "role_sync").(pro_interfaces.RoleSyncService)
	added, removed, err := service.SyncLoginRoles(user.ID, provider, claims)
	if err != nil {
		return err
	}
	recordMappedRoles(r, added, removed)
	return nil
}

func recordMappedRoles(r *http.Request, added, removed []db.MappedRole) {
	ctx := audit.WithActor(r.Context(), audit.SystemActor(audit.ComponentServer))
	for _, m := range added {
		helpers.Audit(r).Record(ctx, audit.NewMappedRoleEvent(audit.IAMMappedRoleAdd, m, audit.MappedRoleCauseLogin))
	}
	for _, m := range removed {
		helpers.Audit(r).Record(ctx, audit.NewMappedRoleEvent(audit.IAMMappedRoleRemove, m, audit.MappedRoleCauseLogin))
	}
}

func getRandomUsername() string {
	return random.String(16)
}

func getRandomProfileName() string {
	return "Anonymous"
}

func getSecretFromFile(source string) (string, error) {
	content, err := os.ReadFile(source)
	if err != nil {
		return "", err
	}

	return string(content), nil
}

// oidcSuccessRedirectURL builds the post-login redirect. url.JoinPath drops the
// leading slash when webHost is empty, which would make the redirect relative to
// the callback path instead of the web root.
func oidcSuccessRedirectURL(webHost string, redirectPath string) (string, error) {
	redirectPath = "/" + strings.TrimLeft(redirectPath, "/")

	if webHost == "" {
		return redirectPath, nil
	}

	return url.JoinPath(webHost, redirectPath)
}

func oidcRedirect(w http.ResponseWriter, r *http.Request) {
	pid := mux.Vars(r)["provider"]
	meta := audit.AuthMethodMetadata{Method: audit.LoginMethodOIDC}
	// The provider comes from the URL, only configured names are recorded.
	_, configured := util.Config.OidcProviders[pid]
	if configured {
		meta.Provider = pid
	}

	oauthState, err := r.Cookie("oauthstate")

	// Errors are shown as plain text at the current URL instead of a silent
	// redirect to the login page, so the user can see what went wrong.
	// Details stay in server logs.

	if err != nil {
		log.Error(err.Error())
		recordLoginFailure(r, "", meta, audit.ReasonInvalidState)
		http.Error(w, "OIDC sign-in failed: state cookie is missing. Try signing in again.", http.StatusBadRequest)
		return
	}

	s := r.FormValue("state")
	b, err := base64.URLEncoding.DecodeString(s)

	if err != nil {
		log.Error(err.Error())
		recordLoginFailure(r, "", meta, audit.ReasonInvalidState)
		http.Error(w, "OIDC sign-in failed: invalid state. Try signing in again.", http.StatusBadRequest)
		return
	}

	var stateData oAuthState
	err = json.Unmarshal(b, &stateData)

	if err != nil {
		log.Error(err.Error())
		recordLoginFailure(r, "", meta, audit.ReasonInvalidState)
		http.Error(w, "OIDC sign-in failed: invalid state. Try signing in again.", http.StatusBadRequest)
		return
	}

	if stateData.Csrf != oauthState.Value {
		recordLoginFailure(r, "", meta, audit.ReasonInvalidState)
		http.Error(w, "OIDC sign-in failed: state mismatch. Try signing in again.", http.StatusBadRequest)
		return
	}

	ctx := context.Background()

	_oidc, oauth, err := getOidcProvider(pid, ctx, r.URL.Path)
	if err != nil {
		log.Error(err.Error())
		reason := audit.ReasonProviderError
		if !configured {
			reason = audit.ReasonMethodDisabled
		}
		recordLoginFailure(r, "", meta, reason)
		http.Error(w, "Failed to initialize OIDC provider. Contact your administrator.", http.StatusInternalServerError)
		return
	}

	provider, ok := util.Config.OidcProviders[pid]
	if !ok {
		log.Error(fmt.Errorf("no such provider: %s", pid))
		recordLoginFailure(r, "", meta, audit.ReasonMethodDisabled)
		http.Error(w, "Unknown OIDC provider.", http.StatusNotFound)
		return
	}

	verifier := _oidc.Verifier(&oidc.Config{ClientID: oauth.ClientID})

	code := r.URL.Query().Get("code")

	oauth2Token, err := oauth.Exchange(ctx, code)
	if err != nil {
		log.Error(err.Error())
		recordLoginFailure(r, "", meta, audit.ReasonProviderError)
		http.Error(w, "OIDC sign-in failed: could not exchange authorization code. Contact your administrator.", http.StatusUnauthorized)
		return
	}

	var claims claimResult

	// Extract the ID Token from OAuth2 token.
	rawIDToken, ok := oauth2Token.Extra("id_token").(string)

	if ok && rawIDToken != "" {
		var idToken *oidc.IDToken
		// Parse and verify ID Token payload.
		idToken, err = verifier.Verify(ctx, rawIDToken)

		if err == nil {
			claims, err = claimOidcToken(idToken, provider)
		}
	} else {
		var userInfo *oidc.UserInfo
		userInfo, err = _oidc.UserInfo(ctx, oauth2.StaticTokenSource(oauth2Token))

		if err == nil {
			if userInfo.Email == "" {
				claims, err = claimOidcUserInfo(userInfo, provider)
			} else {
				claims.email = userInfo.Email
				claims.name = userInfo.Profile
				claims.sub = userInfo.Subject
				claims.emailVerified = oidcEmailVerified(userInfo, provider)
				raw := make(map[string]any)
				if userInfo.Claims(&raw) == nil {
					claims.raw = raw
				}
			}
		}

		claims.username = getRandomUsername()
		if userInfo.Profile == "" {
			claims.name = getRandomProfileName()
		}
	}

	if err != nil {
		log.Error(err.Error())
		recordLoginFailure(r, "", meta, audit.ReasonProviderError)
		http.Error(w, "OIDC sign-in failed: could not read user info from the provider. Contact your administrator.", http.StatusBadGateway)
		return
	}

	if claims.sub == "" {
		log.Error(fmt.Errorf("oidc provider %s returned no sub claim", pid))
		recordLoginFailure(r, "", meta, audit.ReasonProviderError)
		http.Error(w, "OIDC sign-in failed: the provider returned no user ID (sub claim). Contact your administrator.", http.StatusBadGateway)
		return
	}

	if stateData.Link {
		session, ok := getSession(r)
		if !ok || !session.IsVerified() {
			http.Error(w, "You must be signed in to link an external account.", http.StatusUnauthorized)
			return
		}

		sessionUser, uErr := helpers.Store(r).GetUser(session.UserID)
		if uErr != nil {
			log.Error(uErr.Error())
			http.Error(w, "Failed to link external account.", http.StatusInternalServerError)
			return
		}

		linked, lErr := linkExternalIdentity(helpers.Store(r), sessionUser, db.IdentityTypeOidc, pid, claims.sub)
		if lErr != nil {
			log.WithError(lErr).WithFields(log.Fields{
				"user_id":  sessionUser.ID,
				"provider": pid,
				"context":  "oidc_link",
			}).Error("Failed to link external identity")

			switch {
			case errors.Is(lErr, errIdentityLinkedToAnother):
				http.Error(w, "This external account is already linked to another user.", http.StatusConflict)
			case errors.Is(lErr, errProviderAlreadyLinked):
				http.Error(w, "Your account already has a linked identity for this provider. Unlink it first.", http.StatusConflict)
			default:
				http.Error(w, "Failed to link external account.", http.StatusInternalServerError)
			}
			return
		}

		if linked {
			ctx := audit.WithActor(r.Context(), audit.UserActor(sessionUser.ID, sessionUser.Username, audit.AuthSession, ""))
			helpers.Audit(r).Record(ctx, audit.Event{
				Kind:     audit.IAMExternalIdentityLink,
				Target:   audit.UserTarget(sessionUser.ID, sessionUser.Username),
				Metadata: meta,
			})
		}

		redirectURL, _ := url.JoinPath(util.Config.WebHost, "/")
		http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
		return
	}

	user, resolution, err := resolveExternalUser(helpers.Store(r), externalUserProfile{
		Type:          db.IdentityTypeOidc,
		Provider:      pid,
		ExternalUID:   claims.sub,
		Username:      claims.username,
		Name:          claims.name,
		Email:         claims.email,
		EmailVerified: claims.emailVerified,
		// MatchByUsername stays false: OIDC matches by email only
		// (username matching "creates a lot of problems" - see old comment).
	})
	recordExternalResolution(r, user, resolution, meta)

	if err != nil {
		// A rejected sign-in (the username or email is taken) is not a server
		// error. The text stays the same: it must not tell whose email exists.
		var rejected loginError
		reason, status := audit.ReasonInternalError, http.StatusInternalServerError
		if errors.As(err, &rejected) {
			reason, status = rejected.reason, http.StatusUnauthorized
		} else {
			log.Error(err.Error())
		}
		recordLoginFailure(r, "", meta, reason)
		http.Error(w, "OIDC sign-in failed: could not find or create the user account. Contact your administrator.", status)
		return
	}

	if err = syncLoginRoles(r, user, pid, claims.raw); err != nil {
		log.WithError(err).WithFields(log.Fields{"user_id": user.ID, "provider": pid}).Error("Failed to apply group role mappings")
		reason, status := audit.ReasonInternalError, http.StatusInternalServerError
		if errors.Is(err, pro_interfaces.ErrGroupsClaim) {
			reason, status = audit.ReasonProviderError, http.StatusBadGateway
		}
		recordLoginFailure(r, "", meta, reason)
		http.Error(w, "OIDC sign-in failed: could not apply the group roles. Contact your administrator.", status)
		return
	}

	verified, err := createSession(w, r, user, meta)
	if err != nil {
		recordLoginFailure(r, "", meta, audit.ReasonInternalError)
		return
	}

	// With a second factor pending the login is recorded when it is accepted.
	if verified {
		actorCtx := audit.WithActor(r.Context(), audit.UserActor(user.ID, user.Username, audit.AuthSession, ""))
		helpers.Audit(r).Record(actorCtx, audit.Event{
			Kind:     audit.AuthLogin,
			Target:   audit.UserTarget(user.ID, user.Username),
			Metadata: meta,
		})
	}

	config, ok := util.Config.OidcProviders[pid]
	if !ok {
		log.Error(fmt.Errorf("no such provider: %s", pid))
		http.Error(w, "Unknown OIDC provider.", http.StatusNotFound)
		return
	}

	redirectPath := ""
	if config.ReturnViaState {
		redirectPath = stateData.Return
	} else {
		redirectPath = mux.Vars(r)["redirect_path"]
	}

	redirectURL, err := oidcSuccessRedirectURL(util.Config.WebHost, redirectPath)
	if err != nil {
		log.Error(err)
		http.Error(w, "OIDC sign-in failed: invalid redirect URL.", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
}
