package projects

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// workspace creates a workspace straight in the store: owned by the template
// when templateID is given; without one, shared or free.
func (f resourceFixture) workspace(t *testing.T, name string, templateID *int, shared bool) db.Inventory {
	t.Helper()
	inventory, err := f.store.CreateInventory(db.Inventory{
		Name:       name,
		ProjectID:  f.project.ID,
		Type:       db.InventoryTofuWorkspace,
		Inventory:  name,
		TemplateID: templateID,
		Shared:     shared,
	})
	require.NoError(t, err)
	return inventory
}

func (f resourceFixture) tofuTemplate(t *testing.T, name string) db.Template {
	t.Helper()
	repo, err := f.store.CreateRepository(db.Repository{Name: name, ProjectID: f.project.ID, GitURL: "git@example.com:r.git", GitBranch: "main", SSHKeyID: f.key.ID})
	require.NoError(t, err)
	template, err := f.store.CreateTemplate(db.Template{Name: name, ProjectID: f.project.ID, RepositoryID: repo.ID, App: db.AppTofu})
	require.NoError(t, err)
	return template
}

// putWorkspace sends the workspace back with the given "shared" and
// "template_id" JSON values; an empty string leaves the field out.
func (f resourceFixture) putWorkspace(inventory db.Inventory, shared, templateID string) (*httptest.ResponseRecorder, audit.InventoryMetadata) {
	body := fmt.Sprintf(`{"id":%d,"project_id":%d,"name":%q,"type":%q,"inventory":%q`,
		inventory.ID, f.project.ID, inventory.Name, inventory.Type, inventory.Inventory)
	if shared != "" {
		body += `,"shared":` + shared
	}
	if templateID != "" {
		body += `,"template_id":` + templateID
	}
	body += "}"

	r, rec := f.request(http.MethodPut, body, map[string]any{"inventory": inventory}, nil)
	w := httptest.NewRecorder()
	f.inventoryController().UpdateInventory(w, r)

	var meta audit.InventoryMetadata
	if recorded, err := rec.Only(audit.ResourceInventoryUpdate); err == nil {
		meta = recorded.Event.Metadata.(audit.InventoryMetadata)
	}
	return w, meta
}

// templateInventory calls one of the handlers of the inventories of a template.
func (f resourceFixture) templateInventory(handler http.HandlerFunc, template db.Template, inventory db.Inventory) *httptest.ResponseRecorder {
	r, _ := f.request(http.MethodPost, "", map[string]any{"template": template, "inventory": inventory}, nil)
	w := httptest.NewRecorder()
	handler(w, r)
	return w
}

// stored reads the template and the inventory again: the handlers get them
// from the request context, as the middleware read them.
func (f resourceFixture) stored(t *testing.T, template db.Template, inventory db.Inventory) (db.Template, db.Inventory) {
	t.Helper()
	tpl, err := f.store.GetTemplate(f.project.ID, template.ID)
	require.NoError(t, err)
	inv, err := f.store.GetInventory(f.project.ID, inventory.ID)
	require.NoError(t, err)
	return tpl, inv
}

func (f resourceFixture) workspaceNames(t *testing.T, template db.Template) []string {
	t.Helper()
	inventories, err := f.store.GetInventories(f.project.ID,
		db.RetrieveQueryParams{Ownership: db.OwnershipFilter{TemplateID: &template.ID}}, nil)
	require.NoError(t, err)
	names := make([]string, 0, len(inventories))
	for _, inventory := range inventories {
		names = append(names, inventory.Name)
	}
	return names
}

func TestAddInventory_Shared(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")

	tests := []struct {
		name   string
		fields string
		shared bool
		code   int
		err    string
	}{
		{"a shared workspace", `"type":"tofu-workspace","shared":true`, true, http.StatusCreated, ""},
		{"a free workspace, without the flag", `"type":"tofu-workspace"`, false, http.StatusCreated, ""},
		{"a shared Ansible inventory", `"type":"static","shared":true`, false, http.StatusBadRequest, "only a workspace can be shared"},
		{"a shared workspace of a template", fmt.Sprintf(`"type":"tofu-workspace","shared":true,"template_id":%d`, template.ID), false, http.StatusBadRequest, "a shared workspace can not be owned by a template"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"name":"ws","project_id":%d,"inventory":"prod",%s}`, f.project.ID, tt.fields)
			r, rec := f.request(http.MethodPost, body, nil, nil)
			w := httptest.NewRecorder()
			f.inventoryController().AddInventory(w, r)

			require.Equal(t, tt.code, w.Code, w.Body.String())
			if tt.err != "" {
				assert.Contains(t, w.Body.String(), tt.err)
				return
			}

			created := only(t, rec, audit.ResourceInventoryCreate)
			inventory, err := f.store.GetInventory(f.project.ID, mustAtoi(t, created.Event.Target.ID))
			require.NoError(t, err)
			assert.Equal(t, tt.shared, inventory.Shared)
			assert.Nil(t, inventory.TemplateID)
			assert.Equal(t, audit.InventoryMetadata{Type: "tofu-workspace", Shared: tt.shared}, created.Event.Metadata)
		})
	}
}

func TestUpdateInventory_SharesAWorkspaceOnce(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	inventory := f.workspace(t, "prod", &template.ID, false)

	// Sharing: the client sends the workspace with the flag and without its template.
	w, meta := f.putWorkspace(inventory, "true", "null")
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	assert.True(t, meta.Shared)

	_, shared := f.stored(t, template, inventory)
	assert.True(t, shared.Shared)
	assert.Nil(t, shared.TemplateID)

	// The template that owned the workspace stays attached to it.
	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, template))

	t.Run("it can not be taken back", func(t *testing.T) {
		w, _ := f.putWorkspace(shared, "false", "null")
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "a shared workspace can not be made not shared")
	})

	t.Run("no template can own it again", func(t *testing.T) {
		w, _ := f.putWorkspace(shared, "true", fmt.Sprint(template.ID))
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "a shared workspace can not be owned by a template")
	})

	t.Run("a client that does not send the flag keeps it", func(t *testing.T) {
		w, meta := f.putWorkspace(shared, "", "null")
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
		// Only the save that shares the workspace is recorded as sharing.
		assert.False(t, meta.Shared)
	})

	_, stored := f.stored(t, template, inventory)
	assert.True(t, stored.Shared)
	assert.Nil(t, stored.TemplateID)
	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, template))
}

func TestUpdateInventory_SharedWorkspaceMustLeaveItsTemplate(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	inventory := f.workspace(t, "prod", &template.ID, false)

	w, _ := f.putWorkspace(inventory, "true", fmt.Sprint(template.ID))
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "a shared workspace can not be owned by a template")

	_, stored := f.stored(t, template, inventory)
	assert.False(t, stored.Shared)
}

func TestUpdateInventory_AFreeWorkspace(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")

	t.Run("gets an owner", func(t *testing.T) {
		inventory := f.workspace(t, "pinned", nil, false)

		w, meta := f.putWorkspace(inventory, "", fmt.Sprint(template.ID))
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
		assert.False(t, meta.Shared)

		_, stored := f.stored(t, template, inventory)
		require.NotNil(t, stored.TemplateID)
		assert.Equal(t, template.ID, *stored.TemplateID)
	})

	t.Run("becomes shared, attached to no template", func(t *testing.T) {
		inventory := f.workspace(t, "shared", nil, false)

		w, meta := f.putWorkspace(inventory, "true", "null")
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
		assert.True(t, meta.Shared)

		_, stored := f.stored(t, template, inventory)
		assert.True(t, stored.Shared)
		assert.NotContains(t, f.workspaceNames(t, template), "shared")
	})
}

// The handlers get the inventory as the middleware read it. A save that
// shares the workspace between that read and the write of a second request
// must not be undone by the second one.
func TestSharedWorkspace_ARequestThatReadItBeforeItWasSharedCanNotUndoSharing(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	// What the second request read: not shared, owned by the first template.
	stale := f.workspace(t, "prod", &first.ID, false)

	w, _ := f.putWorkspace(stale, "true", "null")
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, second.ID, stale.ID))

	stillShared := func(t *testing.T) {
		t.Helper()
		_, stored := f.stored(t, first, stale)
		assert.True(t, stored.Shared)
		assert.Nil(t, stored.TemplateID)
		assert.Equal(t, []string{"prod"}, f.workspaceNames(t, first))
		assert.Equal(t, []string{"prod"}, f.workspaceNames(t, second))
	}

	t.Run("an edit that does not send the flag", func(t *testing.T) {
		w, _ := f.putWorkspace(stale, "", fmt.Sprint(first.ID))
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "a shared workspace can not be made not shared")
		stillShared(t)
	})

	t.Run("an edit that sends it as it was", func(t *testing.T) {
		w, _ := f.putWorkspace(stale, "false", fmt.Sprint(first.ID))
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "a shared workspace can not be made not shared")
		stillShared(t)
	})

	t.Run("a detach from the template that owned it", func(t *testing.T) {
		w := f.templateInventory(DetachInventory, first, stale)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "a shared workspace can not be made not shared")
		stillShared(t)
	})

	t.Run("an attach of a workspace that was free", func(t *testing.T) {
		free := stale
		free.TemplateID = nil

		w := f.templateInventory(AttachInventory, second, free)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "a shared workspace can not be made not shared")
		stillShared(t)
	})

	t.Run("a second share is the same share", func(t *testing.T) {
		w, _ := f.putWorkspace(stale, "true", "null")
		assert.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
		stillShared(t)
	})
}

func TestUpdateInventory_AnInventoryDeletedMeanwhile(t *testing.T) {
	f := newResourceFixture(t)
	inventory := f.workspace(t, "prod", nil, false)
	require.NoError(t, f.store.DeleteInventory(f.project.ID, inventory.ID))

	w, _ := f.putWorkspace(inventory, "", "null")

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestAttachInventory_ASharedWorkspaceTakesSeveralTemplates(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	inventory := f.workspace(t, "prod", nil, true)

	for _, template := range []db.Template{first, second} {
		w := f.templateInventory(AttachInventory, template, inventory)
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	}

	// Attaching does not give the workspace an owner: it stays shared.
	_, stored := f.stored(t, first, inventory)
	assert.Nil(t, stored.TemplateID)
	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, first))
	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, second))

	t.Run("twice to one template", func(t *testing.T) {
		w := f.templateInventory(AttachInventory, first, inventory)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Inventory is already attached to this template")
	})

	t.Run("a workspace another template owns", func(t *testing.T) {
		w := f.templateInventory(AttachInventory, second, f.workspace(t, "own", &first.ID, false))
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Inventory is already attached to another template")
		assert.Equal(t, []string{"prod"}, f.workspaceNames(t, second))
	})
}

func TestAttachInventory_AFreeWorkspaceGetsOneOwner(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	inventory := f.workspace(t, "prod", nil, false)

	w := f.templateInventory(AttachInventory, first, inventory)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	_, stored := f.stored(t, first, inventory)
	require.NotNil(t, stored.TemplateID)
	assert.Equal(t, first.ID, *stored.TemplateID)
	assert.False(t, stored.Shared)

	w = f.templateInventory(AttachInventory, second, stored)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Inventory is already attached to another template")
}

func TestDetachInventory_ASharedWorkspaceLeavesOneTemplate(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	inventory := f.workspace(t, "prod", nil, true)
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, first.ID, inventory.ID))
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, second.ID, inventory.ID))

	w := f.templateInventory(DetachInventory, first, inventory)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	assert.Empty(t, f.workspaceNames(t, first))
	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, second))
	_, stored := f.stored(t, first, inventory)
	assert.True(t, stored.Shared)

	t.Run("a template it is not attached to", func(t *testing.T) {
		w := f.templateInventory(DetachInventory, first, inventory)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Inventory is not attached to this template")
	})

	t.Run("the default workspace of a template", func(t *testing.T) {
		require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, second, inventory).Code)
		second, _ := f.stored(t, second, inventory)

		w := f.templateInventory(DetachInventory, second, inventory)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "The default workspace of a template can not be detached")
		assert.Equal(t, []string{"prod"}, f.workspaceNames(t, second))
	})
}

func TestDetachInventory_AnOwnedWorkspaceBecomesFree(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	inventory := f.workspace(t, "prod", &first.ID, false)

	w := f.templateInventory(DetachInventory, first, inventory)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	_, stored := f.stored(t, first, inventory)
	assert.Nil(t, stored.TemplateID)
	assert.False(t, stored.Shared, "detaching is not sharing: it can be undone")
	assert.Empty(t, f.workspaceNames(t, first))

	// Free again, it goes to another template as its own.
	w = f.templateInventory(AttachInventory, second, stored)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	_, stored = f.stored(t, second, inventory)
	require.NotNil(t, stored.TemplateID)
	assert.Equal(t, second.ID, *stored.TemplateID)
}

func TestSetTemplateInventory_Workspaces(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")

	attached := f.workspace(t, "attached", nil, true)
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, first.ID, attached.ID))
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, second.ID, attached.ID))

	tests := []struct {
		name      string
		inventory db.Inventory
		code      int
	}{
		{"its own workspace", f.workspace(t, "own", &second.ID, false), http.StatusNoContent},
		{"a shared workspace attached to it", attached, http.StatusNoContent},
		{"a workspace of another template", f.workspace(t, "foreign", &first.ID, false), http.StatusBadRequest},
		{"a shared workspace not attached to it", f.workspace(t, "shared", nil, true), http.StatusBadRequest},
		{"a free workspace", f.workspace(t, "free", nil, false), http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := f.templateInventory(SetTemplateInventory, second, tt.inventory)
			require.Equal(t, tt.code, w.Code, w.Body.String())

			stored, _ := f.stored(t, second, tt.inventory)
			if tt.code == http.StatusNoContent {
				require.NotNil(t, stored.InventoryID)
				assert.Equal(t, tt.inventory.ID, *stored.InventoryID)
			} else if stored.InventoryID != nil {
				assert.NotEqual(t, tt.inventory.ID, *stored.InventoryID)
			}
		})
	}

	// One shared workspace is the default of both templates.
	w := f.templateInventory(SetTemplateInventory, first, attached)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
}

func TestAddTemplate_WithAWorkspace(t *testing.T) {
	f := newResourceFixture(t)
	repo, err := f.store.CreateRepository(db.Repository{Name: "r", ProjectID: f.project.ID, GitURL: "git@example.com:r.git", GitBranch: "main", SSHKeyID: f.key.ID})
	require.NoError(t, err)
	other := f.tofuTemplate(t, "other")
	shared := f.workspace(t, "shared", nil, true)
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, other.ID, shared.ID))
	free := f.workspace(t, "free", nil, false)

	add := func(name string, inventoryID int) db.Template {
		body := fmt.Sprintf(`{"name":%q,"repository_id":%d,"app":"tofu","inventory_id":%d}`, name, repo.ID, inventoryID)
		r, rec := f.request(http.MethodPost, body, nil, nil)
		w := httptest.NewRecorder()
		AddTemplate(w, r)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		created := only(t, rec, audit.ResourceTemplateCreate)
		return db.Template{ID: mustAtoi(t, created.Event.Target.ID)}
	}

	// A shared workspace has no owner still, and both templates run in it.
	withShared, stored := f.stored(t, add("with shared", shared.ID), shared)
	assert.Nil(t, stored.TemplateID)
	assert.True(t, stored.Shared)
	assert.Equal(t, []string{"shared"}, f.workspaceNames(t, withShared))
	assert.Equal(t, []string{"shared"}, f.workspaceNames(t, other))

	// A free workspace becomes the new template's own, as before.
	withFree, stored := f.stored(t, add("with free", free.ID), free)
	require.NotNil(t, stored.TemplateID)
	assert.Equal(t, withFree.ID, *stored.TemplateID)
	assert.False(t, stored.Shared)
}

func TestUpdateTemplate_AttachesTheSharedWorkspaceItIsSavedWith(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	other := f.tofuTemplate(t, "other")
	own := f.workspace(t, "own", &template.ID, false)
	// The form of a template lists the shared workspaces of the project,
	// attached to the template or not.
	shared := f.workspace(t, "shared", nil, true)
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, other.ID, shared.ID))

	save := func(inventoryID int) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"id":%d,"project_id":%d,"name":"infra","repository_id":%d,"app":"tofu","inventory_id":%d}`,
			template.ID, f.project.ID, template.RepositoryID, inventoryID)
		r, _ := f.request(http.MethodPut, body, map[string]any{"template": template}, nil)
		w := httptest.NewRecorder()
		UpdateTemplate(w, r)
		return w
	}

	w := save(shared.ID)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	// The Workspaces tab lists the workspace the tasks run in, with its Default switch on.
	saved, stored := f.stored(t, template, shared)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, shared.ID, *saved.InventoryID)
	assert.Equal(t, []string{"own", "shared"}, f.workspaceNames(t, saved))
	assert.Equal(t, []string{"shared"}, f.workspaceNames(t, other))
	assert.True(t, stored.Shared)
	assert.Nil(t, stored.TemplateID)

	// Attached as by Attach existing workspace: it is the default now, so it can not be detached.
	w = f.templateInventory(DetachInventory, saved, stored)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "The default workspace of a template can not be detached")

	t.Run("a save with another default keeps it attached", func(t *testing.T) {
		w := save(own.ID)
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

		saved, _ := f.stored(t, template, own)
		require.NotNil(t, saved.InventoryID)
		assert.Equal(t, own.ID, *saved.InventoryID)
		assert.Equal(t, []string{"own", "shared"}, f.workspaceNames(t, saved))
	})

	// The form lists the free workspaces of the project too.
	t.Run("a free workspace becomes the template's own", func(t *testing.T) {
		free := f.workspace(t, "free", nil, false)

		w := save(free.ID)
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

		saved, stored := f.stored(t, template, free)
		require.NotNil(t, saved.InventoryID)
		assert.Equal(t, free.ID, *saved.InventoryID)
		require.NotNil(t, stored.TemplateID)
		assert.Equal(t, template.ID, *stored.TemplateID)
		assert.False(t, stored.Shared)
		assert.Equal(t, []string{"free", "own", "shared"}, f.workspaceNames(t, saved))
	})
}

func TestDetachInventory_AnOwnedWorkspaceMadeTheDefaultMeanwhileStays(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	first := f.workspace(t, "first", &template.ID, false)
	second := f.workspace(t, "second", &template.ID, false)
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, first).Code)

	// What the detach request has read: the template runs in the first workspace by default.
	stale, _ := f.stored(t, template, second)
	// Another request makes the second one the default before the detach writes.
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, second).Code)

	w := f.templateInventory(DetachInventory, stale, second)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "The default workspace of a template can not be detached")
	saved, stored := f.stored(t, template, second)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, second.ID, *saved.InventoryID)
	require.NotNil(t, stored.TemplateID)
	assert.Equal(t, template.ID, *stored.TemplateID)
}

func TestDetachInventory_WritesTheOwnerOnly(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	// What the request has read is older than a save that renamed the workspace.
	stale := f.workspace(t, "prod", &template.ID, false)
	renamed := stale
	renamed.Name = "production"
	require.NoError(t, f.store.UpdateInventory(renamed))

	w := f.templateInventory(DetachInventory, template, stale)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	_, stored := f.stored(t, template, stale)
	assert.Nil(t, stored.TemplateID)
	assert.Equal(t, "production", stored.Name)
}

func TestDetachInventory_AWorkspaceMadeTheDefaultMeanwhileStays(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	other := f.tofuTemplate(t, "other")
	own := f.workspace(t, "own", &template.ID, false)
	shared := f.workspace(t, "shared", nil, true)
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, template.ID, shared.ID))
	require.NoError(t, f.store.AttachSharedInventory(f.project.ID, other.ID, shared.ID))
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, own).Code)

	// What the detach request has read: the template runs in its own workspace by default.
	stale, _ := f.stored(t, template, shared)
	// Another request makes the shared workspace the default before the detach writes.
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, shared).Code)

	w := f.templateInventory(DetachInventory, stale, shared)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "The default workspace of a template can not be detached")
	saved, _ := f.stored(t, template, shared)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, shared.ID, *saved.InventoryID)
	assert.Equal(t, []string{"own", "shared"}, f.workspaceNames(t, saved))
	assert.Equal(t, []string{"shared"}, f.workspaceNames(t, other))
}

func TestSetTemplateInventory_AWorkspaceDetachedMeanwhileIsNotTaken(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	first := f.workspace(t, "first", &template.ID, false)
	// What the request has read: the template owns the second workspace too.
	stale := f.workspace(t, "second", &template.ID, false)
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, first).Code)
	_, attached := f.stored(t, template, stale)
	require.Equal(t, http.StatusNoContent, f.templateInventory(DetachInventory, template, attached).Code)

	w := f.templateInventory(SetTemplateInventory, template, stale)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Inventory is not attached to this template")
	saved, _ := f.stored(t, template, stale)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, first.ID, *saved.InventoryID)
}

func TestSetTemplateInventory_WritesTheDefaultInventoryOnly(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	own := f.workspace(t, "own", &template.ID, false)
	// What the request has read is older than a save that renamed the template.
	stale := template
	template.Name = "renamed"
	require.NoError(t, f.store.UpdateTemplate(template))

	w := f.templateInventory(SetTemplateInventory, stale, own)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	saved, _ := f.stored(t, template, own)
	assert.Equal(t, "renamed", saved.Name)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, own.ID, *saved.InventoryID)
}
