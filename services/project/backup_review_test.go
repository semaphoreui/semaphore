package project

// Reproduction of CodeRabbit 4727645700 on PR #4465. Not for commit.

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	proFactory "github.com/semaphoreui/semaphore/pro/db/factory"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// endpointsReadEarlier answers GetEndpoints as it was before the endpoint
// was created: GetBackup reads endpoints, groups and integrations in separate
// queries, and another request created all three in between.
type endpointsReadEarlier struct {
	db.Store
}

func (s endpointsReadEarlier) GetEndpoints(projectID int, params db.RetrieveQueryParams) ([]db.Endpoint, error) {
	return []db.Endpoint{}, nil
}

func TestReview_BackupNamesOnlyGroupsItContains(t *testing.T) {
	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	util.Config = &util.ConfigType{TmpPath: "/tmp"}
	store := sql.InitConfigCreateTestStore()

	proj, err := store.CreateProject(db.Project{Name: "p"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "Repo", GitURL: "git@example.com:test/test", GitBranch: "master"})
	require.NoError(t, err)
	tpl, err := store.CreateTemplate(db.Template{Name: "Deploy", Playbook: "deploy.yml", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	endpoint, err := store.CreateEndpoint(db.Endpoint{Name: "hooks", ProjectID: proj.ID})
	require.NoError(t, err)
	group, err := store.CreateIntegrationGroup(db.IntegrationGroup{Name: "deploys", ProjectID: proj.ID, EndpointID: endpoint.ID})
	require.NoError(t, err)
	_, err = store.CreateIntegration(db.Integration{Name: "hook", ProjectID: proj.ID, GroupID: group.ID, TemplateID: &tpl.ID})
	require.NoError(t, err)

	backup, err := GetBackup(proj.ID, endpointsReadEarlier{Store: store}, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	written := map[string]bool{}
	for _, g := range backup.IntegrationGroups {
		written[g.Name] = true
	}
	for _, i := range backup.Integration {
		require.NotNil(t, i.Group)
		assert.True(t, written[*i.Group], "integration %q names group %q, which the backup does not contain", i.Name, *i.Group)
	}

	str, err := backup.Marshal()
	require.NoError(t, err)
	restored := &BackupFormat{}
	require.NoError(t, restored.Unmarshal(str))
	restored.Meta.Name = "p restored"
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{Username: "u", Name: "U", Email: "u@example.com", Admin: true}})
	require.NoError(t, err)
	_, err = restored.Restore(user, store, proFactory.NewWorkflowStore(store))
	assert.NoError(t, err, "restoring this backup")
}
