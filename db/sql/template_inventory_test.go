package sql

import (
	"testing"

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

func createTestWorkspace(t *testing.T, store *SqlDb, projectID int, name string) db.Inventory {
	t.Helper()
	inventory, err := store.CreateInventory(db.Inventory{
		Name: name, ProjectID: projectID, Type: db.InventoryTofuWorkspace, Inventory: name,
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

func templateInventoryLinks(t *testing.T, store *SqlDb) int64 {
	t.Helper()
	count, err := store.Sql().SelectInt("select count(*) from project__template_inventory")
	require.NoError(t, err)
	return count
}

func TestTemplateInventory_AttachAndDetach(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	workspace := createTestWorkspace(t, store, project.ID, "prod")

	require.NoError(t, store.AttachTemplateInventory(project.ID, first, workspace.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, second, workspace.ID))
	// Attaching twice keeps one link.
	require.NoError(t, store.AttachTemplateInventory(project.ID, second, workspace.ID))
	assert.Equal(t, int64(2), templateInventoryLinks(t, store))

	attached, err := store.IsTemplateInventoryAttached(project.ID, first, workspace.ID)
	require.NoError(t, err)
	assert.True(t, attached)
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, second))

	require.NoError(t, store.DetachTemplateInventory(project.ID, first, workspace.ID))

	attached, err = store.IsTemplateInventoryAttached(project.ID, first, workspace.ID)
	require.NoError(t, err)
	assert.False(t, attached)
	assert.Empty(t, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, second))

	assert.ErrorIs(t, store.DetachTemplateInventory(project.ID, first, workspace.ID), db.ErrNotFound)

	t.Run("the inventory itself is what it was", func(t *testing.T) {
		stored, err := store.GetInventory(project.ID, workspace.ID)
		require.NoError(t, err)
		assert.Equal(t, workspace, stored)
	})
}

func TestTemplateInventory_AttachChecksBothEnds(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	other, err := store.CreateProject(db.Project{Name: "other project"})
	require.NoError(t, err)

	template := createTestWorkspaceTemplate(t, store, project.ID, "infra")
	otherTemplate := createTestWorkspaceTemplate(t, store, other.ID, "infra")
	workspace := createTestWorkspace(t, store, project.ID, "prod")
	otherWorkspace := createTestWorkspace(t, store, other.ID, "prod")

	tests := []struct {
		name        string
		templateID  int
		inventoryID int
	}{
		{"a template of another project", otherTemplate, workspace.ID},
		{"an inventory of another project", template, otherWorkspace.ID},
		{"an unknown inventory", template, 0},
		{"an unknown template", 0, workspace.ID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.ErrorIs(t, store.AttachTemplateInventory(project.ID, tt.templateID, tt.inventoryID), db.ErrNotFound)
		})
	}

	assert.Equal(t, int64(0), templateInventoryLinks(t, store))
}

// A save of an inventory writes the row of the inventory only: the templates
// attached to it are not its to change.
func TestUpdateInventory_KeepsTheTemplatesAttached(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	other, err := store.CreateProject(db.Project{Name: "other project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	workspace := createTestWorkspace(t, store, project.ID, "prod")
	require.NoError(t, store.AttachTemplateInventory(project.ID, first, workspace.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, second, workspace.ID))

	renamed := workspace
	renamed.Name = "renamed"
	require.NoError(t, store.UpdateInventory(renamed))

	assert.Equal(t, []string{"renamed"}, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"renamed"}, templateInventoryNames(t, store, project.ID, second))

	t.Run("an inventory of another project is not written", func(t *testing.T) {
		foreign := workspace
		foreign.ProjectID = other.ID
		foreign.Name = "taken"
		require.NoError(t, store.UpdateInventory(foreign))

		stored, err := store.GetInventory(project.ID, workspace.ID)
		require.NoError(t, err)
		assert.Equal(t, "renamed", stored.Name)
	})
}

func TestGetInventoryRefs_TemplatesAttachedToAnInventory(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	workspace := createTestWorkspace(t, store, project.ID, "prod")
	other := createTestWorkspace(t, store, project.ID, "other")

	// "both" runs in the workspace by default and is attached to it, "attached"
	// is attached only, "default" runs in it without a link, "none" has
	// another workspace.
	both := createTestWorkspaceTemplate(t, store, project.ID, "both")
	attached := createTestWorkspaceTemplate(t, store, project.ID, "attached")
	byDefault := createTestWorkspaceTemplate(t, store, project.ID, "default")
	none := createTestWorkspaceTemplate(t, store, project.ID, "none")
	for _, templateID := range []int{both, byDefault} {
		_, err = store.Sql().Exec(store.PrepareQuery("update project__template set inventory_id=? where id=?"), workspace.ID, templateID)
		require.NoError(t, err)
	}
	require.NoError(t, store.AttachTemplateInventory(project.ID, both, workspace.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, attached, workspace.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, none, other.ID))

	refs, err := store.GetInventoryRefs(project.ID, workspace.ID)
	require.NoError(t, err)

	names := make([]string, 0, len(refs.Templates))
	for _, template := range refs.Templates {
		names = append(names, template.Name)
	}
	// Every template once, also the one that is attached and runs in it by default.
	assert.ElementsMatch(t, []string{"both", "attached", "default"}, names)

	t.Run("an inventory attached to no template has no referrers", func(t *testing.T) {
		loose := createTestWorkspace(t, store, project.ID, "loose")

		refs, err := store.GetInventoryRefs(project.ID, loose.ID)

		require.NoError(t, err)
		assert.Empty(t, refs.Templates)
		// An empty list, not null: the API returns it as it is.
		assert.NotNil(t, refs.Templates)
	})

	t.Run("the links of another project are not read", func(t *testing.T) {
		foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
		require.NoError(t, err)

		refs, err := store.GetInventoryRefs(foreign.ID, workspace.ID)

		require.NoError(t, err)
		assert.Empty(t, refs.Templates)
	})
}

func TestGetInventoryRefs_TaskParams(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, template := createTestTemplate(t, store)
	_, group := createTestIntegrationGroup(t, store, project.ID)
	override := createTestWorkspace(t, store, project.ID, "override")
	other := createTestWorkspace(t, store, project.ID, "other")

	schedule, err := store.CreateSchedule(db.Schedule{
		Name: "nightly", ProjectID: project.ID, TemplateID: &template.ID, CronFormat: "0 0 * * *",
		TaskParams: &db.TaskParams{InventoryID: &override.ID},
	})
	require.NoError(t, err)
	integration, err := store.CreateIntegration(db.Integration{
		Name: "hook", ProjectID: project.ID, GroupID: group.ID, TemplateID: &template.ID,
		TaskParams: &db.TaskParams{InventoryID: &override.ID},
	})
	require.NoError(t, err)

	// Neither of these runs in the inventory.
	_, err = store.CreateSchedule(db.Schedule{
		Name: "other inventory", ProjectID: project.ID, TemplateID: &template.ID, CronFormat: "0 0 * * *",
		TaskParams: &db.TaskParams{InventoryID: &other.ID},
	})
	require.NoError(t, err)
	_, err = store.CreateIntegration(db.Integration{
		Name: "no params", ProjectID: project.ID, GroupID: group.ID, TemplateID: &template.ID,
	})
	require.NoError(t, err)

	refs, err := store.GetInventoryRefs(project.ID, override.ID)
	require.NoError(t, err)
	assert.Equal(t, []db.ObjectReferrer{{ID: schedule.ID, Name: "nightly"}}, refs.Schedules)
	assert.Equal(t, []db.ObjectReferrer{{ID: integration.ID, Name: "hook"}}, refs.Integrations)
	assert.Empty(t, refs.Templates)

	foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
	require.NoError(t, err)
	foreignRefs, err := store.GetInventoryRefs(foreign.ID, override.ID)
	require.NoError(t, err)
	assert.Empty(t, foreignRefs.Schedules)
	assert.Empty(t, foreignRefs.Integrations)

	// What the refs name is what holds the inventory.
	assert.ErrorIs(t, store.DeleteInventory(project.ID, override.ID), db.ErrInvalidOperation)
	require.NoError(t, store.DeleteSchedule(project.ID, schedule.ID))
	assert.ErrorIs(t, store.DeleteInventory(project.ID, override.ID), db.ErrInvalidOperation)
	require.NoError(t, store.DeleteIntegration(project.ID, integration.ID))

	refs, err = store.GetInventoryRefs(project.ID, override.ID)
	require.NoError(t, err)
	// Empty lists, not null: the API returns them as they are.
	assert.Equal(t, []db.ObjectReferrer{}, refs.Schedules)
	assert.Equal(t, []db.ObjectReferrer{}, refs.Integrations)
	require.NoError(t, store.DeleteInventory(project.ID, override.ID))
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
	prod := createTestWorkspace(t, store, project.ID, "prod")
	staging := createTestWorkspace(t, store, project.ID, "staging")
	theirs := createTestWorkspace(t, store, foreign.ID, "theirs")
	createTestWorkspace(t, store, project.ID, "loose")

	require.NoError(t, store.AttachTemplateInventory(project.ID, first, staging.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, first, prod.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, second, prod.ID))
	require.NoError(t, store.AttachTemplateInventory(foreign.ID, outsider, theirs.ID))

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
}

func TestGetInventories_OfATemplate(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")

	mine := createTestWorkspace(t, store, project.ID, "a-mine")
	theirs := createTestWorkspace(t, store, project.ID, "b-theirs")
	both := createTestWorkspace(t, store, project.ID, "c-both")
	createTestWorkspace(t, store, project.ID, "d-loose")
	require.NoError(t, store.AttachTemplateInventory(project.ID, first, mine.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, second, theirs.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, first, both.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, second, both.ID))

	assert.Equal(t, []string{"a-mine", "c-both"}, templateInventoryNames(t, store, project.ID, first))
	assert.Equal(t, []string{"b-theirs", "c-both"}, templateInventoryNames(t, store, project.ID, second))

	// No template: every inventory of the project, attached to a template or not.
	inventories, err := store.GetInventories(project.ID, db.RetrieveQueryParams{}, nil)
	require.NoError(t, err)
	assert.Len(t, inventories, 4)

	t.Run("a template of the project asked for in another project", func(t *testing.T) {
		assert.Empty(t, templateInventoryNames(t, store, foreign.ID, first))
	})

	t.Run("the types narrow the inventories of a template too", func(t *testing.T) {
		inventories, err := store.GetInventories(project.ID,
			db.RetrieveQueryParams{Ownership: db.OwnershipFilter{TemplateID: &first}},
			[]db.InventoryType{db.InventoryStatic})
		require.NoError(t, err)
		assert.Empty(t, inventories)
	})
}

func TestTemplateInventory_LinksGoWithTheirEnds(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	first := createTestWorkspaceTemplate(t, store, project.ID, "first")
	second := createTestWorkspaceTemplate(t, store, project.ID, "second")
	workspace := createTestWorkspace(t, store, project.ID, "prod")
	require.NoError(t, store.AttachTemplateInventory(project.ID, first, workspace.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, second, workspace.ID))

	require.NoError(t, store.DeleteTemplate(project.ID, first))
	assert.Equal(t, int64(1), templateInventoryLinks(t, store))

	// The inventory stays an inventory of the project when a template it was attached to goes.
	_, err = store.GetInventory(project.ID, workspace.ID)
	require.NoError(t, err)

	require.NoError(t, store.DeleteInventory(project.ID, workspace.ID))
	assert.Equal(t, int64(0), templateInventoryLinks(t, store))
}

func TestCreateTemplate_AttachesTheDefaultWorkspace(t *testing.T) {
	store := InitConfigCreateTestStore()
	util.Config.Apps[string(db.AppTofu)] = util.App{}
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	key, err := store.CreateAccessKey(db.AccessKey{Name: "key", Type: db.AccessKeyNone, ProjectID: &project.ID})
	require.NoError(t, err)
	repo, err := store.CreateRepository(db.Repository{Name: "repo", ProjectID: project.ID, GitURL: "git@example.com:t/t.git", GitBranch: "main", SSHKeyID: key.ID})
	require.NoError(t, err)
	workspace := createTestWorkspace(t, store, project.ID, "prod")

	first, err := store.CreateTemplate(db.Template{
		Name: "first", ProjectID: project.ID, RepositoryID: repo.ID, App: db.AppTofu, InventoryID: &workspace.ID})
	require.NoError(t, err)
	// A second template created with the same workspace runs in it next to the first.
	second, err := store.CreateTemplate(db.Template{
		Name: "second", ProjectID: project.ID, RepositoryID: repo.ID, App: db.AppTofu, InventoryID: &workspace.ID})
	require.NoError(t, err)

	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, first.ID))
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, second.ID))

	t.Run("a template that is not a workspace one is not attached", func(t *testing.T) {
		hosts, err := store.CreateInventory(db.Inventory{Name: "hosts", ProjectID: project.ID, Type: db.InventoryStatic})
		require.NoError(t, err)

		bash, err := store.CreateTemplate(db.Template{
			Name: "script", ProjectID: project.ID, RepositoryID: repo.ID, Playbook: "t.sh", App: db.AppBash, InventoryID: &hosts.ID})
		require.NoError(t, err)

		assert.Empty(t, templateInventoryNames(t, store, project.ID, bash.ID))
	})

	t.Run("a template without a default workspace is attached to none", func(t *testing.T) {
		bare, err := store.CreateTemplate(db.Template{Name: "bare", ProjectID: project.ID, RepositoryID: repo.ID, App: db.AppTofu})
		require.NoError(t, err)

		assert.Empty(t, templateInventoryNames(t, store, project.ID, bare.ID))
	})
}

func TestUpdateTemplate_AttachesTheDefaultWorkspace(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	other := createTestTofuTemplate(t, store, project.ID, "other")
	workspace := createTestWorkspace(t, store, project.ID, "prod")
	require.NoError(t, store.AttachTemplateInventory(project.ID, other.ID, workspace.ID))

	// What the editor of a template sends: a workspace the template is not attached to.
	template.InventoryID = &workspace.ID
	require.NoError(t, store.UpdateTemplate(template))

	assert.Equal(t, &workspace.ID, storedDefaultInventory(t, store, project.ID, template.ID))
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, template.ID))
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, other.ID))

	t.Run("a second save keeps one link", func(t *testing.T) {
		require.NoError(t, store.UpdateTemplate(template))

		assert.Equal(t, int64(2), templateInventoryLinks(t, store))
	})

	t.Run("a save with another workspace keeps the one it had", func(t *testing.T) {
		staging := createTestWorkspace(t, store, project.ID, "staging")
		template.InventoryID = &staging.ID

		require.NoError(t, store.UpdateTemplate(template))

		assert.Equal(t, []string{"prod", "staging"}, templateInventoryNames(t, store, project.ID, template.ID))
	})

	t.Run("an inventory that is no workspace of the app is not attached", func(t *testing.T) {
		static, err := store.CreateInventory(db.Inventory{Name: "hosts", ProjectID: project.ID, Type: db.InventoryStatic})
		require.NoError(t, err)
		withStatic := createTestTofuTemplate(t, store, project.ID, "with static")
		withStatic.InventoryID = &static.ID

		require.NoError(t, store.UpdateTemplate(withStatic))

		assert.Empty(t, templateInventoryNames(t, store, project.ID, withStatic.ID))
	})

	t.Run("a workspace of another project is not attached", func(t *testing.T) {
		foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
		require.NoError(t, err)
		outside := createTestWorkspace(t, store, foreign.ID, "outside")
		reaching := createTestTofuTemplate(t, store, project.ID, "reaching")
		reaching.InventoryID = &outside.ID

		// What the write of the template row itself does with such an id is not the subject here.
		_ = store.UpdateTemplate(reaching)

		attached, err := store.IsTemplateInventoryAttached(project.ID, reaching.ID, outside.ID)
		require.NoError(t, err)
		assert.False(t, attached)
		attached, err = store.IsTemplateInventoryAttached(foreign.ID, reaching.ID, outside.ID)
		require.NoError(t, err)
		assert.False(t, attached)
	})

	t.Run("a template that is not a workspace one is not attached", func(t *testing.T) {
		bashID := createTestWorkspaceTemplate(t, store, project.ID, "script")
		bash, err := store.GetTemplate(project.ID, bashID)
		require.NoError(t, err)
		bash.InventoryID = &workspace.ID

		require.NoError(t, store.UpdateTemplate(bash))

		attached, err := store.IsTemplateInventoryAttached(project.ID, bashID, workspace.ID)
		require.NoError(t, err)
		assert.False(t, attached)
	})

	t.Run("a save that fails attaches nothing", func(t *testing.T) {
		failing := createTestTofuTemplate(t, store, project.ID, "failing")
		failing.InventoryID = &workspace.ID
		failing.Name = ""

		require.Error(t, store.UpdateTemplate(failing))

		attached, err := store.IsTemplateInventoryAttached(project.ID, failing.ID, workspace.ID)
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

	attached := createTestWorkspace(t, store, project.ID, "attached")
	require.NoError(t, store.AttachTemplateInventory(project.ID, template.ID, attached.ID))
	second := createTestWorkspace(t, store, project.ID, "second")
	require.NoError(t, store.AttachTemplateInventory(project.ID, template.ID, second.ID))
	theirs := createTestWorkspace(t, store, project.ID, "theirs")
	require.NoError(t, store.AttachTemplateInventory(project.ID, other.ID, theirs.ID))
	loose := createTestWorkspace(t, store, project.ID, "loose")
	outside := createTestWorkspace(t, store, foreign.ID, "outside")

	tests := []struct {
		name        string
		templateID  int
		inventoryID int
		want        error
	}{
		{"a workspace attached to the template", template.ID, attached.ID, nil},
		{"another workspace attached to it", template.ID, second.ID, nil},
		{"a workspace attached to another template", template.ID, theirs.ID, db.ErrInventoryNotAttached},
		{"a workspace attached to no template", template.ID, loose.ID, db.ErrInventoryNotAttached},
		{"an inventory of another project", template.ID, outside.ID, db.ErrNotFound},
		{"an unknown inventory", template.ID, 0, db.ErrNotFound},
		{"an unknown template", 0, attached.ID, db.ErrNotFound},
		{"a template that is not a workspace one takes any inventory of the project", bash, loose.ID, nil},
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
		require.NoError(t, store.SetTemplateInventory(project.ID, template.ID, second.ID))
		require.NoError(t, store.DetachTemplateInventory(project.ID, template.ID, attached.ID))

		err := store.SetTemplateInventory(project.ID, template.ID, attached.ID)

		require.ErrorIs(t, err, db.ErrInventoryNotAttached)
		assert.Equal(t, &second.ID, storedDefaultInventory(t, store, project.ID, template.ID))
	})

	t.Run("only the default inventory is written", func(t *testing.T) {
		stored, err := store.GetTemplate(project.ID, template.ID)
		require.NoError(t, err)
		assert.Equal(t, "infra", stored.Name)
		assert.Equal(t, db.AppTofu, stored.App)
	})
}

func TestDetachTemplateInventory_TheStoredDefaultStays(t *testing.T) {
	store := InitConfigCreateTestStore()
	project, err := store.CreateProject(db.Project{Name: "test project"})
	require.NoError(t, err)
	template := createTestTofuTemplate(t, store, project.ID, "infra")
	other := createTestTofuTemplate(t, store, project.ID, "other")
	workspace := createTestWorkspace(t, store, project.ID, "prod")
	require.NoError(t, store.AttachTemplateInventory(project.ID, template.ID, workspace.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, other.ID, workspace.ID))

	// The default is set after a detach request has read the template: the
	// detach knows nothing of it and must find it in the store.
	require.NoError(t, store.SetTemplateInventory(project.ID, template.ID, workspace.ID))

	err = store.DetachTemplateInventory(project.ID, template.ID, workspace.ID)

	require.ErrorIs(t, err, db.ErrDefaultWorkspaceDetach)
	assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, template.ID))

	t.Run("a template that runs elsewhere by default lets it go", func(t *testing.T) {
		require.NoError(t, store.DetachTemplateInventory(project.ID, other.ID, workspace.ID))
		assert.Empty(t, templateInventoryNames(t, store, project.ID, other.ID))
		assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, template.ID))
	})

	t.Run("a template of another project", func(t *testing.T) {
		foreign, err := store.CreateProject(db.Project{Name: "foreign project"})
		require.NoError(t, err)

		assert.ErrorIs(t, store.DetachTemplateInventory(foreign.ID, template.ID, workspace.ID), db.ErrNotFound)
		assert.Equal(t, []string{"prod"}, templateInventoryNames(t, store, project.ID, template.ID))
	})

	t.Run("a template that is not a workspace one has no default to keep", func(t *testing.T) {
		bash := createTestWorkspaceTemplate(t, store, project.ID, "script")
		require.NoError(t, store.AttachTemplateInventory(project.ID, bash, workspace.ID))
		require.NoError(t, store.SetTemplateInventory(project.ID, bash, workspace.ID))

		require.NoError(t, store.DetachTemplateInventory(project.ID, bash, workspace.ID))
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

	byDefault := createTestWorkspace(t, store, project.ID, "default")
	require.NoError(t, store.AttachTemplateInventory(project.ID, build.ID, byDefault.ID))
	require.NoError(t, store.SetTemplateInventory(project.ID, build.ID, byDefault.ID))
	common := createTestWorkspace(t, store, project.ID, "common")
	require.NoError(t, store.AttachTemplateInventory(project.ID, build.ID, common.ID))
	require.NoError(t, store.AttachTemplateInventory(project.ID, deploy.ID, common.ID))

	keptTemplate := createTestTofuTemplate(t, store, kept.ID, "kept")
	keptWorkspace := createTestWorkspace(t, store, kept.ID, "kept")
	require.NoError(t, store.AttachTemplateInventory(kept.ID, keptTemplate.ID, keptWorkspace.ID))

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
