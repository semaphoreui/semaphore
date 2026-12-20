package projects

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/services/audit"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// workspace creates a workspace straight in the store, attached to no template.
func (f resourceFixture) workspace(t *testing.T, name string) db.Inventory {
	t.Helper()
	inventory, err := f.store.CreateInventory(db.Inventory{
		Name:      name,
		ProjectID: f.project.ID,
		Type:      db.InventoryTofuWorkspace,
		Inventory: name,
	})
	require.NoError(t, err)
	return inventory
}

// attachedWorkspace creates a workspace attached to the templates.
func (f resourceFixture) attachedWorkspace(t *testing.T, name string, templates ...db.Template) db.Inventory {
	t.Helper()
	inventory := f.workspace(t, name)
	for _, template := range templates {
		require.NoError(t, f.store.AttachTemplateInventory(f.project.ID, template.ID, inventory.ID))
	}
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

// listedInventories calls the list of the inventories of the project with a query.
func (f resourceFixture) listedInventories(t *testing.T, query string) []string {
	t.Helper()
	r, _ := f.request(http.MethodGet, "", nil, nil)
	r.URL.RawQuery = query
	w := httptest.NewRecorder()
	f.inventoryController().GetInventory(w, r)
	require.Equal(t, http.StatusOK, w.Code, w.Body.String())

	var rows []map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &rows))
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		// An inventory has no owner and no flag that says several templates may run in it.
		assert.NotContains(t, row, "template_id")
		assert.NotContains(t, row, "shared")
		names = append(names, row["name"].(string))
	}
	return names
}

func TestGetInventory_ListsEveryInventoryOrTheOnesOfATemplate(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	f.attachedWorkspace(t, "a-first", first)
	f.attachedWorkspace(t, "b-both", first, second)
	f.workspace(t, "c-loose")
	_, err := f.store.CreateInventory(db.Inventory{Name: "d-hosts", ProjectID: f.project.ID, Type: db.InventoryStatic})
	require.NoError(t, err)

	tests := []struct {
		name  string
		query string
		want  []string
	}{
		{"every inventory of the project, attached to a template or not", "", []string{"a-first", "b-both", "c-loose", "d-hosts"}},
		{"the ones an app runs in", "app=tofu", []string{"a-first", "b-both", "c-loose"}},
		{"the ones attached to a template", fmt.Sprintf("template_id=%d", first.ID), []string{"a-first", "b-both"}},
		{"the ones attached to another", fmt.Sprintf("template_id=%d", second.ID), []string{"b-both"}},
		{"a template with an app", fmt.Sprintf("app=ansible&template_id=%d", first.ID), []string{}},
		{"an unknown template", "template_id=100500", []string{}},
		{"a template id that is not a number is no filter", "template_id=first", []string{"a-first", "b-both", "c-loose", "d-hosts"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, f.listedInventories(t, tt.query))
		})
	}
}

// A client of an older version sends the owner and the flag it knew: neither
// is a field any more, and neither attaches the inventory to anything.
func TestAddInventory_TakesNoOwner(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")

	tests := []struct {
		name   string
		fields string
	}{
		{"a workspace", `"type":"tofu-workspace"`},
		{"a workspace sent with a template", fmt.Sprintf(`"type":"tofu-workspace","template_id":%d`, template.ID)},
		{"a workspace sent as shared", `"type":"tofu-workspace","shared":true`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := fmt.Sprintf(`{"name":"ws","project_id":%d,"inventory":"prod",%s}`, f.project.ID, tt.fields)
			r, rec := f.request(http.MethodPost, body, nil, nil)
			w := httptest.NewRecorder()
			f.inventoryController().AddInventory(w, r)

			require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
			assert.NotContains(t, w.Body.String(), "template_id")
			assert.NotContains(t, w.Body.String(), "shared")

			created := only(t, rec, audit.ResourceInventoryCreate)
			assert.Equal(t, audit.InventoryMetadata{Type: "tofu-workspace"}, created.Event.Metadata)

			attached, err := f.store.IsTemplateInventoryAttached(f.project.ID, template.ID, mustAtoi(t, created.Event.Target.ID))
			require.NoError(t, err)
			assert.False(t, attached)
		})
	}
}

func TestUpdateInventory_KeepsTheTemplatesAttached(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	inventory := f.attachedWorkspace(t, "prod", first, second)

	tests := []struct {
		name   string
		fields string
	}{
		{"a rename", ``},
		{"a rename sent with a template", fmt.Sprintf(`,"template_id":%d`, first.ID)},
		{"a rename sent without a template", `,"template_id":null`},
		{"a rename sent as not shared", `,"shared":false`},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name := fmt.Sprintf("renamed %d", i)
			body := fmt.Sprintf(`{"id":%d,"project_id":%d,"name":%q,"type":%q,"inventory":%q%s}`,
				inventory.ID, f.project.ID, name, inventory.Type, inventory.Inventory, tt.fields)
			r, rec := f.request(http.MethodPut, body, map[string]any{"inventory": inventory}, nil)
			w := httptest.NewRecorder()
			f.inventoryController().UpdateInventory(w, r)

			require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
			updated := only(t, rec, audit.ResourceInventoryUpdate)
			assert.Equal(t, audit.InventoryMetadata{Type: "tofu-workspace"}, updated.Event.Metadata)

			assert.Equal(t, []string{name}, f.workspaceNames(t, first))
			assert.Equal(t, []string{name}, f.workspaceNames(t, second))
		})
	}
}

func TestAttachInventory_AWorkspaceTakesSeveralTemplates(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	inventory := f.workspace(t, "prod")

	for _, template := range []db.Template{first, second} {
		w := f.templateInventory(AttachInventory, template, inventory)
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	}

	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, first))
	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, second))

	// The inventory itself is what it was: attaching writes the link only.
	_, stored := f.stored(t, first, inventory)
	assert.Equal(t, inventory, stored)

	t.Run("twice to one template", func(t *testing.T) {
		w := f.templateInventory(AttachInventory, first, inventory)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Inventory is already attached to this template")
	})

	t.Run("an inventory the app of the template does not run in", func(t *testing.T) {
		hosts, err := f.store.CreateInventory(db.Inventory{Name: "hosts", ProjectID: f.project.ID, Type: db.InventoryStatic})
		require.NoError(t, err)

		w := f.templateInventory(AttachInventory, first, hosts)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Inventory type is not supported for this template")
		assert.Equal(t, []string{"prod"}, f.workspaceNames(t, first))
	})

	t.Run("the attach is recorded", func(t *testing.T) {
		third := f.tofuTemplate(t, "third")
		r, rec := f.request(http.MethodPost, "", map[string]any{"template": third, "inventory": inventory}, nil)
		AttachInventory(httptest.NewRecorder(), r)

		attached := only(t, rec, audit.ResourceTemplateAttachInventory)
		assert.Equal(t, audit.TemplateInventoryMetadata{InventoryID: inventory.ID}, attached.Event.Metadata)
	})
}

func TestDetachInventory_AWorkspaceLeavesOneTemplate(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	inventory := f.attachedWorkspace(t, "prod", first, second)

	w := f.templateInventory(DetachInventory, first, inventory)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	assert.Empty(t, f.workspaceNames(t, first))
	assert.Equal(t, []string{"prod"}, f.workspaceNames(t, second))
	// It stays an inventory of the project, as it was.
	_, stored := f.stored(t, first, inventory)
	assert.Equal(t, inventory, stored)

	t.Run("a template it is not attached to", func(t *testing.T) {
		w := f.templateInventory(DetachInventory, first, inventory)
		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "Inventory is not attached to this template")
	})

	t.Run("attached again after a detach", func(t *testing.T) {
		w := f.templateInventory(AttachInventory, first, inventory)
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
		assert.Equal(t, []string{"prod"}, f.workspaceNames(t, first))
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

func TestSetTemplateInventory_Workspaces(t *testing.T) {
	f := newResourceFixture(t)
	first := f.tofuTemplate(t, "first")
	second := f.tofuTemplate(t, "second")
	both := f.attachedWorkspace(t, "both", first, second)

	tests := []struct {
		name      string
		inventory db.Inventory
		code      int
	}{
		{"a workspace attached to it", f.attachedWorkspace(t, "mine", second), http.StatusNoContent},
		{"a workspace attached to it and to another template", both, http.StatusNoContent},
		{"a workspace attached to another template", f.attachedWorkspace(t, "theirs", first), http.StatusBadRequest},
		{"a workspace attached to no template", f.workspace(t, "loose"), http.StatusBadRequest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := f.templateInventory(SetTemplateInventory, second, tt.inventory)
			require.Equal(t, tt.code, w.Code, w.Body.String())

			stored, _ := f.stored(t, second, tt.inventory)
			if tt.code == http.StatusNoContent {
				require.NotNil(t, stored.InventoryID)
				assert.Equal(t, tt.inventory.ID, *stored.InventoryID)
			} else {
				assert.Contains(t, w.Body.String(), "Inventory is not attached to this template")
				if stored.InventoryID != nil {
					assert.NotEqual(t, tt.inventory.ID, *stored.InventoryID)
				}
			}
		})
	}

	// One workspace is the default of both templates.
	w := f.templateInventory(SetTemplateInventory, first, both)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
}

func TestAddTemplate_WithAWorkspace(t *testing.T) {
	f := newResourceFixture(t)
	repo, err := f.store.CreateRepository(db.Repository{Name: "r", ProjectID: f.project.ID, GitURL: "git@example.com:r.git", GitBranch: "main", SSHKeyID: f.key.ID})
	require.NoError(t, err)
	other := f.tofuTemplate(t, "other")
	inUse := f.attachedWorkspace(t, "in use", other)
	loose := f.workspace(t, "loose")

	add := func(name string, inventory string) (db.Template, audit.TemplateMetadata) {
		body := fmt.Sprintf(`{"name":%q,"repository_id":%d,"app":"tofu"%s}`, name, repo.ID, inventory)
		r, rec := f.request(http.MethodPost, body, nil, nil)
		w := httptest.NewRecorder()
		AddTemplate(w, r)
		require.Equal(t, http.StatusCreated, w.Code, w.Body.String())
		created := only(t, rec, audit.ResourceTemplateCreate)
		template, err := f.store.GetTemplate(f.project.ID, mustAtoi(t, created.Event.Target.ID))
		require.NoError(t, err)
		return template, created.Event.Metadata.(audit.TemplateMetadata)
	}

	t.Run("a workspace another template runs in takes the new one too", func(t *testing.T) {
		template, _ := add("with in use", fmt.Sprintf(`,"inventory_id":%d`, inUse.ID))

		assert.Equal(t, []string{"in use"}, f.workspaceNames(t, template))
		assert.Equal(t, []string{"in use"}, f.workspaceNames(t, other))
	})

	t.Run("a workspace no template runs in", func(t *testing.T) {
		template, _ := add("with loose", fmt.Sprintf(`,"inventory_id":%d`, loose.ID))

		assert.Equal(t, []string{"loose"}, f.workspaceNames(t, template))
	})

	t.Run("without one, the template gets a workspace of its own making", func(t *testing.T) {
		template, meta := add("with none", "")

		require.NotNil(t, template.InventoryID)
		assert.Equal(t, *template.InventoryID, meta.CreatedInventoryID)
		assert.Equal(t, []string{"default"}, f.workspaceNames(t, template))

		// Made for the template, it is an inventory of the project like any other.
		w := f.templateInventory(AttachInventory, other, db.Inventory{ID: *template.InventoryID, Type: db.InventoryTofuWorkspace})
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())
	})
}

func TestUpdateTemplate_AttachesTheWorkspaceItIsSavedWith(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	other := f.tofuTemplate(t, "other")
	mine := f.attachedWorkspace(t, "mine", template)
	// The form of a template lists every workspace of the project, attached
	// to the template or not.
	theirs := f.attachedWorkspace(t, "theirs", other)

	save := func(inventoryID int) *httptest.ResponseRecorder {
		body := fmt.Sprintf(`{"id":%d,"project_id":%d,"name":"infra","repository_id":%d,"app":"tofu","inventory_id":%d}`,
			template.ID, f.project.ID, template.RepositoryID, inventoryID)
		r, _ := f.request(http.MethodPut, body, map[string]any{"template": template}, nil)
		w := httptest.NewRecorder()
		UpdateTemplate(w, r)
		return w
	}

	w := save(theirs.ID)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	// The Workspaces tab lists the workspace the tasks run in, with its Default switch on.
	saved, stored := f.stored(t, template, theirs)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, theirs.ID, *saved.InventoryID)
	assert.Equal(t, []string{"mine", "theirs"}, f.workspaceNames(t, saved))
	assert.Equal(t, []string{"theirs"}, f.workspaceNames(t, other))

	// Attached as by Attach existing workspace: it is the default now, so it can not be detached.
	w = f.templateInventory(DetachInventory, saved, stored)
	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "The default workspace of a template can not be detached")

	t.Run("a save with another default keeps it attached", func(t *testing.T) {
		w := save(mine.ID)
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

		saved, _ := f.stored(t, template, mine)
		require.NotNil(t, saved.InventoryID)
		assert.Equal(t, mine.ID, *saved.InventoryID)
		assert.Equal(t, []string{"mine", "theirs"}, f.workspaceNames(t, saved))
	})

	t.Run("a workspace no template runs in", func(t *testing.T) {
		loose := f.workspace(t, "loose")

		w := save(loose.ID)
		require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

		saved, _ := f.stored(t, template, loose)
		require.NotNil(t, saved.InventoryID)
		assert.Equal(t, loose.ID, *saved.InventoryID)
		assert.Equal(t, []string{"loose", "mine", "theirs"}, f.workspaceNames(t, saved))
	})
}

func TestDetachInventory_AWorkspaceMadeTheDefaultMeanwhileStays(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	other := f.tofuTemplate(t, "other")
	first := f.attachedWorkspace(t, "first", template)
	second := f.attachedWorkspace(t, "second", template, other)
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, first).Code)

	// What the detach request has read: the template runs in the first workspace by default.
	stale, _ := f.stored(t, template, second)
	// Another request makes the second one the default before the detach writes.
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, second).Code)

	w := f.templateInventory(DetachInventory, stale, second)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "The default workspace of a template can not be detached")
	saved, _ := f.stored(t, template, second)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, second.ID, *saved.InventoryID)
	assert.Equal(t, []string{"first", "second"}, f.workspaceNames(t, saved))
	assert.Equal(t, []string{"second"}, f.workspaceNames(t, other))
}

func TestSetTemplateInventory_AWorkspaceDetachedMeanwhileIsNotTaken(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	first := f.attachedWorkspace(t, "first", template)
	// What the request has read: the template is attached to the second workspace too.
	second := f.attachedWorkspace(t, "second", template)
	require.Equal(t, http.StatusNoContent, f.templateInventory(SetTemplateInventory, template, first).Code)
	require.NoError(t, f.store.DetachTemplateInventory(f.project.ID, template.ID, second.ID))

	w := f.templateInventory(SetTemplateInventory, template, second)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "Inventory is not attached to this template")
	saved, _ := f.stored(t, template, second)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, first.ID, *saved.InventoryID)
}

func TestSetTemplateInventory_WritesTheDefaultInventoryOnly(t *testing.T) {
	f := newResourceFixture(t)
	template := f.tofuTemplate(t, "infra")
	workspace := f.attachedWorkspace(t, "prod", template)
	// What the request has read is older than a save that renamed the template.
	stale := template
	template.Name = "renamed"
	require.NoError(t, f.store.UpdateTemplate(template))

	w := f.templateInventory(SetTemplateInventory, stale, workspace)
	require.Equal(t, http.StatusNoContent, w.Code, w.Body.String())

	saved, _ := f.stored(t, template, workspace)
	assert.Equal(t, "renamed", saved.Name)
	require.NotNil(t, saved.InventoryID)
	assert.Equal(t, workspace.ID, *saved.InventoryID)
}
