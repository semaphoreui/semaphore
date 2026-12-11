package sql

import (
	"testing"
	"time"

	"github.com/semaphoreui/semaphore/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// oldIntegration is a project__integration row of the pre-2.21.14 schema,
// which the store of this version cannot write.
type oldIntegration struct {
	name       string
	templateID *int
	workflowID *int
	authMethod string
	secretID   *int
	authHeader string
	searchable bool
}

func seedOldIntegration(t *testing.T, store *SqlDb, projectID int, row oldIntegration) int {
	t.Helper()
	_, err := store.Sql().Exec(store.PrepareQuery(
		"insert into project__integration (project_id, name, template_id, workflow_id, auth_method, auth_secret_id, auth_header, searchable) "+
			"values (?, ?, ?, ?, ?, ?, ?, ?)"),
		projectID, row.name, row.templateID, row.workflowID, row.authMethod, row.secretID, row.authHeader, row.searchable)
	require.NoError(t, err)
	id, err := store.Sql().SelectInt(store.PrepareQuery(
		"select id from project__integration where project_id = ? and name = ?"), projectID, row.name)
	require.NoError(t, err)
	return int(id)
}

func seedOldAlias(t *testing.T, store *SqlDb, projectID int, integrationID *int, alias string) {
	t.Helper()
	_, err := store.Sql().Exec(store.PrepareQuery(
		"insert into project__integration_alias (project_id, integration_id, alias) values (?, ?, ?)"),
		projectID, integrationID, alias)
	require.NoError(t, err)
}

func endpointNamed(t *testing.T, endpoints []db.Endpoint, name string) db.Endpoint {
	t.Helper()
	for _, e := range endpoints {
		if e.Name == name {
			return e
		}
	}
	require.Failf(t, "endpoint not found", "no endpoint named %q", name)
	return db.Endpoint{}
}

func aliasesOf(t *testing.T, store *SqlDb, endpoint db.Endpoint) []string {
	t.Helper()
	aliases, err := store.GetEndpointAliases(endpoint.ProjectID, endpoint.ID)
	require.NoError(t, err)
	res := make([]string, 0, len(aliases))
	for _, a := range aliases {
		res = append(res, a.Alias)
	}
	return res
}

// legacyIntegrations is the pre-redesign fixture: one project exercising every
// rule of the migration, one with a searchable integration but no project
// alias, one with neither.
type legacyIntegrations struct {
	project, searchableOnly, ownOnly db.Project
	key                              db.AccessKey
	template                         db.Template
	searchableToken                  int // searchable, token auth, a matcher, a dead alias of its own
	searchableNone                   int // searchable, auth 'none' (the column default)
	ownAliases                       int // not searchable, hmac auth, two aliases, an extract value
	noAliases                        int // not searchable, no aliases
	workflowHook                     int // not searchable, runs a workflow, one alias
	remoteSearchable                 int // in searchableOnly
	remoteOwn                        int // in ownOnly
	taskID                           int
}

func seedLegacyIntegrations(t *testing.T, store *SqlDb) legacyIntegrations {
	t.Helper()
	f := legacyIntegrations{}
	f.project, f.template = createTestTemplate(t, store)
	var err error
	f.key, err = store.CreateAccessKey(db.AccessKey{Name: "hook secret", Type: db.AccessKeyString, String: "s3cret", ProjectID: &f.project.ID})
	require.NoError(t, err)
	workflowID := createTestWorkflow(t, store, f.project.ID, "wf")

	f.searchableToken = seedOldIntegration(t, store, f.project.ID, oldIntegration{
		name: "searchable token", templateID: &f.template.ID, authMethod: "token", secretID: &f.key.ID, authHeader: "X-Token", searchable: true})
	f.searchableNone = seedOldIntegration(t, store, f.project.ID, oldIntegration{
		name: "searchable none", templateID: &f.template.ID, authMethod: "none", searchable: true})
	f.ownAliases = seedOldIntegration(t, store, f.project.ID, oldIntegration{
		name: "own aliases", templateID: &f.template.ID, authMethod: "hmac", secretID: &f.key.ID, authHeader: "X-Sig"})
	f.noAliases = seedOldIntegration(t, store, f.project.ID, oldIntegration{
		name: "no aliases", templateID: &f.template.ID, authMethod: ""})
	f.workflowHook = seedOldIntegration(t, store, f.project.ID, oldIntegration{
		name: "workflow hook", workflowID: &workflowID, authMethod: ""})

	seedOldAlias(t, store, f.project.ID, nil, "project-one")
	seedOldAlias(t, store, f.project.ID, nil, "project-two")
	seedOldAlias(t, store, f.project.ID, &f.searchableToken, "dead-alias")
	seedOldAlias(t, store, f.project.ID, &f.ownAliases, "own-one")
	seedOldAlias(t, store, f.project.ID, &f.ownAliases, "own-two")
	seedOldAlias(t, store, f.project.ID, &f.workflowHook, "workflow-alias")

	_, err = store.Sql().Exec(store.PrepareQuery(
		"insert into project__integration_matcher (name, integration_id, match_type, `method`, body_data_type, `key`, `value`) values ('m', ?, 'header', 'equals', '', 'X-Event', 'push')"),
		f.searchableToken)
	require.NoError(t, err)
	// Left behind when "Use project alias" was switched off: never checked
	// by the old receiver and not shown by the old UI.
	_, err = store.Sql().Exec(store.PrepareQuery(
		"insert into project__integration_matcher (name, integration_id, match_type, `method`, body_data_type, `key`, `value`) values ('dormant', ?, 'header', 'equals', '', 'X-Event', 'push')"),
		f.ownAliases)
	require.NoError(t, err)
	_, err = store.Sql().Exec(store.PrepareQuery(
		"insert into project__integration_extract_value (name, integration_id, value_source, body_data_type, `key`, `variable`, variable_type) values ('v', ?, 'header', '', 'X-Ref', 'ref', 'environment')"),
		f.ownAliases)
	require.NoError(t, err)
	task, err := store.CreateTask(db.Task{ProjectID: f.project.ID, TemplateID: f.template.ID, IntegrationID: &f.ownAliases, Status: "success"}, 0)
	require.NoError(t, err)
	f.taskID = task.ID

	f.searchableOnly, err = store.CreateProject(db.Project{Name: "searchable only"})
	require.NoError(t, err)
	remoteTemplate := createTestTemplateIn(t, store, f.searchableOnly.ID)
	f.remoteSearchable = seedOldIntegration(t, store, f.searchableOnly.ID, oldIntegration{
		name: "remote searchable", templateID: &remoteTemplate, authMethod: "", searchable: true})

	f.ownOnly, err = store.CreateProject(db.Project{Name: "own only"})
	require.NoError(t, err)
	ownTemplate := createTestTemplateIn(t, store, f.ownOnly.ID)
	f.remoteOwn = seedOldIntegration(t, store, f.ownOnly.ID, oldIntegration{
		name: "remote own", templateID: &ownTemplate, authMethod: ""})

	return f
}

// createTestTemplateIn adds a bash template to an existing project.
func createTestTemplateIn(t *testing.T, store *SqlDb, projectID int) int {
	t.Helper()
	key, err := store.CreateAccessKey(db.AccessKey{Name: "k", Type: db.AccessKeyNone, ProjectID: &projectID})
	require.NoError(t, err)
	repoID, err := store.insert("id",
		"insert into project__repository (project_id, name, git_url, git_branch, ssh_key_id) "+
			"values (?, 'r', 'git@example.com:t/t.git', 'main', ?)", projectID, key.ID)
	require.NoError(t, err)
	template, err := store.CreateTemplate(db.Template{Name: "t", ProjectID: projectID, RepositoryID: repoID, Playbook: "t.yml", App: db.AppBash})
	require.NoError(t, err)
	return template.ID
}

func TestMigration_2_21_14_MovesAliasesAndAuthToEndpointsAndGroups(t *testing.T) {
	before := "2.21.10"
	store := InitConfigCreateTestStoreAt(&before)
	f := seedLegacyIntegrations(t, store)

	require.NoError(t, db.Migrate(store, nil))

	// Project aliases → a Default endpoint without auth, holding exactly them.
	endpoints, err := store.GetEndpoints(f.project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, endpoints, 4, "Default + one per non-searchable integration")
	def := endpointNamed(t, endpoints, "Default")
	assert.Equal(t, db.IntegrationAuth{AuthMethod: db.IntegrationAuthNone, AuthHeader: ""}, def.IntegrationAuth)
	assert.ElementsMatch(t, []string{"project-one", "project-two"}, aliasesOf(t, store, def))

	// A non-searchable integration → its own endpoint with its auth and aliases.
	own := endpointNamed(t, endpoints, "own aliases")
	assert.Equal(t, db.IntegrationAuth{AuthMethod: db.IntegrationAuthHmac, AuthSecretID: &f.key.ID, AuthHeader: "X-Sig"}, own.IntegrationAuth)
	assert.ElementsMatch(t, []string{"own-one", "own-two"}, aliasesOf(t, store, own))
	assert.Empty(t, aliasesOf(t, store, endpointNamed(t, endpoints, "no aliases")))
	assert.Equal(t, []string{"workflow-alias"}, aliasesOf(t, store, endpointNamed(t, endpoints, "workflow hook")))

	// The alias of a searchable integration matched nothing before and is gone.
	_, err = store.GetEndpointByAlias("dead-alias")
	assert.ErrorIs(t, err, db.ErrNotFound)

	// One group per integration, named after it.
	groups, err := store.GetIntegrationGroups(f.project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, groups, 5)
	groupOf := func(integrationID int) db.IntegrationGroup {
		integration, err := store.GetIntegration(f.project.ID, integrationID)
		require.NoError(t, err)
		group, err := store.GetIntegrationGroup(f.project.ID, integration.GroupID)
		require.NoError(t, err)
		assert.Equal(t, integration.Name, group.Name)
		return group
	}

	// Searchable with auth → on Default, overriding with its own auth.
	tokenGroup := groupOf(f.searchableToken)
	assert.Equal(t, def.ID, tokenGroup.EndpointID)
	assert.True(t, tokenGroup.AuthOverride)
	assert.Equal(t, db.IntegrationAuth{AuthMethod: db.IntegrationAuthToken, AuthSecretID: &f.key.ID, AuthHeader: "X-Token"}, tokenGroup.IntegrationAuth)

	// Searchable with 'none' (the column default) → on Default, inheriting.
	noneGroup := groupOf(f.searchableNone)
	assert.Equal(t, def.ID, noneGroup.EndpointID)
	assert.False(t, noneGroup.AuthOverride)
	assert.Equal(t, db.IntegrationAuth{}, noneGroup.IntegrationAuth)

	// Non-searchable → on its own endpoint, inheriting.
	for _, id := range []int{f.ownAliases, f.noAliases, f.workflowHook} {
		group := groupOf(id)
		assert.Equal(t, endpointNamed(t, endpoints, group.Name).ID, group.EndpointID, group.Name)
		assert.False(t, group.AuthOverride, group.Name)
		assert.Equal(t, db.IntegrationAuth{}, group.IntegrationAuth, group.Name)
	}

	// Two groups now run from Default.
	onDefault, err := store.GetIntegrationGroupsByEndpoint(f.project.ID, def.ID)
	require.NoError(t, err)
	assert.Len(t, onDefault, 2)

	// Children, the task link and the targets are untouched.
	matchers, err := store.GetIntegrationMatchers(f.project.ID, db.RetrieveQueryParams{}, f.searchableToken)
	require.NoError(t, err)
	assert.Len(t, matchers, 1)
	// The matchers of an integration with its own aliases were never checked.
	// Every matcher is checked now, so they go: kept, they would start
	// refusing a webhook that has always run. It ran on every request, and a
	// run without matchers never starts, so it gets an Always matcher instead.
	for _, id := range []int{f.ownAliases, f.noAliases, f.workflowHook} {
		own, err := store.GetIntegrationMatchers(f.project.ID, db.RetrieveQueryParams{}, id)
		require.NoError(t, err)
		require.Len(t, own, 1, id)
		assert.Equal(t, db.IntegrationMatchAlways, own[0].MatchType)
		assert.Equal(t, "Any request", own[0].Name)
	}
	// A searchable integration without matchers never ran, and still has none.
	idle, err := store.GetIntegrationMatchers(f.project.ID, db.RetrieveQueryParams{}, f.searchableNone)
	require.NoError(t, err)
	assert.Empty(t, idle)
	values, err := store.GetIntegrationExtractValues(f.project.ID, db.RetrieveQueryParams{}, f.ownAliases)
	require.NoError(t, err)
	assert.Len(t, values, 1)
	task, err := store.GetTask(f.project.ID, f.taskID)
	require.NoError(t, err)
	require.NotNil(t, task.IntegrationID)
	assert.Equal(t, f.ownAliases, *task.IntegrationID)
	workflowHook, err := store.GetIntegration(f.project.ID, f.workflowHook)
	require.NoError(t, err)
	assert.NotNil(t, workflowHook.WorkflowID)
	assert.Nil(t, workflowHook.TemplateID)

	// A project with a searchable integration but no project alias still gets
	// a Default endpoint, with no alias, so the integration keeps a home.
	remoteEndpoints, err := store.GetEndpoints(f.searchableOnly.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, remoteEndpoints, 1)
	assert.Equal(t, "Default", remoteEndpoints[0].Name)
	assert.Empty(t, aliasesOf(t, store, remoteEndpoints[0]))

	// A project with only non-searchable integrations gets no Default endpoint.
	ownEndpoints, err := store.GetEndpoints(f.ownOnly.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, ownEndpoints, 1)
	assert.Equal(t, "remote own", ownEndpoints[0].Name)

	// The old table and the working columns are gone.
	_, err = store.Sql().SelectInt("select count(*) from project__integration_alias")
	assert.Error(t, err, "project__integration_alias must be dropped")
	for _, column := range []string{"auth_method", "auth_secret_id", "auth_header", "searchable"} {
		_, err = store.Sql().SelectInt("select count(" + column + ") from project__integration")
		assert.Error(t, err, column+" must be dropped from project__integration")
	}
	for _, table := range []string{"project__endpoint", "project__integration_group"} {
		_, err = store.Sql().SelectInt("select count(legacy_integration_id) from " + table)
		assert.Error(t, err, "legacy_integration_id must be dropped from "+table)
	}

	// The new store works on the migrated data: a group needs its endpoint,
	// and deleting a group takes its integration along.
	err = store.DeleteEndpoint(f.project.ID, def.ID)
	assertValidationError(t, err, "Endpoint is used by integration groups")
	require.NoError(t, store.DeleteIntegrationGroup(f.project.ID, tokenGroup.ID))
	_, err = store.GetIntegration(f.project.ID, f.searchableToken)
	assert.ErrorIs(t, err, db.ErrNotFound)
	matchers, err = store.GetIntegrationMatchers(f.project.ID, db.RetrieveQueryParams{}, f.searchableToken)
	require.NoError(t, err)
	assert.Empty(t, matchers, "matchers cascade with their integration")
}

// Switched to no auth, the old form kept the key and the header; the
// endpoint made from such an integration carries neither.
func TestMigration_2_21_14_NoAuthEndpointGetsNoLeftoverKey(t *testing.T) {
	before := "2.21.10"
	store := InitConfigCreateTestStoreAt(&before)
	project, template := createTestTemplate(t, store)
	key, err := store.CreateAccessKey(db.AccessKey{Name: "old token", Type: db.AccessKeyString, String: "s3cret", ProjectID: &project.ID})
	require.NoError(t, err)
	for _, method := range []string{"", "none"} {
		seedOldIntegration(t, store, project.ID, oldIntegration{
			name: "switched " + method, templateID: &template.ID, authMethod: method, secretID: &key.ID, authHeader: "X-Token"})
	}

	require.NoError(t, db.Migrate(store, nil))

	endpoints, err := store.GetEndpoints(project.ID, db.RetrieveQueryParams{})
	require.NoError(t, err)
	require.Len(t, endpoints, 2)
	for _, e := range endpoints {
		assert.Equal(t, db.IntegrationAuth{}, e.IntegrationAuth, e.Name)
	}
}

func TestMigration_2_21_14_Rollback(t *testing.T) {
	before := "2.21.10"
	store := InitConfigCreateTestStoreAt(&before)
	f := seedLegacyIntegrations(t, store)
	require.NoError(t, db.Migrate(store, nil))

	require.NoError(t, db.Rollback(store, "2.21.10"))

	type oldRow struct {
		ID           int    `db:"id"`
		AuthMethod   string `db:"auth_method"`
		AuthSecretID *int   `db:"auth_secret_id"`
		AuthHeader   string `db:"auth_header"`
		Searchable   bool   `db:"searchable"`
	}
	var rows []oldRow
	_, err := store.Sql().Select(&rows, store.PrepareQuery(
		"select id, auth_method, auth_secret_id, auth_header, searchable from project__integration where project_id = ? order by id"), f.project.ID)
	require.NoError(t, err)
	byID := map[int]oldRow{}
	for _, r := range rows {
		byID[r.ID] = r
	}
	require.Len(t, byID, 5)

	// Two integrations shared the Default endpoint: both are searchable again,
	// each with the auth its group checked.
	assert.Equal(t, oldRow{ID: f.searchableToken, AuthMethod: "token", AuthSecretID: &f.key.ID, AuthHeader: "X-Token", Searchable: true}, byID[f.searchableToken])
	assert.Equal(t, oldRow{ID: f.searchableNone, AuthMethod: "", AuthHeader: "", Searchable: true}, byID[f.searchableNone])
	// An endpoint with one integration gives it back its own auth and aliases.
	assert.Equal(t, oldRow{ID: f.ownAliases, AuthMethod: "hmac", AuthSecretID: &f.key.ID, AuthHeader: "X-Sig", Searchable: false}, byID[f.ownAliases])
	assert.Equal(t, oldRow{ID: f.noAliases, AuthMethod: "", Searchable: false}, byID[f.noAliases])
	assert.Equal(t, oldRow{ID: f.workflowHook, AuthMethod: "", Searchable: false}, byID[f.workflowHook])

	type oldAlias struct {
		Alias         string `db:"alias"`
		IntegrationID *int   `db:"integration_id"`
	}
	var aliases []oldAlias
	_, err = store.Sql().Select(&aliases, store.PrepareQuery(
		"select alias, integration_id from project__integration_alias where project_id = ? order by alias"), f.project.ID)
	require.NoError(t, err)
	assert.Equal(t, []oldAlias{
		{"own-one", &f.ownAliases},
		{"own-two", &f.ownAliases},
		{"project-one", nil},
		{"project-two", nil},
		{"workflow-alias", &f.workflowHook},
	}, aliases, "the dead alias of the searchable integration is not recoverable")

	for _, table := range []string{"project__endpoint", "project__endpoint_alias", "project__integration_group"} {
		_, err = store.Sql().SelectInt("select count(*) from " + table)
		assert.Error(t, err, table+" must be dropped")
	}
	_, err = store.Sql().SelectInt("select count(group_id) from project__integration")
	assert.Error(t, err, "group_id must be dropped from project__integration")

	// The previous receiver does not know Always.
	always, err := store.Sql().SelectInt("select count(*) from project__integration_matcher where match_type = 'always'")
	require.NoError(t, err)
	assert.Zero(t, always)

	// The rolled-back schema accepts the migration again.
	require.NoError(t, db.Migrate(store, nil))
	def, err := store.GetEndpointByAlias("project-one")
	require.NoError(t, err)
	assert.Equal(t, "Default", def.Name)
	own, err := store.GetIntegrationMatchers(f.project.ID, db.RetrieveQueryParams{}, f.ownAliases)
	require.NoError(t, err)
	require.Len(t, own, 1, "one Always matcher again, not two")
	assert.Equal(t, db.IntegrationMatchAlways, own[0].MatchType)
}

// The call history refers to project__integration, which SQLite rebuilds in
// this migration: a call must keep its integration through the upgrade and
// the rollback, and lose it only when the integration itself is deleted.
func TestMigration_2_21_14_KeepsIntegrationCallHistory(t *testing.T) {
	before := "2.21.10"
	store := InitConfigCreateTestStoreAt(&before)
	f := seedLegacyIntegrations(t, store)

	require.NoError(t, store.CreateIntegrationCall(db.IntegrationCall{
		ProjectID: f.project.ID, IntegrationID: &f.ownAliases, IntegrationName: "own aliases",
		Alias: "own-one", Created: time.Now(), SourceIP: "203.0.113.9", Method: "POST",
		Outcome: db.IntegrationCallOK,
	}))

	recorded := func() db.IntegrationCall {
		calls, err := store.GetIntegrationCalls(f.project.ID, db.RetrieveQueryParams{}, "", nil, false)
		require.NoError(t, err)
		require.Len(t, calls, 1)
		return calls[0]
	}

	require.NoError(t, db.Migrate(store, nil))
	require.NotNil(t, recorded().IntegrationID)
	assert.Equal(t, f.ownAliases, *recorded().IntegrationID)

	require.NoError(t, db.Rollback(store, "2.21.10"))
	require.NotNil(t, recorded().IntegrationID)
	assert.Equal(t, f.ownAliases, *recorded().IntegrationID)

	require.NoError(t, db.Migrate(store, nil))
	require.NoError(t, store.DeleteIntegration(f.project.ID, f.ownAliases))
	assert.Nil(t, recorded().IntegrationID, "the foreign key follows the rebuilt table")
	assert.Equal(t, "own aliases", recorded().IntegrationName)
}

// currentHooks builds endpoints, groups and integrations on the current
// schema, the way a project looks some time after the upgrade.
type currentHooks struct {
	t        *testing.T
	store    *SqlDb
	project  db.Project
	template db.Template
}

func newCurrentHooks(t *testing.T, store *SqlDb) currentHooks {
	t.Helper()
	project, template := createTestTemplate(t, store)
	return currentHooks{t: t, store: store, project: project, template: template}
}

// endpoint creates an endpoint with the given aliases.
func (h currentHooks) endpoint(name string, aliases ...string) db.Endpoint {
	h.t.Helper()
	endpoint, err := h.store.CreateEndpoint(db.Endpoint{Name: name, ProjectID: h.project.ID})
	require.NoError(h.t, err)
	for _, alias := range aliases {
		_, err = h.store.CreateEndpointAlias(db.EndpointAlias{ProjectID: h.project.ID, EndpointID: endpoint.ID, Alias: alias})
		require.NoError(h.t, err)
	}
	return endpoint
}

// integration creates an integration in a group of its own on the endpoint,
// with one matcher on X-Event, or an Always matcher when event is empty.
func (h currentHooks) integration(endpoint db.Endpoint, name string, event string) int {
	h.t.Helper()
	id := h.idle(endpoint, name)
	matcher := db.IntegrationMatcher{Name: "always", IntegrationID: id, MatchType: db.IntegrationMatchAlways}
	if event != "" {
		matcher = db.IntegrationMatcher{
			Name: "event", IntegrationID: id, MatchType: db.IntegrationMatchHeader,
			Method: db.IntegrationMatchMethodEquals, Key: "X-Event", Value: event,
		}
	}
	_, err := h.store.CreateIntegrationMatcher(h.project.ID, matcher)
	require.NoError(h.t, err)
	return id
}

// idle creates an integration without matchers, which never starts, in a
// group of its own on the endpoint.
func (h currentHooks) idle(endpoint db.Endpoint, name string) int {
	h.t.Helper()
	group, err := h.store.CreateIntegrationGroup(db.IntegrationGroup{Name: name, ProjectID: h.project.ID, EndpointID: endpoint.ID})
	require.NoError(h.t, err)
	integration, err := h.store.CreateIntegration(db.Integration{Name: name, ProjectID: h.project.ID, GroupID: group.ID, TemplateID: &h.template.ID})
	require.NoError(h.t, err)
	return integration.ID
}

// matchTypes lists the match types of an integration's matchers after the
// rollback, read from the table as the old schema has it.
func matchTypes(t *testing.T, store *SqlDb, integrationID int) []string {
	t.Helper()
	var types []string
	_, err := store.Sql().Select(&types, store.PrepareQuery(
		"select match_type from project__integration_matcher where integration_id = ? order by id"), integrationID)
	require.NoError(t, err)
	return types
}

// rolledBack is how the pre-2.21.14 receiver sees a project: which
// integrations the project aliases reach (searchable, matchers apply) and
// which alias belongs to which integration (nil: a project alias).
type rolledBack struct {
	searchable map[int]bool
	aliases    map[string]*int
}

func readRolledBack(t *testing.T, store *SqlDb, projectID int) rolledBack {
	t.Helper()
	res := rolledBack{searchable: map[int]bool{}, aliases: map[string]*int{}}

	var integrations []struct {
		ID         int  `db:"id"`
		Searchable bool `db:"searchable"`
	}
	_, err := store.Sql().Select(&integrations, store.PrepareQuery(
		"select id, searchable from project__integration where project_id = ?"), projectID)
	require.NoError(t, err)
	for _, i := range integrations {
		res.searchable[i.ID] = i.Searchable
	}

	var aliases []struct {
		Alias         string `db:"alias"`
		IntegrationID *int   `db:"integration_id"`
	}
	_, err = store.Sql().Select(&aliases, store.PrepareQuery(
		"select alias, integration_id from project__integration_alias where project_id = ?"), projectID)
	require.NoError(t, err)
	for _, a := range aliases {
		res.aliases[a.Alias] = a.IntegrationID
	}

	return res
}

// The pre-2.21.14 receiver applies matchers only to a searchable integration
// reached through a project alias; an integration's own alias runs it whatever
// its matchers say. An endpoint whose only integration has matchers must
// therefore come back as a project alias and a searchable integration, or the
// downgrade would start jobs the matchers reject.
func TestMigration_2_21_14_RollbackKeepsMatchersInForce(t *testing.T) {
	store := InitConfigCreateTestStore()
	h := newCurrentHooks(t, store)
	filtered := h.integration(h.endpoint("filtered", "filtered-url"), "pushes only", "push")
	plain := h.integration(h.endpoint("plain", "plain-url"), "every call", "")

	require.NoError(t, db.Rollback(store, "2.21.10"))

	old := readRolledBack(t, store, h.project.ID)
	assert.True(t, old.searchable[filtered], "the old receiver checks matchers of searchable integrations only")
	require.Contains(t, old.aliases, "filtered-url")
	assert.Nil(t, old.aliases["filtered-url"], "the old receiver checks matchers behind a project alias only")

	// Without matchers the integration's own alias is exactly what it was.
	assert.False(t, old.searchable[plain])
	require.Contains(t, old.aliases, "plain-url")
	require.NotNil(t, old.aliases["plain-url"])
	assert.Equal(t, plain, *old.aliases["plain-url"])
}

// An endpoint nothing can reach must not turn its integrations searchable:
// the project aliases of another endpoint would start them.
func TestMigration_2_21_14_RollbackKeepsUnreachableIntegrationsUnreachable(t *testing.T) {
	store := InitConfigCreateTestStore()
	h := newCurrentHooks(t, store)
	shared := h.endpoint("shared", "shared-url")
	one := h.integration(shared, "one", "push")
	two := h.integration(shared, "two", "tag")
	noURL := h.endpoint("no url")
	hiddenOne := h.integration(noURL, "hidden one", "push")
	hiddenTwo := h.integration(noURL, "hidden two", "")

	require.NoError(t, db.Rollback(store, "2.21.10"))

	old := readRolledBack(t, store, h.project.ID)
	assert.True(t, old.searchable[one])
	assert.True(t, old.searchable[two])
	assert.False(t, old.searchable[hiddenOne], "shared-url must not start an integration it never reached")
	assert.False(t, old.searchable[hiddenTwo], "shared-url must not start an integration it never reached")
	assert.Equal(t, map[string]*int{"shared-url": nil}, old.aliases)
}

// An endpoint without integrations starts nothing. Alone in its project it
// comes back as a project alias, which starts nothing either as long as no
// integration is searchable.
func TestMigration_2_21_14_RollbackOfAnEmptyEndpoint(t *testing.T) {
	store := InitConfigCreateTestStore()
	h := newCurrentHooks(t, store)
	h.endpoint("empty", "empty-url")
	own := h.integration(h.endpoint("own", "own-url"), "own", "")

	require.NoError(t, db.Rollback(store, "2.21.10"))

	old := readRolledBack(t, store, h.project.ID)
	assert.Equal(t, map[int]bool{own: false}, old.searchable)
	require.Contains(t, old.aliases, "empty-url")
	assert.Nil(t, old.aliases["empty-url"])
}

// A run without matchers never starts. Its endpoint's URLs start nothing, so
// they must not become the integration's own alias, which the old receiver
// runs whatever the matchers say: they come back as project aliases, and the
// integration is neither searchable nor reached by an alias of its own.
func TestMigration_2_21_14_RollbackKeepsARunWithoutMatchersIdle(t *testing.T) {
	store := InitConfigCreateTestStore()
	h := newCurrentHooks(t, store)
	idle := h.idle(h.endpoint("idle", "idle-url"), "never")

	require.NoError(t, db.Rollback(store, "2.21.10"))

	old := readRolledBack(t, store, h.project.ID)
	assert.False(t, old.searchable[idle])
	assert.Equal(t, map[string]*int{"idle-url": nil}, old.aliases)
}

// On an endpoint with one idle run and one that starts on every request, the
// URL goes to the active run, as its own alias; the idle run stays out of reach.
func TestMigration_2_21_14_RollbackGivesTheAliasToTheOnlyActiveRun(t *testing.T) {
	store := InitConfigCreateTestStore()
	h := newCurrentHooks(t, store)
	endpoint := h.endpoint("hooks", "hooks-url")
	idle := h.idle(endpoint, "never")
	always := h.integration(endpoint, "always", "")

	require.NoError(t, db.Rollback(store, "2.21.10"))

	old := readRolledBack(t, store, h.project.ID)
	assert.False(t, old.searchable[idle])
	assert.False(t, old.searchable[always])
	require.Contains(t, old.aliases, "hooks-url")
	require.NotNil(t, old.aliases["hooks-url"])
	assert.Equal(t, always, *old.aliases["hooks-url"])
	assert.Empty(t, matchTypes(t, store, always), "Always goes: behind its own alias the old receiver runs it anyway")
}

// Always next to a real matcher does not lift it: the endpoint needs the
// project aliases, the real matcher stays, and Always goes.
func TestMigration_2_21_14_RollbackKeepsTheFilterNextToAlways(t *testing.T) {
	store := InitConfigCreateTestStore()
	h := newCurrentHooks(t, store)
	filtered := h.integration(h.endpoint("filtered", "filtered-url"), "pushes only", "push")
	_, err := store.CreateIntegrationMatcher(h.project.ID, db.IntegrationMatcher{Name: "always", IntegrationID: filtered, MatchType: db.IntegrationMatchAlways})
	require.NoError(t, err)

	require.NoError(t, db.Rollback(store, "2.21.10"))

	old := readRolledBack(t, store, h.project.ID)
	assert.True(t, old.searchable[filtered])
	assert.Equal(t, map[string]*int{"filtered-url": nil}, old.aliases)
	assert.Equal(t, []string{"header"}, matchTypes(t, store, filtered))
}

// The old schema has one set of project aliases per project, and every one of
// them reaches every searchable integration. A layout that needs more than
// that cannot be rolled back without a URL starting jobs it never started, so
// the rollback refuses it and changes nothing.
func TestMigration_2_21_14_RollbackRefusesWhatWouldWidenAnAlias(t *testing.T) {
	tests := []struct {
		name  string
		seed  func(h currentHooks)
		names []string
	}{
		{
			name: "an empty endpoint next to an endpoint shared by several integrations",
			seed: func(h currentHooks) {
				shared := h.endpoint("shared", "shared-url")
				h.integration(shared, "one", "push")
				h.integration(shared, "two", "tag")
				h.endpoint("empty", "empty-url")
			},
			names: []string{"empty"},
		},
		{
			name: "an endpoint whose only run has no matchers next to an endpoint shared by several integrations",
			seed: func(h currentHooks) {
				shared := h.endpoint("shared", "shared-url")
				h.integration(shared, "one", "push")
				h.integration(shared, "two", "tag")
				h.idle(h.endpoint("idle", "idle-url"), "never")
			},
			names: []string{"idle"},
		},
		{
			name: "two endpoints that need the project aliases",
			seed: func(h currentHooks) {
				first := h.endpoint("first", "first-url")
				h.integration(first, "one", "push")
				h.integration(first, "two", "tag")
				h.integration(h.endpoint("second", "second-url"), "three", "push")
			},
			names: []string{"first", "second"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := InitConfigCreateTestStore()
			h := newCurrentHooks(t, store)
			tt.seed(h)
			integrations, err := store.GetIntegrations(h.project.ID, db.RetrieveQueryParams{}, false)
			require.NoError(t, err)

			err = db.Rollback(store, "2.21.10")

			require.Error(t, err)
			for _, name := range tt.names {
				assert.ErrorContains(t, err, name, "the error names the endpoint to fix")
			}
			assert.NotContains(t, err.Error(), "-url", "an alias is a bearer secret and stays out of the error")

			// Nothing moved: the schema and the data are the current ones.
			applied, err := store.IsMigrationApplied(db.Migration{Version: "2.21.14"})
			require.NoError(t, err)
			assert.True(t, applied)
			after, err := store.GetIntegrations(h.project.ID, db.RetrieveQueryParams{}, false)
			require.NoError(t, err)
			assert.Equal(t, integrations, after)
			endpoints, err := store.GetEndpoints(h.project.ID, db.RetrieveQueryParams{})
			require.NoError(t, err)
			for _, endpoint := range endpoints {
				assert.NotEmpty(t, aliasesOf(t, store, endpoint), endpoint.Name)
			}
		})
	}
}

// A refused rollback stops the whole undo: the migrations below the refused
// one stay applied, or the database would be left between two versions.
func TestRollback_StopsAtAMigrationThatWasNotRolledBack(t *testing.T) {
	store := InitConfigCreateTestStore()
	h := newCurrentHooks(t, store)
	h.integration(h.endpoint("first", "first-url"), "one", "push")
	h.integration(h.endpoint("second", "second-url"), "two", "push")

	err := db.Rollback(store, "2.21.9")

	require.Error(t, err)
	for _, version := range []string{"2.21.14", "2.21.10"} {
		applied, err := store.IsMigrationApplied(db.Migration{Version: version})
		require.NoError(t, err)
		assert.True(t, applied, version)
	}
}
