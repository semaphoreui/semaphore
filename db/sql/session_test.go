package sql

import (
	"testing"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPITokens_PrefixLookupAndExactDelete(t *testing.T) {
	store := InitConfigCreateTestStore()
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "alice", Name: "alice", Email: "alice@example.com"}})
	require.NoError(t, err)
	for _, id := range []string{"abcdefgh1111", "abcdefgh2222", "zzzzzzzz3333"} {
		_, err = store.CreateAPIToken(db.APITokenTypeAPI, db.APIToken{ID: id, UserID: user.ID, Name: id})
		require.NoError(t, err)
	}

	matched, err := store.GetAPITokensByPrefix(user.ID, "abcdefgh", db.APITokenTypeAPI)
	require.NoError(t, err)
	var ids []string
	for _, token := range matched {
		ids = append(ids, token.ID)
	}
	assert.ElementsMatch(t, []string{"abcdefgh1111", "abcdefgh2222"}, ids)

	_, err = store.GetAPITokensByPrefix(user.ID, "short", db.APITokenTypeAPI)
	assert.Error(t, err, "a prefix shorter than 8 characters is refused")

	require.NoError(t, store.DeleteAPIToken(user.ID, "abcdefgh1111"))
	assert.ErrorIs(t, store.DeleteAPIToken(user.ID, "abcdefgh1111"), db.ErrNotFound, "a token deleted earlier is not reported again")
	assert.ErrorIs(t, store.DeleteAPIToken(user.ID, "abcdefgh"), db.ErrNotFound, "delete takes an exact ID, not a prefix")
}

func TestAPITokens_TypesAreSeparate(t *testing.T) {
	store := InitConfigCreateTestStore()
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "alice", Name: "alice", Email: "alice@example.com"}})
	require.NoError(t, err)
	_, err = store.CreateAPIToken(db.APITokenTypeAPI, db.APIToken{ID: "abcdefgh1111", UserID: user.ID, Name: "rest"})
	require.NoError(t, err)
	created, err := store.CreateAPIToken(db.APITokenTypeMCP, db.APIToken{ID: "abcdefgh2222", UserID: user.ID, Name: "agent", Type: db.APITokenTypeAPI})
	require.NoError(t, err)
	assert.Equal(t, db.APITokenTypeMCP, created.Type, "the type argument wins over token.Type")

	got, err := store.GetAPIToken("abcdefgh2222")
	require.NoError(t, err)
	assert.Equal(t, db.APITokenTypeMCP, got.Type, "a lookup by value finds a token of any type and says which")
	got, err = store.GetAPIToken("abcdefgh1111")
	require.NoError(t, err)
	assert.Equal(t, db.APITokenTypeAPI, got.Type)

	listed, err := store.GetAPITokens(user.ID, db.APITokenTypeAPI)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, "abcdefgh1111", listed[0].ID)

	matched, err := store.GetAPITokensByPrefix(user.ID, "abcdefgh", db.APITokenTypeMCP)
	require.NoError(t, err)
	require.Len(t, matched, 1)
	assert.Equal(t, "abcdefgh2222", matched[0].ID)
}

func TestAPITokens_AnyTypeSeesEveryType(t *testing.T) {
	store := InitConfigCreateTestStore()
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "alice", Name: "alice", Email: "alice@example.com"}})
	require.NoError(t, err)
	bob, err := store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "bob", Name: "bob", Email: "bob@example.com"}})
	require.NoError(t, err)
	_, err = store.CreateAPIToken(db.APITokenTypeAPI, db.APIToken{ID: "abcdefgh1111", UserID: user.ID, Name: "rest"})
	require.NoError(t, err)
	_, err = store.CreateAPIToken(db.APITokenTypeMCP, db.APIToken{ID: "abcdefgh2222", UserID: user.ID, Name: "agent"})
	require.NoError(t, err)
	_, err = store.CreateAPIToken(db.APITokenTypeAPI, db.APIToken{ID: "zzzzzzzz3333", UserID: user.ID, Name: "other"})
	require.NoError(t, err)
	_, err = store.CreateAPIToken(db.APITokenTypeMCP, db.APIToken{ID: "abcdefgh4444", UserID: bob.ID, Name: "bob"})
	require.NoError(t, err)

	ids := func(tokens []db.APIToken) (out []string) {
		for _, token := range tokens {
			out = append(out, token.ID+" "+string(token.Type))
		}
		return
	}

	listed, err := store.GetAPITokens(user.ID, db.APITokenTypeAny)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"abcdefgh1111 api", "abcdefgh2222 mcp", "zzzzzzzz3333 api"}, ids(listed), "every type of the user, each with its type")

	matched, err := store.GetAPITokensByPrefix(user.ID, "abcdefgh", db.APITokenTypeAny)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"abcdefgh1111 api", "abcdefgh2222 mcp"}, ids(matched), "the user's own, of every type")
}

func TestAPITokens_CreateRefusesAnUnknownType(t *testing.T) {
	store := InitConfigCreateTestStore()
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "alice", Name: "alice", Email: "alice@example.com"}})
	require.NoError(t, err)

	for _, tokenType := range []db.APITokenType{db.APITokenTypeAny, "ssh"} {
		_, err = store.CreateAPIToken(tokenType, db.APIToken{ID: "abcdefgh1111", UserID: user.ID, Name: "x"})
		assert.ErrorContains(t, err, "invalid token type", "%q", string(tokenType))
	}
	listed, err := store.GetAPITokens(user.ID, db.APITokenTypeAny)
	require.NoError(t, err)
	assert.Empty(t, listed)
}

// The audit records a delete only when the store confirms it removed a row.
func TestAuditedDeletes_ReportMissingRow(t *testing.T) {
	store := InitConfigCreateTestStore()
	user, err := store.CreateUser(db.UserWithPwd{Pwd: "verystrongpassword1", User: db.User{Username: "bob", Name: "bob", Email: "bob@example.com"}})
	require.NoError(t, err)
	projectID, repositoryID := newTemplateTestProject(t, store)
	template, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "t", Playbook: "p.yml"})
	require.NoError(t, err)

	manager, err := store.GetSharedRoleBySlug("manager")
	require.NoError(t, err)
	err = store.CreateProjectUser(projectID, user.ID, []int{manager.ID})
	require.NoError(t, err)
	ops, err := store.CreateRole(db.Role{Slug: "ops", Name: "ops", ProjectID: &projectID})
	require.NoError(t, err)
	perm, err := store.CreateTemplateRole(db.TemplateRolePerm{ProjectID: projectID, TemplateID: template.ID, RoleID: ops.ID, Permissions: db.CanRunProjectTasks})
	require.NoError(t, err)
	totp, err := store.AddTotpVerification(user.ID, "otpauth://totp/x", "")
	require.NoError(t, err)
	_, err = store.CreateExternalIdentity(db.UserExternalIdentity{UserID: user.ID, Type: db.IdentityTypeOidc, Provider: "corp", ExternalUID: "sub-1"})
	require.NoError(t, err)
	inventory, err := store.CreateInventory(db.Inventory{ProjectID: projectID, Name: "i", Type: db.InventoryStatic})
	require.NoError(t, err)
	env, err := store.CreateEnvironment(db.Environment{ProjectID: projectID, Name: "e", JSON: "{}"})
	require.NoError(t, err)
	other, err := store.CreateProject(db.Project{Name: "other"})
	require.NoError(t, err)

	deletes := map[string]func() error{
		"project user":  func() error { return store.DeleteProjectUser(projectID, user.ID) },
		"template role": func() error { return store.DeleteTemplateRole(projectID, template.ID, perm.ID) },
		"totp":          func() error { return store.DeleteTotpVerification(user.ID, totp.ID) },
		"identity":      func() error { return store.DeleteExternalIdentity(user.ID, db.IdentityTypeOidc, "corp") },
		"inventory":     func() error { return store.DeleteInventory(projectID, inventory.ID) },
		"environment":   func() error { return store.DeleteEnvironment(projectID, env.ID) },
		"project":       func() error { return store.DeleteProject(other.ID) },
	}
	for name, del := range deletes {
		t.Run(name, func(t *testing.T) {
			require.NoError(t, del())
			assert.ErrorIs(t, del(), db.ErrNotFound)
		})
	}

	t.Run("template", func(t *testing.T) {
		require.NoError(t, store.DeleteTemplate(projectID, template.ID))
		assert.ErrorIs(t, store.DeleteTemplate(projectID, template.ID), db.ErrNotFound)
	})

	t.Run("option stays idempotent", func(t *testing.T) {
		require.NoError(t, store.SetOption("audit_test", "1"))
		require.NoError(t, store.DeleteOption("audit_test"))
		assert.NoError(t, store.DeleteOption("audit_test"))
	})
}

func TestAuditedDeletes_MissingTaskParamsIsNotAFailure(t *testing.T) {
	store := InitConfigCreateTestStore()
	projectID, repositoryID := newTemplateTestProject(t, store)
	template, err := store.CreateTemplate(db.Template{ProjectID: projectID, RepositoryID: repositoryID, Name: "t", Playbook: "p.yml"})
	require.NoError(t, err)

	schedule, err := store.CreateSchedule(db.Schedule{ProjectID: projectID, TemplateID: &template.ID, Name: "s", CronFormat: "* * * * *", Active: true, Type: db.ScheduleTypeCron, TaskParams: &db.TaskParams{}})
	require.NoError(t, err)
	_, group := createTestIntegrationGroup(t, store, projectID)
	integration, err := store.CreateIntegration(db.Integration{ProjectID: projectID, GroupID: group.ID, TemplateID: &template.ID, Name: "i", TaskParams: &db.TaskParams{}})
	require.NoError(t, err)

	tests := []struct {
		name         string
		taskParamsID *int
		del          func() error
	}{
		{"schedule", schedule.TaskParamsID, func() error { return store.DeleteSchedule(projectID, schedule.ID) }},
		{"integration", integration.TaskParamsID, func() error { return store.DeleteIntegration(projectID, integration.ID) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.NotNil(t, tt.taskParamsID)
			_, err := store.exec("PRAGMA foreign_keys = OFF")
			require.NoError(t, err)
			require.NoError(t, store.deleteObject(projectID, db.TaskParamsProps, *tt.taskParamsID))
			_, err = store.exec("PRAGMA foreign_keys = ON")
			require.NoError(t, err)
			require.NoError(t, tt.del())
			assert.ErrorIs(t, tt.del(), db.ErrNotFound)
		})
	}
}
