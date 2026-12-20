package ansible_vault

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The executor playbook test covers decryption by Ansible. Check the file
// format and fresh salt here even when Ansible isn't installed.
func TestEncrypt(t *testing.T) {
	plaintext := []byte("token: !unsafe \"secret {{ 1 + 1 }}\"\n")
	first, err := Encrypt(plaintext, "password", "task")
	require.NoError(t, err)
	second, err := Encrypt(plaintext, "password", "task")
	require.NoError(t, err)
	assert.NotEqual(t, first, second)
	lines := strings.Split(strings.TrimSuffix(string(first), "\n"), "\n")
	require.Greater(t, len(lines), 2)
	assert.Equal(t, "$ANSIBLE_VAULT;1.2;AES256;task", lines[0])
	for _, line := range lines[1:] {
		assert.Regexp(t, "^[0-9a-f]{1,80}$", line)
	}
}
