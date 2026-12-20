// Package ansible_vault writes files in the Ansible Vault format
// (version 1.2, cipher AES256) with the standard library only, so a secret
// can be handed to ansible-playbook as a vault-encrypted file without the
// ansible-vault binary.
//
// The format, as implemented by ansible-core (lib/ansible/parsing/vault,
// VaultAES256): a random 32-byte salt; PBKDF2-HMAC-SHA256 over the password
// with 10000 iterations yields 80 bytes — a 32-byte AES key, a 32-byte HMAC
// key and a 16-byte counter IV; the plaintext is padded with PKCS7 to the AES
// block size (CTR needs no padding, Ansible pads anyway and unpads on read);
// AES-256-CTR; HMAC-SHA256 of the ciphertext. The body is
// hex(hex(salt) "\n" hex(hmac) "\n" hex(ciphertext)) — hex twice, kept for
// compatibility — wrapped at 80 columns under the header line.
package ansible_vault

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const (
	header     = "$ANSIBLE_VAULT"
	version    = "1.2"
	cipherName = "AES256"

	saltSize   = 32
	keySize    = 32
	iterations = 10000
	lineWidth  = 80
)

// Encrypt returns the content of a vault file holding plaintext, encrypted
// with password and labeled with the task's generated vault ID. The label
// lets Ansible select the password even with vault_id_match enabled.
func Encrypt(plaintext []byte, password, vaultID string) ([]byte, error) {
	salt := make([]byte, saltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("ansible vault: salt: %w", err)
	}
	key1, key2, iv, err := deriveKeys(password, salt)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key1)
	if err != nil {
		return nil, fmt.Errorf("ansible vault: %w", err)
	}
	padded := pkcs7Pad(plaintext, block.BlockSize())
	ciphertext := make([]byte, len(padded))
	cipher.NewCTR(block, iv).XORKeyStream(ciphertext, padded)

	mac := hmac.New(sha256.New, key2)
	mac.Write(ciphertext)

	inner := bytes.Join([][]byte{
		hexEncode(salt),
		hexEncode(mac.Sum(nil)),
		hexEncode(ciphertext),
	}, []byte("\n"))
	body := hexEncode(inner)

	var out bytes.Buffer
	out.Grow(len(header) + len(body) + len(body)/lineWidth + 16)
	out.WriteString(header + ";" + version + ";" + cipherName + ";" + vaultID + "\n")
	for len(body) > lineWidth {
		out.Write(body[:lineWidth])
		out.WriteByte('\n')
		body = body[lineWidth:]
	}
	out.Write(body)
	out.WriteByte('\n')
	return out.Bytes(), nil
}

func deriveKeys(password string, salt []byte) (key1, key2, iv []byte, err error) {
	derived, err := pbkdf2.Key(sha256.New, password, salt, iterations, 2*keySize+aes.BlockSize)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("ansible vault: key derivation: %w", err)
	}
	return derived[:keySize], derived[keySize : 2*keySize], derived[2*keySize:], nil
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	n := blockSize - len(data)%blockSize
	return append(append([]byte{}, data...), bytes.Repeat([]byte{byte(n)}, n)...)
}

func hexEncode(b []byte) []byte {
	out := make([]byte, hex.EncodedLen(len(b)))
	hex.Encode(out, b)
	return out
}
