package api

// Reproductions of the open CodeRabbit / Copilot findings on PR #4465.
// Every test asserts the behaviour the finding asks for, so a failure
// confirms the finding. Not for commit.

import (
	"net/http"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
)

// Copilot 4775253758: the help says a request that fails the endpoint's check
// starts nothing. A group that overrides the auth decides by its own auth.
// This test passes: it confirms the behaviour the help text gets wrong.
func TestReview_OverridingGroupRunsDespiteFailedEndpointAuth(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthToken, "X-Token", "override-alias")
	open := f.addGroup(t, "open", &db.IntegrationAuth{AuthMethod: db.IntegrationAuthNone})
	integration := f.addAlwaysIntegration(t, open, "hook")

	svc := &stubIntegrationService{key: &db.AccessKey{Type: db.AccessKeyString, String: "s3cret"}}
	ctrl := NewIntegrationController(f.store, svc, nil, nil)

	w := send(ctrl, f.alias, `{}`, map[string]string{"X-Token": "wrong"})
	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Contains(t, f.store.ran, integration.ID, "the request failed the endpoint's token check and still started a run")
}
