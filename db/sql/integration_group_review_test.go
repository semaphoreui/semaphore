package sql

// Reproduction of CodeRabbit 4744137003 on PR #4465. Not for commit.

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// DeleteIntegrationGroup, step by step, with an integration that joins the
// group after the list was read: the final group delete removes it through
// the foreign key, and nothing removes its task params.
func TestReview_GroupDeleteLeavesTaskParamsOfIntegrationAddedMeanwhile(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, template := createTestTemplate(t, store)
	endpoint, err := store.CreateEndpoint(db.Endpoint{Name: "hooks", ProjectID: project.ID})
	require.NoError(t, err)
	group, err := store.CreateIntegrationGroup(db.IntegrationGroup{Name: "g", ProjectID: project.ID, EndpointID: endpoint.ID})
	require.NoError(t, err)

	// Step 1 of DeleteIntegrationGroup: read the members.
	members, err := store.GetIntegrationsByGroup(project.ID, group.ID, false)
	require.NoError(t, err)
	require.Empty(t, members)

	// Another request adds an integration with task params to the group.
	added, err := store.CreateIntegration(db.Integration{
		Name: "added meanwhile", ProjectID: project.ID, GroupID: group.ID, TemplateID: &template.ID,
		TaskParams: &db.TaskParams{Message: "orphan?"},
	})
	require.NoError(t, err)
	require.NotNil(t, added.TaskParamsID)

	// Step 2 deletes the listed members (none); step 3 deletes the group.
	for _, integration := range members {
		require.NoError(t, store.deleteIntegrationOfGroup(integration))
	}
	require.NoError(t, store.deleteObject(project.ID, db.IntegrationGroupProps, group.ID))

	_, err = store.GetIntegration(project.ID, added.ID)
	require.ErrorIs(t, err, db.ErrNotFound, "the integration went with the group through the foreign key")

	orphans, err := store.Sql().SelectInt(store.PrepareQuery(
		"select count(*) from project__task_params p where p.project_id=? "+
			"and not exists (select 1 from project__integration i where i.task_params_id = p.id)"), project.ID)
	require.NoError(t, err)
	assert.Zero(t, orphans, "task params of a deleted integration stay behind")
}
