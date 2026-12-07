package api

// Reproductions of the open CodeRabbit / Copilot findings on PR #4465.
// Every test asserts the behaviour the finding asks for, so a failure
// confirms the finding. Not for commit.

import (
	"net/http"
	"testing"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Copilot 4775253577: the store accepts an auth method the receiver does not
// know, and then every request is refused.
func TestReview_UnknownAuthMethodIsNotStored(t *testing.T) {
	for _, method := range []db.IntegrationAuthMethod{"none", "bogus"} {
		t.Run(string(method), func(t *testing.T) {
			f := newReceiveFixture(t, db.IntegrationAuthNone, "", string(method)+"-probe-alias")

			created, err := f.store.CreateEndpoint(db.Endpoint{
				Name: "probe", ProjectID: f.project.ID,
				IntegrationAuth: db.IntegrationAuth{AuthMethod: method},
			})
			if err != nil {
				return // refused: what the finding asks for
			}

			_, err = f.store.CreateEndpointAlias(db.EndpointAlias{Alias: string(method) + "-alias", ProjectID: f.project.ID, EndpointID: created.ID})
			require.NoError(t, err)
			group, err := f.store.CreateIntegrationGroup(db.IntegrationGroup{Name: "g", ProjectID: f.project.ID, EndpointID: created.ID})
			require.NoError(t, err)
			f.addAlwaysIntegration(t, group, "hook")

			ctrl := NewIntegrationController(f.store, &stubIntegrationService{}, nil, nil)
			send(ctrl, string(method)+"-alias", `{}`, nil)

			calls := receivedCalls(t, f.store, string(method)+"-alias")
			require.Len(t, calls, 1)
			assert.NotEqual(t, db.IntegrationCallUnauthorized, calls[0].Outcome,
				"accepted on save, but every request is refused: %s", calls[0].Reason)
		})
	}
}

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

// Copilot 4775253377: integration POST/PUT bodies without group_id, valid
// before the redesign, are now refused.
func TestReview_IntegrationWithoutGroupIsRefused(t *testing.T) {
	f := newReceiveFixture(t, db.IntegrationAuthNone, "", "api-compat-alias")

	_, err := f.store.CreateIntegration(db.Integration{Name: "old client", ProjectID: f.project.ID, TemplateID: &f.template.ID})
	assert.NoError(t, err, "a body of the previous API (no group_id) is refused")
}

// Copilot 4775253377: the alias routes of the previous API are gone.
func TestReview_LegacyAliasRoutesExist(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	util.Config.Debugging = &util.DebuggingConfig{}
	router := Route(store, nil, nil, nil, fakeRoleMappingStore{}, nil, nil, poolWithTasks(), nil, nil, nil, nil, nil, nil, nil, noLicense{}, nil, nil, nil, nil, nil)

	templates := map[string]bool{}
	require.NoError(t, router.Walk(func(route *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		if tpl, err := route.GetPathTemplate(); err == nil {
			templates[tpl] = true
		}
		return nil
	}))

	assert.True(t, templates["/api/project/{project_id}/endpoints/{endpoint_id}/aliases"], "control: the walk sees the new alias route")

	for _, legacy := range []string{
		"/api/project/{project_id}/integrations/aliases",
		"/api/project/{project_id}/integrations/{integration_id}/aliases",
	} {
		assert.True(t, templates[legacy], "route of the previous API is missing: %s", legacy)
	}
}
