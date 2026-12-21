package jwt

import (
	"encoding/json"
	jose "github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

var allowedAlgs = []jose.SignatureAlgorithm{jose.ES256}

func newTestSigner(t *testing.T, opts SignerOptions) Signer {
	t.Helper()
	pemBytes, err := GenerateKeyPEM()
	require.NoError(t, err)
	s, err := NewECDSASignerFromPEM(pemBytes, opts)
	require.NoError(t, err)
	return s
}

func TestSigner_SignRoundtrip(t *testing.T) {
	s := newTestSigner(t, SignerOptions{
		Issuer:     "semaphore",
		DefaultTTL: time.Hour,
		MaxTTL:     time.Hour,
	})

	token, err := s.Sign(TaskInfo{
		TaskID:     42,
		ProjectID:  7,
		TemplateID: 3,
		Audience:   Audience{"openbao", "vault"},
	})
	require.NoError(t, err)

	parsed, err := josejwt.ParseSigned(token, allowedAlgs)
	require.NoError(t, err)

	var claims TaskClaims
	require.NoError(t, parsed.UnsafeClaimsWithoutVerification(&claims))

	assert.Equal(t, "semaphore", claims.Issuer)
	assert.Equal(t, "task:42", claims.Subject)
	assert.Equal(t, 42, claims.TaskID)
	assert.Equal(t, 7, claims.ProjectID)
	assert.Equal(t, 3, claims.TemplateID)
	assert.Equal(t, Audience{"openbao", "vault"}, claims.Audience)
	assert.NotEmpty(t, claims.JWTID)
	assert.NotZero(t, claims.ExpiresAt)
}

func TestSigner_TTLClamping(t *testing.T) {
	s := newTestSigner(t, SignerOptions{
		DefaultTTL: time.Minute,
		MaxTTL:     time.Hour,
	})

	token, err := s.Sign(TaskInfo{
		TaskID: 1,
		TTL:    24 * time.Hour, // way above MaxTTL
	})
	require.NoError(t, err)

	parsed, err := josejwt.ParseSigned(token, allowedAlgs)
	require.NoError(t, err)

	var claims TaskClaims
	require.NoError(t, parsed.UnsafeClaimsWithoutVerification(&claims))

	lifetime := time.Duration(claims.ExpiresAt-claims.IssuedAt) * time.Second
	assert.Equal(t, time.Hour, lifetime)
}

func TestSigner_JWKSExposesKey(t *testing.T) {
	s := newTestSigner(t, SignerOptions{DefaultTTL: time.Hour, MaxTTL: time.Hour})

	jwks, err := s.JWKS()
	require.NoError(t, err)
	assert.Contains(t, string(jwks), `"kty":"EC"`)
	assert.Contains(t, string(jwks), `"crv":"P-256"`)
	assert.Contains(t, string(jwks), s.KeyID())
}

func TestSigner_RetiringKeysAppearInJWKS(t *testing.T) {
	activePEM, err := GenerateKeyPEM()
	require.NoError(t, err)

	oldPEM, err := GenerateKeyPEM()
	require.NoError(t, err)

	oldSigner, err := NewECDSASignerFromPEM(oldPEM, SignerOptions{})
	require.NoError(t, err)

	signer, err := NewECDSASignerWithRetiringKeys(
		activePEM,
		[][]byte{oldPEM},
		SignerOptions{},
	)
	require.NoError(t, err)

	assert.NotEqual(t, oldSigner.KeyID(), signer.KeyID())

	jwksBytes, err := signer.JWKS()
	require.NoError(t, err)

	var jwks jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(jwksBytes, &jwks))

	require.Len(t, jwks.Keys, 2)

	for _, key := range jwks.Keys {
		assert.True(t, key.IsPublic())
		assert.NotEmpty(t, key.KeyID)
	}

	require.Len(t, jwks.Key(signer.KeyID()), 1)
	require.Len(t, jwks.Key(oldSigner.KeyID()), 1)
}

func TestSigner_NewTokensUseActiveKey(t *testing.T) {
	activePEM, err := GenerateKeyPEM()
	require.NoError(t, err)

	oldPEM, err := GenerateKeyPEM()
	require.NoError(t, err)

	signer, err := NewECDSASignerWithRetiringKeys(
		activePEM,
		[][]byte{oldPEM},
		SignerOptions{},
	)
	require.NoError(t, err)

	token, err := signer.Sign(TaskInfo{TaskID: 10})
	require.NoError(t, err)

	parsed, err := josejwt.ParseSigned(token, allowedAlgs)
	require.NoError(t, err)

	require.Len(t, parsed.Headers, 1)
	assert.Equal(t, signer.KeyID(), parsed.Headers[0].KeyID)
}

func TestSigner_OldTokensRemainVerifiable(t *testing.T) {
	oldPEM, err := GenerateKeyPEM()
	require.NoError(t, err)

	activePEM, err := GenerateKeyPEM()
	require.NoError(t, err)

	oldSigner, err := NewECDSASignerFromPEM(oldPEM, SignerOptions{})
	require.NoError(t, err)

	oldToken, err := oldSigner.Sign(TaskInfo{TaskID: 25})
	require.NoError(t, err)

	newSigner, err := NewECDSASignerWithRetiringKeys(
		activePEM,
		[][]byte{oldPEM},
		SignerOptions{},
	)
	require.NoError(t, err)

	jwksBytes, err := newSigner.JWKS()
	require.NoError(t, err)

	var jwks jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(jwksBytes, &jwks))

	oldPublicKeys := jwks.Key(oldSigner.KeyID())
	require.Len(t, oldPublicKeys, 1)

	parsed, err := josejwt.ParseSigned(oldToken, allowedAlgs)
	require.NoError(t, err)

	var claims TaskClaims
	require.NoError(t, parsed.Claims(oldPublicKeys[0].Key, &claims))

	assert.Equal(t, 25, claims.TaskID)
}

func TestSigner_RejectsDuplicateRetiringKey(t *testing.T) {
	activePEM, err := GenerateKeyPEM()
	require.NoError(t, err)

	_, err = NewECDSASignerWithRetiringKeys(
		activePEM,
		[][]byte{activePEM},
		SignerOptions{},
	)

	require.Error(t, err)
}
