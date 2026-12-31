package util

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/semaphoreui/semaphore/pkg/jwt"
)

// OptionStore is the minimal interface required to load and persist the JWT
// signing key. db.Store satisfies this interface; using an interface here
// avoids an import cycle between util and db.
type OptionStore interface {
	GetOption(key string) (string, error)
	SetOption(key string, value string) error
}

// jwtSigningKeyOption is the database option key under which the AES-GCM
// encrypted ECDSA P-256 private key PEM is stored.
const jwtSigningKeyOption = "jwt_signing_key"
const jwtRetiringKeysOption = "jwt_retiring_keys"

// InitJWTSignerFromStore initialises the global JWT signer.
// It must be called once after the db.Store has been opened and after ConfigInit has run.
func InitJWTSignerFromStore(store OptionStore) (singer jwt.Signer, err error) {
	if !Config.JWT.Enabled {
		return
	}

	opts := jwtSignerOptions()

	activePEM, err := loadOrCreateJWTKey(store)
	if err != nil {
		return nil, fmt.Errorf("jwt: could not load or create signing key: %w", err)
	}

	retiringPEMs, err := loadRetiringJWTKeys(store, activePEM)
	if err != nil {
		return nil, fmt.Errorf("jwt: could not load retiring signing keys: %w", err)
	}

	signer, err := jwt.NewECDSASignerWithRetiringKeys(activePEM, retiringPEMs, opts)
	if err != nil {
		return nil, fmt.Errorf("jwt: failed to initialise signer: %w", err)
	}

	return signer, nil
}

// jwtSignerOptions builds SignerOptions from the current Config.
func jwtSignerOptions() jwt.SignerOptions {
	ttl := time.Hour
	if Config.JWT.DefaultTTL != "" {
		if parsed, err := time.ParseDuration(Config.JWT.DefaultTTL); err == nil {
			ttl = parsed
		} else {
			fmt.Fprintf(os.Stderr, "jwt: invalid jwt_default_ttl %q, falling back to 1h: %v\n", Config.JWT.DefaultTTL, err)
		}
	}

	maxTTL := 24 * time.Hour
	if Config.JWT.MaxTTL != "" {
		if parsed, err := time.ParseDuration(Config.JWT.MaxTTL); err == nil && parsed > 0 {
			maxTTL = parsed
		} else {
			fmt.Fprintf(os.Stderr, "jwt: invalid jwt_max_ttl %q, falling back to 24h: %v\n", Config.JWT.MaxTTL, err)
		}
	}

	return jwt.SignerOptions{
		Issuer:     Config.JWT.Issuer,
		DefaultTTL: ttl,
		MaxTTL:     maxTTL,
	}
}

// loadOrCreateJWTKey returns the raw PEM bytes of the JWT signing key.
func loadOrCreateJWTKey(store OptionStore) ([]byte, error) {
	stored, err := store.GetOption(jwtSigningKeyOption)
	if err != nil {
		return nil, fmt.Errorf("read option: %w", err)
	}

	if stored != "" {
		return decryptJWTKey(stored)
	}

	pemBytes, err := jwt.GenerateKeyPEM()
	if err != nil {
		return nil, err
	}

	encrypted, err := encryptJWTKey(pemBytes)
	if err != nil {
		return nil, err
	}

	if err := store.SetOption(jwtSigningKeyOption, encrypted); err != nil {
		return nil, fmt.Errorf("persist signing key: %w", err)
	}

	return pemBytes, nil
}

// CheckJWTSigningKey classifies the stored JWT signing key for vault check.
func CheckJWTSigningKey(store OptionStore) (slot string, err error) {
	stored, err := store.GetOption(jwtSigningKeyOption)
	if err != nil {
		return "", fmt.Errorf("read jwt signing key option: %w", err)
	}
	if stored == "" {
		return "", nil
	}
	return Config.classifyOptionSecret(stored), nil
}

// RekeyJWTSigningKey re-encrypts the active and retiring JWT signing keys
// under the active option key.
func RekeyJWTSigningKey(store OptionStore, oldKey string) error {
	activeStored, err := store.GetOption(jwtSigningKeyOption)
	if err != nil {
		return fmt.Errorf("read jwt signing key option: %w", err)
	}

	retiringStored, err := store.GetOption(jwtRetiringKeysOption)
	if err != nil {
		return fmt.Errorf("read jwt retiring keys option: %w", err)
	}

	var activeReEncrypted string
	if activeStored != "" {
		plaintext, err := decryptJWTOption(activeStored, oldKey)
		if err != nil {
			return fmt.Errorf("jwt: decrypt signing key for rekey: %w", err)
		}

		activeReEncrypted, err = Config.EncryptOption(plaintext)
		if err != nil {
			return fmt.Errorf("jwt: re-encrypt signing key: %w", err)
		}
	}

	var retiringReEncrypted string
	if retiringStored != "" {
		plaintext, err := decryptJWTOption(retiringStored, oldKey)
		if err != nil {
			return fmt.Errorf("jwt: decrypt retiring keys for rekey: %w", err)
		}

		retiringReEncrypted, err = Config.EncryptOption(plaintext)
		if err != nil {
			return fmt.Errorf("jwt: re-encrypt retiring keys: %w", err)
		}
	}

	retiringChanged := retiringStored != "" && retiringReEncrypted != retiringStored
	activeChanged := activeStored != "" && activeReEncrypted != activeStored

	if retiringChanged {
		if err := store.SetOption(jwtRetiringKeysOption, retiringReEncrypted); err != nil {
			return fmt.Errorf("jwt: persist re-encrypted retiring keys: %w", err)
		}
	}

	if activeChanged {
		if err := store.SetOption(jwtSigningKeyOption, activeReEncrypted); err != nil {
			if retiringChanged {
				if rollbackErr := store.SetOption(jwtRetiringKeysOption, retiringStored); rollbackErr != nil {
					return fmt.Errorf(
						"jwt: persist re-encrypted signing key: %w (also failed to restore retiring keys: %v)",
						err,
						rollbackErr,
					)
				}
			}

			return fmt.Errorf("jwt: persist re-encrypted signing key: %w", err)
		}
	}

	return nil
}

// decryptJWTOption supports the configured option keyring and the legacy
// explicit old-key migration path.
func decryptJWTOption(stored, oldKey string) ([]byte, error) {
	plaintext, err := Config.DecryptOption(stored)
	if err == nil || oldKey == "" {
		return plaintext, err
	}

	_, ciphertext, _ := parseEnvelope(stored)
	return DecryptAESGCM(ciphertext, oldKey)
}

// encryptJWTKey encrypts pemBytes using the option keyring primary key.
func encryptJWTKey(pemBytes []byte) (string, error) {
	return Config.EncryptOption(pemBytes)
}

// decryptJWTKey reverses encryptJWTKey.
func decryptJWTKey(stored string) ([]byte, error) {
	plaintext, err := Config.DecryptOption(stored)
	if err != nil {
		return nil, fmt.Errorf("jwt: decrypt signing key: %w", err)
	}
	return plaintext, nil
}

// loadRetiringJWTKeys loads previously active JWT signing keys.
func loadRetiringJWTKeys(store OptionStore, activePEM []byte) ([][]byte, error) {
	stored, err := store.GetOption(jwtRetiringKeysOption)
	if err != nil {
		return nil, fmt.Errorf("read retiring keys option: %w", err)
	}

	if stored == "" {
		return nil, nil
	}

	plaintext, err := Config.DecryptOption(stored)
	if err != nil {
		return nil, fmt.Errorf("decrypt retiring keys: %w", err)
	}

	var keys [][]byte
	if err := json.Unmarshal(plaintext, &keys); err != nil {
		return nil, fmt.Errorf("decode retiring keys: %w", err)
	}

	activeSigner, err := jwt.NewECDSASignerFromPEM(activePEM, jwt.SignerOptions{})
	if err != nil {
		return nil, fmt.Errorf("parse active signing key: %w", err)
	}

	seen := map[string]bool{
		activeSigner.KeyID(): true,
	}

	result := make([][]byte, 0, len(keys))

	for _, key := range keys {
		if len(key) == 0 {
			continue
		}

		signer, err := jwt.NewECDSASignerFromPEM(key, jwt.SignerOptions{})
		if err != nil {
			return nil, fmt.Errorf("parse retiring signing key: %w", err)
		}

		kid := signer.KeyID()
		if seen[kid] {
			continue
		}

		seen[kid] = true
		result = append(result, key)
	}

	return result, nil
}

// RotateJWTSigningKey creates a new active signing key while retaining the
// previous active key for verification of outstanding tokens.
func RotateJWTSigningKey(store OptionStore) error {
	activePEM, err := loadOrCreateJWTKey(store)
	if err != nil {
		return fmt.Errorf("jwt: load active signing key: %w", err)
	}

	retiringPEMs, err := loadRetiringJWTKeys(store, activePEM)
	if err != nil {
		return fmt.Errorf("jwt: load retiring signing keys: %w", err)
	}

	newPEM, err := jwt.GenerateKeyPEM()
	if err != nil {
		return fmt.Errorf("jwt: generate replacement signing key: %w", err)
	}

	retiringPEMs = append(retiringPEMs, activePEM)

	retiringJSON, err := json.Marshal(retiringPEMs)
	if err != nil {
		return fmt.Errorf("jwt: encode retiring signing keys: %w", err)
	}

	encryptedRetiring, err := Config.EncryptOption(retiringJSON)
	if err != nil {
		return fmt.Errorf("jwt: encrypt retiring signing keys: %w", err)
	}

	encryptedActive, err := encryptJWTKey(newPEM)
	if err != nil {
		return fmt.Errorf("jwt: encrypt replacement signing key: %w", err)
	}

	// Persist the old key first. If saving the new active key fails,
	// startup filters the duplicate active key from the retiring collection.
	if err := store.SetOption(jwtRetiringKeysOption, encryptedRetiring); err != nil {
		return fmt.Errorf("jwt: persist retiring signing keys: %w", err)
	}

	if err := store.SetOption(jwtSigningKeyOption, encryptedActive); err != nil {
		return fmt.Errorf("jwt: persist replacement signing key: %w", err)
	}

	return nil
}
