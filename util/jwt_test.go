package util

import (
	"encoding/json"
	"testing"

	jose "github.com/go-jose/go-jose/v4"
	josejwt "github.com/go-jose/go-jose/v4/jwt"
	"github.com/semaphoreui/semaphore/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockOptionStore struct {
	options    map[string]string
	failSetKey string
}

func newMockOptionStore() *mockOptionStore {
	return &mockOptionStore{options: map[string]string{}}
}

func (m *mockOptionStore) GetOption(key string) (string, error) {
	return m.options[key], nil
}

func (m *mockOptionStore) SetOption(key string, value string) error {
	if key == m.failSetKey {
		return assert.AnError
	}

	m.options[key] = value
	return nil
}

func TestRekeyJWTSigningKey_MigratesLegacyToOption(t *testing.T) {
	keyAccess := genKey(0x01)
	keyOption := genKey(0x02)

	// Legacy JWT: encrypted with the access key, no key-id prefix.
	store := newMockOptionStore()
	legacy, err := EncryptAESGCM([]byte("pem-bytes"), keyAccess)
	require.NoError(t, err)
	store.options[jwtSigningKeyOption] = legacy

	// Keyset: access a + a separate option key b.
	Config = mustKeyset(t, keysCfg(map[string]string{"a": keyAccess, "b": keyOption}, "a", "b"), "", "")

	// Before rekey: classified as legacy (no id), but still loads via fallback.
	slot, err := CheckJWTSigningKey(store)
	require.NoError(t, err)
	assert.Equal(t, "legacy (no id)", slot)

	// Rekey migrates it to the active option key (stamping its id).
	require.NoError(t, RekeyJWTSigningKey(store, ""))

	slot, err = CheckJWTSigningKey(store)
	require.NoError(t, err)
	assert.Equal(t, "active:"+keyID(keyOption), slot)

	// And it now decrypts under the option key directly.
	_, ct, _ := parseEnvelope(store.options[jwtSigningKeyOption])
	plain, err := DecryptAESGCM(ct, keyOption)
	require.NoError(t, err)
	assert.Equal(t, "pem-bytes", string(plain))
}

func TestRekeyJWTSigningKey_NoOptionStored(t *testing.T) {
	Config = mustKeyset(t, keysCfg(map[string]string{"a": genKey(0x01)}, "a", ""), "", "")
	store := newMockOptionStore()

	require.NoError(t, RekeyJWTSigningKey(store, ""))

	slot, err := CheckJWTSigningKey(store)
	require.NoError(t, err)
	assert.Empty(t, slot)
}

func TestRotateJWTSigningKey_RetainsPreviousKey(t *testing.T) {
	oldConfig := Config
	t.Cleanup(func() { Config = oldConfig })

	optionKey := genKey(0x02)
	Config = mustKeyset(t, keysCfg(map[string]string{"option": optionKey}, "", "option"), "", "")
	Config.JWT = &JWTConfig{
		Enabled: true,
		Issuer:  "semaphore-test",
	}

	store := newMockOptionStore()

	oldSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)
	oldKID := oldSigner.KeyID()

	require.NoError(t, RotateJWTSigningKey(store))

	newSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)
	assert.NotEqual(t, oldKID, newSigner.KeyID())

	jwksBytes, err := newSigner.JWKS()
	require.NoError(t, err)

	var jwks jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(jwksBytes, &jwks))
	require.Len(t, jwks.Key(oldKID), 1)
	require.Len(t, jwks.Key(newSigner.KeyID()), 1)
}

func TestRotateJWTSigningKey_RetainsKeysAcrossMultipleRotations(t *testing.T) {
	oldConfig := Config
	t.Cleanup(func() { Config = oldConfig })

	optionKey := genKey(0x02)
	Config = mustKeyset(t, keysCfg(map[string]string{"option": optionKey}, "", "option"), "", "")
	Config.JWT = &JWTConfig{
		Enabled: true,
		Issuer:  "semaphore-test",
	}

	store := newMockOptionStore()

	firstSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)

	require.NoError(t, RotateJWTSigningKey(store))
	secondSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)

	require.NoError(t, RotateJWTSigningKey(store))
	thirdSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)

	assert.NotEqual(t, firstSigner.KeyID(), secondSigner.KeyID())
	assert.NotEqual(t, secondSigner.KeyID(), thirdSigner.KeyID())

	jwksBytes, err := thirdSigner.JWKS()
	require.NoError(t, err)

	var jwks jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(jwksBytes, &jwks))
	require.Len(t, jwks.Key(firstSigner.KeyID()), 1)
	require.Len(t, jwks.Key(secondSigner.KeyID()), 1)
	require.Len(t, jwks.Key(thirdSigner.KeyID()), 1)
}

func TestRotateJWTSigningKey_OldTokensRemainVerifiable(t *testing.T) {
	oldConfig := Config
	t.Cleanup(func() { Config = oldConfig })

	optionKey := genKey(0x02)
	Config = mustKeyset(t, keysCfg(map[string]string{"option": optionKey}, "", "option"), "", "")
	Config.JWT = &JWTConfig{
		Enabled: true,
		Issuer:  "semaphore-test",
	}

	store := newMockOptionStore()

	oldSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)

	oldToken, err := oldSigner.Sign(jwt.TaskInfo{
		TaskID: 123,
	})
	require.NoError(t, err)

	oldKID := oldSigner.KeyID()

	require.NoError(t, RotateJWTSigningKey(store))

	newSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)
	assert.NotEqual(t, oldKID, newSigner.KeyID())

	jwksBytes, err := newSigner.JWKS()
	require.NoError(t, err)

	var jwks jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(jwksBytes, &jwks))

	oldPublicKeys := jwks.Key(oldKID)
	require.Len(t, oldPublicKeys, 1)

	parsed, err := josejwt.ParseSigned(oldToken, []jose.SignatureAlgorithm{jose.ES256})
	require.NoError(t, err)

	var claims jwt.TaskClaims
	require.NoError(t, parsed.Claims(oldPublicKeys[0].Key, &claims))
	assert.Equal(t, 123, claims.TaskID)
}

func TestRekeyJWTSigningKey_ReencryptsRetiringKeys(t *testing.T) {
	oldConfig := Config
	t.Cleanup(func() { Config = oldConfig })

	oldKey := genKey(0x01)
	newKey := genKey(0x02)

	Config = mustKeyset(t, keysCfg(map[string]string{"old": oldKey}, "", "old"), "", "")

	activePEM, err := jwt.GenerateKeyPEM()
	require.NoError(t, err)

	retiringPEM, err := jwt.GenerateKeyPEM()
	require.NoError(t, err)

	retiringJSON, err := json.Marshal([][]byte{retiringPEM})
	require.NoError(t, err)

	activeCiphertext, err := Config.EncryptOption(activePEM)
	require.NoError(t, err)

	retiringCiphertext, err := Config.EncryptOption(retiringJSON)
	require.NoError(t, err)

	store := newMockOptionStore()
	store.options[jwtSigningKeyOption] = activeCiphertext
	store.options[jwtRetiringKeysOption] = retiringCiphertext

	Config = mustKeyset(
		t,
		keysCfg(map[string]string{
			"old": oldKey,
			"new": newKey,
		}, "", "new"),
		"",
		"",
	)

	require.NoError(t, RekeyJWTSigningKey(store, ""))

	_, activeCT, _ := parseEnvelope(store.options[jwtSigningKeyOption])
	decryptedActive, err := DecryptAESGCM(activeCT, newKey)
	require.NoError(t, err)
	assert.Equal(t, activePEM, decryptedActive)

	_, retiringCT, _ := parseEnvelope(store.options[jwtRetiringKeysOption])
	decryptedRetiring, err := DecryptAESGCM(retiringCT, newKey)
	require.NoError(t, err)
	assert.Equal(t, retiringJSON, decryptedRetiring)
}

func TestRotateJWTSigningKey_ActiveKeySaveFailure(t *testing.T) {
	oldConfig := Config
	t.Cleanup(func() { Config = oldConfig })

	optionKey := genKey(0x02)
	Config = mustKeyset(t, keysCfg(map[string]string{"option": optionKey}, "", "option"), "", "")
	Config.JWT = &JWTConfig{
		Enabled: true,
		Issuer:  "semaphore-test",
	}

	store := newMockOptionStore()

	oldSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)
	oldKID := oldSigner.KeyID()

	store.failSetKey = jwtSigningKeyOption

	err = RotateJWTSigningKey(store)
	require.Error(t, err)

	store.failSetKey = ""

	reloadedSigner, err := InitJWTSignerFromStore(store)
	require.NoError(t, err)
	assert.Equal(t, oldKID, reloadedSigner.KeyID())

	jwksBytes, err := reloadedSigner.JWKS()
	require.NoError(t, err)

	var jwks jose.JSONWebKeySet
	require.NoError(t, json.Unmarshal(jwksBytes, &jwks))
	require.Len(t, jwks.Key(oldKID), 1)
	require.Len(t, jwks.Keys, 1)
}
func TestRekeyJWTSigningKey_RetiringSaveFailure(t *testing.T) {
	oldConfig := Config
	t.Cleanup(func() { Config = oldConfig })

	oldKey := genKey(0x01)
	newKey := genKey(0x02)

	Config = mustKeyset(t, keysCfg(map[string]string{"old": oldKey}, "", "old"), "", "")

	activePEM, err := jwt.GenerateKeyPEM()
	require.NoError(t, err)

	retiringPEM, err := jwt.GenerateKeyPEM()
	require.NoError(t, err)

	retiringJSON, err := json.Marshal([][]byte{retiringPEM})
	require.NoError(t, err)

	activeCiphertext, err := Config.EncryptOption(activePEM)
	require.NoError(t, err)

	retiringCiphertext, err := Config.EncryptOption(retiringJSON)
	require.NoError(t, err)

	store := newMockOptionStore()
	store.options[jwtSigningKeyOption] = activeCiphertext
	store.options[jwtRetiringKeysOption] = retiringCiphertext
	store.failSetKey = jwtRetiringKeysOption

	Config = mustKeyset(t, keysCfg(map[string]string{
		"old": oldKey,
		"new": newKey,
	}, "", "new"), "", "")

	err = RekeyJWTSigningKey(store, "")
	require.Error(t, err)

	assert.Equal(t, activeCiphertext, store.options[jwtSigningKeyOption])
	assert.Equal(t, retiringCiphertext, store.options[jwtRetiringKeysOption])
}
