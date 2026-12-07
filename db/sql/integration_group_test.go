package sql

import (
	"fmt"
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

// Deleting a group lists its integrations and then deletes them one by one.
// Another request can move an integration to a different group in between;
// that integration is no longer the group's and must survive with its task
// params. The trigger stands in for the other request: it moves the last
// integration of the list (the list is sorted by name) at the moment the
// first one is deleted.
func TestIntegrationGroup_DeleteLeavesAnIntegrationMovedMeanwhile(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, first := createTestIntegration(t, store)
	endpoint, err := store.GetEndpoints(project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, endpoint, 1)
	other, err := store.CreateIntegrationGroup(db.IntegrationGroup{Name: "other group", ProjectID: project.ID, EndpointID: endpoint[0].ID})
	require.NoError(t, err)

	moved, err := store.CreateIntegration(db.Integration{
		Name: "zz moved meanwhile", ProjectID: project.ID, GroupID: first.GroupID, TemplateID: first.TemplateID,
		TaskParams: &db.TaskParams{Message: "keep me"},
	})
	require.NoError(t, err)
	require.NotNil(t, moved.TaskParamsID)

	listed, err := store.GetIntegrationsByGroup(project.ID, first.GroupID, false)
	require.NoError(t, err)
	require.Len(t, listed, 2)
	require.Equal(t, moved.ID, listed[1].ID, "the moved integration must be deleted after the trigger fires")

	_, err = store.Sql().Exec(fmt.Sprintf(
		"create trigger move_meanwhile before delete on project__integration when old.id = %d "+
			"begin update project__integration set group_id = %d where id = %d; end",
		first.ID, other.ID, moved.ID))
	require.NoError(t, err)

	require.NoError(t, store.DeleteIntegrationGroup(project.ID, first.GroupID))

	_, err = store.GetIntegrationGroup(project.ID, first.GroupID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	_, err = store.GetIntegration(project.ID, first.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)

	survivor, err := store.GetIntegration(project.ID, moved.ID)
	require.NoError(t, err, "the integration left the group before it was deleted")
	assert.Equal(t, other.ID, survivor.GroupID)
	require.NotNil(t, survivor.TaskParams, "its task params stay with it")
	assert.Equal(t, "keep me", survivor.TaskParams.Message)
}

// Another request can also save the first task params of an integration
// between the list and its deletion. The list still says it has none, and the
// new params row, which no foreign key covers, must go with the integration
// all the same. The trigger stands in for the other request: it links a
// params row to the last integration of the list at the moment the first one
// is deleted.
func TestIntegrationGroup_DeleteTakesTaskParamsSavedMeanwhile(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, first := createTestIntegration(t, store)

	late, err := store.CreateIntegration(db.Integration{
		Name: "zz gets params meanwhile", ProjectID: project.ID, GroupID: first.GroupID, TemplateID: first.TemplateID,
	})
	require.NoError(t, err)

	listed, err := store.GetIntegrationsByGroup(project.ID, first.GroupID, false)
	require.NoError(t, err)
	require.Len(t, listed, 2)
	require.Equal(t, late.ID, listed[1].ID, "the integration must be deleted after the trigger fires")
	require.Nil(t, listed[1].TaskParamsID, "the list is read before the params are saved")

	params := db.TaskParams{ProjectID: project.ID, Message: "saved meanwhile"}
	require.NoError(t, store.Sql().Insert(&params))

	_, err = store.Sql().Exec(fmt.Sprintf(
		"create trigger params_meanwhile before delete on project__integration when old.id = %d "+
			"begin update project__integration set task_params_id = %d where id = %d; end",
		first.ID, params.ID, late.ID))
	require.NoError(t, err)

	require.NoError(t, store.DeleteIntegrationGroup(project.ID, first.GroupID))

	_, err = store.GetIntegrationGroup(project.ID, first.GroupID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	_, err = store.GetIntegration(project.ID, late.ID)
	assert.ErrorIs(t, err, db.ErrNotFound)
	var orphan db.TaskParams
	err = store.getObject(project.ID, db.TaskParamsProps, params.ID, &orphan)
	assert.ErrorIs(t, err, db.ErrNotFound, "the params saved after the list was read go with the integration")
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
