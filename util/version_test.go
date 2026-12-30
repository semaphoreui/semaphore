package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseMinorVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		want    string
		ok      bool
	}{
		{"release", "2.21.3", "2.21", true},
		{"release with v", "v2.21.3", "2.21", true},
		{"another patch of the same release", "2.21.17", "2.21", true},
		{"release candidate", "2.22.0-rc1", "2.22", true},
		{"beta", "2.22.0-beta9", "2.22", true},
		{"commits after a tag", "v2.16.0~3", "2.16", true},
		{"git describe", "v2.20.19-beta1-453-g406944178", "2.20", true},
		{"build metadata", "2.21.0+pro", "2.21", true},
		{"no patch", "2.21", "2.21", true},
		{"two-digit minor is not a fraction", "2.10.0", "2.10", true},
		{"leading zeros", "02.021.1", "2.21", true},
		{"zero minor", "3.0.0", "3.0", true},
		{"undefined", "undefined", "", false},
		{"branch", "develop", "", false},
		{"branch with slash", "feat/x", "", false},
		{"stable branch", "2-21-stable", "", false},
		{"empty", "", "", false},
		{"letter instead of minor", "2.x.1", "", false},
		{"major only", "2", "", false},
		{"minor glued to text", "2.21rc1", "", false},
		{"text before the version", "semaphore-2.21.3", "", false},
		{"too long number", "2.12345.0", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ParseMinorVersion(tt.version)
			assert.Equal(t, tt.ok, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestMinorVersion_ReadsVer(t *testing.T) {
	old := Ver
	t.Cleanup(func() { Ver = old })

	Ver = "2.21.7"
	got, ok := MinorVersion()
	assert.True(t, ok)
	assert.Equal(t, "2.21", got)

	Ver = "undefined"
	got, ok = MinorVersion()
	assert.False(t, ok)
	assert.Empty(t, got)
}
