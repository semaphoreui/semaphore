package util

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadFileWithLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "key.json")
	require.NoError(t, os.WriteFile(path, []byte("secret"), 0o600))

	t.Run("accepts file at the limit", func(t *testing.T) {
		data, err := ReadFileWithLimit(path, 6)
		require.NoError(t, err)
		assert.Equal(t, []byte("secret"), data)
	})

	t.Run("rejects file above the limit", func(t *testing.T) {
		data, err := ReadFileWithLimit(path, 5)
		require.Error(t, err)
		assert.Nil(t, data)
		assert.Contains(t, err.Error(), "exceeds size limit")
		assert.Contains(t, err.Error(), "maximum is 5 bytes")
	})

	t.Run("rejects non-positive limit", func(t *testing.T) {
		_, err := ReadFileWithLimit(path, 0)
		require.Error(t, err)
	})
}
