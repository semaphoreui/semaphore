package main

import (
	"strconv"
	"strings"

	"github.com/snikch/goodman/hooks"
	trans "github.com/snikch/goodman/transaction"
)

const (
	adminToken   = "h4a_i4qslpnxyyref71rk5nqbwxccrs7enwvggx0vfs="
	expiredToken = "kwofd61g93-yuqvex8efmhjkgnbxlo8mp1tin6spyhu="
)

var skipTests = []string{
	// TODO - dredd seems not to like the text response from this endpoint
	"/api/ping > PING test > 200 > text/plain; charset=utf-8",
	"/api/ws > Websocket handler > 200 > application/json",
	"authentication > /api/auth/login > Performs Login > 204 > application/json",
	"authentication > /api/auth/logout > Destroys current session > 204 > application/json",
	"runner > /api/project/{project_id}/runners > Add project runner > 201 > application/json",
	// A call is only ever recorded by a real webhook request; there is no API to create
	// one to fetch. Covered by TestGetIntegrationCall in api/projects.
	"integration > /api/project/{project_id}/integrations/calls/{call_id} > Get one integration call with its request body > 200 > application/json",
	// The stand has no hosts, so a single host cannot be read or decommissioned.
	"project > /api/project/{project_id}/hosts/{host_id} > Get a host of the project (PRO) > 200 > application/json",
	"/api/hosts/{host_id} > Get a host (PRO) > 200 > application/json",
	"/api/hosts/{host_id}/decommission > Decommission the host (PRO) > 204 > application/json",
	// Only a source of the Pro module has a check, and it needs its outside system.
	"inventory > /api/project/{project_id}/inventory/{inventory_id}/sources/check > Checks the settings of a source against its outside system, saves nothing > 200 > application/json",
}

// Dredd expects that you have already set up the database and run all migrations before it begins.
// It will NOT initialize the database, only insert its test data.
// It does this in a way which ignores errors, which is fine on the ci, but might be an issue locally
// so look at the logs carefully if these tests fail and if in doubt re-init the db
// These hooks do NOT clean up after themselves and they produce a lot of database writes,
// so don't run this in production
func main() {

	h := hooks.NewHooks()
	server := hooks.NewServer(hooks.NewHooksRunner(h))

	//Get database connection info and create an admin who's token is used to execute the tests
	h.BeforeAll(func(t []*trans.Transaction) {
		loadConfig()
		addTestRunnerUser()
	})

	for _, v := range skipTests {
		h.Before(v, skipTest)
	}

	h.BeforeEach(func(t *trans.Transaction) {
		if strings.HasPrefix(t.Name, "user") {
			addCapabilities([]string{"user"})
		} else if strings.HasPrefix(t.Name, "project") || strings.HasPrefix(t.Name, "projects") {
			addCapabilities([]string{"project"})
		}
	})

	h.Before("user > /api/user/tokens/{token_id} > Revokes tokens by prefix > 204 > application/json", func(transaction *trans.Transaction) {
		dbConnect()
		defer store.Close()
		addToken(expiredToken, testRunnerUser.ID)
	})

	h.After("user > /api/user/tokens/{token_id} > Revokes tokens by prefix > 204 > application/json", func(transaction *trans.Transaction) {
		dbConnect()
		defer store.Close()
		//tokens are expired and not deleted so we need to clean up
		_ = store.DeleteAPIToken(testRunnerUser.ID, expiredToken)
	})

	// This one seems to need some manual value setting in the body
	h.Before("user > /api/users/{user_id}/password > Updates user password > 204 > application/json", func(transaction *trans.Transaction) {
		transaction.Request.Body = "{\"password\":\"staub\"}"
	})

	// delete the auto generated association and insert the user id into the query
	h.Before("project > /api/project/{project_id}/users > Link user to project > 204 > application/json", func(transaction *trans.Transaction) {
		dbConnect()
		defer store.Close()
		deleteUserProjectRelation(userProject.ID, userPathTestUser.ID)
		transaction.Request.Body = "{ \"user_id\": " + strconv.Itoa(userPathTestUser.ID) + ",\"role\": \"owner\"}"
	})

	h.Before("project > /api/project/{project_id}/users/{user_id} > Update user roles > 204 > application/json", func(transaction *trans.Transaction) {
		transaction.Request.Body = "{\"roles\":[\"manager\",\"task_runner\"]}"
	})

	h.Before("project > /api/project/{project_id}/invites > Get invitations for project > 200 > application/json", capabilityWrapper("invite"))
	h.Before("project > /api/project/{project_id}/invites > Create project invitation > 201 > application/json", capabilityWrapper("invite"))
	h.Before("project > /api/project/{project_id}/invites/{invite_id} > Get specific project invitation > 200 > application/json", capabilityWrapper("invite"))
	h.Before("project > /api/project/{project_id}/invites/{invite_id} > Update project invitation status > 204 > application/json", capabilityWrapper("invite"))
	h.Before("project > /api/project/{project_id}/invites/{invite_id} > Delete project invitation > 204 > application/json", capabilityWrapper("invite"))

	h.Before("integration > /api/project/{project_id}/endpoints > get all endpoints > 200 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/endpoints/{endpoint_id} > Get Endpoint > 200 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/endpoints/{endpoint_id} > Update Endpoint > 204 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/endpoints/{endpoint_id} > Remove endpoint > 204 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/endpoints/{endpoint_id}/refs > Get integration groups using the endpoint > 200 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/endpoints/{endpoint_id}/aliases > Get all aliases of the endpoint > 200 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/endpoints/{endpoint_id}/aliases > Create a new alias for the endpoint > 200 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/endpoints/{endpoint_id}/aliases/{alias_id} > Remove endpoint alias > 204 > application/json", capabilityWrapper("endpoint_alias"))

	h.Before("integration > /api/project/{project_id}/integration_groups > get all integration groups > 200 > application/json", capabilityWrapper("integration_group"))
	h.Before("integration > /api/project/{project_id}/integration_groups > create a new integration group > 201 > application/json", capabilityWrapper("endpoint"))
	h.Before("integration > /api/project/{project_id}/integration_groups/{group_id} > Get Integration Group > 200 > application/json", capabilityWrapper("integration_group"))
	h.Before("integration > /api/project/{project_id}/integration_groups/{group_id} > Update Integration Group > 204 > application/json", capabilityWrapper("integration_group"))
	h.Before("integration > /api/project/{project_id}/integration_groups/{group_id} > Remove integration group with its integrations > 204 > application/json", capabilityWrapper("integration_group"))
	h.Before("integration > /api/project/{project_id}/integration_groups/{group_id}/refs > Get integrations of the group > 200 > application/json", capabilityWrapper("integration_group"))
	h.Before("integration > /api/project/{project_id}/integration_groups/{group_id}/integrations > Get integrations of the group in full > 200 > application/json", capabilityWrapper("integration_group"))

	h.Before("integration > /api/project/{project_id}/integrations > get all integrations > 200 > application/json", capabilityWrapper("integration"))
	h.Before("integration > /api/project/{project_id}/integrations > create a new integration > 201 > application/json", capabilityWrapper("integration"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id} > Get Integration > 200 > application/json", capabilityWrapper("integration"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id} > Update Integration > 204 > application/json", capabilityWrapper("integration"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id} > Remove integration > 204 > application/json", capabilityWrapper("integration"))

	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/values > Get Integration Extracted Values linked to integration extractor > 200 > application/json", capabilityWrapper("integrationextractvalue"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/values > Add Integration Extracted Value > 204 > application/json", capabilityWrapper("integrationextractvalue"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/values/{extractvalue_id} > Removes integration extract value > 204 > application/json", capabilityWrapper("integrationextractvalue"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/values > Add Integration Extracted Value > 204 > application/json", capabilityWrapper("integration"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/values/{extractvalue_id} > Updates Integration ExtractValue > 204 > application/json", capabilityWrapper("integrationextractvalue"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/matchers > Get Integration Matcher linked to integration extractor > 200 > application/json", capabilityWrapper("integration"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/matchers > Add Integration Matcher > 204 > application/json", capabilityWrapper("integration"))
	h.Before("integration > /api/project/{project_id}/integrations/{integration_id}/matchers/{matcher_id} > Updates Integration Matcher > 204 > application/json", capabilityWrapper("integrationmatcher"))

	h.Before("key-store > /api/project/{project_id}/keys > Add access key > 201 > application/json", capabilityWrapper("access_key"))
	h.Before("key-store > /api/project/{project_id}/keys/{key_id} > Updates access key > 204 > application/json", capabilityWrapper("access_key"))
	h.Before("key-store > /api/project/{project_id}/keys/{key_id} > Removes access key > 204 > application/json", capabilityWrapper("access_key"))

	h.Before("repository > /api/project/{project_id}/repositories > Add repository > 201 > application/json", capabilityWrapper("access_key"))
	h.Before("repository > /api/project/{project_id}/repositories/{repository_id} > Get repository > 200 > application/json", capabilityWrapper("repository"))
	h.Before("repository > /api/project/{project_id}/repositories/{repository_id} > Updates repository > 204 > application/json", capabilityWrapper("repository"))
	h.Before("repository > /api/project/{project_id}/repositories/{repository_id} > Removes repository > 204 > application/json", capabilityWrapper("repository"))

	h.Before("project > /api/project/{project_id}/host_configs > Get the credential mappings of the project > 200 > application/json", capabilityWrapper("host_config"))
	h.Before("project > /api/project/{project_id}/host_configs > Add a credential mapping > 201 > application/json", capabilityWrapper("access_key"))
	h.Before("project > /api/project/{project_id}/host_configs/{host_config_id} > Get a credential mapping > 200 > application/json", capabilityWrapper("host_config"))
	h.Before("project > /api/project/{project_id}/host_configs/{host_config_id} > Update a credential mapping > 204 > application/json", capabilityWrapper("host_config"))
	h.Before("project > /api/project/{project_id}/host_configs/{host_config_id} > Delete a credential mapping > 204 > application/json", capabilityWrapper("host_config"))
	h.Before("project > /api/project/{project_id}/execution_environments > Get the execution environments of the project > 200 > application/json", capabilityWrapper("execution_environment"))
	h.Before("project > /api/project/{project_id}/execution_environments/{execution_environment_id} > Get an execution environment > 200 > application/json", capabilityWrapper("execution_environment"))
	h.Before("project > /api/project/{project_id}/execution_environments/{execution_environment_id}/refs > Get what uses the execution environment > 200 > application/json", capabilityWrapper("execution_environment"))
	h.Before("project > /api/project/{project_id}/execution_environments/{execution_environment_id} > Delete an execution environment > 204 > application/json", capabilityWrapper("execution_environment"))
	if executionEnvironmentsEnabled() {
		h.Before("project > /api/project/{project_id}/execution_environments/{execution_environment_id} > Update an execution environment (PRO) > 204 > application/json", capabilityWrapper("execution_environment"))
	} else {
		// Creating and changing one needs a PRO plan: both the community and the PRO server answer 403 without it.
		h.Before("project > /api/project/{project_id}/execution_environments > Add an execution environment (PRO) > 201 > application/json", skipTest)
		h.Before("project > /api/project/{project_id}/execution_environments/{execution_environment_id} > Update an execution environment (PRO) > 204 > application/json", skipTest)
	}

	h.Before("inventory > /api/project/{project_id}/inventory > create inventory > 201 > application/json", capabilityWrapper("inventory"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id} > Get inventory > 200 > application/json", capabilityWrapper("inventory"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id} > Updates inventory > 204 > application/json", capabilityWrapper("inventory"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id} > Removes inventory > 204 > application/json", capabilityWrapper("inventory"))

	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/variables > Replaces the variables of a managed inventory > 204 > application/json", capabilityWrapper("inventory_host"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/hosts > Get hosts of a managed inventory > 200 > application/json", capabilityWrapper("inventory_host"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/hosts > Add a host to a managed inventory > 201 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"inventory_host"})
		t.Request.Body = "{\"name\":\"dredd-" + getUUID() + ".example.org\",\"enabled\":true}"
	})
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/hosts/{inventory_host_id} > Get a host of a managed inventory > 200 > application/json", capabilityWrapper("inventory_host"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/hosts/{inventory_host_id} > Updates a host of a managed inventory > 204 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"inventory_host"})
		t.Request.Body = "{\"name\":\"dredd-" + getUUID() + ".example.org\"}"
	})
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/hosts/{inventory_host_id}/enabled > Enables or disables a host of a managed inventory > 204 > application/json", capabilityWrapper("inventory_host"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/hosts/{inventory_host_id} > Removes a host of a managed inventory > 204 > application/json", capabilityWrapper("inventory_host"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/host_groups > Adds hosts of a managed inventory to groups and removes them from groups > 204 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"inventory_group"})
		t.Request.Body = "{\"hosts\":[" + strconv.Itoa(inventoryHostID) + "],\"add\":[" + strconv.Itoa(inventoryGroupID) + "]}"
	})
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/groups > Get groups of a managed inventory > 200 > application/json", capabilityWrapper("inventory_group"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/groups > Add a group to a managed inventory > 201 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"inventory_host"})
		t.Request.Body = "{\"name\":\"dredd_" + getUUID() + "\"}"
	})
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/groups/{inventory_group_id} > Get a group of a managed inventory > 200 > application/json", capabilityWrapper("inventory_group"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/groups/{inventory_group_id} > Updates a group of a managed inventory > 204 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"inventory_group"})
		t.Request.Body = "{\"name\":\"dredd_" + getUUID() + "\"}"
	})
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/groups/{inventory_group_id} > Removes a group of a managed inventory > 204 > application/json", capabilityWrapper("inventory_group"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/sources > Get sources of a managed inventory > 200 > application/json", capabilityWrapper("inventory_source"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/sources > Add a source to a managed inventory > 201 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"inventory_source"})
		t.Request.Body = "{\"name\":\"dredd-" + getUUID() + "\",\"type\":\"git\",\"repository_id\":" + strconv.Itoa(repoID) + ",\"params\":{\"path\":\"hosts.yml\"}}"
	})
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/sources/{inventory_source_id} > Get a source of a managed inventory > 200 > application/json", capabilityWrapper("inventory_source"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/sources/{inventory_source_id} > Updates a source of a managed inventory > 204 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"inventory_source"})
		t.Request.Body = "{\"name\":\"dredd-" + getUUID() + "\",\"type\":\"git\",\"repository_id\":" + strconv.Itoa(repoID) + ",\"params\":{\"path\":\"hosts.yml\"}}"
	})
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/sources/{inventory_source_id} > Removes a source of a managed inventory with its hosts and groups > 204 > application/json", capabilityWrapper("inventory_source"))
	h.Before("inventory > /api/project/{project_id}/inventory/{inventory_id}/sources/{inventory_source_id}/sync > Starts a sync of a source of a managed inventory > 204 > application/json", capabilityWrapper("inventory_source"))

	h.Before("variable-group > /api/project/{project_id}/environment > Add environment > 201 > application/json", capabilityWrapper("environment"))
	h.Before("variable-group > /api/project/{project_id}/environment/{environment_id} > Get environment > 200 > application/json", capabilityWrapper("environment"))
	h.Before("variable-group > /api/project/{project_id}/environment/{environment_id} > Update environment > 204 > application/json", capabilityWrapper("environment"))
	h.Before("variable-group > /api/project/{project_id}/environment/{environment_id} > Removes environment > 204 > application/json", capabilityWrapper("environment"))

	h.Before("template > /api/project/{project_id}/templates > create template > 201 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"repository", "inventory", "environment", "view"})
	})

	h.Before("template > /api/project/{project_id}/templates/{template_id}/stop_all_tasks > Stop all active tasks of template > 204 > application/json", capabilityWrapper("template"))
	h.Before("template > /api/project/{project_id}/templates/{template_id} > Get template > 200 > application/json", capabilityWrapper("template"))
	h.Before("template > /api/project/{project_id}/templates/{template_id} > Updates template > 204 > application/json", capabilityWrapper("template"))
	h.Before("template > /api/project/{project_id}/templates/{template_id} > Removes template > 204 > application/json", capabilityWrapper("template"))

	h.Before("template > /api/project/{project_id}/templates/{template_id}/perms > Get template permissions > 200 > application/json", capabilityWrapper("template"))
	h.Before("template > /api/project/{project_id}/templates/{template_id}/perms > Grant a role on the template > 201 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"template"})
		t.Request.Body = "{\"role_slug\": \"task_runner\", \"permissions\": 1}"
	})
	h.Before("template > /api/project/{project_id}/templates/{template_id}/perms/{perm_id} > Get one template permission > 200 > application/json", capabilityWrapper("template_perm"))
	h.Before("template > /api/project/{project_id}/templates/{template_id}/perms/{perm_id} > Change the permissions of a grant > 204 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"template_perm"})
		t.Request.Body = "{\"role_slug\": \"task_runner\", \"permissions\": 5}"
	})
	h.Before("template > /api/project/{project_id}/templates/{template_id}/perms/{perm_id} > Remove a grant > 204 > application/json", capabilityWrapper("template_perm"))

	// Global roles need a PRO plan: the community server answers 404, a PRO server without a plan 403.
	globalRoleTests := []string{
		"user > /api/users/{user_id}/global-roles > Lists the global roles assigned to the user > 200 > application/json",
		"user > /api/users/{user_id}/global-roles > Assigns a global role to the user > 201 > application/json",
		"user > /api/users/{user_id}/global-roles/{assignment_id} > Removes a global role from the user > 204 > application/json",
		"user > /api/users/{user_id}/global-permissions > Effective global permissions of the user > 200 > application/json",
		"user > /api/global-roles > Lists global roles > 200 > application/json",
		"user > /api/global-roles > Creates a global role > 201 > application/json",
		"user > /api/global-roles/{role_id} > Gets a global role > 200 > application/json",
		"user > /api/global-roles/{role_id} > Updates a global role > 204 > application/json",
		"user > /api/global-roles/{role_id} > Deletes a global role > 204 > application/json",
	}
	if !globalRolesEnabled() {
		for _, v := range globalRoleTests {
			h.Before(v, skipTest)
		}
	} else {
		// The fixture already holds the role, so the assignment is removed before it is assigned again.
		h.Before("user > /api/users/{user_id}/global-roles > Assigns a global role to the user > 201 > application/json", func(transaction *trans.Transaction) {
			addCapabilities([]string{"global_role"})
			dbConnect()
			defer store.Close()
			if err := globalRoleStore.DeleteGlobalRoleAssignment(userPathTestUser.ID, globalRoleAssignment.ID); err != nil {
				panic(err)
			}
			transaction.Request.Body = "{\"role_id\": " + strconv.Itoa(globalRole.ID) + "}"
		})
		h.Before("user > /api/users/{user_id}/global-roles/{assignment_id} > Removes a global role from the user > 204 > application/json", capabilityWrapper("global_role"))
		h.Before("user > /api/global-roles > Creates a global role > 201 > application/json", func(transaction *trans.Transaction) {
			transaction.Request.Body = "{\"slug\": \"ITGR-" + getUUID() + "\", \"name\": \"Dredd global role\", \"permissions\": 8}"
		})
		h.Before("user > /api/global-roles/{role_id} > Gets a global role > 200 > application/json", capabilityWrapper("global_role"))
		h.Before("user > /api/global-roles/{role_id} > Updates a global role > 204 > application/json", func(transaction *trans.Transaction) {
			addCapabilities([]string{"global_role"})
			transaction.Request.Body = "{\"name\": \"Dredd global role\", \"permissions\": 8}"
		})
		// A plain delete needs a role nobody holds, so the fixture with the assignment is not used.
		h.Before("user > /api/global-roles/{role_id} > Deletes a global role > 204 > application/json", func(transaction *trans.Transaction) {
			dbConnect()
			defer store.Close()
			globalRole = addGlobalRole()
		})
	}

	// The hosts registry is off in the community build.
	if !hostsEnabled() {
		for _, v := range []string{
			"project > /api/project/{project_id}/hosts > Get hosts of the project (PRO) > 200 > application/json",
			"project > /api/project/{project_id}/hosts/{host_id}/tasks > Get project tasks of the host (PRO) > 200 > application/json",
			"/api/hosts > Get hosts of all projects (PRO) > 200 > application/json",
			"/api/hosts/{host_id}/tasks > Get tasks of the host (PRO) > 200 > application/json",
		} {
			h.Before(v, skipTest)
		}
	}

	// The integration call history needs a PRO plan the Dredd stand does not have: both the community and the PRO server answer 403.
	if !integrationHistoryEnabled() {
		h.Before("integration > /api/project/{project_id}/integrations/calls > Get the integration call history of the project, newest first > 200 > application/json", skipTest)
	}

	if isProBuild() {
		h.Before("workflow > /api/project/{project_id}/workflows > Get workflows > 200 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows > Add workflow > 201 > application/json", capabilityWrapper("template"))
		h.Before("workflow > /api/project/{project_id}/workflows > Add workflow > 201 > application/json", func(t *trans.Transaction) {
			t.Request.Body = "{\"name\":\"workflow-doc-test\",\"survey_vars\":[{\"name\":\"wf_var\",\"title\":\"Workflow var\",\"type\":\"\"}],\"nodes\":[{\"id\":1,\"template_id\":" + strconv.Itoa(templateID) + ",\"survey_inputs\":[{\"var\":\"dredd_var\",\"workflow_var\":\"wf_var\"}]},{\"id\":2,\"kind\":\"approval\"}],\"edges\":[{\"source_node_id\":1,\"destination_node_id\":2,\"condition\":\"on_success\"}]}"
		})
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id} > Get workflow > 200 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id} > Update workflow > 204 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id} > Update workflow > 204 > application/json", func(t *trans.Transaction) {
			t.Request.Body = "{\"id\":" + strconv.Itoa(workflowID) + ",\"project_id\":" + strconv.Itoa(userProject.ID) + ",\"name\":\"workflow-updated\",\"survey_vars\":[{\"name\":\"wf_var\",\"title\":\"Workflow var\",\"type\":\"\",\"default_value\":\"v1\"}],\"nodes\":[{\"id\":1,\"template_id\":" + strconv.Itoa(templateID) + ",\"survey_inputs\":[{\"var\":\"dredd_var\",\"workflow_var\":\"wf_var\"}]},{\"id\":2,\"kind\":\"approval\",\"approval_timeout\":120}],\"edges\":[{\"source_node_id\":1,\"destination_node_id\":2,\"condition\":\"on_success\"}]}"
		})
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id} > Remove workflow > 204 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/revisions > Get workflow revisions > 200 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/revisions/{revision_id} > Get workflow revision > 200 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms > Get workflow permissions > 200 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Get one workflow permission > 200 > application/json", capabilityWrapper("workflow_perm"))

		// Writing a workflow grant needs an Enterprise plan, a PRO server without one answers 403.
		if !customRolesEnabled() {
			h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms > Grant a role on the workflow > 201 > application/json", skipTest)
			h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Change the permissions of a grant > 204 > application/json", skipTest)
			h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Remove a grant > 204 > application/json", skipTest)
		} else {
			h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms > Grant a role on the workflow > 201 > application/json", func(t *trans.Transaction) {
				addCapabilities([]string{"workflow"})
				t.Request.Body = "{\"role_slug\": \"task_runner\", \"permissions\": 16}"
			})
			h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Change the permissions of a grant > 204 > application/json", func(t *trans.Transaction) {
				addCapabilities([]string{"workflow_perm"})
				t.Request.Body = "{\"role_slug\": \"task_runner\", \"permissions\": 48}"
			})
			h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Remove a grant > 204 > application/json", capabilityWrapper("workflow_perm"))
		}
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs > Run workflow > 201 > application/json", capabilityWrapper("workflow"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs > Run workflow > 201 > application/json", func(t *trans.Transaction) {
			// The answers to the workflow's survey (see Add workflow above).
			t.Request.Body = "{\"environment\":{\"wf_var\":\"from-dredd\"}}"
		})
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs > Get workflow runs > 200 > application/json", capabilityWrapper("workflow_run"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id} > Get workflow run details > 200 > application/json", capabilityWrapper("workflow_run"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/stop > Stop workflow run > 200 > application/json", capabilityWrapper("workflow_run"))
		// Only a finished run can be re-run.
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/rerun > Re-run workflow run > 201 > application/json", capabilityWrapper("workflow_run_finished"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/rerun > Re-run workflow run > 201 > application/json", func(t *trans.Transaction) {
			t.Request.Body = "{\"mode\":\"all\"}"
		})
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/artifacts > Get merged workflow run artifacts > 200 > application/json", capabilityWrapper("workflow_run"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/approvals > Get workflow run approvals > 200 > application/json", capabilityWrapper("workflow_approval"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/approvals/{node_id} > Resolve workflow approval > 200 > application/json", capabilityWrapper("workflow_approval"))
		h.Before("workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/approvals/{node_id} > Resolve workflow approval > 200 > application/json", func(t *trans.Transaction) {
			t.Request.Body = "{\"status\":\"approved\"}"
		})

		// project runners
		h.Before("runner > /api/project/{project_id}/runners > Get project runners > 200 > application/json", capabilityWrapper("project"))
		//h.Before("runner > /api/project/{project_id}/runners > Add project runner > 201 > application/json", capabilityWrapper("project"))
		h.Before("runner > /api/project/{project_id}/runner_tags > Get project runner tags > 200 > application/json", capabilityWrapper("project"))
		h.Before("runner > /api/project/{project_id}/runners/{runner_id} > Get project runner > 200 > application/json", capabilityWrapper("runner"))
		h.Before("runner > /api/project/{project_id}/runners/{runner_id} > Update project runner > 204 > application/json", capabilityWrapper("runner"))
		h.Before("runner > /api/project/{project_id}/runners/{runner_id} > Delete project runner > 204 > application/json", capabilityWrapper("runner"))
		h.Before("runner > /api/project/{project_id}/runners/{runner_id}/active > Set project runner active state > 204 > application/json", capabilityWrapper("runner"))
		h.Before("runner > /api/project/{project_id}/runners/{runner_id}/cache > Clear project runner cache > 204 > application/json", capabilityWrapper("runner"))
	} else {
		// Workflows and project runners are implemented by the PRO module.
		// In a non-PRO build (e.g. PR builds without access to pro_impl)
		// these endpoints are not functional, so their tests must be skipped.
		proOnlyTests := []string{
			"workflow > /api/project/{project_id}/workflows > Get workflows > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows > Add workflow > 201 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id} > Get workflow > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id} > Update workflow > 204 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id} > Remove workflow > 204 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/revisions > Get workflow revisions > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/revisions/{revision_id} > Get workflow revision > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/perms > Get workflow permissions > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/perms > Grant a role on the workflow > 201 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Get one workflow permission > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Change the permissions of a grant > 204 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/perms/{perm_id} > Remove a grant > 204 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs > Run workflow > 201 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs > Get workflow runs > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id} > Get workflow run details > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/stop > Stop workflow run > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/rerun > Re-run workflow run > 201 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/approvals > Get workflow run approvals > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/approvals/{node_id} > Resolve workflow approval > 200 > application/json",
			"workflow > /api/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/artifacts > Get merged workflow run artifacts > 200 > application/json",
			"runner > /api/project/{project_id}/runners > Get project runners > 200 > application/json",
			"runner > /api/project/{project_id}/runner_tags > Get project runner tags > 200 > application/json",
			"runner > /api/project/{project_id}/runners/{runner_id} > Get project runner > 200 > application/json",
			"runner > /api/project/{project_id}/runners/{runner_id} > Update project runner > 204 > application/json",
			"runner > /api/project/{project_id}/runners/{runner_id} > Delete project runner > 204 > application/json",
			"runner > /api/project/{project_id}/runners/{runner_id}/active > Set project runner active state > 204 > application/json",
			"runner > /api/project/{project_id}/runners/{runner_id}/registration-token > Regenerate the one-time registration token of an unregistered project runner > 200 > application/json",
			"runner > /api/project/{project_id}/runners/{runner_id}/cache > Clear project runner cache > 204 > application/json",
		}
		for _, v := range proOnlyTests {
			h.Before(v, skipTest)
		}
	}

	// The Dredd server runs with mcp.enabled off: the tools of a connection answer 501.
	h.Before("/api/mcp/tools > List the MCP tools of a set for a connection > 200 > application/json", skipTest)

	h.Before("task > /api/project/{project_id}/tasks > Starts a job > 201 > application/json", capabilityWrapper("template"))
	h.Before("task > /api/project/{project_id}/tasks/last > Get last 200 Tasks related to current project > 200 > application/json", capabilityWrapper("template"))

	h.Before("task > /api/project/{project_id}/tasks/{task_id} > Get a single task > 200 > application/json", capabilityWrapper("task"))
	h.Before("task > /api/project/{project_id}/tasks/{task_id} > Deletes task (including output) > 204 > application/json", capabilityWrapper("task"))
	h.Before("task > /api/project/{project_id}/tasks/{task_id}/output > Get task output > 200 > application/json", capabilityWrapper("task"))
	h.Before("task > /api/project/{project_id}/tasks/{task_id}/raw_output > Get task raw output > 200 > text/plain; charset=utf-8", capabilityWrapper("task"))
	h.Before("task > /api/project/{project_id}/tasks/{task_id}/stop > Stop a job > 204 > application/json", capabilityWrapper("task"))

	h.Before("schedule > /api/project/{project_id}/schedules/{schedule_id} > Get schedule > 200 > application/json", capabilityWrapper("schedule"))
	h.Before("schedule > /api/project/{project_id}/schedules/{schedule_id} > Updates schedule > 204 > application/json", capabilityWrapper("schedule"))
	h.Before("schedule > /api/project/{project_id}/schedules/{schedule_id} > Deletes schedule > 204 > application/json", capabilityWrapper("schedule"))

	h.Before("project > /api/project/{project_id}/views/{view_id} > Get view > 200 > application/json", capabilityWrapper("view"))
	h.Before("project > /api/project/{project_id}/views/{view_id} > Updates view > 204 > application/json", capabilityWrapper("view"))
	h.Before("project > /api/project/{project_id}/views/{view_id} > Removes view > 204 > application/json", capabilityWrapper("view"))

	h.Before("project > /api/project/{project_id}/backup > Get backup > 200 > application/json", func(t *trans.Transaction) {
		addCapabilities([]string{"repository", "inventory", "environment", "view", "template"})
	})

	// global runners (admin)
	h.Before("runner > /api/runners/{runner_id} > Get global runner > 200 > application/json", capabilityWrapper("global_runner"))
	h.Before("runner > /api/runners/{runner_id} > Update global runner > 204 > application/json", capabilityWrapper("global_runner"))
	h.Before("runner > /api/runners/{runner_id} > Delete global runner > 204 > application/json", capabilityWrapper("global_runner"))
	h.Before("runner > /api/runners/{runner_id}/active > Set global runner active state > 204 > application/json", capabilityWrapper("global_runner"))
	h.Before("runner > /api/runners/{runner_id}/cache > Clear global runner cache > 204 > application/json", capabilityWrapper("global_runner"))

	//Add these last as they normalize the requests and path values after hook processing
	h.BeforeAll(func(transactions []*trans.Transaction) {
		for _, t := range transactions {
			h.Before(t.Name, setupObjectsAndPaths)
		}
	})

	// Delete the test runner user so adding him next time does not result in errors
	h.AfterAll(removeTestRunnerUser)

	server.Serve()
	defer server.Listener.Close()
}
