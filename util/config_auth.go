package util

import (
	"fmt"
	"net/url"
	"time"
)

// DefaultSessionInactivityTimeout is how long a session may stay unused before
// it is rejected when auth.session_inactivity_hours is not configured. It
// applies regardless of the configured absolute session lifetime.
const DefaultSessionInactivityTimeout = 7 * 24 * time.Hour

// AuthConfig holds settings that apply to every login method.
type AuthConfig struct {
  
	// JWT authenticates users from a signed JWT set by a reverse proxy.
	JWT *JWTAuthConfig `json:"jwt,omitempty"`
  
	// MaxSessionLifeHours is the absolute lifetime of a login session in
	// hours, counted from the moment the user logged in. Once exceeded the
	// session is rejected and expired, even if it was active recently, and the
	// user must log in again. 0 (default) means no absolute limit: sessions
	// then only expire after the inactivity timeout without activity.
	MaxSessionLifeHours int `json:"max_session_life_hours,omitempty" rule:"^[0-9]*$" env:"SEMAPHORE_SESSION_MAX_LIFE_HOURS"`

	// SessionInactivityHours is how long a login session may stay unused, in
	// hours, before it is rejected and expired. Every authenticated request
	// resets the counter. 0 (default) means the built-in 168 hours (7 days).
	// The inactivity timeout cannot be disabled.
	SessionInactivityHours int `json:"session_inactivity_hours,omitempty" rule:"^[0-9]*$" env:"SEMAPHORE_SESSION_INACTIVITY_HOURS"`
}

// MaxSessionLife returns the absolute session lifetime configured by
// auth.max_session_life_hours, or 0 when sessions have no absolute limit.
// It is safe to call when the auth section is not configured.
func (c *ConfigType) MaxSessionLife() time.Duration {
	if c.Auth.MaxSessionLifeHours <= 0 {
		return 0
	}
	return time.Duration(c.Auth.MaxSessionLifeHours) * time.Hour
}

// SessionInactivityTimeout returns how long a session may stay unused before
// it is rejected, as configured by auth.session_inactivity_hours, or
// DefaultSessionInactivityTimeout when the option is not set. It is safe to
// call when the auth section is not configured.
func (c *ConfigType) SessionInactivityTimeout() time.Duration {
	if c.Auth.SessionInactivityHours <= 0 {
		return DefaultSessionInactivityTimeout
	}
	return time.Duration(c.Auth.SessionInactivityHours) * time.Hour
}

type RecaptchaConfig struct {
	Enabled string `json:"enabled,omitempty" env:"SEMAPHORE_RECAPTCHA_ENABLED"`
	SiteKey string `json:"site_key,omitempty" env:"SEMAPHORE_RECAPTCHA_SITE_KEY"`
}

type EmailAuthConfig struct {
	Enabled                  bool     `json:"enabled" env:"SEMAPHORE_EMAIL_2TP_ENABLED"`
	AllowLoginAsExternalUser bool     `json:"allow_login_as_external_user" env:"SEMAPHORE_EMAIL_2TP_ALLOW_LOGIN_AS_EXTERNAL_USER"`
	AllowCreateExternalUsers bool     `json:"allow_create_external_user" env:"SEMAPHORE_EMAIL_2TP_ALLOW_CREATE_EXTERNAL_USER"`
	AllowedDomains           []string `json:"allowed_domains" env:"SEMAPHORE_EMAIL_2TP_ALLOWED_DOMAINS"`
	DisableForOidc           bool     `json:"disable_for_oidc" env:"SEMAPHORE_EMAIL_2TP_DISABLE_FOR_OIDC"`
}

// JWTAuthConfig configures login through a signed JWT that a reverse proxy
// (for example Pomerium) adds to every request. The proxy is trusted for the
// identity in the token; Semaphore only checks the signature and claims.
type JWTAuthConfig struct {
	// Enabled turns on JWT proxy authentication. When the configured header is
	// present on a request, the token must be valid: there is no fallback to
	// session or API token authentication.
	Enabled bool `json:"enabled" env:"SEMAPHORE_JWT_AUTH_ENABLED"`
	// Header is the HTTP request header the proxy puts the JWT in, for example
	// `X-Pomerium-Jwt-Assertion`. Required when JWT auth is enabled.
	Header string `json:"header" env:"SEMAPHORE_JWT_AUTH_HEADER"`
	// JWKSURL is the URL of the proxy's JSON Web Key Set, used to verify token
	// signatures. Must be http or https; required when JWT auth is enabled. The
	// key set is refreshed in the background.
	JWKSURL string `json:"jwks_url" env:"SEMAPHORE_JWT_AUTH_JWKS_URL"`
	// Audience is a value the token's `aud` claim must contain. Empty means
	// `aud` is not checked.
	Audience string `json:"audience" env:"SEMAPHORE_JWT_AUTH_AUDIENCE"`
	// Issuer is the value the token's `iss` claim must equal. Empty means
	// `iss` is not checked.
	Issuer string `json:"issuer" env:"SEMAPHORE_JWT_AUTH_ISSUER"`
	// UsernameClaim is the token claim used as the username of a new user.
	// Default: `email`.
	UsernameClaim string `json:"username_claim" env:"SEMAPHORE_JWT_AUTH_USERNAME_CLAIM"`
	// NameClaim is the token claim used as the user's display name. Default:
	// `name`.
	NameClaim string `json:"name_claim" env:"SEMAPHORE_JWT_AUTH_NAME_CLAIM"`
	// EmailClaim is the token claim holding the user's email address. Default:
	// `email`.
	EmailClaim string `json:"email_claim" env:"SEMAPHORE_JWT_AUTH_EMAIL_CLAIM"`
	// SignoutURL is where the web UI sends the browser after logout, typically
	// the proxy's sign-out endpoint. Without it the proxy sends the JWT again
	// on the next request and the user is signed straight back in.
	SignoutURL string `json:"signout_url" env:"SEMAPHORE_JWT_AUTH_SIGNOUT_URL"`
}

// Validate checks the settings JWT proxy auth cannot work without. It does
// nothing when JWT auth is disabled.
func (j *JWTAuthConfig) Validate() error {
	if !j.Enabled {
		return nil
	}

	if j.Header == "" {
		return fmt.Errorf("jwt auth is enabled but header is not configured (set auth.jwt.header or SEMAPHORE_JWT_AUTH_HEADER)")
	}
	if j.JWKSURL == "" {
		return fmt.Errorf("jwt auth is enabled but jwks_url is not configured (set auth.jwt.jwks_url or SEMAPHORE_JWT_AUTH_JWKS_URL)")
	}

	u, err := url.Parse(j.JWKSURL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("auth.jwt.jwks_url must be an http or https URL with a host, got %q", j.JWKSURL)
	}

	return nil
}

// GetUsernameClaim returns the claim used as the username, `email` by default.
func (j *JWTAuthConfig) GetUsernameClaim() string {
	if j.UsernameClaim == "" {
		return "email"
	}
	return j.UsernameClaim
}

// GetEmailClaim returns the claim holding the email, `email` by default.
func (j *JWTAuthConfig) GetEmailClaim() string {
	if j.EmailClaim == "" {
		return "email"
	}
	return j.EmailClaim
}

// GetNameClaim returns the claim used as the display name, `name` by default.
func (j *JWTAuthConfig) GetNameClaim() string {
	if j.NameClaim == "" {
		return "name"
	}
	return j.NameClaim
}

// GetHeader returns the request header that carries the JWT.
func (j *JWTAuthConfig) GetHeader() string {
	return j.Header
}

type MultifactorAuthConfig struct {
	Totp  *TotpConfig      `json:"totp,omitempty"`
	Email *EmailAuthConfig `json:"email,omitempty"`
}
