package api

import (
	"bytes"
	"embed"
	"fmt"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/pro_interfaces"

	proApi "github.com/semaphoreui/semaphore/pro/api"
	proProjects "github.com/semaphoreui/semaphore/pro/api/projects"
	"github.com/semaphoreui/semaphore/services/server"
	taskServices "github.com/semaphoreui/semaphore/services/tasks"

	"github.com/semaphoreui/semaphore/api/tasks"
	"github.com/semaphoreui/semaphore/pkg/jwt"
	"github.com/semaphoreui/semaphore/pkg/metrics"
	"github.com/semaphoreui/semaphore/pkg/tz"
	log "github.com/sirupsen/logrus"

	"github.com/semaphoreui/semaphore/api/runners"

	"github.com/gorilla/mux"
	"github.com/semaphoreui/semaphore/api/projects"
	"github.com/semaphoreui/semaphore/api/sockets"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/util"
)

var startTime = tz.Now()

//go:embed public/*
var publicAssets embed.FS

// StoreMiddleware WTF?
func StoreMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}

// JSONMiddleware ensures that all the routes respond with Json, this is added by default to all routes
func JSONMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "application/json")
		next.ServeHTTP(w, r)
	})
}

// plainTextMiddleware resets headers to Plain Text if needed
func plainTextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/plain; charset=utf-8")
		next.ServeHTTP(w, r)
	})
}

func pongHandler(w http.ResponseWriter, r *http.Request) {
	//nolint: errcheck
	w.Write([]byte("pong"))
}

// DelayMiddleware adds artificial delay to simulate slow network conditions
func DelayMiddleware(delay time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			time.Sleep(delay)
			next.ServeHTTP(w, r)
		})
	}
}

// Route declares all routes
func Route(
	store db.Store,
	globalRoleStore db.GlobalRoleStore,
	terraformStore db.TerraformStore,
	workflowStore db.WorkflowManager,
	roleMappingStore db.RoleMappingStore,
	galaxyStore db.GalaxyStore,
	ansibleTaskRepo db.AnsibleTaskRepository,
	hostRepo db.HostRepository,
	taskPool *taskServices.TaskPool,
	projectService server.ProjectService,
	integrationService server.IntegrationService,
	encryptionService server.AccessKeyEncryptionService,
	accessKeyInstallationService server.AccessKeyInstallationService,
	secretStorageService server.SecretStorageService,
	accessKeyService server.AccessKeyService,
	environmentService server.EnvironmentService,
	subscriptionService pro_interfaces.SubscriptionService,
	jwtSigner jwt.Signer,
	runnerService server.RunnerService,
	inventorySourceService *server.InventorySourceService,
	workflowService pro_interfaces.WorkflowService,
	appMetrics *metrics.Metrics,
) *mux.Router {

	projectController := &projects.ProjectController{ProjectService: projectService}
	runnerController := runners.NewRunnerController(store, taskPool, encryptionService, jwtSigner)
	jwksController := NewJwksController(jwtSigner)
	integrationController := NewIntegrationController(store, integrationService, workflowStore, workflowService)
	environmentController := projects.NewEnvironmentController(store, encryptionService, accessKeyService, environmentService, secretStorageService)
	secretStorageController := projects.NewSecretStorageController(store, secretStorageService)
	repositoryController := projects.NewRepositoryController(accessKeyInstallationService, encryptionService)
	inventorySourceController := projects.NewInventorySourceController(inventorySourceService)
	keyController := projects.NewKeyController(accessKeyService)
	projectsController := projects.NewProjectsController(accessKeyService)
	terraformController := proApi.NewTerraformController(encryptionService, terraformStore, store)
	terraformInventoryController := proProjects.NewTerraformInventoryController(terraformStore)
	workflowController := proProjects.NewWorkflowController(workflowService, workflowStore)
	workflowMiddlewareController := projects.NewWorkflowController(workflowStore)
	backupController := projects.NewBackupController(workflowStore, subscriptionService)
	projectIntegrationController := projects.NewIntegrationController(subscriptionService)
	projectIntegrationCallController := projects.NewIntegrationCallController(subscriptionService)
	scheduleController := projects.NewScheduleController(subscriptionService)
	userController := NewUserController(subscriptionService)
	userTokenController := newUserTokenController(util.MCPEnabled(), subscriptionService)
	usersController := NewUsersController(subscriptionService)
	subscriptionController := proApi.NewSubscriptionController(store, store, store, terraformStore, hostRepo)
	projectRunnerController := proProjects.NewProjectRunnerController(subscriptionService, runnerService)
	globalRunnerController := NewGlobalRunnerController(runnerService)
	taskController := projects.NewTaskController(store, ansibleTaskRepo)
	hostController := proProjects.NewHostController(hostRepo, subscriptionService)
	rolesController := proApi.NewRolesController(store)
	globalRolesController := proApi.NewGlobalRolesController(globalRoleStore, store, subscriptionService)
	roleMappingsController := proApi.NewRoleMappingsController(roleMappingStore, store)
	galaxyController := proApi.NewGalaxyController(galaxyStore, subscriptionService,
		util.Config.Galaxy.UpstreamURL, util.Config.Galaxy.CacheMaxBytes)
	auditController := proApi.NewAuditController(store, subscriptionService)
	templateController := projects.NewTemplateController(store, store)
	workflowPermController := projects.NewWorkflowPermController(store, subscriptionService)
	systemInfoController := NewSystemInfoController(subscriptionService)

	r := mux.NewRouter()
	r.NotFoundHandler = http.HandlerFunc(servePublic)

	if util.Config.Debugging.ApiDelay != "" {
		delay, err := time.ParseDuration(util.Config.Debugging.ApiDelay)
		if err != nil {
			log.WithError(err).WithFields(log.Fields{
				"context": "debugging",
			}).Panic("Invalid API delay format")
		}
		r.Use(DelayMiddleware(delay))
	}

	webPath := "/"
	if util.WebHostURL != nil {
		webPath = util.WebHostURL.Path
		if !strings.HasSuffix(webPath, "/") {
			webPath += "/"
		}
	}

	r.Use(mux.CORSMethodMiddleware(r))

	r.Path("/.well-known/jwks.json").Methods("GET", "HEAD").HandlerFunc(jwksController.GetJWKS)

	pingRouter := r.Path(webPath + "api/ping").Subrouter()
	pingRouter.Use(plainTextMiddleware)
	pingRouter.Methods("GET", "HEAD").HandlerFunc(pongHandler)

	// MCP checks access itself and answers with its own content types, so it
	// stays outside the shared /api groups (JSON responses, session and API-token auth).
	// Its tools call the REST API through r with the token of the MCP request.
	// Each tool set has its own endpoint, mounted with an exact path, so the REST
	// route /api/mcp/tools next to them never reaches an MCP handler.
	mcpController := proApi.NewMCPController(mcpConfig(webPath), store, globalRoleStore, subscriptionService, r)
	r.Path(webPath + "api/mcp/project").Handler(mcpController.ProjectHandler())
	r.Path(webPath + "api/mcp/admin").Handler(mcpController.AdminHandler())

	metricsRouter := r.Path(webPath + "api/metrics").Subrouter()
	metricsRouter.Use(metricsAuthMiddleware)
	metricsRouter.Methods("GET", "HEAD").Handler(appMetrics)

	publicAPIRouter := r.PathPrefix(webPath + "api").Subrouter()
	publicAPIRouter.Use(StoreMiddleware, JSONMiddleware)

	publicAPIRouter.HandleFunc("/auth/login", login).Methods("GET", "POST")
	publicAPIRouter.HandleFunc("/auth/verify", verifySession).Methods("POST")
	publicAPIRouter.HandleFunc("/auth/recovery", recoverySession).Methods("POST")

	publicAPIRouter.HandleFunc("/auth/logout", logout).Methods("POST")
	publicAPIRouter.HandleFunc("/auth/oidc/{provider}/login", oidcLogin).Methods("GET", "POST")
	publicAPIRouter.HandleFunc("/auth/oidc/{provider}/redirect", oidcRedirect).Methods("GET")
	publicAPIRouter.HandleFunc("/auth/oidc/{provider}/redirect/{redirect_path:.*}", oidcRedirect).Methods("GET")

	internalAPI := publicAPIRouter.PathPrefix("/internal").Subrouter()
	internalAPI.HandleFunc("/runners", runners.RegisterRunner).Methods("POST")

	runnersAPI := internalAPI.PathPrefix("/runners").Subrouter()
	runnersAPI.Use(runners.RunnerMiddleware)
	runnersAPI.Path("").HandlerFunc(runnerController.GetRunner).Methods("GET", "HEAD")
	runnersAPI.Path("").HandlerFunc(runnerController.UpdateRunner).Methods("PUT")
	runnersAPI.Path("").HandlerFunc(runners.UnregisterRunner).Methods("DELETE")

	// The built-in Galaxy server for ansible-galaxy. It accepts only the token of a running task.
	galaxyAPI := publicAPIRouter.PathPrefix("/galaxy").Subrouter()
	galaxyAPI.Use(galaxyController.TaskTokenMiddleware)
	// ansible-galaxy ends its addresses with a slash, and the server crops it before the router.
	galaxyAPI.Path("").HandlerFunc(galaxyController.GetAPIRoot).Methods("GET")
	galaxyAPI.Path("/").HandlerFunc(galaxyController.GetAPIRoot).Methods("GET")
	galaxyAPI.Path("/v3/collections/{namespace}/{name}{slash:/?}").HandlerFunc(galaxyController.GetCollection).Methods("GET")
	galaxyAPI.Path("/v3/collections/{namespace}/{name}/versions{slash:/?}").HandlerFunc(galaxyController.GetCollectionVersions).Methods("GET")
	galaxyAPI.Path("/v3/collections/{namespace}/{name}/versions/{version}{slash:/?}").HandlerFunc(galaxyController.GetCollectionVersion).Methods("GET")
	galaxyAPI.Path("/v3/artifacts/{filename}").HandlerFunc(galaxyController.DownloadCollection).Methods("GET")

	publicWebHookRouter := r.PathPrefix(webPath + "api").Subrouter()
	publicWebHookRouter.Use(StoreMiddleware, JSONMiddleware)
	publicWebHookRouter.Path("/integrations/{integration_alias}").HandlerFunc(
		integrationController.ReceiveIntegration).Methods("POST", "GET", "OPTIONS")

	terraformWebhookRouter := publicWebHookRouter.PathPrefix("/terraform").Subrouter()
	terraformWebhookRouter.Use(terraformController.TerraformInventoryAliasMiddleware)
	terraformWebhookRouter.Path("/{alias}").HandlerFunc(terraformController.GetTerraformState).Methods("GET")
	terraformWebhookRouter.Path("/{alias}").HandlerFunc(terraformController.AddTerraformState).Methods("POST")
	terraformWebhookRouter.Path("/{alias}").HandlerFunc(terraformController.LockTerraformState).Methods("LOCK")
	terraformWebhookRouter.Path("/{alias}").HandlerFunc(terraformController.UnlockTerraformState).Methods("UNLOCK")

	authenticatedWS := r.PathPrefix(webPath + "api").Subrouter()
	authenticatedWS.Use(JSONMiddleware, authenticationWithStore)
	authenticatedWS.Path("/ws").HandlerFunc(sockets.Handler).Methods("GET", "HEAD")

	authenticatedAPI := r.PathPrefix(webPath + "api").Subrouter()
	authenticatedAPI.Use(csrfProtectionMiddleware, StoreMiddleware, JSONMiddleware, globalRoleStoreMiddleware(globalRoleStore), authentication)

	authenticatedAPI.Path("/info").HandlerFunc(systemInfoController.GetSystemInfo).Methods("GET", "HEAD")

	// The subscription of the instance: reading it returns the key, so every route needs the permission.
	subscriptionAPI := authenticatedAPI.NewRoute().Subrouter()
	subscriptionAPI.Use(globalPermissionMiddleware(db.CanManageGlobalSubscription))
	subscriptionAPI.Path("/subscription").HandlerFunc(subscriptionController.Activate).Methods("POST")
	subscriptionAPI.Path("/subscription/refresh").HandlerFunc(subscriptionController.Refresh).Methods("POST")
	subscriptionAPI.Path("/subscription").HandlerFunc(subscriptionController.GetSubscription).Methods("GET")
	subscriptionAPI.Path("/subscription").HandlerFunc(subscriptionController.Delete).Methods("DELETE")

	authenticatedAPI.Path("/projects").HandlerFunc(projects.GetProjects).Methods("GET", "HEAD")
	authenticatedAPI.Path("/projects").HandlerFunc(projectsController.AddProject).Methods("POST")
	authenticatedAPI.Path("/projects/restore").HandlerFunc(backupController.Restore).Methods("POST")
	authenticatedAPI.Path("/events").HandlerFunc(getAllEvents).Methods("GET", "HEAD")
	authenticatedAPI.HandleFunc("/events/last", getLastEvents).Methods("GET", "HEAD")

	authenticatedAPI.Path("/users").HandlerFunc(usersController.GetUsers).Methods("GET", "HEAD")
	authenticatedAPI.Path("/users").Handler(
		globalPermissionMiddleware(db.CanManageGlobalUsers)(http.HandlerFunc(usersController.AddUser)),
	).Methods("POST")
	authenticatedAPI.Path("/user").HandlerFunc(userController.GetUser).Methods("GET", "HEAD")

	authenticatedAPI.Path("/apps").HandlerFunc(getApps).Methods("GET", "HEAD")

	// The tools a connection of the signed-in user would get, for the connection tabs; the MCP
	// controller answers it, as it alone knows the tool sets. The MCP endpoints above match their
	// exact paths only.
	authenticatedAPI.Path("/mcp/tools").Handler(mcpController.ToolsHandler()).Methods("GET", "HEAD")

	tokenAPI := authenticatedAPI.PathPrefix("/user").Subrouter()
	tokenAPI.Path("/tokens").HandlerFunc(userTokenController.GetTokens).Methods("GET", "HEAD")
	tokenAPI.Path("/tokens").HandlerFunc(userTokenController.CreateToken).Methods("POST")
	tokenAPI.HandleFunc("/tokens/{token_id}", userTokenController.DeleteToken).Methods("DELETE")
	tokenAPI.Path("/options").HandlerFunc(getUserOptions).Methods("GET", "HEAD")
	tokenAPI.Path("/options").HandlerFunc(setUserOption).Methods("POST")
	tokenAPI.Path("/identities/ldap").HandlerFunc(linkLdapIdentity).Methods("POST")

	auditAPI := authenticatedAPI.PathPrefix("/audit").Subrouter()
	auditAPI.Use(auditLogMiddleware)
	auditAPI.Path("/events").HandlerFunc(getAuditEvents(auditController.GetEvents)).Methods("GET")
	auditAPI.Path("/events/export").HandlerFunc(auditController.ExportEvents).Methods("GET")

	// Instance settings: options, apps, runners, cluster, active tasks.
	systemAPI := authenticatedAPI.NewRoute().Subrouter()
	systemAPI.Use(globalPermissionMiddleware(db.CanManageGlobalSystem))
	systemAPI.Path("/options").HandlerFunc(getOptions).Methods("GET", "HEAD")
	systemAPI.Path("/options").HandlerFunc(setOption).Methods("POST")
	systemAPI.Path("/admin/info").HandlerFunc(getAdminInfo).Methods("GET", "HEAD")

	systemAPI.Path("/cluster").HandlerFunc(getClusterStatus).Methods("GET", "HEAD")
	systemAPI.Path("/cluster/tasks").HandlerFunc(getClusterTasks).Methods("GET", "HEAD")
	systemAPI.Path("/cluster/tasks").HandlerFunc(clearClusterTasks).Methods("DELETE")

	systemAPI.Path("/runners").HandlerFunc(globalRunnerController.GetRunners).Methods("GET", "HEAD")
	systemAPI.Path("/runners").HandlerFunc(globalRunnerController.AddRunner).Methods("POST", "HEAD")
	systemAPI.Path("/runner_tags").HandlerFunc(globalRunnerController.GetRunnerTags).Methods("GET", "HEAD")

	systemAPI.Path("/cache").HandlerFunc(clearCache).Methods("DELETE", "HEAD")

	globalRunnersAPI := systemAPI.PathPrefix("/runners").Subrouter()
	globalRunnersAPI.Use(globalRunnerController.RunnerMiddleware)
	globalRunnersAPI.Path("/{runner_id}").HandlerFunc(globalRunnerController.GetRunner).Methods("GET", "HEAD")
	globalRunnersAPI.Path("/{runner_id}").HandlerFunc(globalRunnerController.UpdateRunner).Methods("PUT", "POST")
	globalRunnersAPI.Path("/{runner_id}/active").HandlerFunc(globalRunnerController.SetRunnerActive).Methods("POST")
	globalRunnersAPI.Path("/{runner_id}/registration-token").HandlerFunc(globalRunnerController.RegenerateRegistrationToken).Methods("POST")
	globalRunnersAPI.Path("/{runner_id}").HandlerFunc(globalRunnerController.DeleteRunner).Methods("DELETE")
	globalRunnersAPI.Path("/{runner_id}/cache").HandlerFunc(globalRunnerController.ClearRunnerCache).Methods("DELETE")

	systemAPI.Path("/role_mappings").HandlerFunc(roleMappingsController.GetMappings).Methods("GET", "HEAD")
	systemAPI.Path("/role_mappings").HandlerFunc(roleMappingsController.AddMapping).Methods("POST")
	systemAPI.Path("/role_mappings/groups").HandlerFunc(roleMappingsController.GetProviderGroups).Methods("GET", "HEAD")
	systemAPI.Path("/role_mappings/{mapping_id}").HandlerFunc(roleMappingsController.GetMapping).Methods("GET", "HEAD")
	systemAPI.Path("/role_mappings/{mapping_id}").HandlerFunc(roleMappingsController.UpdateMapping).Methods("PUT")
	systemAPI.Path("/role_mappings/{mapping_id}").HandlerFunc(roleMappingsController.DeleteMapping).Methods("DELETE")

	systemAPI.Path("/galaxy_collections").HandlerFunc(galaxyController.GetCollections).Methods("GET", "HEAD")
	systemAPI.Path("/galaxy_collections").HandlerFunc(galaxyController.UploadCollection).Methods("POST")
	systemAPI.Path("/galaxy_collections/{collection_id}").HandlerFunc(galaxyController.DeleteCollection).Methods("DELETE")

	appsAPI := systemAPI.PathPrefix("/apps").Subrouter()
	appsAPI.Use(appMiddleware)
	appsAPI.Path("/{app_id}").HandlerFunc(getApp).Methods("GET", "HEAD")
	appsAPI.Path("/{app_id}").HandlerFunc(setApp).Methods("PUT", "POST")
	appsAPI.Path("/{app_id}/active").HandlerFunc(setAppActive).Methods("POST")
	appsAPI.Path("/{app_id}").HandlerFunc(deleteApp).Methods("DELETE")

	systemAPI.Path("/hosts").HandlerFunc(hostController.GetHosts).Methods("GET", "HEAD")
	systemAPI.Path("/hosts/{host_id}").HandlerFunc(hostController.GetHost).Methods("GET", "HEAD")
	systemAPI.Path("/hosts/{host_id}/tasks").HandlerFunc(hostController.GetHostTasks).Methods("GET", "HEAD")
	systemAPI.Path("/hosts/{host_id}/decommission").HandlerFunc(hostController.DecommissionHost).Methods("POST")

	systemAPI.Path("/tasks").HandlerFunc(tasks.GetTasks).Methods("GET", "HEAD")
	tasksAPI := systemAPI.PathPrefix("/tasks").Subrouter()
	tasksAPI.Use(tasks.TaskMiddleware)
	tasksAPI.Path("/{task_id}").HandlerFunc(tasks.GetTasks).Methods("GET", "HEAD")
	tasksAPI.Path("/{task_id}").HandlerFunc(tasks.DeleteTask).Methods("DELETE")

	// Global roles and who holds them. The catalog route comes before the role routes so that "permissions"
	// is never read as a slug.
	rolesAdminAPI := authenticatedAPI.NewRoute().Subrouter()
	rolesAdminAPI.Use(globalPermissionMiddleware(db.CanManageGlobalRoles))
	rolesAdminAPI.Path("/roles").HandlerFunc(rolesController.GetRoles).Methods("GET", "HEAD")
	rolesAdminAPI.Path("/roles").HandlerFunc(rolesController.AddRole).Methods("POST", "HEAD")

	rolesAPI := rolesAdminAPI.PathPrefix("/roles").Subrouter()
	rolesAPI.Path("/{role_slug}").HandlerFunc(rolesController.GetGlobalRole).Methods("GET", "HEAD")
	rolesAPI.Path("/{role_slug}").HandlerFunc(rolesController.UpdateRole).Methods("PUT", "POST")
	rolesAPI.Path("/{role_slug}").HandlerFunc(rolesController.DeleteRole).Methods("DELETE")

	// The catalog goes first so that "permissions" is never read as a role id.
	rolesAdminAPI.Path("/global-roles/permissions").HandlerFunc(globalRolesController.GetGlobalPermissionCatalog).Methods("GET", "HEAD")
	rolesAdminAPI.Path("/global-roles").HandlerFunc(globalRolesController.GetGlobalRoles).Methods("GET", "HEAD")
	rolesAdminAPI.Path("/global-roles").HandlerFunc(globalRolesController.AddGlobalRole).Methods("POST")

	globalRolesAPI := rolesAdminAPI.PathPrefix("/global-roles").Subrouter()
	globalRolesAPI.Path("/{role_id}").HandlerFunc(globalRolesController.GetGlobalRole).Methods("GET", "HEAD")
	globalRolesAPI.Path("/{role_id}").HandlerFunc(globalRolesController.UpdateGlobalRole).Methods("PUT", "POST")
	globalRolesAPI.Path("/{role_id}").HandlerFunc(globalRolesController.DeleteGlobalRole).Methods("DELETE")

	globalRoleAssignmentsAPI := rolesAdminAPI.PathPrefix("/users/{user_id}/global-roles").Subrouter()
	globalRoleAssignmentsAPI.Path("").HandlerFunc(globalRolesController.GetGlobalRoleAssignments).Methods("GET", "HEAD")
	globalRoleAssignmentsAPI.Path("").HandlerFunc(globalRolesController.AddGlobalRoleAssignment).Methods("POST")
	globalRoleAssignmentsAPI.Path("/{assignment_id}").HandlerFunc(globalRolesController.DeleteGlobalRoleAssignment).Methods("DELETE")
	rolesAdminAPI.Path("/users/{user_id}/global-permissions").HandlerFunc(globalRolesController.GetEffectiveGlobalPermissions).Methods("GET", "HEAD")

	userUserAPI := authenticatedAPI.Path("/users/{user_id}").Subrouter()
	userUserAPI.Use(usersController.ReadonlyUserMiddleware)
	userUserAPI.Methods("GET", "HEAD").HandlerFunc(userController.GetUser)

	userAPI := authenticatedAPI.Path("/users/{user_id}").Subrouter()
	userAPI.Use(usersController.GetUserMiddleware)

	userAPI.Methods("PUT").HandlerFunc(usersController.UpdateUser)
	userAPI.Methods("DELETE").HandlerFunc(usersController.DeleteUser)

	userPasswordAPI := authenticatedAPI.PathPrefix("/users/{user_id}").Subrouter()
	userPasswordAPI.Use(usersController.GetUserMiddleware)
	userPasswordAPI.Path("/password").HandlerFunc(usersController.UpdateUserPassword).Methods("POST")
	userPasswordAPI.Path("/2fas/totp").HandlerFunc(usersController.EnableTotp).Methods("POST")
	userPasswordAPI.Path("/2fas/totp/{totp_id}/qr").HandlerFunc(usersController.TotpQr).Methods("GET")
	userPasswordAPI.Path("/2fas/totp/{totp_id}").HandlerFunc(usersController.DisableTotp).Methods("DELETE")
	userPasswordAPI.Path("/identities").HandlerFunc(usersController.GetUserIdentities).Methods("GET", "HEAD")
	userPasswordAPI.Path("/identities/{type}/{provider}").HandlerFunc(usersController.DeleteUserIdentity).Methods("DELETE")

	projectGet := authenticatedAPI.Path("/project/{project_id}").Subrouter()
	projectGet.Use(projects.ProjectMiddleware)
	projectGet.Methods("GET", "HEAD").HandlerFunc(projects.GetProject)

	//
	// Start and Stop tasks
	projectTaskStart := authenticatedAPI.PathPrefix("/project/{project_id}").Subrouter()
	projectTaskStart.Use(projects.ProjectMiddleware, taskController.NewTaskMiddleware, taskController.GetTaskPermissionsMiddleware, projects.GetMustCanMiddleware(db.CanRunProjectTasks))
	projectTaskStart.Path("/tasks").HandlerFunc(taskController.AddTask).Methods("POST")

	projectTaskStop := authenticatedAPI.PathPrefix("/project/{project_id}").Subrouter()
	projectTaskStop.Use(projects.ProjectMiddleware, taskController.GetTaskMiddleware, taskController.GetTaskPermissionsMiddleware, projects.GetMustCanMiddleware(db.CanRunProjectTasks))
	projectTaskStop.HandleFunc("/tasks/{task_id}/stop", taskController.StopTask).Methods("POST")
	projectTaskStop.HandleFunc("/tasks/{task_id}/confirm", taskController.ConfirmTask).Methods("POST")
	projectTaskStop.HandleFunc("/tasks/{task_id}/reject", taskController.RejectTask).Methods("POST")

	//
	// Project resources CRUD
	//
	// Any member reads these: the lists answer only what the member may see
	projectMemberAPI := authenticatedAPI.PathPrefix("/project/{project_id}").Subrouter()
	projectMemberAPI.Use(projects.ProjectMiddleware)
	projectMemberAPI.Path("/role").HandlerFunc(projects.GetUserRole).Methods("GET", "HEAD")
	projectMemberAPI.Path("/tasks").HandlerFunc(taskController.GetAllTasks).Methods("GET", "HEAD")
	projectMemberAPI.HandleFunc("/tasks/last", taskController.GetLastTasks).Methods("GET", "HEAD")
	projectMemberAPI.Path("/stats").HandlerFunc(taskController.GetTaskStats).Methods("GET", "HEAD")
	projectMemberAPI.Path("/templates").HandlerFunc(projects.GetTemplates).Methods("GET", "HEAD")
	projectMemberAPI.Path("/workflows").HandlerFunc(workflowController.GetWorkflows).Methods("GET", "HEAD")
	projectMemberAPI.Path("/views").HandlerFunc(projects.GetViews).Methods("GET", "HEAD")
	projectMemberAPI.Path("/roles/all").HandlerFunc(rolesController.GetProjectAndSharedRoles).Methods("GET", "HEAD")

	projectMemberViews := projectMemberAPI.PathPrefix("/views").Subrouter()
	projectMemberViews.Use(projects.ViewMiddleware)
	projectMemberViews.HandleFunc("/{view_id}/templates", projects.GetViewTemplates).Methods("GET", "HEAD")

	projectUserAPI := authenticatedAPI.PathPrefix("/project/{project_id}").Subrouter()
	projectUserAPI.Use(projects.ProjectMiddleware, projects.GetMustCanMiddleware(db.CanManageProjectResources))

	projectUserAPI.Path("/events").HandlerFunc(getAllEvents).Methods("GET", "HEAD")
	projectUserAPI.HandleFunc("/events/last", getLastEvents).Methods("GET", "HEAD")

	projectUserAPI.Path("/users").HandlerFunc(projects.GetUsers).Methods("GET", "HEAD")

	projectUserAPI.Path("/keys").HandlerFunc(projects.GetKeys).Methods("GET", "HEAD")
	projectUserAPI.Path("/keys").HandlerFunc(keyController.AddKey).Methods("POST")

	projectUserAPI.Path("/secret_storages").HandlerFunc(secretStorageController.GetSecretStorages).Methods("GET", "HEAD")
	projectUserAPI.Path("/secret_storages").HandlerFunc(secretStorageController.Add).Methods("POST")

	projectUserAPI.Path("/repositories").HandlerFunc(projects.GetRepositories).Methods("GET", "HEAD")
	projectUserAPI.Path("/repositories").HandlerFunc(projects.AddRepository).Methods("POST")

	projectUserAPI.Path("/host_configs").HandlerFunc(projects.GetHostConfigs).Methods("GET", "HEAD")
	projectUserAPI.Path("/host_configs").HandlerFunc(projects.AddHostConfig).Methods("POST")

	projectUserAPI.Path("/inventory").HandlerFunc(projects.GetInventory).Methods("GET", "HEAD")
	projectUserAPI.Path("/inventory").HandlerFunc(projects.AddInventory).Methods("POST")

	projectUserAPI.Path("/environment").HandlerFunc(projects.GetEnvironment).Methods("GET", "HEAD")
	projectUserAPI.Path("/environment").HandlerFunc(environmentController.AddEnvironment).Methods("POST")

	projectUserAPI.Path("/templates").HandlerFunc(projects.AddTemplate).Methods("POST")

	projectUserAPI.Path("/schedules").HandlerFunc(projects.GetProjectSchedules).Methods("GET", "HEAD")
	projectUserAPI.Path("/schedules").HandlerFunc(scheduleController.AddSchedule).Methods("POST")
	projectUserAPI.Path("/schedules/validate").HandlerFunc(projects.ValidateScheduleCronFormat).Methods("POST")

	projectUserAPI.Path("/views").HandlerFunc(projects.AddView).Methods("POST")
	projectUserAPI.Path("/views/positions").HandlerFunc(projects.SetViewPositions).Methods("POST")

	projectUserAPI.Path("/endpoints").HandlerFunc(projects.GetEndpoints).Methods("GET", "HEAD")
	projectUserAPI.Path("/endpoints").HandlerFunc(projects.AddEndpoint).Methods("POST")
	projectUserAPI.Path("/integration_groups").HandlerFunc(projects.GetIntegrationGroups).Methods("GET", "HEAD")
	projectUserAPI.Path("/integration_groups").HandlerFunc(projects.AddIntegrationGroup).Methods("POST")
	projectUserAPI.Path("/integrations").HandlerFunc(projects.GetIntegrations).Methods("GET", "HEAD")
	projectUserAPI.Path("/integrations").HandlerFunc(projectIntegrationController.AddIntegration).Methods("POST")
	projectUserAPI.Path("/backup").HandlerFunc(backupController.GetBackup).Methods("GET", "HEAD")
	projectUserAPI.Path("/notifications/test").HandlerFunc(projectController.SendTestNotification).Methods("POST")

	projectUserAPI.Path("/runners").HandlerFunc(projectRunnerController.GetRunners).Methods("GET", "HEAD")
	projectUserAPI.Path("/runners").HandlerFunc(projectRunnerController.AddRunner).Methods("POST")
	projectUserAPI.Path("/runner_tags").HandlerFunc(projectRunnerController.GetRunnerTags).Methods("GET", "HEAD")

	projectRunnersAPI := projectUserAPI.PathPrefix("/runners").Subrouter()
	projectRunnersAPI.Use(projectRunnerController.RunnerMiddleware)
	projectRunnersAPI.Path("/{runner_id}").HandlerFunc(projectRunnerController.GetRunner).Methods("GET", "HEAD")
	projectRunnersAPI.Path("/{runner_id}").HandlerFunc(projectRunnerController.UpdateRunner).Methods("PUT", "POST")
	projectRunnersAPI.Path("/{runner_id}/active").HandlerFunc(projectRunnerController.SetRunnerActive).Methods("POST")
	projectRunnersAPI.Path("/{runner_id}/registration-token").HandlerFunc(projectRunnerController.RegenerateRegistrationToken).Methods("POST")
	projectRunnersAPI.Path("/{runner_id}").HandlerFunc(projectRunnerController.DeleteRunner).Methods("DELETE")
	projectRunnersAPI.Path("/{runner_id}/cache").HandlerFunc(projectRunnerController.ClearRunnerCache).Methods("DELETE")

	projectUserAPI.Path("/roles").HandlerFunc(rolesController.GetProjectRoles).Methods("GET", "HEAD")
	projectUserAPI.Path("/roles").HandlerFunc(rolesController.AddProjectRole).Methods("POST")

	projectRolesAPI := projectUserAPI.PathPrefix("/roles").Subrouter()
	projectRolesAPI.Path("/{role_slug}").HandlerFunc(rolesController.GetProjectRole).Methods("GET", "HEAD")
	projectRolesAPI.Path("/{role_slug}").HandlerFunc(rolesController.UpdateProjectRole).Methods("PUT", "POST")
	projectRolesAPI.Path("/{role_slug}").HandlerFunc(rolesController.DeleteProjectRole).Methods("DELETE")

	//
	// Updating and deleting project
	projectAdminAPI := authenticatedAPI.Path("/project/{project_id}").Subrouter()
	projectAdminAPI.Use(projects.ProjectMiddleware, projects.GetMustCanMiddleware(db.CanUpdateProject))
	projectAdminAPI.Methods("PUT").HandlerFunc(projectController.UpdateProject)
	projectAdminAPI.Methods("DELETE").HandlerFunc(projectController.DeleteProject)

	meAPI := authenticatedAPI.Path("/project/{project_id}/me").Subrouter()
	meAPI.Use(projects.ProjectMiddleware)
	meAPI.HandleFunc("", projects.LeftProject).Methods("DELETE")

	cacheAPI := authenticatedAPI.Path("/project/{project_id}/cache").Subrouter()
	cacheAPI.Use(projects.ProjectMiddleware)
	cacheAPI.HandleFunc("", projects.ClearCache).Methods("DELETE")

	//
	// Manage project users
	projectAdminUsersAPI := authenticatedAPI.PathPrefix("/project/{project_id}").Subrouter()

	projectAdminUsersAPI.Use(projects.ProjectMiddleware, projects.GetMustCanMiddleware(db.CanManageProjectUsers))
	projectAdminUsersAPI.Path("/users").HandlerFunc(projects.AddUser).Methods("POST")

	projectUserManagement := projectAdminUsersAPI.PathPrefix("/users").Subrouter()
	projectUserManagement.Use(projects.UserMiddleware)

	projectUserManagement.HandleFunc("/{user_id}", projects.GetUsers).Methods("GET", "HEAD")
	projectUserManagement.HandleFunc("/{user_id}", projects.UpdateUser).Methods("PUT")
	projectUserManagement.HandleFunc("/{user_id}", projects.RemoveUser).Methods("DELETE")

	//
	// Project resources CRUD (continue)
	projectKeyManagement := projectUserAPI.PathPrefix("/keys").Subrouter()
	projectKeyManagement.Use(projects.KeyMiddleware)

	projectKeyManagement.HandleFunc("/{key_id}", projects.GetKeys).Methods("GET", "HEAD")
	projectKeyManagement.HandleFunc("/{key_id}/refs", projects.GetKeyRefs).Methods("GET", "HEAD")
	projectKeyManagement.HandleFunc("/{key_id}", keyController.UpdateKey).Methods("PUT")
	projectKeyManagement.HandleFunc("/{key_id}", keyController.RemoveKey).Methods("DELETE")

	projectSecretStorageManagement := projectUserAPI.PathPrefix("/secret_storages").Subrouter()
	projectSecretStorageManagement.Use(projects.SecretStorageMiddleware)
	projectSecretStorageManagement.HandleFunc("/{storage_id}", secretStorageController.GetSecretStorage).Methods("GET", "HEAD")
	projectSecretStorageManagement.HandleFunc("/{storage_id}/refs", secretStorageController.GetRefs).Methods("GET", "HEAD")
	projectSecretStorageManagement.HandleFunc("/{storage_id}", secretStorageController.Update).Methods("PUT")
	projectSecretStorageManagement.HandleFunc("/{storage_id}", secretStorageController.Remove).Methods("DELETE")
	projectSecretStorageManagement.HandleFunc("/{storage_id}/sync", secretStorageController.SyncSecrets).Methods("POST")

	projectRepoManagement := projectUserAPI.PathPrefix("/repositories").Subrouter()
	projectRepoManagement.Use(projects.RepositoryMiddleware)

	projectRepoManagement.HandleFunc("/{repository_id}", projects.GetRepositories).Methods("GET", "HEAD")
	projectRepoManagement.HandleFunc("/{repository_id}/refs", projects.GetRepositoryRefs).Methods("GET", "HEAD")
	projectRepoManagement.HandleFunc("/{repository_id}", projects.UpdateRepository).Methods("PUT")
	projectRepoManagement.HandleFunc("/{repository_id}", projects.RemoveRepository).Methods("DELETE")
	projectRepoManagement.HandleFunc("/{repository_id}/branches", repositoryController.GetRepositoryBranches).Methods("GET", "HEAD")
	projectRepoManagement.HandleFunc("/{repository_id}/playbooks", repositoryController.GetRepositoryPlaybooks).Methods("GET", "HEAD")

	projectHostConfigManagement := projectUserAPI.PathPrefix("/host_configs").Subrouter()
	projectHostConfigManagement.Use(projects.HostConfigMiddleware)

	projectHostConfigManagement.HandleFunc("/{host_config_id}", projects.GetHostConfigs).Methods("GET", "HEAD")
	projectHostConfigManagement.HandleFunc("/{host_config_id}", projects.UpdateHostConfig).Methods("PUT")
	projectHostConfigManagement.HandleFunc("/{host_config_id}", projects.RemoveHostConfig).Methods("DELETE")

	projectInventoryManagement := projectUserAPI.PathPrefix("/inventory").Subrouter()
	projectInventoryManagement.Use(projects.InventoryMiddleware)

	projectInventoryManagement.HandleFunc("/{inventory_id}", projects.GetInventory).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/refs", projects.GetInventoryRefs).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}", projects.UpdateInventory).Methods("PUT")
	projectInventoryManagement.HandleFunc("/{inventory_id}", projects.RemoveInventory).Methods("DELETE")

	projectInventoryManagement.HandleFunc("/{inventory_id}/variables", projects.SetInventoryVariables).Methods("PUT")

	projectInventoryManagement.HandleFunc("/{inventory_id}/hosts", projects.GetInventoryHosts).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/hosts", projects.AddInventoryHost).Methods("POST")
	projectInventoryManagement.HandleFunc("/{inventory_id}/hosts/{inventory_host_id}", projects.GetInventoryHost).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/hosts/{inventory_host_id}", projects.UpdateInventoryHost).Methods("PUT")
	projectInventoryManagement.HandleFunc("/{inventory_id}/hosts/{inventory_host_id}", projects.RemoveInventoryHost).Methods("DELETE")
	projectInventoryManagement.HandleFunc("/{inventory_id}/hosts/{inventory_host_id}/enabled", projects.SetInventoryHostEnabled).Methods("PUT")
	projectInventoryManagement.HandleFunc("/{inventory_id}/host_groups", projects.SetInventoryHostGroups).Methods("PUT")

	projectInventoryManagement.HandleFunc("/{inventory_id}/groups", projects.GetInventoryGroups).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/groups", projects.AddInventoryGroup).Methods("POST")
	projectInventoryManagement.HandleFunc("/{inventory_id}/groups/{inventory_group_id}", projects.GetInventoryGroup).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/groups/{inventory_group_id}", projects.UpdateInventoryGroup).Methods("PUT")
	projectInventoryManagement.HandleFunc("/{inventory_id}/groups/{inventory_group_id}", projects.RemoveInventoryGroup).Methods("DELETE")

	projectInventoryManagement.HandleFunc("/{inventory_id}/sources", inventorySourceController.GetInventorySources).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/sources", inventorySourceController.AddInventorySource).Methods("POST")
	projectInventoryManagement.HandleFunc("/{inventory_id}/sources/check", inventorySourceController.CheckInventorySource).Methods("POST")
	projectInventoryManagement.HandleFunc("/{inventory_id}/sources/{inventory_source_id}", inventorySourceController.GetInventorySource).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/sources/{inventory_source_id}", inventorySourceController.UpdateInventorySource).Methods("PUT")
	projectInventoryManagement.HandleFunc("/{inventory_id}/sources/{inventory_source_id}", inventorySourceController.RemoveInventorySource).Methods("DELETE")
	projectInventoryManagement.HandleFunc("/{inventory_id}/sources/{inventory_source_id}/sync", inventorySourceController.SyncInventorySource).Methods("POST")

	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/aliases", terraformInventoryController.GetTerraformInventoryAliases).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/aliases", terraformInventoryController.AddTerraformInventoryAlias).Methods("POST")
	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/aliases/{alias_id}", terraformInventoryController.GetTerraformInventoryAlias).Methods("GET")
	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/aliases/{alias_id}", terraformInventoryController.DeleteTerraformInventoryAlias).Methods("DELETE")
	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/aliases/{alias_id}", terraformInventoryController.SetTerraformInventoryAliasAccessKey).Methods("PUT")

	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/states", terraformInventoryController.GetTerraformInventoryStates).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/states/latest", terraformInventoryController.GetTerraformInventoryLatestState).Methods("GET", "HEAD")
	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/states/{state_id}", terraformInventoryController.GetTerraformInventoryState).Methods("GET")
	projectInventoryManagement.HandleFunc("/{inventory_id}/terraform/states/{state_id}", terraformInventoryController.DeleteTerraformInventoryState).Methods("DELETE")

	projectEnvManagement := projectUserAPI.PathPrefix("/environment").Subrouter()
	projectEnvManagement.Use(environmentController.EnvironmentMiddleware)

	projectEnvManagement.HandleFunc("/{environment_id}", projects.GetEnvironment).Methods("GET", "HEAD")
	projectEnvManagement.HandleFunc("/{environment_id}/refs", projects.GetEnvironmentRefs).Methods("GET", "HEAD")
	projectEnvManagement.HandleFunc("/{environment_id}", environmentController.UpdateEnvironment).Methods("PUT")
	projectEnvManagement.HandleFunc("/{environment_id}", environmentController.RemoveEnvironment).Methods("DELETE")
	projectEnvManagement.HandleFunc("/{environment_id}/sync", environmentController.SyncEnvironment).Methods("POST")

	//
	// Objects load before the verb check: a template, workflow or task the member may not read is not there
	projectTmplManagement := authenticatedAPI.PathPrefix("/project/{project_id}/templates").Subrouter()
	projectTmplManagement.Use(projects.ProjectMiddleware, projects.TemplatesMiddleware, projects.GetMustCanMiddleware(db.CanManageProjectResources))

	projectTmplManagement.HandleFunc("/{template_id}", projects.UpdateTemplate).Methods("PUT")
	projectTmplManagement.HandleFunc("/{template_id}/description", projects.UpdateTemplateDescription).Methods("PUT")
	projectTmplManagement.HandleFunc("/{template_id}", projects.RemoveTemplate).Methods("DELETE")
	projectTmplManagement.HandleFunc("/{template_id}", projects.GetTemplate).Methods("GET")
	projectTmplManagement.HandleFunc("/{template_id}/refs", projects.GetTemplateRefs).Methods("GET", "HEAD")
	projectTmplManagement.HandleFunc("/{template_id}/tasks", taskController.GetAllTasks).Methods("GET")
	projectTmplManagement.HandleFunc("/{template_id}/tasks/last", taskController.GetLastTasks).Methods("GET")
	projectTmplManagement.HandleFunc("/{template_id}/schedules", projects.GetTemplateSchedules).Methods("GET")
	projectTmplManagement.HandleFunc("/{template_id}/stats", taskController.GetTaskStats).Methods("GET")
	projectTmplManagement.HandleFunc("/{template_id}/stop_all_tasks", taskController.StopAllTasks).Methods("POST")

	projectTmplManagement.HandleFunc("/{template_id}/perms", templateController.GetTemplatePerms).Methods("GET")
	projectTmplManagement.HandleFunc("/{template_id}/perms", templateController.AddTemplatePerm).Methods("POST")
	projectTmplManagement.HandleFunc("/{template_id}/perms/{perm_id}", templateController.GetTemplatePerm).Methods("GET")
	projectTmplManagement.HandleFunc("/{template_id}/perms/{perm_id}", templateController.UpdateTemplatePerm).Methods("PUT")
	projectTmplManagement.HandleFunc("/{template_id}/perms/{perm_id}", templateController.DeleteTemplatePerm).Methods("DELETE")

	projectTmplInvManagement := projectTmplManagement.PathPrefix("/{template_id}/inventory").Subrouter()
	projectTmplInvManagement.Use(projects.InventoryMiddleware)
	projectTmplInvManagement.HandleFunc("/{inventory_id}/set_default", projects.SetTemplateInventory).Methods("POST")
	projectTmplInvManagement.HandleFunc("/{inventory_id}/attach", projects.AttachInventory).Methods("POST")
	projectTmplInvManagement.HandleFunc("/{inventory_id}/detach", projects.DetachInventory).Methods("POST")

	//
	// Workflows have verbs of their own
	projectWorkflowAPI := authenticatedAPI.PathPrefix("/project/{project_id}").Subrouter()
	projectWorkflowAPI.Use(projects.ProjectMiddleware, projects.GetMustCanMiddleware(db.CanEditWorkflows))
	projectWorkflowAPI.Path("/workflows").HandlerFunc(workflowController.AddWorkflow).Methods("POST")

	projectWorkflowManagement := authenticatedAPI.PathPrefix("/project/{project_id}/workflows").Subrouter()
	projectWorkflowManagement.Use(projects.ProjectMiddleware, workflowMiddlewareController.WorkflowsMiddleware, projects.GetMustCanMiddleware(db.CanEditWorkflows))
	projectWorkflowManagement.HandleFunc("/{workflow_id}", workflowController.UpdateWorkflow).Methods("PUT")
	projectWorkflowManagement.HandleFunc("/{workflow_id}", workflowController.RemoveWorkflow).Methods("DELETE")
	projectWorkflowManagement.HandleFunc("/{workflow_id}", workflowController.GetWorkflow).Methods("GET")
	projectWorkflowManagement.HandleFunc("/{workflow_id}/revisions", workflowController.GetWorkflowRevisions).Methods("GET", "HEAD")
	projectWorkflowManagement.HandleFunc("/{workflow_id}/revisions/{revision_id}", workflowController.GetWorkflowRevision).Methods("GET", "HEAD")

	projectWorkflowManagement.HandleFunc("/{workflow_id}/perms", workflowPermController.GetWorkflowPerms).Methods("GET")
	projectWorkflowManagement.HandleFunc("/{workflow_id}/perms", workflowPermController.AddWorkflowPerm).Methods("POST")
	projectWorkflowManagement.HandleFunc("/{workflow_id}/perms/{perm_id}", workflowPermController.GetWorkflowPerm).Methods("GET")
	projectWorkflowManagement.HandleFunc("/{workflow_id}/perms/{perm_id}", workflowPermController.UpdateWorkflowPerm).Methods("PUT")
	projectWorkflowManagement.HandleFunc("/{workflow_id}/perms/{perm_id}", workflowPermController.DeleteWorkflowPerm).Methods("DELETE")

	projectWorkflowRunAPI := authenticatedAPI.PathPrefix("/project/{project_id}/workflows").Subrouter()
	projectWorkflowRunAPI.Use(projects.ProjectMiddleware, workflowMiddlewareController.WorkflowsMiddleware, projects.GetMustCanMiddleware(db.CanRunWorkflows))
	projectWorkflowRunAPI.HandleFunc("/{workflow_id}/runs", workflowController.RunWorkflow).Methods("POST")
	projectWorkflowRunAPI.HandleFunc("/{workflow_id}/runs", workflowController.GetWorkflowRuns).Methods("GET", "HEAD")

	projectWorkflowRunManagement := projectWorkflowRunAPI.PathPrefix("/{workflow_id}/runs").Subrouter()
	projectWorkflowRunManagement.Use(workflowMiddlewareController.WorkflowRunsMiddleware)
	projectWorkflowRunManagement.HandleFunc("/{run_id}", workflowController.GetWorkflowRun).Methods("GET", "HEAD")
	projectWorkflowRunManagement.HandleFunc("/{run_id}/stop", workflowController.StopWorkflowRun).Methods("POST")
	projectWorkflowRunManagement.HandleFunc("/{run_id}/rerun", workflowController.RerunWorkflowRun).Methods("POST")
	projectWorkflowRunManagement.HandleFunc("/{run_id}/artifacts", workflowController.GetWorkflowRunArtifacts).Methods("GET", "HEAD")
	projectWorkflowRunManagement.HandleFunc("/{run_id}/approvals", workflowController.GetWorkflowApprovals).Methods("GET", "HEAD")

	projectWorkflowApprovalAPI := authenticatedAPI.PathPrefix("/project/{project_id}/workflows/{workflow_id}/runs/{run_id}/approvals").Subrouter()
	projectWorkflowApprovalAPI.Use(projects.ProjectMiddleware, workflowMiddlewareController.WorkflowsMiddleware, workflowMiddlewareController.WorkflowRunsMiddleware, projects.GetMustCanMiddleware(db.CanApproveWorkflows))
	projectWorkflowApprovalAPI.HandleFunc("/{node_id}", workflowController.ResolveWorkflowApproval).Methods("POST")

	projectTaskManagement := authenticatedAPI.PathPrefix("/project/{project_id}/tasks").Subrouter()
	projectTaskManagement.Use(projects.ProjectMiddleware, taskController.GetTaskMiddleware, taskController.GetTaskPermissionsMiddleware, projects.GetMustCanMiddleware(db.CanManageProjectResources))

	projectTaskManagement.HandleFunc("/{task_id}/output", taskController.GetTaskOutput).Methods("GET", "HEAD")
	projectTaskManagement.HandleFunc("/{task_id}/raw_output", taskController.GetTaskRawOutput).Methods("GET", "HEAD")
	projectTaskManagement.HandleFunc("/{task_id}", taskController.GetTask).Methods("GET", "HEAD")
	projectTaskManagement.HandleFunc("/{task_id}", taskController.RemoveTask).Methods("DELETE")
	projectTaskManagement.HandleFunc("/{task_id}/stages", taskController.GetTaskStages).Methods("GET", "HEAD")
	projectTaskManagement.HandleFunc("/{task_id}/ansible/hosts", taskController.GetAnsibleTaskHosts).Methods("GET", "HEAD")
	projectTaskManagement.HandleFunc("/{task_id}/ansible/errors", taskController.GetAnsibleTaskErrors).Methods("GET", "HEAD")

	projectHostsAPI := authenticatedAPI.PathPrefix("/project/{project_id}/hosts").Subrouter()
	projectHostsAPI.Use(projects.ProjectMiddleware, projects.GetMustCanMiddleware(db.CanReadProject))
	projectHostsAPI.HandleFunc("", hostController.GetProjectHosts).Methods("GET", "HEAD")
	projectHostsAPI.HandleFunc("/{host_id}", hostController.GetProjectHost).Methods("GET", "HEAD")
	projectHostsAPI.HandleFunc("/{host_id}/tasks", hostController.GetProjectHostTasks).Methods("GET", "HEAD")

	projectScheduleManagement := projectUserAPI.PathPrefix("/schedules").Subrouter()
	projectScheduleManagement.Use(projects.SchedulesMiddleware)
	projectScheduleManagement.HandleFunc("/{schedule_id}", projects.GetSchedule).Methods("GET", "HEAD")
	projectScheduleManagement.HandleFunc("/{schedule_id}", scheduleController.UpdateSchedule).Methods("PUT")
	projectScheduleManagement.HandleFunc("/{schedule_id}/active", projects.SetScheduleActive).Methods("PUT")
	projectScheduleManagement.HandleFunc("/{schedule_id}", projects.RemoveSchedule).Methods("DELETE")

	projectViewManagement := projectUserAPI.PathPrefix("/views").Subrouter()
	projectViewManagement.Use(projects.ViewMiddleware)
	projectViewManagement.HandleFunc("/{view_id}", projects.GetViews).Methods("GET", "HEAD")
	projectViewManagement.HandleFunc("/{view_id}", projects.UpdateView).Methods("PUT")
	projectViewManagement.HandleFunc("/{view_id}", projects.RemoveView).Methods("DELETE")

	// Webhook endpoints: the public URLs (aliases) and the auth they are checked with.
	projectEndpointsAPI := projectUserAPI.PathPrefix("/endpoints").Subrouter()
	projectEndpointsAPI.Use(projects.ProjectMiddleware, projects.EndpointMiddleware)
	projectEndpointsAPI.HandleFunc("/{endpoint_id}", projects.GetEndpoint).Methods("GET", "HEAD")
	projectEndpointsAPI.HandleFunc("/{endpoint_id}", projects.UpdateEndpoint).Methods("PUT")
	projectEndpointsAPI.HandleFunc("/{endpoint_id}", projects.DeleteEndpoint).Methods("DELETE")
	projectEndpointsAPI.HandleFunc("/{endpoint_id}/refs", projects.GetEndpointRefs).Methods("GET", "HEAD")
	projectEndpointsAPI.HandleFunc("/{endpoint_id}/aliases", projects.GetEndpointAliases).Methods("GET", "HEAD")
	projectEndpointsAPI.HandleFunc("/{endpoint_id}/aliases", projects.AddEndpointAlias).Methods("POST")
	projectEndpointsAPI.HandleFunc("/{endpoint_id}/aliases/{alias_id}", projects.RemoveEndpointAlias).Methods("DELETE")

	// Integration groups: the integrations that run from one endpoint. A separate
	// prefix, so "groups" is never read as an integration id.
	projectIntegrationGroupsAPI := projectUserAPI.PathPrefix("/integration_groups").Subrouter()
	projectIntegrationGroupsAPI.Use(projects.ProjectMiddleware, projects.IntegrationGroupMiddleware)
	projectIntegrationGroupsAPI.HandleFunc("/{group_id}", projects.GetIntegrationGroup).Methods("GET", "HEAD")
	projectIntegrationGroupsAPI.HandleFunc("/{group_id}", projects.UpdateIntegrationGroup).Methods("PUT")
	projectIntegrationGroupsAPI.HandleFunc("/{group_id}", projects.DeleteIntegrationGroup).Methods("DELETE")
	projectIntegrationGroupsAPI.HandleFunc("/{group_id}/refs", projects.GetIntegrationGroupRefs).Methods("GET", "HEAD")
	projectIntegrationGroupsAPI.HandleFunc("/{group_id}/integrations", projects.GetIntegrationGroupIntegrations).Methods("GET", "HEAD")

	// The call history is project-wide, so it must stay out of the {integration_id} subrouter below.
	projectIntegrationCallsAPI := projectUserAPI.PathPrefix("/integrations").Subrouter()
	projectIntegrationCallsAPI.Use(projects.ProjectMiddleware)
	projectIntegrationCallsAPI.HandleFunc("/calls", projectIntegrationCallController.GetIntegrationCalls).Methods("GET", "HEAD")
	projectIntegrationCallsAPI.HandleFunc("/calls/{call_id}", projectIntegrationCallController.GetIntegrationCall).Methods("GET", "HEAD")

	projectIntegrationsAPI := projectUserAPI.PathPrefix("/integrations").Subrouter()
	projectIntegrationsAPI.Use(projects.ProjectMiddleware, projects.IntegrationMiddleware)
	projectIntegrationsAPI.HandleFunc("/{integration_id}", projectIntegrationController.UpdateIntegration).Methods("PUT")
	projectIntegrationsAPI.HandleFunc("/{integration_id}", projects.DeleteIntegration).Methods("DELETE")
	projectIntegrationsAPI.HandleFunc("/{integration_id}", projects.GetIntegration).Methods("GET")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/refs", projects.GetIntegrationRefs).Methods("GET", "HEAD")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/matchers", projects.GetIntegrationMatchers).Methods("GET", "HEAD")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/matchers", projects.AddIntegrationMatcher).Methods("POST")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/values", projects.GetIntegrationExtractValues).Methods("GET", "HEAD")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/values", projects.AddIntegrationExtractValue).Methods("POST")

	projectIntegrationsAPI.HandleFunc("/{integration_id}/matchers/{matcher_id}", projects.GetIntegrationMatcher).Methods("GET", "HEAD")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/matchers/{matcher_id}", projects.UpdateIntegrationMatcher).Methods("PUT")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/matchers/{matcher_id}", projects.DeleteIntegrationMatcher).Methods("DELETE")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/matchers/{matcher_id}/refs", projects.GetIntegrationMatcherRefs).Methods("GET", "HEAD")

	projectIntegrationsAPI.HandleFunc("/{integration_id}/values/{value_id}", projects.GetIntegrationExtractValue).Methods("GET", "HEAD")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/values/{value_id}", projects.UpdateIntegrationExtractValue).Methods("PUT")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/values/{value_id}", projects.DeleteIntegrationExtractValue).Methods("DELETE")
	projectIntegrationsAPI.HandleFunc("/{integration_id}/values/{value_id}/refs", projects.GetIntegrationExtractValueRefs).Methods("GET")

	if os.Getenv("DEBUG") == "1" {
		defer debugPrintRoutes(r)
	}

	return r
}

func debugPrintRoutes(r *mux.Router) {
	err := r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		pathTemplate, err := route.GetPathTemplate()
		if err == nil {
			fmt.Println("ROUTE:", pathTemplate)
		}
		pathRegexp, err := route.GetPathRegexp()
		if err == nil {
			fmt.Println("Path regexp:", pathRegexp)
		}
		queriesTemplates, err := route.GetQueriesTemplates()
		if err == nil {
			fmt.Println("Queries templates:", strings.Join(queriesTemplates, ","))
		}
		queriesRegexps, err := route.GetQueriesRegexp()
		if err == nil {
			fmt.Println("Queries regexps:", strings.Join(queriesRegexps, ","))
		}
		methods, err := route.GetMethods()
		if err == nil {
			fmt.Println("Methods:", strings.Join(methods, ","))
		}
		fmt.Println()
		return nil
	})

	if err != nil {
		fmt.Println(err)
	}
}

func servePublic(w http.ResponseWriter, r *http.Request) {
	webPath := "/"
	if util.WebHostURL != nil {
		webPath = util.WebHostURL.Path
		if !strings.HasSuffix(webPath, "/") {
			webPath += "/"
		}
	}

	reqPath := r.URL.Path
	apiPath := path.Join(webPath, "api")

	if reqPath == apiPath || strings.HasPrefix(reqPath, apiPath) {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}

	// Check if this is a request for the swagger UI
	swaggerPath := path.Join(webPath, "swagger")
	if reqPath == swaggerPath || reqPath == swaggerPath+"/" {
		serveFile(w, r, "swagger/index.html")
		return
	}

	if !strings.Contains(reqPath, ".") {
		serveFile(w, r, "index.html")
		return
	}

	newPath := strings.Replace(
		reqPath,
		webPath,
		"",
		1,
	)

	serveFile(w, r, newPath)
}

func serveFile(w http.ResponseWriter, r *http.Request, name string) {
	res, err := publicAssets.ReadFile(
		fmt.Sprintf("public/%s", name),
	)

	if err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusNotFound),
			http.StatusNotFound,
		)

		return
	}

	if util.WebHostURL != nil && name == "index.html" {
		baseURL := util.WebHostURL.String()

		if !strings.HasSuffix(baseURL, "/") {
			baseURL += "/"
		}

		res = []byte(
			strings.Replace(
				string(res),
				`<base href="/">`,
				fmt.Sprintf(`<base href="%s">`, baseURL),
				1,
			),
		)
	}

	if !strings.HasSuffix(name, ".html") {
		w.Header().Add(
			"Cache-Control",
			fmt.Sprintf("max-age=%d, public, must-revalidate, proxy-revalidate", 24*time.Hour),
		)
	}

	http.ServeContent(
		w,
		r,
		name,
		startTime,
		bytes.NewReader(
			res,
		),
	)
}

// mcpConfig is what the built-in MCP server takes from the configuration at start.
func mcpConfig(webPath string) pro_interfaces.MCPConfig {
	config := pro_interfaces.MCPConfig{
		Enabled:                  util.MCPEnabled(),
		WebPath:                  webPath,
		WebHost:                  util.Config.WebHost,
		NonAdminCanCreateProject: util.Config.NonAdminCanCreateProject,
	}
	if util.Config.Schedule != nil {
		config.ScheduleTimezone = util.Config.Schedule.Timezone
	}
	return config
}
