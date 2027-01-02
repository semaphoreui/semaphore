package main

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"

	"github.com/semaphoreui/semaphore/db"
	trans "github.com/snikch/goodman/transaction"
)

// STATE
// Runtime created objects we need to reference in test setups
var testRunnerUser *db.User
var userPathTestUser *db.User
var userProject *db.Project
var userKey *db.AccessKey
var task *db.Task
var schedule *db.Schedule
var view *db.View
var endpoint *db.Endpoint
var integrationGroup *db.IntegrationGroup
var integration *db.Integration
var integrationextractvalue *db.IntegrationExtractValue
var integrationmatch *db.IntegrationMatcher
var invite *db.ProjectInvite
var runner *db.Runner
var globalRunner *db.Runner
var workflow *db.WorkflowTemplate
var workflowRun *db.WorkflowRun
var workflowApproval *db.WorkflowApproval
var globalRole *db.GlobalRole
var globalRoleAssignment *db.GlobalRoleAssignment

// Runtime created simple ID values for some items we need to reference in other objects
var repoID int
var hostConfigID int
var executionEnvironmentID int
var inventoryID int
var inventoryHostID int
var inventoryGroupID int
var inventorySourceID int
var environmentID int
var templateID int
var endpointID int
var integrationGroupID int
var integrationID int
var integrationExtractValueID int
var integrationMatchID int
var endpointAliasID int
var workflowID int
var workflowRunID int
var workflowNodeID int
var permID int

var capabilities = map[string][]string{
	"user":                  {},
	"project":               {"user"},
	"repository":            {"access_key"},
	"host_config":           {"access_key"},
	"execution_environment": {"project"},
	"inventory":             {"repository"},
	"inventory_host":        {"repository"},
	"inventory_group":       {"inventory_host"},
	"inventory_source":      {"repository"},
	"environment":           {"repository"},
	"template":              {"repository", "inventory", "environment", "view"},
	"task":                  {"template"},
	"schedule":              {"template"},
	"view":                  {},
	// The generated body carries auth_secret_id, which alterRequestBody points at userKey.
	"endpoint":                {"project", "access_key"},
	"endpoint_alias":          {"endpoint"},
	"integration_group":       {"endpoint"},
	"integration":             {"project", "template", "integration_group"},
	"integrationextractvalue": {"integration"},
	"integrationmatcher":      {"integration"},
	"invite":                  {"user", "project"},
	"runner":                  {"project"},
	"global_runner":           {},
	"workflow":                {"template"},
	"workflow_run":            {"workflow"},
	"workflow_run_finished":   {"workflow"},
	"workflow_approval":       {"workflow_run"},
	"template_perm":           {"template"},
	"workflow_perm":           {"workflow"},
	"global_role":             {"user"},
}

func capabilityWrapper(cap string) func(t *trans.Transaction) {
	return func(t *trans.Transaction) {
		addCapabilities([]string{cap})
	}
}

func addCapabilities(caps []string) {
	dbConnect()
	defer store.Close()
	resolved := make([]string, 0)
	uid := getUUID()
	resolveCapability(caps, resolved, uid)
}

func resolveCapability(caps []string, resolved []string, uid string) {
	for _, v := range caps {

		//if cap has deps resolve them
		if val, ok := capabilities[v]; ok {
			resolveCapability(val, resolved, uid)
		}

		//skip if already resolved
		if _, exists := stringInSlice(v, resolved); exists {
			continue
		}

		//Add dep specific stuff
		switch v {
		case "invite":
			invite = addInvite()
		case "schedule":
			schedule = addSchedule()
		case "view":
			view = addView()
		case "user":
			userPathTestUser = addUser()
		case "project":
			userProject = addProject()
			//allow the admin user (test executor) to manipulate the project
			addUserProjectRelation(userProject.ID, testRunnerUser.ID)
			addUserProjectRelation(userProject.ID, userPathTestUser.ID)
		case "access_key":
			userKey = addAccessKey(&userProject.ID)
		case "host_config":
			res, err := store.CreateHostConfig(db.HostConfig{
				ProjectID: userProject.ID,
				Type:      db.HostConfigHost,
				Name:      "ITH-" + uid + ".example.org",
				SSHKeyID:  userKey.ID,
			})
			printError(err)
			hostConfigID = res.ID
		case "execution_environment":
			res, err := store.CreateExecutionEnvironment(db.ExecutionEnvironment{
				ProjectID: userProject.ID,
				Name:      "ITEE-" + uid,
				Image:     "semaphoreui/job:latest",
			})
			printError(err)
			executionEnvironmentID = res.ID
		case "repository":
			pRepo, err := store.CreateRepository(db.Repository{
				ProjectID: userProject.ID,
				GitURL:    "git@github.com/ansible,semaphore/semaphore",
				GitBranch: "develop",
				SSHKeyID:  userKey.ID,
				Name:      "ITR-" + uid,
			})
			printError(err)
			repoID = pRepo.ID
		case "inventory":
			res, err := store.CreateInventory(db.Inventory{
				ProjectID:    userProject.ID,
				Name:         "ITI-" + uid,
				Type:         "static",
				SSHKeyID:     &userKey.ID,
				BecomeKeyID:  &userKey.ID,
				Inventory:    "Test Inventory",
				RepositoryID: &repoID,
			})
			printError(err)
			inventoryID = res.ID
		case "inventory_host":
			res, err := store.CreateInventory(db.Inventory{
				ProjectID: userProject.ID,
				Name:      "ITM-" + uid,
				Type:      db.InventoryManaged,
			})
			printError(err)
			inventoryID = res.ID
			host, err := store.CreateInventoryHost(db.InventoryHost{
				ProjectID:   userProject.ID,
				InventoryID: res.ID,
				Name:        "ith-" + uid + ".example.org",
				Enabled:     true,
			}, nil)
			printError(err)
			inventoryHostID = host.ID
		case "inventory_group":
			group, err := store.CreateInventoryGroup(db.InventoryGroup{
				ProjectID:   userProject.ID,
				InventoryID: inventoryID,
				Name:        "itg_" + uid,
			}, nil)
			printError(err)
			inventoryGroupID = group.ID
		case "inventory_source":
			res, err := store.CreateInventory(db.Inventory{
				ProjectID: userProject.ID,
				Name:      "ITS-" + uid,
				Type:      db.InventoryManaged,
			})
			printError(err)
			inventoryID = res.ID
			source, err := store.CreateInventorySource(db.InventorySource{
				ProjectID:    userProject.ID,
				InventoryID:  res.ID,
				Name:         "its-" + uid,
				Type:         db.InventorySourceGit,
				RepositoryID: &repoID,
				Params:       db.MapStringAnyField{"path": "hosts.yml"},
			})
			printError(err)
			inventorySourceID = source.ID
		case "environment":
			pwd := "test-pass"
			env := "{}"
			secret := db.EnvironmentSecret{
				Type:      db.EnvironmentSecretEnv,
				Name:      "TEST",
				Secret:    "VALUE",
				Operation: "create",
			}
			res, err := store.CreateEnvironment(db.Environment{
				ProjectID: userProject.ID,
				Name:      "ITI-" + uid,
				JSON:      "{}",
				Password:  &pwd,
				ENV:       &env,
			})
			printError(err)
			_, err = store.CreateAccessKey(db.AccessKey{
				String:        secret.Secret,
				EnvironmentID: &res.ID,
				ProjectID:     &userProject.ID,
				Type:          db.AccessKeyString,
				Owner:         secret.Type.GetAccessKeyOwner(),
			})
			printError(err)
			environmentID = res.ID
		case "template":
			args := "[]"
			desc := "Hello, World!"
			branch := "main"
			res, err := store.CreateTemplate(db.Template{
				ProjectID:               userProject.ID,
				InventoryID:             &inventoryID,
				RepositoryID:            repoID,
				EnvironmentIDs:          []int{environmentID},
				Name:                    "Test-" + uid,
				Playbook:                "test-playbook.yml",
				Arguments:               &args,
				AllowOverrideArgsInTask: false,
				Description:             &desc,
				ViewID:                  &view.ID,
				App:                     db.AppAnsible,
				GitBranch:               &branch,
				// A non-required survey variable, so a workflow node can bind it to a
				// workflow variable (survey_inputs) without blocking task creation.
				SurveyVars: []db.SurveyVar{{Name: "dredd_var", Title: "Dredd var"}},
			})

			printError(err)
			templateID = res.ID
		case "task":
			task = addTask()
		case "endpoint":
			endpoint = addEndpoint()
			endpointID = endpoint.ID
		case "endpoint_alias":
			endpointAliasID = addEndpointAlias(endpointID).ID
		case "integration_group":
			integrationGroup = addIntegrationGroup()
			integrationGroupID = integrationGroup.ID
		case "integration":
			integration = addIntegration()
			integrationID = integration.ID
		case "integrationextractvalue":
			integrationextractvalue = addIntegrationExtractValue()
			integrationExtractValueID = integrationextractvalue.ID
		case "integrationmatcher":
			integrationmatch = addIntegrationMatcher()
			integrationMatchID = integrationmatch.ID
		case "runner":
			runner = addRunner()
		case "global_runner":
			globalRunner = addGlobalRunner()
		case "workflow":
			workflow = addWorkflow()
			workflowID = workflow.ID
		case "workflow_run":
			workflowRun = addWorkflowRun()
			workflowRunID = workflowRun.ID
		case "workflow_run_finished":
			workflowRun = addWorkflowRunWithStatus(db.WorkflowRunFailed)
			workflowRunID = workflowRun.ID
		case "workflow_approval":
			workflowApproval = addWorkflowApproval()
			workflowNodeID = workflowApproval.WorkflowNodeID
		case "template_perm":
			permID = addTemplatePerm()
		case "workflow_perm":
			permID = addWorkflowPerm()
		case "global_role":
			globalRole = addGlobalRole()
			globalRoleAssignment = addGlobalRoleAssignment(userPathTestUser.ID, globalRole.ID)
		default:
			panic("unknown capability " + v)
		}
		resolved = append(resolved, v)
	}
}

// HOOKS
var skipTest = func(t *trans.Transaction) {
	t.Skip = true
}

// Contains all the substitutions for paths under test
// The parameter example value in the api-doc should respond to the index+1 of the function in this slice
// ie the project id, with example value 1, will be replaced by the return value of pathSubPatterns[0]
var pathSubPatterns = []func() string{
	func() string { return strconv.Itoa(userProject.ID) },
	func() string { return strconv.Itoa(userPathTestUser.ID) },
	func() string { return strconv.Itoa(userKey.ID) },
	func() string { return strconv.Itoa(repoID) },
	func() string { return strconv.Itoa(inventoryID) },
	func() string { return strconv.Itoa(environmentID) },
	func() string { return strconv.Itoa(templateID) },
	func() string { return strconv.Itoa(task.ID) },
	func() string { return strconv.Itoa(schedule.ID) },
	func() string { return strconv.Itoa(view.ID) },
	func() string { return strconv.Itoa(integration.ID) },
	func() string { return strconv.Itoa(integrationextractvalue.ID) },
	func() string { return strconv.Itoa(integrationmatch.ID) },
	func() string { return strconv.Itoa(invite.ID) },       // invite_id, x-example: 14
	func() string { return strconv.Itoa(endpointAliasID) }, // alias_id, x-example: 15
	func() string {
		if runner == nil {
			return "0"
		}
		return strconv.Itoa(runner.ID)
	}, // runner_id (project), x-example: 16
	func() string { return strconv.Itoa(globalRunner.ID) }, // global runner_id, x-example: 17
	func() string {
		if workflow == nil {
			return "0"
		}
		return strconv.Itoa(workflow.ID)
	}, // workflow_id, x-example: 18
	func() string {
		if workflowRun == nil {
			return "0"
		}
		return strconv.Itoa(workflowRun.ID)
	}, // run_id, x-example: 19
	func() string {
		return strconv.Itoa(workflowNodeID)
	}, // node_id, x-example: 20
	func() string { return strconv.Itoa(hostConfigID) }, // host_config_id, x-example: 21
	func() string {
		if workflow == nil {
			return "0"
		}
		return strconv.Itoa(workflow.RevisionID)
	}, // revision_id, x-example: 22
	func() string {
		if globalRoleAssignment == nil {
			return "0"
		}
		return strconv.Itoa(globalRoleAssignment.ID)
	}, // assignment_id, x-example: 23
	func() string {
		if globalRole == nil {
			return "0"
		}
		return strconv.Itoa(globalRole.ID)
	}, // global role_id, x-example: 24
	func() string { return strconv.Itoa(permID) },                 // perm_id, x-example: 25
	func() string { return "0" },                                  // host_id, x-example: 26, the stand has no hosts
	func() string { return strconv.Itoa(inventoryHostID) },        // inventory_host_id, x-example: 27
	func() string { return strconv.Itoa(inventoryGroupID) },       // inventory_group_id, x-example: 28
	func() string { return strconv.Itoa(inventorySourceID) },      // inventory_source_id, x-example: 29
	func() string { return strconv.Itoa(endpointID) },             // endpoint_id, x-example: 30
	func() string { return strconv.Itoa(integrationGroupID) },     // group_id, x-example: 31
	func() string { return strconv.Itoa(executionEnvironmentID) }, // execution_environment_id, x-example: 32
}

// alterRequestPath with the above slice of functions
func alterRequestPath(t *trans.Transaction) {
	pathArgs := strings.Split(t.FullPath, "/")
	exploded := make([]string, len(pathArgs))
	copy(exploded, pathArgs)
	for k, v := range pathSubPatterns {

		pos, exists := stringInSlice(strconv.Itoa(k+1), exploded)
		if exists {
			pathArgs[pos] = v()
		}
	}
	t.FullPath = strings.Join(pathArgs, "/")

	t.Request.URI = t.FullPath
}

func alterRequestBody(t *trans.Transaction) {
	var request map[string]any
	json.Unmarshal([]byte(t.Request.Body), &request)

	if userProject != nil {
		bodyFieldProcessor("project_id", userProject.ID, &request)
	}
	bodyFieldProcessor("json", "{}", &request)
	if userKey != nil {
		bodyFieldProcessor("ssh_key_id", userKey.ID, &request)
		bodyFieldProcessor("become_key_id", userKey.ID, &request)
		// IntegrationRequest.auth_secret_id references an access key for
		// token/HMAC webhook verification. Without a valid key reference,
		// integration POST/PUT fail on the access_key FK constraint.
		bodyFieldProcessor("auth_secret_id", userKey.ID, &request)
	}
	if invite != nil {
		bodyFieldProcessor("invite_id", 4, &request)
	}
	if t.Request.Method == "PUT" && strings.Contains(t.Request.URI, "/templates/") {
		bodyFieldProcessor("name", "Test-"+getUUID(), &request)
	}

	bodyFieldProcessor("environment_id", environmentID, &request)
	bodyFieldProcessor("environment_ids", []int{environmentID}, &request)
	bodyFieldProcessor("inventory_id", inventoryID, &request)
	bodyFieldProcessor("repository_id", repoID, &request)
	bodyFieldProcessor("template_id", templateID, &request)
	bodyFieldProcessor("build_template_id", nil, &request)
	bodyFieldProcessor("execution_environment_id", nil, &request)
	bodyFieldProcessor("default_execution_environment_id", nil, &request)
	bodyFieldProcessor("registry_key_id", nil, &request)
	// An integration runs either a template or a workflow; the generated body
	// carries both ids, so the workflow one is cleared.
	bodyFieldProcessor("workflow_id", nil, &request)
	if task != nil {
		bodyFieldProcessor("task_id", task.ID, &request)
	}
	if schedule != nil {
		bodyFieldProcessor("schedule_id", schedule.ID, &request)
	}
	if view != nil {
		bodyFieldProcessor("view_id", view.ID, &request)
	}

	if endpoint != nil {
		bodyFieldProcessor("endpoint_id", endpoint.ID, &request)
	}
	if integrationGroup != nil {
		bodyFieldProcessor("group_id", integrationGroup.ID, &request)
	}
	if integration != nil {
		bodyFieldProcessor("integration_id", integration.ID, &request)
	}
	if integrationextractvalue != nil {
		bodyFieldProcessor("value_id", integrationextractvalue.ID, &request)
	}
	if integrationmatch != nil {
		bodyFieldProcessor("matcher_id", integrationmatch.ID, &request)
	}

	// Inject object ID to body for PUT requests
	if strings.ToLower(t.Request.Method) == "put" {

		putRequestPathRE := regexp.MustCompile(`\w+/(\d+)/?$`)
		m := putRequestPathRE.FindStringSubmatch(t.FullPath)
		if len(m) > 0 {
			objectID, err := strconv.Atoi(m[1])
			if err != nil {
				panic("Invalid object ID in PUT request " + t.FullPath)
			}
			request["id"] = objectID

		} else if !regexp.MustCompile(`/\d+/\w+$`).MatchString(t.FullPath) {
			// A PUT of one field of an object, like /inventory/1/variables, carries no id
			panic("Unexpected PUT request " + t.FullPath)
		}
	}

	out, _ := json.Marshal(request)
	t.Request.Body = string(out)
}

func bodyFieldProcessor(id string, sub any, request *map[string]any) {
	if _, ok := (*request)[id]; ok {
		(*request)[id] = sub
	}
}
