package sql

import (
	"testing"

	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// createTestWorkspaceTemplate adds a template to a project; the name keeps
// several of them apart. The links do not depend on the app of a template, and
// bash is the one that needs no configuration.
func createTestWorkspaceTemplate(t *testing.T, store *SqlDb, projectID int, name string) int {
	t.Helper()
	key, err := store.CreateAccessKey(db.AccessKey{Name: name, Type: db.AccessKeyNone, ProjectID: &projectID})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{Name: name, ProjectID: projectID, GitURL: "git@example.com:t/t.git", GitBranch: "main", SSHKeyID: key.ID})
	require.NoError(t, err)
	template, err := store.CreateTemplate(db.Template{Name: name, ProjectID: projectID, RepositoryID: repo.ID, Playbook: "t.yml", App: db.AppBash})
	require.NoError(t, err)
	return template.ID
}

func createTestWorkspace(t *testing.T, store *SqlDb, projectID int, name string, templateID *int, shared bool) db.Inventory {
	t.Helper()
	inventory, err := store.CreateInventory(db.Inventory{
		Name: name, ProjectID: projectID, Type: db.InventoryTofuWorkspace, Inventory: name, TemplateID: templateID,
		Shared: shared,
	})
	require.NoError(t, err)
	return inventory
}

func templateInventoryNames(t *testing.T, store *SqlDb, projectID, templateID int) []string {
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

func TestSharedInventory_AttachAndDetach(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)

	require.NoError(t, store.AttachSharedInventory(project.ID, first, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, second, shared.ID))
	// Attaching twice keeps one link.
	require.NoError(t, store.AttachSharedInventory(project.ID, second, shared.ID))

	attached, err := store.IsSharedInventoryAttached(project.ID, first, shared.ID)
	require.NoError(t, err)
	assert.True(t, attached)
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, second))

	require.NoError(t, store.DetachSharedInventory(project.ID, first, shared.ID))

	attached, err = store.IsSharedInventoryAttached(project.ID, first, shared.ID)
	require.NoError(t, err)
	assert.False(t, attached)
	assert.Empty(t, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, second))

	assert.ErrorIs(t, store.DetachSharedInventory(project.ID, first, shared.ID), db.ErrNotFound)
}

func TestSharedInventory_AttachChecksBothEnds(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	other, err := store.CreateProject(db.Project{Name: "other project"})
	require.NoError(t, err)

	template := createTestWorkspaceTemplate(t, store, project.ID, "infra")
	otherTemplate := createTestWorkspaceTemplate(t, store, other.ID, "infra")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	owned := createTestWorkspace(t, store, project.ID, "owned", &template, false)
	free := createTestWorkspace(t, store, project.ID, "free", nil, false)
	otherShared := createTestWorkspace(t, store, other.ID, "shared", nil, true)

	tests := []struct {
		name        string
		templateID  int
		inventoryID int
	}{
		{"a template of another project", otherTemplate, shared.ID},
		{"an inventory of another project", template, otherShared.ID},
		{"a workspace a template owns", template, owned.ID},
		{"a workspace that is not shared", template, free.ID},
		{"an unknown inventory", template, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, store.AttachSharedInventory(project.ID, tt.templateID, tt.inventoryID), db.ErrNotFound)
		})
	}

	count, err := store.Sql().SelectInt("select count(*) from project__template_inventory")
	require.NoError(t, err)
	assert.Equal(t, int64(0), count)
}

func TestSharedInventory_ShareKeepsTheTemplateAttached(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestWorkspaceTemplate(t, store, project.ID, "infra")
	workspace := createTestWorkspace(t, store, project.ID, "tpl.prod", &template, false)

	workspace.Name = "prod"
	workspace.Shared = true
	workspace.TemplateID = nil
	require.NoError(t, store.UpdateInventory(workspace))

	stored, err := store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)
	assert.True(t, stored.Shared)
	assert.Nil(t, stored.TemplateID)
	assert.Equal(t, "prod", stored.Name)
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, template))
}

// Two saves that both read the workspace before either wrote it: the second
// one validated its changes against a copy the first has made stale.
func TestUpdateInventory_AStaleCopyCanNotUndoSharing(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	workspace := createTestWorkspace(t, store, project.ID, "prod", &first, false)

	// Both saves read the workspace: not shared, owned by the first template.
	sharing, err := store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)
	stale, err := store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)

	sharing.Shared = true
	sharing.TemplateID = nil
	require.NoError(t, store.UpdateInventory(sharing))
	require.NoError(t, store.AttachSharedInventory(project.ID, second, workspace.ID))

	tests := []struct {
		name   string
		change func(inventory *db.Inventory)
		want   string
	}{
		{"a rename that carries the old owner and no flag", func(inventory *db.Inventory) {
			inventory.Name = "renamed"
		}, "a shared workspace can not be made not shared"},
		{"a detach from the old owner", func(inventory *db.Inventory) {
			inventory.TemplateID = nil
		}, "a shared workspace can not be made not shared"},
		{"an attach to another template", func(inventory *db.Inventory) {
			inventory.TemplateID = &second
		}, "a shared workspace can not be made not shared"},
		{"a share that keeps the old owner", func(inventory *db.Inventory) {
			inventory.Shared = true
		}, "a shared workspace can not be owned by a template"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			inventory := stale
			tt.change(&inventory)

			err := store.UpdateInventory(inventory)

			require.Error(t, err)
			assert.ErrorContains(t, err, tt.want)

			// Nothing of the refused save is stored, and both templates keep the workspace.
			stored, err := store.GetInventory(project.ID, workspace.ID)
			require.NoError(t, err)
			assert.True(t, stored.Shared)
			assert.Nil(t, stored.TemplateID)
			assert.Equal(t, "prod", stored.Name)
			assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, first))
			assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, second))
		})
	}

	t.Run("a save that knows the workspace is shared goes through", func(t *testing.T) {
		fresh, err := store.GetInventory(project.ID, workspace.ID)
		require.NoError(t, err)
		fresh.Name = "renamed"

		require.NoError(t, store.UpdateInventory(fresh))

		stored, err := store.GetInventory(project.ID, workspace.ID)
		require.NoError(t, err)
		assert.True(t, stored.Shared)
		assert.Equal(t, "renamed", stored.Name)
		assert.Equal(t, []string{"renamed"}, templateInventoryNames(t, store, project.ID, first))
		assert.Equal(t, []string{"renamed"}, templateInventoryNames(t, store, project.ID, second))
	})
}

// The owner a sharing save keeps attached is the stored one: the workspace
// may have changed hands after the caller read it.
func TestUpdateInventory_SharingAttachesTheStoredOwner(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	workspace := createTestWorkspace(t, store, project.ID, "prod", &first, false)

	sharing, err := store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)

	moved := sharing
	moved.TemplateID = &second
	require.NoError(t, store.UpdateInventory(moved))

	sharing.Shared = true
	sharing.TemplateID = nil
	require.NoError(t, store.UpdateInventory(sharing))

	assert.Empty(t, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, second))

	t.Run("a free workspace is shared attached to no template", func(t *testing.T) {
		free := createTestWorkspace(t, store, project.ID, "free", nil, false)
		free.Shared = true
		require.NoError(t, store.UpdateInventory(free))

		stored, err := store.GetInventory(project.ID, free.ID)
		require.NoError(t, err)
		assert.True(t, stored.Shared)
		assert.NotContains(t, templateInventoryNames(t, store, project.ID, first), "free")
		assert.NotContains(t, templateInventoryNames(t, store, project.ID, second), "free")
	})
}

func TestUpdateInventory_InventoryOfAnotherProject(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	other, err := store.CreateProject(db.Project{Name: "other project"})
	require.NoError(t, err)
	workspace := createTestWorkspace(t, store, project.ID, "prod", nil, false)

	foreign := workspace
	foreign.ProjectID = other.ID
	foreign.Name = "taken"
	assert.ErrorIs(t, store.UpdateInventory(foreign), db.ErrNotFound)

	missing := workspace
	missing.ID += 1000
	assert.ErrorIs(t, store.UpdateInventory(missing), db.ErrNotFound)

	stored, err := store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)
	assert.Equal(t, "prod", stored.Name)
}

func TestGetInventoryRefs_TemplatesAttachedToASharedWorkspace(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	other := createTestWorkspace(t, store, project.ID, "other", nil, true)

	// "both" runs in the workspace by default and is attached to it, "attached"
	// is attached only, "default" runs in it without a link, "none" has
	// another workspace.
	both := createTestWorkspaceTemplate(t, store, project.ID, "both")
	attached := createTestWorkspaceTemplate(t, store, project.ID, "attached")
	byDefault := createTestWorkspaceTemplate(t, store, project.ID, "default")
	none := createTestWorkspaceTemplate(t, store, project.ID, "none")
	for _, templateID := range []int{both, byDefault} {
		_, err = store.Sql().Exec(store.PrepareQuery("update project__template set inventory_id=? where id=?"), shared.ID, templateID)
		require.NoError(t, err)
	}
	require.NoError(t, store.AttachSharedInventory(project.ID, both, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, attached, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, none, other.ID))

	refs, err := store.GetInventoryRefs(project.ID, shared.ID)
	require.NoError(t, err)

	names := make([]string, 0, len(refs.Templates))
	for _, template := range refs.Templates {
		names = append(names, template.Name)
	}
	// Every template once, also the one that is attached and runs in it by default.
	assert.ElementsMatch(t, []string{"both", "attached", "default"}, names)

	t.Run("a workspace attached to no template has no referrers", func(t *testing.T) {
		free := createTestWorkspace(t, store, project.ID, "free", nil, true)

		refs, err := store.GetInventoryRefs(project.ID, free.ID)

		require.NoError(t, err)
		assert.Empty(t, refs.Templates)
		// An empty list, not null: the API returns it as it is.
		assert.NotNil(t, refs.Templates)
	})

	t.Run("the links of another project are not read", func(t *testing.T) {
		foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
		require.NoError(t, err)

		refs, err := store.GetInventoryRefs(foreign.ID, shared.ID)

		require.NoError(t, err)
		assert.Empty(t, refs.Templates)
	})
}

func TestGetInventoriesWithAttachments(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	createTestWorkspaceTemplate(t, store, project.ID, "third")
	outsider := createTestWorkspaceTemplate(t, store, foreign.ID, "outsider")
	prod := createTestWorkspace(t, store, project.ID, "prod", nil, true)
	staging := createTestWorkspace(t, store, project.ID, "staging", nil, true)
	theirs := createTestWorkspace(t, store, foreign.ID, "theirs", nil, true)
	// An owned workspace is not a link: it is the template_id of the inventory.
	createTestWorkspace(t, store, project.ID, "own", &first, false)

	require.NoError(t, store.AttachSharedInventory(project.ID, first, staging.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, first, prod.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, second, prod.ID))
	require.NoError(t, store.AttachSharedInventory(foreign.ID, outsider, theirs.ID))

	state, err := store.GetInventoriesWithAttachments(project.ID)
	require.NoError(t, err)
	assert.Equal(t, map[int][]int{
		first:  {prod.ID, staging.ID},
		second: {prod.ID},
	}, state.Attachments)

	// The inventories are the ones the list of the project gives, in its order.
	listed, err := store.GetInventories(project.ID, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	require.Len(t, listed, 3)
	assert.Equal(t, listed, state.Inventories)

	t.Run("a project with no inventories", func(t *testing.T) {
		empty, err := store.CreateProject(db.Project{Name: "empty project"})
		require.NoError(t, err)

		state, err := store.GetInventoriesWithAttachments(empty.ID)

		require.NoError(t, err)
		assert.Empty(t, state.Inventories)
		assert.Empty(t, state.Attachments)
	})

	t.Run("a workspace shared by a save comes with the template that owned it", func(t *testing.T) {
		own := createTestWorkspace(t, store, project.ID, "to share", &second, false)
		own.Shared, own.TemplateID = true, nil
		require.NoError(t, store.UpdateInventory(own))

		state, err := store.GetInventoriesWithAttachments(project.ID)

		require.NoError(t, err)
		assert.Equal(t, []int{prod.ID, own.ID}, state.Attachments[second])
		for _, inventory := range state.Inventories {
			if inventory.ID == own.ID {
				assert.True(t, inventory.Shared)
			}
		}
	})
}

func TestGetInventories_OfATemplate(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")

	createTestWorkspace(t, store, project.ID, "a-own", &first, false)
	createTestWorkspace(t, store, project.ID, "b-foreign", &second, false)
	attached := createTestWorkspace(t, store, project.ID, "c-attached", nil, true)
	createTestWorkspace(t, store, project.ID, "d-free", nil, false)
	require.NoError(t, store.AttachSharedInventory(project.ID, first, attached.ID))

	assert.Equal(t, []string{"a-own", "c-attached"}, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"b-foreign"}, templateInventoryNames(t, store, project.ID, second))

	// Without an owner: the shared workspaces, attached to a template or not, and the free ones.
	inventories, err := store.GetInventories(project.ID,
		db.RetrieveQueryParams{Ownership: db.OwnershipFilter{WithoutOwnerOnly: true}}, nil)
	require.NoError(t, err)
	require.Len(t, inventories, 2)
	assert.Equal(t, "c-attached", inventories[0].Name)
	assert.Equal(t, "d-free", inventories[1].Name)

	// No filter at all: the backup reads every inventory of the project.
	inventories, err = store.GetInventories(project.ID, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	assert.Len(t, inventories, 4)
}

func TestSharedInventory_LinksGoWithTheirEnds(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	require.NoError(t, store.AttachSharedInventory(project.ID, first, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, second, shared.ID))

	links := func() int64 {
		count, e := store.Sql().SelectInt("select count(*) from project__template_inventory")
		require.NoError(t, e)
		return count
	}

	require.NoError(t, store.DeleteTemplate(project.ID, first))
	assert.Equal(t, int64(1), links())

	require.NoError(t, store.DeleteInventory(project.ID, shared.ID))
	assert.Equal(t, int64(0), links())
}

// createTestTofuTemplate adds a workspace template: the store keeps the
// default workspace of such a template among the workspaces attached to it.
func createTestTofuTemplate(t *testing.T, store *SqlDb, projectID int, name string) db.Template {
	t.Helper()
	util.Config.Apps[string(db.AppTofu)] = util.App{}
	key, err := store.CreateAccessKey(db.AccessKey{Name: name, Type: db.AccessKeyNone, ProjectID: &projectID})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{Name: name, ProjectID: projectID, GitURL: "git@example.com:t/t.git", GitBranch: "main", SSHKeyID: key.ID})
	require.NoError(t, err)
	template, err := store.CreateTemplate(db.Template{Name: name, ProjectID: projectID, RepositoryID: repo.ID, App: db.AppTofu})
	require.NoError(t, err)
	return template
}

func storedDefaultInventory(t *testing.T, store *SqlDb, projectID, templateID int) *int {
	t.Helper()
	template, err := store.GetTemplate(projectID, templateID)
	require.NoError(t, err)
	return template.InventoryID
}

func TestDetachOwnedInventory(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	other := createTestTofuTemplate(t, store, project.ID, "other")

	owner := func(inventory db.Inventory) *int {
		t.Helper()
		stored, e := store.GetInventory(inventory.ProjectID, inventory.ID)
		require.NoError(t, e)
		return stored.TemplateID
	}

	t.Run("an owned workspace becomes free and keeps the rest", func(t *testing.T) {
		own := createTestWorkspace(t, store, project.ID, "own", &template.ID, false)

		require.NoError(t, store.DetachOwnedInventory(project.ID, template.ID, own.ID))

		stored, err := store.GetInventory(project.ID, own.ID)
		require.NoError(t, err)
		assert.Nil(t, stored.TemplateID)
		assert.False(t, stored.Shared)
		assert.Equal(t, "own", stored.Name)

		// Free: the template does not own it any more.
		assert.ErrorIs(t, store.DetachOwnedInventory(project.ID, template.ID, own.ID), db.ErrInventoryNotAttached)
	})

	t.Run("the stored default workspace stays", func(t *testing.T) {
		// Made the default after the detach request has read the template.
		byDefault := createTestWorkspace(t, store, project.ID, "default", &template.ID, false)
		require.NoError(t, store.SetTemplateInventory(project.ID, template.ID, byDefault.ID))

		err := store.DetachOwnedInventory(project.ID, template.ID, byDefault.ID)

		require.ErrorIs(t, err, db.ErrDefaultWorkspaceDetach)
		assert.Equal(t, &template.ID, owner(byDefault))
	})

	t.Run("a workspace of another template", func(t *testing.T) {
		theirs := createTestWorkspace(t, store, project.ID, "theirs", &other.ID, false)

		assert.ErrorIs(t, store.DetachOwnedInventory(project.ID, template.ID, theirs.ID), db.ErrInventoryNotAttached)
		assert.Equal(t, &other.ID, owner(theirs))
	})

	t.Run("a workspace shared meanwhile stays with its templates", func(t *testing.T) {
		shared := createTestWorkspace(t, store, project.ID, "shared", &template.ID, false)
		shared.Shared, shared.TemplateID = true, nil
		require.NoError(t, store.UpdateInventory(shared))

		err := store.DetachOwnedInventory(project.ID, template.ID, shared.ID)

		assert.ErrorContains(t, err, "a shared workspace can not be made not shared")
		assert.Contains(t, templateInventoryNames(t, store, project.ID, template.ID), "shared")
	})

	t.Run("an inventory or a template of another project", func(t *testing.T) {
		outside := createTestWorkspace(t, store, foreign.ID, "outside", nil, false)
		own := createTestWorkspace(t, store, project.ID, "own too", &template.ID, false)

		assert.ErrorIs(t, store.DetachOwnedInventory(project.ID, template.ID, outside.ID), db.ErrNotFound)
		assert.ErrorIs(t, store.DetachOwnedInventory(foreign.ID, template.ID, own.ID), db.ErrNotFound)
		assert.Equal(t, &template.ID, owner(own))
	})

	t.Run("a template that is not a workspace one has no default to keep", func(t *testing.T) {
		bash := createTestWorkspaceTemplate(t, store, project.ID, "script")
		inventory, err := store.CreateInventory(db.Inventory{Name: "hosts", ProjectID: project.ID, Type: db.InventoryStatic, TemplateID: &bash})
		require.NoError(t, err)
		require.NoError(t, store.SetTemplateInventory(project.ID, bash, inventory.ID))

		require.NoError(t, store.DetachOwnedInventory(project.ID, bash, inventory.ID))
		assert.Nil(t, owner(inventory))
	})
}

func TestUpdateTemplate_TakesTheDefaultWorkspace(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	other := createTestTofuTemplate(t, store, project.ID, "other")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	require.NoError(t, store.AttachSharedInventory(project.ID, other.ID, shared.ID))

	// What the editor of a template sends: a shared workspace the template is not attached to.
	template.InventoryID = &shared.ID
	require.NoError(t, store.UpdateTemplate(template))

	assert.Equal(t, &shared.ID, storedDefaultInventory(t, store, project.ID, template.ID))
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, template.ID))
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, other.ID))

	t.Run("a second save keeps one link", func(t *testing.T) {
		require.NoError(t, store.UpdateTemplate(template))

		count, err := store.Sql().SelectInt("select count(*) from project__template_inventory")
		require.NoError(t, err)
		assert.Equal(t, int64(2), count)
	})

	t.Run("a free workspace becomes the template's own", func(t *testing.T) {
		free := createTestWorkspace(t, store, project.ID, "free", nil, false)
		withFree := createTestTofuTemplate(t, store, project.ID, "with free")
		withFree.InventoryID = &free.ID

		require.NoError(t, store.UpdateTemplate(withFree))

		assert.Equal(t, &free.ID, storedDefaultInventory(t, store, project.ID, withFree.ID))
		assert.Equal(t, []string{"free"}, templateInventoryNames(t, store, project.ID, withFree.ID))
		stored, err := store.GetInventory(project.ID, free.ID)
		require.NoError(t, err)
		assert.Equal(t, &withFree.ID, stored.TemplateID)
		assert.False(t, stored.Shared)

		// Its own now: a second template saved with it does not take it away.
		second := createTestTofuTemplate(t, store, project.ID, "second with free")
		second.InventoryID = &free.ID
		require.NoError(t, store.UpdateTemplate(second))

		stored, err = store.GetInventory(project.ID, free.ID)
		require.NoError(t, err)
		assert.Equal(t, &withFree.ID, stored.TemplateID)
		assert.Empty(t, templateInventoryNames(t, store, project.ID, second.ID))
	})

	t.Run("an inventory that is no workspace of the app keeps no owner", func(t *testing.T) {
		static, err := store.CreateInventory(db.Inventory{Name: "hosts", ProjectID: project.ID, Type: db.InventoryStatic})
		require.NoError(t, err)
		withStatic := createTestTofuTemplate(t, store, project.ID, "with static")
		withStatic.InventoryID = &static.ID

		require.NoError(t, store.UpdateTemplate(withStatic))

		stored, err := store.GetInventory(project.ID, static.ID)
		require.NoError(t, err)
		assert.Nil(t, stored.TemplateID)
	})

	t.Run("a workspace of another project is not taken", func(t *testing.T) {
		foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
		require.NoError(t, err)
		outside := createTestWorkspace(t, store, foreign.ID, "outside", nil, false)
		reaching := createTestTofuTemplate(t, store, project.ID, "reaching")
		reaching.InventoryID = &outside.ID

		// What the write of the template row itself does with such an id is not the subject here.
		_ = store.UpdateTemplate(reaching)

		stored, err := store.GetInventory(foreign.ID, outside.ID)
		require.NoError(t, err)
		assert.Nil(t, stored.TemplateID)
	})

	t.Run("a template that is not a workspace one is not attached", func(t *testing.T) {
		bashID := createTestWorkspaceTemplate(t, store, project.ID, "script")
		bash, err := store.GetTemplate(project.ID, bashID)
		require.NoError(t, err)
		bash.InventoryID = &shared.ID

		require.NoError(t, store.UpdateTemplate(bash))

		attached, err := store.IsSharedInventoryAttached(project.ID, bashID, shared.ID)
		require.NoError(t, err)
		assert.False(t, attached)
	})

	t.Run("a save that fails attaches nothing", func(t *testing.T) {
		failing := createTestTofuTemplate(t, store, project.ID, "failing")
		failing.InventoryID = &shared.ID
		failing.Name = ""

		require.Error(t, store.UpdateTemplate(failing))

		attached, err := store.IsSharedInventoryAttached(project.ID, failing.ID, shared.ID)
		require.NoError(t, err)
		assert.False(t, attached)
	})
}

func TestSetTemplateInventory(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	other := createTestTofuTemplate(t, store, project.ID, "other")
	bash := createTestWorkspaceTemplate(t, store, project.ID, "script")

	attached := createTestWorkspace(t, store, project.ID, "attached", nil, true)
	require.NoError(t, store.AttachSharedInventory(project.ID, template.ID, attached.ID))
	own := createTestWorkspace(t, store, project.ID, "own", &template.ID, false)
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	require.NoError(t, store.AttachSharedInventory(project.ID, other.ID, shared.ID))
	free := createTestWorkspace(t, store, project.ID, "free", nil, false)
	theirs := createTestWorkspace(t, store, project.ID, "theirs", &other.ID, false)
	outside := createTestWorkspace(t, store, foreign.ID, "outside", nil, true)

	tests := []struct {
		name        string
		templateID  int
		inventoryID int
		want        error
	}{
		{"a shared workspace attached to the template", template.ID, attached.ID, nil},
		{"its own workspace", template.ID, own.ID, nil},
		{"a shared workspace attached to another template", template.ID, shared.ID, db.ErrInventoryNotAttached},
		{"a free workspace", template.ID, free.ID, db.ErrInventoryNotAttached},
		{"a workspace of another template", template.ID, theirs.ID, db.ErrInventoryNotAttached},
		{"an inventory of another project", template.ID, outside.ID, db.ErrNotFound},
		{"an unknown inventory", template.ID, 0, db.ErrNotFound},
		{"an unknown template", 0, attached.ID, db.ErrNotFound},
		{"a template that is not a workspace one takes any inventory of the project", bash, free.ID, nil},
		{"but none of another project", bash, outside.ID, db.ErrNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var before *int
			if tt.templateID != 0 {
				before = storedDefaultInventory(t, store, project.ID, tt.templateID)
			}

			err := store.SetTemplateInventory(project.ID, tt.templateID, tt.inventoryID)

			if tt.want != nil {
				require.ErrorIs(t, err, tt.want)
				if tt.templateID != 0 {
					assert.Equal(t, before, storedDefaultInventory(t, store, project.ID, tt.templateID))
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, &tt.inventoryID, storedDefaultInventory(t, store, project.ID, tt.templateID))
		})
	}

	t.Run("a workspace detached meanwhile is not taken", func(t *testing.T) {
		// What a request that has checked the attachment does after a detach came in between.
		require.NoError(t, store.SetTemplateInventory(project.ID, template.ID, own.ID))
		require.NoError(t, store.DetachSharedInventory(project.ID, template.ID, attached.ID))

		err := store.SetTemplateInventory(project.ID, template.ID, attached.ID)

		require.ErrorIs(t, err, db.ErrInventoryNotAttached)
		assert.Equal(t, &own.ID, storedDefaultInventory(t, store, project.ID, template.ID))
	})

	t.Run("only the default inventory is written", func(t *testing.T) {
		stored, err := store.GetTemplate(project.ID, template.ID)
		require.NoError(t, err)
		assert.Equal(t, "infra", stored.Name)
		assert.Equal(t, db.AppTofu, stored.App)
	})
}

func TestDetachSharedInventory_TheStoredDefaultStays(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	other := createTestTofuTemplate(t, store, project.ID, "other")
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	require.NoError(t, store.AttachSharedInventory(project.ID, template.ID, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, other.ID, shared.ID))

	// The default is set after a detach request has read the template: the
	// detach knows nothing of it and must find it in the store.
	require.NoError(t, store.SetTemplateInventory(project.ID, template.ID, shared.ID))

	err = store.DetachSharedInventory(project.ID, template.ID, shared.ID)

	require.ErrorIs(t, err, db.ErrDefaultWorkspaceDetach)
	assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, template.ID))

	t.Run("a template that runs elsewhere by default lets it go", func(t *testing.T) {
		require.NoError(t, store.DetachSharedInventory(project.ID, other.ID, shared.ID))
		assert.Empty(t, templateInventoryNames(t, store, project.ID, other.ID))
		assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, template.ID))
	})

	t.Run("a template of another project", func(t *testing.T) {
		foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
		require.NoError(t, err)

		assert.ErrorIs(t, store.DetachSharedInventory(foreign.ID, template.ID, shared.ID), db.ErrNotFound)
		assert.Equal(t, []string{"shared"}, templateInventoryNames(t, store, project.ID, template.ID))
	})

	t.Run("a template that is not a workspace one has no default to keep", func(t *testing.T) {
		bash := createTestWorkspaceTemplate(t, store, project.ID, "script")
		require.NoError(t, store.AttachSharedInventory(project.ID, bash, shared.ID))
		require.NoError(t, store.SetTemplateInventory(project.ID, bash, shared.ID))

		require.NoError(t, store.DetachSharedInventory(project.ID, bash, shared.ID))
	})
}

// The delete of a project takes its templates before its inventories, the
// order of every write that needs the rows of both. The first statement is the
// one that lets a template go while another is built from it: it runs before
// the rest of the delete, and the whole project still goes.
func TestDeleteProject_WithTemplatesAndTheirWorkspaces(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	kept, err := store.CreateProject(db.Project{Name: "kept project"})
	require.NoError(t, err)

	build := createTestTofuTemplate(t, store, project.ID, "build")
	deploy := createTestTofuTemplate(t, store, project.ID, "deploy")
	_, err = store.Sql().Exec("update project__template set build_template_id=? where id=?", build.ID, deploy.ID)
	require.NoError(t, err)

	owned := createTestWorkspace(t, store, project.ID, "owned", &build.ID, false)
	require.NoError(t, store.SetTemplateInventory(project.ID, build.ID, owned.ID))
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)
	require.NoError(t, store.AttachSharedInventory(project.ID, build.ID, shared.ID))
	require.NoError(t, store.AttachSharedInventory(project.ID, deploy.ID, shared.ID))

	keptTemplate := createTestTofuTemplate(t, store, kept.ID, "kept")
	keptShared := createTestWorkspace(t, store, kept.ID, "kept", nil, true)
	require.NoError(t, store.AttachSharedInventory(kept.ID, keptTemplate.ID, keptShared.ID))

	require.NoError(t, store.DeleteProject(project.ID))

	tests := []struct {
		table    string
		expected int64
	}{
		{"project", 1},
		{"project__template", 1},
		{"project__inventory", 1},
		{"project__template_inventory", 1},
	}
	for _, tt := range tests {
		t.Run(tt.table, func(t *testing.T) {
			rows, err := store.Sql().SelectInt("select count(*) from " + tt.table)
			require.NoError(t, err)
			assert.Equal(t, tt.expected, rows)
		})
	}

	assert.Equal(t, []string{"kept"}, templateInventoryNames(t, store, kept.ID, keptTemplate.ID))
}

func TestLockInventoryOwnerTx(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	owned := createTestWorkspace(t, store, project.ID, "owned", &template.ID, false)
	free := createTestWorkspace(t, store, project.ID, "free", nil, false)
	shared := createTestWorkspace(t, store, project.ID, "shared", nil, true)

	tests := []struct {
		name        string
		projectID   int
		inventoryID int
		expected    *int
	}{
		{"a workspace of a template", project.ID, owned.ID, &template.ID},
		{"a workspace of no template", project.ID, free.ID, nil},
		{"a shared workspace", project.ID, shared.ID, nil},
		{"a workspace that does not exist", project.ID, shared.ID + 1000, nil},
		{"a workspace of another project", foreign.ID, owned.ID, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var owner *int

			require.NoError(t, store.mcpTx(func(tx *gorp.Transaction) (e error) {
				owner, e = store.lockInventoryOwnerTx(tx, tt.projectID, tt.inventoryID)
				return
			}))

			assert.Equal(t, tt.expected, owner)
		})
	}
}

// A save that shares a workspace reads its owner, locks the row of that
// template and only then the row of the workspace. Between the two a detach
// and a save of another template can give the workspace another owner: the
// save must not go on to lock that one after the workspace.
func TestUpdateInventoryTx_SharingNeedsTheOwnerLockedFirst(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	other := createTestTofuTemplate(t, store, project.ID, "other")
	workspace := createTestWorkspace(t, store, project.ID, "workspace", &template.ID, false)

	shared := workspace
	shared.Shared = true
	shared.TemplateID = nil

	tests := []struct {
		name   string
		locked *int
	}{
		{"no template is locked", nil},
		{"another template is locked", &other.ID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := store.mcpTx(func(tx *gorp.Transaction) error {
				return store.updateInventoryTx(tx, shared, tt.locked)
			})

			require.ErrorIs(t, err, errInventoryOwnerChanged)

			stored, err := store.GetInventory(project.ID, workspace.ID)
			require.NoError(t, err)
			assert.False(t, stored.Shared)
			assert.Equal(t, &template.ID, stored.TemplateID)

			attached, err := store.IsSharedInventoryAttached(project.ID, template.ID, workspace.ID)
			require.NoError(t, err)
			assert.False(t, attached)
		})
	}

	t.Run("a save that does not share needs no lock", func(t *testing.T) {
		renamed := workspace
		renamed.Name = "renamed"

		require.NoError(t, store.mcpTx(func(tx *gorp.Transaction) error {
			return store.updateInventoryTx(tx, renamed, nil)
		}))

		assert.Equal(t, []string{"renamed"}, templateInventoryNames(t, store, project.ID, template.ID))
	})

	t.Run("a workspace of no template needs no lock", func(t *testing.T) {
		free := createTestWorkspace(t, store, project.ID, "free", nil, false)
		free.Shared = true

		require.NoError(t, store.mcpTx(func(tx *gorp.Transaction) error {
			return store.updateInventoryTx(tx, free, nil)
		}))

		stored, err := store.GetInventory(project.ID, free.ID)
		require.NoError(t, err)
		assert.True(t, stored.Shared)
	})

	t.Run("the owner is locked", func(t *testing.T) {
		require.NoError(t, store.mcpTx(func(tx *gorp.Transaction) error {
			owner, e := store.lockInventoryOwnerTx(tx, project.ID, workspace.ID)
			if e != nil {
				return e
			}
			return store.updateInventoryTx(tx, shared, owner)
		}))

		stored, err := store.GetInventory(project.ID, workspace.ID)
		require.NoError(t, err)
		assert.True(t, stored.Shared)
		assert.Nil(t, stored.TemplateID)

		attached, err := store.IsSharedInventoryAttached(project.ID, template.ID, workspace.ID)
		require.NoError(t, err)
		assert.True(t, attached)

		attached, err = store.IsSharedInventoryAttached(project.ID, other.ID, workspace.ID)
		require.NoError(t, err)
		assert.False(t, attached)
	})
}
