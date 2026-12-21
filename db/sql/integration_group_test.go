package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegrationGroup_CRUD(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, key := createTestProjectWithKey(t, store)
	endpoint, err := store.CreateEndpoint(db.Endpoint{Name: "hooks", ProjectID: project.ID})
	require.NoError(t, err)

	created, err := store.CreateIntegrationGroup(db.IntegrationGroup{
		Name: "deploys", ProjectID: project.ID, EndpointID: endpoint.ID, AuthOverride: true,
		IntegrationAuth: db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthSecretID: &key.ID, AuthHeader: "X-Token"},
	})
	require.NoError(t, err)
	assert.NotZero(t, created.ID)

	loaded, err := store.GetIntegrationGroup(project.ID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created, loaded)

	loaded.Name = "deploys and tests"
	loaded.AuthHeader = "X-Deploy-Token"
	require.NoError(t, store.UpdateIntegrationGroup(loaded))

	updated, err := store.GetIntegrationGroup(project.ID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, loaded, updated)

	list, err := store.GetIntegrationGroups(project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	assert.Equal(t, []db.IntegrationGroup{updated}, list)

	require.NoError(t, store.DeleteIntegrationGroup(project.ID, created.ID))
	_, err = store.GetIntegrationGroup(project.ID, created.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}

func TestIntegrationGroup_InheritingGroupKeepsNoAuth(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, key := createTestProjectWithKey(t, store)
	endpoint, err := store.CreateEndpoint(db.Endpoint{Name: "hooks", ProjectID: project.ID})
	require.NoError(t, err)

	created, err := store.CreateIntegrationGroup(db.IntegrationGroup{
		Name: "inherits", ProjectID: project.ID, EndpointID: endpoint.ID,
		IntegrationAuth: db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthSecretID: &key.ID, AuthHeader: "X-Token"},
	})
	require.NoError(t, err)
	assert.Equal(t, db.IntegrationAuth{}, created.IntegrationAuth, "auth is cleared when the group does not override")

	loaded, err := store.GetIntegrationGroup(project.ID, created.ID)
	require.NoError(t, err)
	assert.Equal(t, db.IntegrationAuth{}, loaded.IntegrationAuth)

	// Switching the override off on update clears it too.
	loaded.AuthOverride = true
	loaded.IntegrationAuth = db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthSecretID: &key.ID}
	require.NoError(t, store.UpdateIntegrationGroup(loaded))
	loaded.AuthOverride = false
	require.NoError(t, store.UpdateIntegrationGroup(loaded))

	reloaded, err := store.GetIntegrationGroup(project.ID, created.ID)
	require.NoError(t, err)
	assert.False(t, reloaded.AuthOverride)
	assert.Equal(t, db.IntegrationAuth{}, reloaded.IntegrationAuth)
}

func TestIntegrationGroup_OverridingNoneKeepsNoKey(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, key := createTestProjectWithKey(t, store)
	endpoint, err := store.CreateEndpoint(db.Endpoint{Name: "hooks", ProjectID: project.ID})
	require.NoError(t, err)

	created, err := store.CreateIntegrationGroup(db.IntegrationGroup{
		Name: "open", ProjectID: project.ID, EndpointID: endpoint.ID, AuthOverride: true,
		IntegrationAuth: db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthSecretID: &key.ID, AuthHeader: "X-Token"},
	})
	require.NoError(t, err)

	missingKey := key.ID + 1000
	created.AuthMethod = db.IntegrationAuthNone
	created.AuthSecretID = &missingKey
	require.NoError(t, store.UpdateIntegrationGroup(created), "a key that is gone is not checked for None")

	loaded, err := store.GetIntegrationGroup(project.ID, created.ID)
	require.NoError(t, err)
	assert.True(t, loaded.AuthOverride)
	assert.Equal(t, db.IntegrationAuth{}, loaded.IntegrationAuth)
}

func TestIntegrationGroup_OverridingAuthMethod(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, _ := createTestProjectWithKey(t, store)
	endpoint, err := store.CreateEndpoint(db.Endpoint{Name: "hooks", ProjectID: project.ID})
	require.NoError(t, err)

	for _, method := range []db.IntegrationAuthMethod{"none", "bogus"} {
		_, err = store.CreateIntegrationGroup(db.IntegrationGroup{
			Name: "refused", ProjectID: project.ID, EndpointID: endpoint.ID, AuthOverride: true,
			IntegrationAuth: db.IntegrationAuth{AuthMethod: method},
		})
		assertValidationError(t, err, "Unknown auth method: "+string(method))
	}
}

func TestIntegrationGroup_Validation(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, _ := createTestProjectWithKey(t, store)
	endpoint, err := store.CreateEndpoint(db.Endpoint{Name: "hooks", ProjectID: project.ID})
	require.NoError(t, err)

	other, otherKey := createTestProjectWithKey(t, store)
	otherEndpoint, err := store.CreateEndpoint(db.Endpoint{Name: "foreign hooks", ProjectID: other.ID})
	require.NoError(t, err)

	_, err = store.CreateIntegrationGroup(db.IntegrationGroup{ProjectID: project.ID, EndpointID: endpoint.ID})
	assertValidationError(t, err, "No Name set for integration group")

	_, err = store.CreateIntegrationGroup(db.IntegrationGroup{Name: "no endpoint", ProjectID: project.ID})
	assertValidationError(t, err, "Integration group must use an endpoint")

	_, err = store.CreateIntegrationGroup(db.IntegrationGroup{Name: "foreign endpoint", ProjectID: project.ID, EndpointID: otherEndpoint.ID})
	assertValidationError(t, err, "Endpoint does not exist in the project")

	_, err = store.CreateIntegrationGroup(db.IntegrationGroup{
		Name: "foreign key", ProjectID: project.ID, EndpointID: endpoint.ID, AuthOverride: true,
		IntegrationAuth: db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthSecretID: &otherKey.ID},
	})
	assertValidationError(t, err, "Auth secret does not exist in the project")

	// Without the override the foreign key is dropped rather than refused: it is never used.
	inheriting, err := store.CreateIntegrationGroup(db.IntegrationGroup{
		Name: "inherits", ProjectID: project.ID, EndpointID: endpoint.ID,
		IntegrationAuth: db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthSecretID: &otherKey.ID},
	})
	require.NoError(t, err)
	assert.Nil(t, inheriting.AuthSecretID)

	moved := inheriting
	moved.EndpointID = otherEndpoint.ID
	err = store.UpdateIntegrationGroup(moved)
	assertValidationError(t, err, "Endpoint does not exist in the project")

	_, err = store.GetIntegrationGroup(other.ID, inheriting.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	assert.ErrorIs(t, store.DeleteIntegrationGroup(other.ID, inheriting.ID), db.ErrNotFound)
}

func TestIntegrationGroup_ByEndpoint(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, _ := createTestProjectWithKey(t, store)
	first, err := store.CreateEndpoint(db.Endpoint{Name: "first", ProjectID: project.ID})
	require.NoError(t, err)
	second, err := store.CreateEndpoint(db.Endpoint{Name: "second", ProjectID: project.ID})
	require.NoError(t, err)

	a, err := store.CreateIntegrationGroup(db.IntegrationGroup{Name: "a", ProjectID: project.ID, EndpointID: first.ID})
	require.NoError(t, err)
	b, err := store.CreateIntegrationGroup(db.IntegrationGroup{Name: "b", ProjectID: project.ID, EndpointID: first.ID})
	require.NoError(t, err)
	_, err = store.CreateIntegrationGroup(db.IntegrationGroup{Name: "c", ProjectID: project.ID, EndpointID: second.ID})
	require.NoError(t, err)

	onFirst, err := store.GetIntegrationGroupsByEndpoint(project.ID, first.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.IntegrationGroup{a, b}, onFirst)

	foreign, err := store.GetIntegrationGroupsByEndpoint(project.ID+1, first.ID)
	require.NoError(t, err)
	assert.Empty(t, foreign)
}

func TestIntegrationGroup_DeleteTakesIntegrationsAndTaskParams(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, integration := createTestIntegration(t, store)

	integration.TaskParams = &db.TaskParams{Message: "hello"}
	require.NoError(t, store.UpdateIntegration(integration))
	withParams, err := store.GetIntegration(project.ID, integration.ID)
	require.NoError(t, err)
	require.NotNil(t, withParams.TaskParamsID)

	matcher, err := store.CreateIntegrationMatcher(project.ID, db.IntegrationMatcher{
		Name: "m", IntegrationID: integration.ID, MatchType: db.IntegrationMatchHeader,
		Method: db.IntegrationMatchMethodEquals, Key: "X-Event", Value: "push",
	})
	require.NoError(t, err)

	refs, err := store.GetIntegrationGroupRefs(project.ID, integration.GroupID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: integration.ID, Name: integration.Name}}, refs.Integrations)

	require.NoError(t, store.DeleteIntegrationGroup(project.ID, integration.GroupID))

	_, err = store.GetIntegration(project.ID, integration.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	_, err = store.GetIntegrationMatcher(project.ID, matcher.ID, integration.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	var orphan db.TaskParams
	err = store.getObject(project.ID, db.TaskParamsProps, *withParams.TaskParamsID, &orphan)
	assert.ErrorIs(t, err, db.ErrNotFound, "the integration's task params go with it")
}

func TestDeleteProject_WithEndpointsAndGroups(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, integration := createTestIntegration(t, store)
	endpoint, err := store.GetEndpoints(project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, endpoint, 1)
	_, err = store.CreateEndpointAlias(db.EndpointAlias{Alias: "gone-with-project", ProjectID: project.ID, EndpointID: endpoint[0].ID})
	require.NoError(t, err)

	require.NoError(t, store.DeleteProject(project.ID))

	_, err = store.GetEndpointByAlias("gone-with-project")
	assert.ErrorIs(t, err, db.ErrNotFound)
	for _, table := range []string{"project__endpoint", "project__integration_group", "project__integration"} {
		count, err := store.Sql().SelectInt(store.PrepareQuery("select count(*) from "+table+" where project_id = ?"), project.ID)
		require.NoError(t, err)
		assert.Zero(t, count, table)
	}
	_, err = store.GetIntegration(project.ID, integration.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}

// The delete reads the group as it is when it runs, not as the user saw it:
// after the integrations were listed, one joined the group with task params,
// one left it for another group, and one got its first task params. The
// first and the last go with their params; the one that left survives with
// its params.
func TestIntegrationGroup_DeleteTakesTheGroupAsItIsNow(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, first := createTestIntegration(t, store)
	endpoint, err := store.GetEndpoints(project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, endpoint, 1)
	other, err := store.CreateIntegrationGroup(db.IntegrationGroup{Name: "other group", ProjectID: project.ID, EndpointID: endpoint[0].ID})
	require.NoError(t, err)

	leaving, err := store.CreateIntegration(db.Integration{
		Name: "leaves", ProjectID: project.ID, GroupID: first.GroupID, TemplateID: first.TemplateID,
		TaskParams: &db.TaskParams{Message: "keep me"},
	})
	require.NoError(t, err)

	refs, err := store.GetIntegrationGroupRefs(project.ID, first.GroupID)
	require.NoError(t, err)
	require.Len(t, refs.Integrations, 2, "what the user saw")

	joined, err := store.CreateIntegration(db.Integration{
		Name: "joins", ProjectID: project.ID, GroupID: first.GroupID, TemplateID: first.TemplateID,
		TaskParams: &db.TaskParams{Message: "joined"},
	})
	require.NoError(t, err)
	leaving.GroupID = other.ID
	require.NoError(t, store.UpdateIntegration(leaving))
	first.TaskParams = &db.TaskParams{Message: "first params"}
	require.NoError(t, store.UpdateIntegration(first))
	first, err = store.GetIntegration(project.ID, first.ID)
	require.NoError(t, err)
	require.NotNil(t, first.TaskParamsID)

	require.NoError(t, store.DeleteIntegrationGroup(project.ID, first.GroupID))

	_, err = store.GetIntegrationGroup(project.ID, first.GroupID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	for _, gone := range []db.Integration{first, joined} {
		_, err = store.GetIntegration(project.ID, gone.ID)
		assert.ErrorIs(t, err, db.ErrNotFound, gone.Name)
		var params db.TaskParams
		err = store.getObject(project.ID, db.TaskParamsProps, *gone.TaskParamsID, &params)
		assert.ErrorIs(t, err, db.ErrNotFound, "the task params of %q go with it", gone.Name)
	}

	survivor, err := store.GetIntegration(project.ID, leaving.ID)
	require.NoError(t, err, "the integration left the group before it was deleted")
	assert.Equal(t, other.ID, survivor.GroupID)
	require.NotNil(t, survivor.TaskParams, "its task params stay with it")
	assert.Equal(t, "keep me", survivor.TaskParams.Message)
}

func TestIntegrationGroup_DeleteOfAMissingGroup(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, integration := createTestIntegration(t, store)

	assert.ErrorIs(t, store.DeleteIntegrationGroup(project.ID, integration.GroupID+1000), db.ErrNotFound)
	assert.ErrorIs(t, store.DeleteIntegrationGroup(project.ID+1000, integration.GroupID), db.ErrNotFound, "another project's group")
	_, err := store.GetIntegration(project.ID, integration.ID)
	assert.NoError(t, err, "nothing is deleted")
}

// See TestEndpoint_UpdateTellsUnchangedFromMissing: the same contract for a group.
func TestIntegrationGroup_UpdateTellsUnchangedFromMissing(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, _ := createTestProjectWithKey(t, store)
	_, group := createTestIntegrationGroup(t, store, project.ID)

	require.NoError(t, store.UpdateIntegrationGroup(group), "an unchanged save succeeds")
	loaded, err := store.GetIntegrationGroup(project.ID, group.ID)
	require.NoError(t, err)
	assert.Equal(t, group, loaded)

	missing := group
	missing.ID += 1000
	assert.ErrorIs(t, store.UpdateIntegrationGroup(missing), db.ErrNotFound)
}
