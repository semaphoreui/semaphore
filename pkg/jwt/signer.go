package jwt

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	jose "github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
)

// Signer mints signed JWTs and exposes its public keys as a JWKS endpoint.
type Signer interface {
	Sign(info TaskInfo) (string, error)
	JWKS() ([]byte, error)
	KeyID() string
}

type ecdsaSigner struct {
	kid              string
	signer           jose.Signer
	verificationKeys []jose.JSONWebKey
	options          SignerOptions
}

// GenerateKeyPEM generates a new ECDSA P-256 private key encoded as PKCS#8 PEM.
func GenerateKeyPEM() ([]byte, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("jwt: generate key: %w", err)
	}

	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("jwt: marshal key: %w", err)
	}

	return pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	}), nil
}

const defaultTTL = 24 * time.Hour

// NewECDSASignerFromPEM creates a Signer from a PEM-encoded ECDSA P-256 private key.
func NewECDSASignerFromPEM(pemBytes []byte, opts SignerOptions) (Signer, error) {
	return NewECDSASignerWithRetiringKeys(pemBytes, nil, opts)
}

// NewECDSASignerWithRetiringKeys creates a signer with one active
// signing key and additional keys used only for verification.
func NewECDSASignerWithRetiringKeys(activePEM []byte, retiringPEMs [][]byte, opts SignerOptions) (Signer, error) {
	if opts.MaxTTL <= 0 {
		opts.MaxTTL = defaultTTL
	}

	if opts.DefaultTTL <= 0 {
		opts.DefaultTTL = defaultTTL
	}

	if opts.DefaultTTL > opts.MaxTTL {
		opts.DefaultTTL = opts.MaxTTL
	}

	key, err := parsePrivateKey(activePEM)
	if err != nil {
		return nil, fmt.Errorf("jwt: parse active key: %w", err)
	}

	kid, err := computeKID(&key.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("jwt: compute active key ID: %w", err)
	}

	signingKey := jose.SigningKey{
		Algorithm: jose.ES256,
		Key: jose.JSONWebKey{
			Key:       key,
			KeyID:     kid,
			Algorithm: string(jose.ES256),
			Use:       "sig",
		},
	}

	sigOpts := (&jose.SignerOptions{}).WithType("JWT")

	js, err := jose.NewSigner(signingKey, sigOpts)
	if err != nil {
		return nil, fmt.Errorf("jwt: create signer: %w", err)
	}

	verificationKeys := []jose.JSONWebKey{
		{
			Key:       &key.PublicKey,
			KeyID:     kid,
			Algorithm: string(jose.ES256),
			Use:       "sig",
		},
	}

	seenKIDs := map[string]struct{}{
		kid: {},
	}

	for i, retiringPEM := range retiringPEMs {
		retiringKey, err := parsePrivateKey(retiringPEM)
		if err != nil {
			return nil, fmt.Errorf("jwt: parse retiring key %d: %w", i, err)
		}

		retiringKID, err := computeKID(&retiringKey.PublicKey)
		if err != nil {
			return nil, fmt.Errorf("jwt: compute retiring key ID %d: %w", i, err)
		}

		if _, exists := seenKIDs[retiringKID]; exists {
			return nil, fmt.Errorf("jwt: duplicate signing key ID %q", retiringKID)
		}

		seenKIDs[retiringKID] = struct{}{}

		verificationKeys = append(verificationKeys, jose.JSONWebKey{
			Key:       &retiringKey.PublicKey,
			KeyID:     retiringKID,
			Algorithm: string(jose.ES256),
			Use:       "sig",
		})
	}

	return &ecdsaSigner{
		kid:              kid,
		signer:           js,
		verificationKeys: verificationKeys,
		options:          opts,
	}, nil
}

// KeyID returns the key ID of the active signing key.
func (s *ecdsaSigner) KeyID() string {
	return s.kid
}

func (s *ecdsaSigner) Sign(info TaskInfo) (string, error) {
	now := time.Now().UTC()

	ttl := s.options.DefaultTTL
	if info.TTL > 0 {
		ttl = info.TTL
	}

	if ttl > s.options.MaxTTL {
		ttl = s.options.MaxTTL
	}

	jti, err := randomJTI()
	if err != nil {
		return "", fmt.Errorf("jwt: generate token ID: %w", err)
	}

	claims := TaskClaims{
		Issuer:     s.options.Issuer,
		Subject:    fmt.Sprintf("task:%d", info.TaskID),
		Audience:   info.Audience,
		ExpiresAt:  now.Add(ttl).Unix(),
		NotBefore:  now.Unix(),
		IssuedAt:   now.Unix(),
		JWTID:      jti,
		TaskID:     info.TaskID,
		ProjectID:  info.ProjectID,
		TemplateID: info.TemplateID,
		UserID:     info.UserID,
	}

	token, err := josejwt.Signed(s.signer).Claims(claims).Serialize()
	if err != nil {
		return "", fmt.Errorf("jwt: sign token: %w", err)
	}

	return token, nil
}

// JWKS returns the public verification keys.
func (s *ecdsaSigner) JWKS() ([]byte, error) {
	keys := make([]jose.JSONWebKey, 0, len(s.verificationKeys))

	for _, key := range s.verificationKeys {
		publicKey := key.Public()
		publicKey.Algorithm = string(jose.ES256)
		publicKey.Use = "sig"
		keys = append(keys, publicKey)
	}

	set := jose.JSONWebKeySet{Keys: keys}
	return json.Marshal(set)
}

func parsePrivateKey(data []byte) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode(data)
	if block == nil {
		return nil, errors.New("jwt: no PEM block found in key file")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("jwt: parse private key: %w", err)
	}

	ecKey, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("jwt: key is not ECDSA (got %T)", key)
	}

	if ecKey.Curve != elliptic.P256() {
		return nil, fmt.Errorf("jwt: unsupported curve %q, expected P-256", ecKey.Curve.Params().Name)
	}

	return ecKey, nil
}

func computeKID(pub *ecdsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}

	sum := sha256.Sum256(der)
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func randomJTI() (string, error) {
	var b [16]byte

	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b[:]), nil
}
