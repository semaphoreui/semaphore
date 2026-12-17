package project

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/db/sql"
	proFactory "github.com/semaphoreui/semaphore/pro/db/factory"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// inventoryNames are the names of the inventories of a template: the ones it
// owns and the shared workspaces attached to it.
func inventoryNames(t *testing.T, store db.Store, projectID, templateID int) []string {
	t.Helper()
	inventories, err := store.GetInventories(projectID,
		db.RetrieveQueryParams{Ownership: db.OwnershipFilter{TemplateID: &templateID}}, nil)
	require.NoError(t, err)
	names := make([]string, 0, len(inventories))
	for _, inventory := range inventories {
		names = append(names, inventory.Name)
	}
	return names
}

func TestBackupRestore_SharedWorkspaces(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	proj, err := store.CreateProject(db.Project{Name: "Shared"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "none", Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "infra", GitURL: "git@example.com:infra", GitBranch: "main"})
	require.NoError(t, err)

	workspace := func(name string, shared bool) db.Inventory {
		inventory, e := store.CreateInventory(db.Inventory{
			ProjectID: proj.ID, Name: name, Type: db.InventoryTofuWorkspace, Inventory: name, Shared: shared,
		})
		require.NoError(t, e)
		return inventory
	}
	prod := workspace("prod", true)
	staging := workspace("staging", true)
	workspace("unused", true)
	workspace("free", false)

	// The default workspace of "network" is a shared one it is attached to;
	// "compute" is attached to two and runs in neither by default; "plain"
	// is attached to none. The backup does not look at the app of a template,
	// and the empty one needs no configuration.
	network, err := store.CreateTemplate(db.Template{Name: "network", Playbook: "network", ProjectID: proj.ID, RepositoryID: repo.ID, InventoryID: &prod.ID})
	require.NoError(t, err)
	compute, err := store.CreateTemplate(db.Template{Name: "compute", Playbook: "compute", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	_, err = store.CreateTemplate(db.Template{Name: "plain", Playbook: "plain", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	require.NoError(t, store.AttachSharedInventory(proj.ID, network.ID, prod.ID))
	require.NoError(t, store.AttachSharedInventory(proj.ID, compute.ID, staging.ID))
	require.NoError(t, store.AttachSharedInventory(proj.ID, compute.ID, prod.ID))

	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{Username: "u", Name: "U", Email: "u@example.com", Admin: true}})
	require.NoError(t, err)

	backup, err := GetBackup(proj.ID, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	exported := map[string][]string{}
	for _, template := range backup.Templates {
		exported[template.Name] = template.SharedInventories
	}
	// By name, in the order of the names: the file does not depend on the ids.
	assert.Equal(t, map[string][]string{
		"network": {"prod"},
		"compute": {"prod", "staging"},
		"plain":   nil,
	}, exported)

	str, err := backup.Marshal()
	require.NoError(t, err)
	restoredBackup := &BackupFormat{}
	require.NoError(t, restoredBackup.Unmarshal(str))
	restoredBackup.Meta.Name = "Shared restored"
	require.NoError(t, restoredBackup.Verify())
	restored, err := restoredBackup.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	templateIDs := map[string]int{}
	for _, template := range templates {
		templateIDs[template.Name] = template.ID
	}
	require.Len(t, templateIDs, 3)

	assert.Equal(t, []string{"prod"}, inventoryNames(t, store, restored.ID, templateIDs["network"]))
	assert.Equal(t, []string{"prod", "staging"}, inventoryNames(t, store, restored.ID, templateIDs["compute"]))
	assert.Empty(t, inventoryNames(t, store, restored.ID, templateIDs["plain"]))

	// The links are those of the restored project: its own workspaces, its own templates.
	inventories, err := store.GetInventories(restored.ID, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	shared := map[string]bool{}
	for _, inventory := range inventories {
		shared[inventory.Name] = inventory.Shared
		assert.NotContains(t, []int{prod.ID, staging.ID}, inventory.ID)
	}
	assert.Equal(t, map[string]bool{"prod": true, "staging": true, "unused": true, "free": false}, shared)

	// The source project keeps what it had.
	assert.Equal(t, []string{"prod"}, inventoryNames(t, store, proj.ID, network.ID))
	assert.Equal(t, []string{"prod", "staging"}, inventoryNames(t, store, proj.ID, compute.ID))
}

func TestBackupRestore_AFileWithoutSharedInventories(t *testing.T) {
	// A file written before version 8 names no attached workspaces: the
	// templates are restored attached to none.
	backup := &BackupFormat{
		Version:      7,
		Meta:         BackupMeta{Project: db.Project{Name: "Old file"}},
		Keys:         []BackupAccessKey{{AccessKey: db.AccessKey{Name: "none", Type: db.AccessKeyNone}}},
		Repositories: []BackupRepository{{Repository: db.Repository{Name: "infra", GitURL: "git@example.com:infra", GitBranch: "main"}, SSHKey: new("none")}},
		Inventories: []BackupInventory{
			{Inventory: db.Inventory{Name: "prod", Type: db.InventoryTofuWorkspace, Inventory: "prod", Shared: true}},
		},
		Templates: []BackupTemplate{
			{Template: db.Template{Name: "network", Playbook: "network"}, Repository: "infra", Inventory: new("prod")},
		},
	}
	require.NoError(t, backup.Verify())

	store := sql.InitConfigCreateTestStore()
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{Username: "u", Name: "U", Email: "u@example.com", Admin: true}})
	require.NoError(t, err)
	restored, err := backup.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	require.NotNil(t, templates[0].InventoryID)
	assert.Empty(t, inventoryNames(t, store, restored.ID, templates[0].ID))
}

func TestVerify_RejectsBrokenSharedInventories(t *testing.T) {
	inventories := []BackupInventory{
		{Inventory: db.Inventory{Name: "prod", Type: db.InventoryTofuWorkspace, Shared: true}},
		{Inventory: db.Inventory{Name: "free", Type: db.InventoryTofuWorkspace}},
	}

	tests := []struct {
		name   string
		shared []string
		want   string
	}{
		{"an inventory the file does not have", []string{"missing"}, `shared_inventories names unknown inventory "missing"`},
		{"a workspace that is not shared", []string{"free"}, `shared_inventories names inventory "free", which is not shared`},
		{"the same workspace twice", []string{"prod", "prod"}, `shared_inventories lists inventory "prod" twice`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := BackupTemplate{Template: db.Template{Name: "network"}, Repository: "infra", SharedInventories: tt.shared}
			backup := &BackupFormat{
				Repositories: []BackupRepository{{Repository: db.Repository{Name: "infra"}}},
				Inventories:  inventories,
				Templates:    []BackupTemplate{template},
			}

			err := template.Verify(backup)

			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}

	t.Run("a shared workspace attached once is accepted", func(t *testing.T) {
		template := BackupTemplate{Template: db.Template{Name: "network"}, Repository: "infra", SharedInventories: []string{"prod"}}
		backup := &BackupFormat{
			Repositories: []BackupRepository{{Repository: db.Repository{Name: "infra"}}},
			Inventories:  inventories,
			Templates:    []BackupTemplate{template},
		}

		assert.NoError(t, template.Verify(backup))
	})
}

func TestBackupInventory_VerifyRejectsASharedInventoryThatIsNoWorkspace(t *testing.T) {
	inv := BackupInventory{Inventory: db.Inventory{Name: "hosts", Type: db.InventoryStatic, Shared: true}}

	err := inv.Verify(&BackupFormat{Inventories: []BackupInventory{inv}})

	require.Error(t, err)
	assert.Contains(t, err.Error(), `inventory "hosts": only a workspace can be shared`)
}

// sharingStore shares a workspace in the middle of a backup: share runs once,
// in the read that follows the inventories.
type sharingStore struct {
	db.Store
	share func()
}

func (s *sharingStore) GetEnvironments(projectID int, params db.RetrieveQueryParams) ([]db.Environment, error) {
	if s.share != nil {
		share := s.share
		s.share = nil
		share()
	}
	return s.Store.GetEnvironments(projectID, params)
}

func TestBackupRestore_AWorkspaceSharedDuringTheBackup(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	proj, err := store.CreateProject(db.Project{Name: "Sharing"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "none", Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "infra", GitURL: "git@example.com:infra", GitBranch: "main"})
	require.NoError(t, err)
	network, err := store.CreateTemplate(db.Template{Name: "network", Playbook: "network", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	compute, err := store.CreateTemplate(db.Template{Name: "compute", Playbook: "compute", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	// The workspace of "network" alone when the backup starts.
	prod, err := store.CreateInventory(db.Inventory{
		ProjectID: proj.ID, Name: "prod", Type: db.InventoryTofuWorkspace, Inventory: "prod", TemplateID: &network.ID,
	})
	require.NoError(t, err)
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{Username: "u", Name: "U", Email: "u@example.com", Admin: true}})
	require.NoError(t, err)

	// What a save that shares the workspace and an attach of a second template do.
	racing := &sharingStore{Store: store, share: func() {
		shared := prod
		shared.Shared = true
		shared.TemplateID = nil
		require.NoError(t, store.UpdateInventory(shared))
		require.NoError(t, store.AttachSharedInventory(proj.ID, compute.ID, prod.ID))
	}}

	backup, err := GetBackup(proj.ID, racing, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	require.Nil(t, racing.share, "the workspace was not shared during the backup")
	assert.Equal(t, []string{"prod"}, inventoryNames(t, store, proj.ID, compute.ID))

	// The file holds the workspace as it was before the save: not shared and
	// attached to no template, not the flag of one moment with the links of another.
	require.Len(t, backup.Inventories, 1)
	assert.False(t, backup.Inventories[0].Shared)
	for _, template := range backup.Templates {
		assert.Empty(t, template.SharedInventories, "template %q", template.Name)
	}

	str, err := backup.Marshal()
	require.NoError(t, err)
	restoredBackup := &BackupFormat{}
	require.NoError(t, restoredBackup.Unmarshal(str))
	restoredBackup.Meta.Name = "Sharing restored"
	require.NoError(t, restoredBackup.Verify())
	restored, err := restoredBackup.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	inventories, err := store.GetInventories(restored.ID, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	require.Len(t, inventories, 1)
	assert.False(t, inventories[0].Shared)
}
