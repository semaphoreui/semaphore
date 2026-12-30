package api

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// The public webhook takes no session: without security of its own, the
// operation would inherit the global one and the docs would ask for a token.
func TestApiDocs_WebhookNeedsNoSession(t *testing.T) {
	raw, err := os.ReadFile("../api-docs.yml")
	require.NoError(t, err)
	// A path item holds a parameter list next to its operations.
	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	post, ok := doc.Paths["/integrations/{integration_alias}"]["post"].(map[string]any)
	require.True(t, ok, "the webhook operation is documented")
	security, ok := post["security"]
	require.True(t, ok, "the webhook operation has security of its own")
	assert.Empty(t, security)
}
