package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newAgentTestStore returns a store that accepts agent and script templates.
func newAgentTestStore(t *testing.T) *SqlDb {
	t.Helper()
	config := util.Config
	t.Cleanup(func() { util.Config = config })
	store := InitConfigCreateTestStore()
	util.Config.Apps = map[string]util.App{
		string(db.AppClaude): {Active: true}, string(db.AppCodex): {Active: true}, string(db.AppBash): {Active: true},
	}
	return store
}

func agentTestTemplate(projectID, repoID int, keyID *int) db.Template {
	return db.Template{
		Name: "agent", App: db.AppClaude, ProjectID: projectID, RepositoryID: repoID,
		TaskParams: db.MapStringAnyField{"prompt": "fix the build"}, HarnessKeyID: keyID,
	}
}

func TestTemplateHarnessKey_IsStored(t *testing.T) {
	store := newAgentTestStore(t)
	projectID, repoID := newTemplateTestProject(t, store)
	first := newMcpTokenKey(t, store, projectID, "first", "enc-1")
	second := newMcpTokenKey(t, store, projectID, "second", "enc-2")

	tpl, err := store.CreateTemplate(agentTestTemplate(projectID, repoID, &first.ID))
	require.NoError(t, err)

	stored, err := store.GetTemplate(projectID, tpl.ID)
	require.NoError(t, err)
	assert.Equal(t, &first.ID, stored.HarnessKeyID)
	assert.Nil(t, stored.HarnessKey, "only a task loads the secret")

	stored.HarnessKeyID = &second.ID
	require.NoError(t, store.UpdateTemplate(stored))

	list, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, &second.ID, list[0].HarnessKeyID)

	// An agent that becomes a script gives the key up.
	stored.App = db.AppBash
	stored.Playbook = "deploy.sh"
	stored.TaskParams = nil
	stored.HarnessKeyID = nil
	require.NoError(t, store.UpdateTemplate(stored))
	stored, err = store.GetTemplate(projectID, tpl.ID)
	require.NoError(t, err)
	assert.Nil(t, stored.HarnessKeyID)
}

func TestTemplateHarnessKey_Rejected(t *testing.T) {
	store := newAgentTestStore(t)
	projectID, repoID := newTemplateTestProject(t, store)
	otherProjectID, _ := newTemplateTestProject(t, store)
	good := newMcpTokenKey(t, store, projectID, "good", "enc")
	foreign := newMcpTokenKey(t, store, otherProjectID, "foreign", "enc")

	tpl, err := store.CreateTemplate(agentTestTemplate(projectID, repoID, &good.ID))
	require.NoError(t, err)

	create := func(key db.AccessKey) int {
		secret := "enc"
		key.ProjectID, key.Secret = &projectID, &secret
		created, err := store.CreateAccessKey(key)
		require.NoError(t, err)
		return created.ID
	}

	tests := []struct {
		name    string
		keyID   int
		wantErr string
	}{
		{"another project", foreign.ID, "not found in the project"},
		{"no such secret", 100500, "not found in the project"},
		{"environment secret", create(db.AccessKey{Name: "env", Type: db.AccessKeyString, Owner: db.AccessKeyEnvironment}), "not found in the project"},
		{"storage credential", create(db.AccessKey{Name: "storage", Type: db.AccessKeyString, Owner: db.AccessKeySecretStorage}), "not found in the project"},
		{"login with password", create(db.AccessKey{Name: "login", Type: db.AccessKeyLoginPassword}), "must be a secret of type string"},
		{"ssh key", create(db.AccessKey{Name: "ssh", Type: db.AccessKeySSH}), "must be a secret of type string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var validationErr *common_errors.ValidationError

			created := agentTestTemplate(projectID, repoID, &tt.keyID)
			created.Name = "another agent"
			_, err := store.CreateTemplate(created)
			assert.ErrorAs(t, err, &validationErr)
			assert.ErrorContains(t, err, tt.wantErr)

			changed := agentTestTemplate(projectID, repoID, &tt.keyID)
			changed.ID = tpl.ID
			err = store.UpdateTemplate(changed)
			assert.ErrorAs(t, err, &validationErr)
			assert.ErrorContains(t, err, tt.wantErr)
		})
	}

	list, err := store.GetTemplates(projectID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, list, 1, "nothing was created")
	assert.Equal(t, &good.ID, list[0].HarnessKeyID, "nothing was changed")
}

func TestDeleteAccessKey_HeldByAgentTemplate(t *testing.T) {
	store := newAgentTestStore(t)
	projectID, repoID := newTemplateTestProject(t, store)
	key := newMcpTokenKey(t, store, projectID, "llm key", "enc")
	tpl, err := store.CreateTemplate(agentTestTemplate(projectID, repoID, &key.ID))
	require.NoError(t, err)

	refs, err := store.GetAccessKeyRefs(projectID, key.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: tpl.ID, Name: "agent"}}, refs.Templates)

	assert.ErrorIs(t, store.DeleteAccessKey(projectID, key.ID), db.ErrInvalidOperation)

	require.NoError(t, store.DeleteTemplate(projectID, tpl.ID))
	assert.NoError(t, store.DeleteAccessKey(projectID, key.ID))
}

// The alias of a workspace holds the key that guards its HTTP backend. The
// deletion of the key relies on the references to refuse before the value is
// removed from an external storage.
func TestGetAccessKeyRefs_TerraformAlias(t *testing.T) {
	store := newAgentTestStore(t)
	projectID, _ := newTemplateTestProject(t, store)
	key := newMcpTokenKey(t, store, projectID, "backend key", "enc")
	alias := func(name string, sshKeyID *int) db.ObjectReferrer {
		inventory, err := store.CreateInventory(db.Inventory{
			ProjectID: projectID, Name: name, Type: db.InventoryTerraformWorkspace, SSHKeyID: sshKeyID,
		})
		require.NoError(t, err)
		for _, suffix := range []string{"-a", "-b"} {
			_, err = store.exec("insert into project__terraform_inventory_alias (project_id, inventory_id, auth_key_id, alias) values (?, ?, ?, ?)",
				projectID, inventory.ID, key.ID, name+suffix)
			require.NoError(t, err)
		}
		return db.ObjectReferrer{ID: inventory.ID, Name: name}
	}
	want := []db.ObjectReferrer{alias("production", nil), alias("staging", &key.ID)}

	refs, err := store.GetAccessKeyRefs(projectID, key.ID)

	require.NoError(t, err)
	assert.ElementsMatch(t, want, refs.Inventories, "each workspace once")
	assert.ErrorIs(t, store.DeleteAccessKey(projectID, key.ID), db.ErrInvalidOperation)
}

// The reference from a template to its secret must not hold up the project.
func TestDeleteProject_WithAgentTemplate(t *testing.T) {
	store := newAgentTestStore(t)
	projectID, repoID := newTemplateTestProject(t, store)
	key := newMcpTokenKey(t, store, projectID, "llm key", "enc")
	_, err := store.CreateTemplate(agentTestTemplate(projectID, repoID, &key.ID))
	require.NoError(t, err)

	require.NoError(t, store.DeleteProject(projectID))

	_, err = store.GetProject(projectID)
	assert.ErrorIs(t, err, db.ErrNotFound)
}
