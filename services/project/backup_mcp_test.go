package project

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	proFactory "github.com/semaphoreui/semaphore/pro/db/factory"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The token of an MCP server is a secret of the project like any other: the
// backup lists it by name and type, without the value. MCP servers are not
// part of the backup format yet, so nothing refers to it after a restore.
func TestBackup_McpTokenIsAnOrdinaryKey(t *testing.T) {
	previousConfig := util.Config
	t.Cleanup(func() { util.Config = previousConfig })
	util.Config = &util.ConfigType{TmpPath: "/tmp"}

	store := sql.InitConfigCreateTestStore()

	proj, err := store.CreateProject(db.Project{Name: "agents"})
	require.NoError(t, err)
	secret := "encrypted"
	key, err := store.CreateAccessKey(db.AccessKey{
		Name: "github token", ProjectID: &proj.ID, Type: db.AccessKeyString, Secret: &secret,
	})
	require.NoError(t, err)

	_, _, err = store.CreateMcpInventory(
		db.Inventory{ProjectID: proj.ID, Name: "mcp", Type: db.InventoryMcp},
		[]db.McpServer{{Name: "github", URL: "https://api.githubcopilot.com/mcp/", Enabled: true, TokenKeyID: &key.ID}})
	require.NoError(t, err)

	backup, err := GetBackup(proj.ID, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	require.Len(t, backup.Keys, 1)
	assert.Equal(t, "github token", backup.Keys[0].Name)
	body, err := backup.Marshal()
	require.NoError(t, err)
	assert.NotContains(t, body, secret)

	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{
		Username: "test", Name: "Test", Email: "test@example.com", Admin: true,
	}})
	require.NoError(t, err)

	backup.Meta.Name = "agents restored"
	restored, err := backup.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	keys, err := store.GetAccessKeys(restored.ID, db.GetAccessKeyOptions{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, keys, 1)
	assert.Equal(t, db.AccessKeyString, keys[0].Type)
}
