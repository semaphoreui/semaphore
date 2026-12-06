package review_tmp

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

// CodeRabbit 4727645682: the public webhook inherits the global session security.
func TestReview_WebhookNeedsNoSession(t *testing.T) {
	raw, err := os.ReadFile("../../api-docs.yml")
	require.NoError(t, err)
	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &doc))
	t.Logf("global security: %v", doc["security"])

	post := doc["paths"].(map[string]any)["/integrations/{integration_alias}"].(map[string]any)["post"].(map[string]any)
	security, ok := post["security"]
	assert.True(t, ok, "the webhook operation has no security of its own, so it inherits %v", doc["security"])
	assert.Empty(t, security)
}
