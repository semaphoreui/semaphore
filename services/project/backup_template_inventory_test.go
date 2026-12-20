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

// inventoryNames are the names of the inventories attached to a template.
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

func TestBackupRestore_InventoriesAttachedToTemplates(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	proj, err := store.CreateProject(db.Project{Name: "Attached"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "none", Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "infra", GitURL: "git@example.com:infra", GitBranch: "main"})
	require.NoError(t, err)

	workspace := func(name string) db.Inventory {
		inventory, e := store.CreateInventory(db.Inventory{
			ProjectID: proj.ID, Name: name, Type: db.InventoryTofuWorkspace, Inventory: name,
		})
		require.NoError(t, e)
		return inventory
	}
	prod := workspace("prod")
	staging := workspace("staging")
	workspace("unused")

	// The default workspace of "network" is one it is attached to; "compute"
	// is attached to two and runs in neither by default; "plain" is attached
	// to none. The backup does not look at the app of a template, and the
	// empty one needs no configuration.
	network, err := store.CreateTemplate(db.Template{Name: "network", Playbook: "network", ProjectID: proj.ID, RepositoryID: repo.ID, InventoryID: &prod.ID})
	require.NoError(t, err)
	compute, err := store.CreateTemplate(db.Template{Name: "compute", Playbook: "compute", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	_, err = store.CreateTemplate(db.Template{Name: "plain", Playbook: "plain", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	require.NoError(t, store.AttachTemplateInventory(proj.ID, network.ID, prod.ID))
	require.NoError(t, store.AttachTemplateInventory(proj.ID, compute.ID, staging.ID))
	require.NoError(t, store.AttachTemplateInventory(proj.ID, compute.ID, prod.ID))

	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{Username: "u", Name: "U", Email: "u@example.com", Admin: true}})
	require.NoError(t, err)

	backup, err := GetBackup(proj.ID, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	exported := map[string][]string{}
	for _, template := range backup.Templates {
		exported[template.Name] = template.Inventories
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
	restoredBackup.Meta.Name = "Attached restored"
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
	names := make([]string, 0, len(inventories))
	for _, inventory := range inventories {
		names = append(names, inventory.Name)
		assert.NotContains(t, []int{prod.ID, staging.ID}, inventory.ID)
	}
	assert.Equal(t, []string{"prod", "staging", "unused"}, names)

	// The source project keeps what it had.
	assert.Equal(t, []string{"prod"}, inventoryNames(t, store, proj.ID, network.ID))
	assert.Equal(t, []string{"prod", "staging"}, inventoryNames(t, store, proj.ID, compute.ID))
}

// A file written before version 8 names no attached inventories. A workspace
// template still runs in its default workspace, so the restore attaches it to
// that one; a template of another app is attached to none.
func TestBackupRestore_AFileWithoutAttachedInventories(t *testing.T) {
	backup := &BackupFormat{
		Version:      7,
		Meta:         BackupMeta{Project: db.Project{Name: "Old file"}},
		Keys:         []BackupAccessKey{{AccessKey: db.AccessKey{Name: "none", Type: db.AccessKeyNone}}},
		Repositories: []BackupRepository{{Repository: db.Repository{Name: "infra", GitURL: "git@example.com:infra", GitBranch: "main"}, SSHKey: new("none")}},
		Inventories: []BackupInventory{
			{Inventory: db.Inventory{Name: "prod", Type: db.InventoryTofuWorkspace, Inventory: "prod"}},
		},
		Templates: []BackupTemplate{
			{Template: db.Template{Name: "network", App: db.AppTofu}, Repository: "infra", Inventory: new("prod")},
			{Template: db.Template{Name: "script", Playbook: "script"}, Repository: "infra", Inventory: new("prod")},
		},
	}
	require.NoError(t, backup.Verify())

	store := sql.InitConfigCreateTestStore()
	util.Config.Apps[string(db.AppTofu)] = util.App{}
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{Username: "u", Name: "U", Email: "u@example.com", Admin: true}})
	require.NoError(t, err)
	restored, err := backup.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 2)
	attached := map[string][]string{}
	for _, template := range templates {
		require.NotNil(t, template.InventoryID)
		attached[template.Name] = inventoryNames(t, store, restored.ID, template.ID)
	}
	assert.Equal(t, map[string][]string{"network": {"prod"}, "script": {}}, attached)
}

func TestVerify_RejectsBrokenTemplateInventories(t *testing.T) {
	inventories := []BackupInventory{
		{Inventory: db.Inventory{Name: "prod", Type: db.InventoryTofuWorkspace}},
		{Inventory: db.Inventory{Name: "staging", Type: db.InventoryTofuWorkspace}},
	}

	tests := []struct {
		name     string
		attached []string
		want     string
	}{
		{"an inventory the file does not have", []string{"missing"}, `inventories names unknown inventory "missing"`},
		{"the same inventory twice", []string{"prod", "staging", "prod"}, `inventories lists inventory "prod" twice`},
		{"an inventory attached once", []string{"prod"}, ""},
		{"several inventories", []string{"prod", "staging"}, ""},
		{"none", nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			template := BackupTemplate{Template: db.Template{Name: "network"}, Repository: "infra", Inventories: tt.attached}
			backup := &BackupFormat{
				Repositories: []BackupRepository{{Repository: db.Repository{Name: "infra"}}},
				Inventories:  inventories,
				Templates:    []BackupTemplate{template},
			}

			err := template.Verify(backup)

			if tt.want == "" {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
		})
	}
}

// attachingStore attaches a new inventory in the middle of a backup: attach
// runs once, in the read that follows the inventories.
type attachingStore struct {
	db.Store
	attach func()
}

func (s *attachingStore) GetEnvironments(projectID int, params db.RetrieveQueryParams) ([]db.Environment, error) {
	if s.attach != nil {
		attach := s.attach
		s.attach = nil
		attach()
	}
	return s.Store.GetEnvironments(projectID, params)
}

func TestBackupRestore_AnInventoryAttachedDuringTheBackup(t *testing.T) {
	store := sql.InitConfigCreateTestStore()
	proj, err := store.CreateProject(db.Project{Name: "Attaching"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{ProjectID: &proj.ID, Name: "none", Type: db.AccessKeyNone})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{ProjectID: proj.ID, SSHKeyID: key.ID, Name: "infra", GitURL: "git@example.com:infra", GitBranch: "main"})
	require.NoError(t, err)
	network, err := store.CreateTemplate(db.Template{Name: "network", Playbook: "network", ProjectID: proj.ID, RepositoryID: repo.ID})
	require.NoError(t, err)
	prod, err := store.CreateInventory(db.Inventory{ProjectID: proj.ID, Name: "prod", Type: db.InventoryTofuWorkspace, Inventory: "prod"})
	require.NoError(t, err)
	require.NoError(t, store.AttachTemplateInventory(proj.ID, network.ID, prod.ID))
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "3412341234123", User: db.User{Username: "u", Name: "U", Email: "u@example.com", Admin: true}})
	require.NoError(t, err)

	// What a request that makes a workspace on the page of a template does.
	racing := &attachingStore{Store: store, attach: func() {
		late, e := store.CreateInventory(db.Inventory{ProjectID: proj.ID, Name: "late", Type: db.InventoryTofuWorkspace, Inventory: "late"})
		require.NoError(t, e)
		require.NoError(t, store.AttachTemplateInventory(proj.ID, network.ID, late.ID))
	}}

	backup, err := GetBackup(proj.ID, racing, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	require.Nil(t, racing.attach, "nothing was attached during the backup")
	assert.Equal(t, []string{"late", "prod"}, inventoryNames(t, store, proj.ID, network.ID))

	// The file holds the inventories and the links of one moment: no link to
	// an inventory it does not have.
	require.Len(t, backup.Inventories, 1)
	require.Len(t, backup.Templates, 1)
	assert.Equal(t, []string{"prod"}, backup.Templates[0].Inventories)

	str, err := backup.Marshal()
	require.NoError(t, err)
	restoredBackup := &BackupFormat{}
	require.NoError(t, restoredBackup.Unmarshal(str))
	restoredBackup.Meta.Name = "Attaching restored"
	require.NoError(t, restoredBackup.Verify())
	restored, err := restoredBackup.Restore(user, store, proFactory.NewWorkflowStore(store))
	require.NoError(t, err)

	templates, err := store.GetTemplates(restored.ID, db.TemplateFilter{}, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, templates, 1)
	assert.Equal(t, []string{"prod"}, inventoryNames(t, store, restored.ID, templates[0].ID))
}
