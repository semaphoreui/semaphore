package project

import (
	"fmt"

	"github.com/semaphoreui/semaphore/db"
)

type BackupDB struct {
	meta         db.Project
	templates    []db.Template
	repositories []db.Repository
	hostConfigs  []db.HostConfig

	executionEnvironments []db.ExecutionEnvironment

	keys             []db.AccessKey
	views            []db.View
	inventories      []db.Inventory
	inventoryHosts   map[int][]db.InventoryHost
	inventoryGroups  map[int][]db.InventoryGroup
	inventorySources map[int][]db.InventorySource
	environments     []db.Environment
	schedules        []db.Schedule

	endpoints                []db.Endpoint
	endpointAliases          map[int][]db.EndpointAlias
	integrationGroups        []db.IntegrationGroup
	integrations             []db.Integration
	integrationMatchers      map[int][]db.IntegrationMatcher
	integrationExtractValues map[int][]db.IntegrationExtractValue

	secretStorages []db.SecretStorage
	roles          []db.Role
	unassigned     []UnassignedRole
	templateRoles  map[int][]db.TemplateRolePerm
	// templateInventories are the ids of the inventories attached to each
	// template, by the id of the template.
	templateInventories map[int][]int
	workflowRoles       map[int][]db.WorkflowRolePerm
	runners             []db.Runner
	workflows           []db.WorkflowTemplate
	// version is the format version of the file being restored.
	version int

	// store is the main store every entity restores into. Held here so Restore
	// implementations read it from BackupDB instead of taking it as a parameter.
	store db.Store
	// workflowStore persists workflow templates. Workflows are a Pro feature
	// living outside db.Store (see db.WorkflowManager), so it is injected
	// separately rather than reached through store.
	workflowStore db.WorkflowManager
}

// BackupFormatVersion is 8: version 2 gave roles slugs, 3 added the workflow verbs and grants on workflows,
// 4 writes read_project, so a role or a grant without it is meant that way, 5 carries the hosts and groups
// of a managed inventory, which an older server would drop without a word, 6 carries the inventory sources
// and which source owns each host and group, 7 keeps the webhook URLs and the auth in endpoints and
// integration groups and no longer on each integration, so an older server would restore the integrations
// with neither, 8 carries the inventories attached to each template, which an older server would
// restore attached to no template, 9 carries the execution environments, without which an older server
// would run the templates on the host of the runner.
const BackupFormatVersion = 9

// CleanupError says the project stayed behind after a failed restore.
type CleanupError struct {
	ProjectID int
	Err       error
	DeleteErr error
}

func (e *CleanupError) Error() string {
	return fmt.Sprintf("%v (project %d could not be removed: %v)", e.Err, e.ProjectID, e.DeleteErr)
}

func (e *CleanupError) Unwrap() error { return e.Err }

// UnassignedTemplate is a template whose grant to the role was not restored.
type UnassignedTemplate struct {
	ID          int                      `json:"id"`
	Name        string                   `json:"name"`
	Permissions db.ProjectUserPermission `json:"permissions"`
}

// UnassignedWorkflow is a workflow whose grant to the role was not restored.
type UnassignedWorkflow struct {
	ID          int                      `json:"id"`
	Name        string                   `json:"name"`
	Permissions db.ProjectUserPermission `json:"permissions"`
}

// Why a role is in the report.
const (
	ReasonNotInFile = "not_in_file"
	ReasonSlugTaken = "slug_taken"
)

// UnassignedRole is a role the restore left to the user: not in the file, or its slug is held by a shared role.
type UnassignedRole struct {
	Slug        string                   `json:"slug"`
	Reason      string                   `json:"reason"`
	Name        string                   `json:"name,omitempty"`
	Permissions db.ProjectUserPermission `json:"permissions,omitempty"`
	Templates   []UnassignedTemplate     `json:"templates"`
	Workflows   []UnassignedWorkflow     `json:"workflows"`
}

// RestoredProject is the restore result: the project and what it did not restore.
type RestoredProject struct {
	db.Project
	UnassignedRoles []UnassignedRole `json:"unassigned_roles"`
}

type BackupFormat struct {
	Version      int                `backup:"version"`
	Meta         BackupMeta         `backup:"meta"`
	Templates    []BackupTemplate   `backup:"templates"`
	Repositories []BackupRepository `backup:"repositories"`
	HostConfigs  []BackupHostConfig `backup:"host_configs"`
	// ExecutionEnvironments of a file older than version 9 are made out of the images of its
	// templates, see upgradeLegacyExecutorImages.
	ExecutionEnvironments []BackupExecutionEnvironment `backup:"execution_environments"`
	Keys                  []BackupAccessKey            `backup:"keys"`
	Views                 []BackupView                 `backup:"views"`
	Inventories           []BackupInventory            `backup:"inventories"`
	Environments          []BackupEnvironment          `backup:"environments"`
	Endpoints             []BackupEndpoint             `backup:"endpoints"`
	IntegrationGroups     []BackupIntegrationGroup     `backup:"integration_groups"`
	Integration           []BackupIntegration          `backup:"integrations"`
	// IntegrationAliases are the project-level aliases of a file written
	// before 2.21.14; upgradeLegacyIntegrations turns them into a Default
	// endpoint.
	IntegrationAliases []string              `backup:"integration_aliases,legacy"`
	Schedules          []BackupSchedule      `backup:"schedules"`
	SecretStorages     []BackupSecretStorage `backup:"secret_storages"`
	Roles              []BackupRole          `backup:"roles"`
	Runners            []BackupRunner        `backup:"runners"`
	Workflows          []BackupWorkflow      `backup:"workflows"`
}

type BackupMeta struct {
	db.Project
	DefaultExecutionEnvironment *string `backup:"default_execution_environment"`
}

type BackupEnvironment struct {
	db.Environment
}

type BackupAccessKey struct {
	db.AccessKey
	SourceStorage *string `backup:"source_storage"`
	Storage       *string `backup:"storage"`
}

// BackupSchedule stores the schedule's target by name: exactly one of
// Template and Workflow is set. Backups written before workflow targets
// existed carry "template" only and restore unchanged.
type BackupSchedule struct {
	db.Schedule
	Template            *string `backup:"template"`
	Workflow            *string `backup:"workflow"`
	CheckableRepository *string `backup:"checkable_repository"`
}

type BackupView struct {
	db.View
}

type BackupInventory struct {
	db.Inventory
	SSHKey    *string                 `backup:"ssh_key"`
	BecomeKey *string                 `backup:"become_key"`
	Sources   []BackupInventorySource `backup:"sources"`
	Hosts     []BackupInventoryHost   `backup:"hosts"`
	Groups    []BackupInventoryGroup  `backup:"groups"`
}

// BackupInventorySource leaves the sync state behind, the next sync fills it
type BackupInventorySource struct {
	Name       string                 `backup:"name"`
	Type       db.InventorySourceType `backup:"type"`
	Repository *string                `backup:"repository"`
	Key        *string                `backup:"key"`
	Params     db.MapStringAnyField   `backup:"params"`
	Variables  string                 `backup:"variables"`

	SyncEnabled  bool `backup:"sync_enabled"`
	SyncInterval int  `backup:"sync_interval"`
}

// BackupInventoryHost names its source, nil for a manual host
type BackupInventoryHost struct {
	Name        string  `backup:"name"`
	Description string  `backup:"description"`
	Enabled     bool    `backup:"enabled"`
	Variables   string  `backup:"variables"`
	Source      *string `backup:"source"`
}

// BackupInventoryGroup refers to hosts, child groups and the source of its inventory by name
type BackupInventoryGroup struct {
	Name        string   `backup:"name"`
	Description string   `backup:"description"`
	Variables   string   `backup:"variables"`
	Hosts       []string `backup:"hosts"`
	Children    []string `backup:"children"`
	Source      *string  `backup:"source"`
}

type BackupRepository struct {
	db.Repository
	SSHKey *string `backup:"ssh_key"`
}

type BackupHostConfig struct {
	db.HostConfig
	SSHKey *string `backup:"ssh_key"`
}

// BackupExecutionEnvironment names its registry credential; the secret is never in a backup.
type BackupExecutionEnvironment struct {
	db.ExecutionEnvironment
	RegistryKey *string `backup:"registry_key"`
}

type BackupTemplateRole struct {
	Slug        string                   `backup:"slug"`
	Permissions db.ProjectUserPermission `backup:"permissions"`
}

type BackupTemplate struct {
	db.Template

	Inventory *string `backup:"inventory"`
	// Inventories are the names of the inventories attached to the template.
	// The default workspace of a workspace template is among them and in
	// Inventory as well.
	Inventories []string `backup:"inventories"`

	Repository    string   `backup:"repository"`
	Environments  []string `backup:"environments"`
	BuildTemplate *string  `backup:"build_template"`
	View          *string  `backup:"view"`

	// ExecutionEnvironment is the name of the environment the template runs in.
	ExecutionEnvironment *string `backup:"execution_environment"`
	// LegacyExecutorImage is the image of a template in a file older than version 9.
	LegacyExecutorImage *string `backup:"executor_image,legacy"`

	Vaults []BackupTemplateVault `backup:"vaults"`
	//Cron          *string               `backup:"cron"`

	// Deprecated: Left here for compatibility with old backups
	VaultKey *string `json:"vault_key"`

	Roles []BackupTemplateRole `backup:"roles"`
}

type BackupTemplateVault struct {
	db.TemplateVault
	VaultKey *string `backup:"vault_key"`
}

// BackupEndpoint wraps an endpoint with its aliases and its key by name.
type BackupEndpoint struct {
	db.Endpoint
	Aliases        []string `backup:"aliases"`
	AuthSecretName *string  `backup:"auth_secret"`
}

// BackupIntegrationGroup wraps a group with its endpoint and key by name.
type BackupIntegrationGroup struct {
	db.IntegrationGroup
	Endpoint       string  `backup:"endpoint"`
	AuthSecretName *string `backup:"auth_secret"`
}

// BackupIntegration wraps an integration with its group and its target by
// name: exactly one of Template and Workflow is set. Backups written before
// workflow targets existed carry "template" only and restore unchanged.
//
// The Legacy fields are what a file written before 2.21.14 said about the
// integration's own aliases and auth; upgradeLegacyIntegrations turns them
// into endpoints and groups. They are never written.
type BackupIntegration struct {
	db.Integration
	Group         *string                      `backup:"group"`
	Matchers      []db.IntegrationMatcher      `backup:"matchers"`
	ExtractValues []db.IntegrationExtractValue `backup:"extract_values"`
	Template      *string                      `backup:"template"`
	Workflow      *string                      `backup:"workflow"`

	LegacyAliases    []string                 `backup:"aliases,legacy"`
	LegacyAuthSecret *string                  `backup:"auth_secret,legacy"`
	LegacyAuthMethod db.IntegrationAuthMethod `backup:"auth_method,legacy"`
	LegacyAuthHeader string                   `backup:"auth_header,legacy"`
	LegacySearchable bool                     `backup:"searchable,legacy"`
}

type BackupSecretStorage struct {
	db.SecretStorage
}

type BackupRole struct {
	db.Role
}

type BackupRunner struct {
	db.Runner
}

// BackupWorkflow wraps a workflow template for export/import. Nodes are wrapped
// separately so their template reference can be stored by name instead of by
// project-scoped ID. Edges (carried by the embedded WorkflowTemplate) reference
// nodes by ID, which is preserved verbatim and remapped on restore.
type BackupWorkflow struct {
	db.WorkflowTemplate
	Nodes []BackupWorkflowNode `backup:"nodes"`
	Roles []BackupWorkflowRole `backup:"roles"`
}

type BackupWorkflowRole struct {
	Slug        string                   `backup:"slug"`
	Permissions db.ProjectUserPermission `backup:"permissions"`
}

// BackupWorkflowNode wraps a workflow node, replacing its template_id with a
// name reference that is portable across projects. The task params inventory
// is carried by name via TaskParams.InventoryName, like schedules do.
type BackupWorkflowNode struct {
	db.WorkflowNode
	Template *string `backup:"template"`
	// Inventory is the name of the inventory an inventory sync node syncs
	Inventory *string `backup:"inventory"`
}

type BackupEntry interface {
	GetName() string
	Verify(backup *BackupFormat) error
	Restore(b *BackupDB) error
}

func (e BackupEnvironment) GetName() string {
	return e.Name
}

func (e BackupInventory) GetName() string {
	return e.Name
}

func (e BackupAccessKey) GetName() string {
	return e.Name
}

func (e BackupRepository) GetName() string {
	return e.Name
}

func (e BackupExecutionEnvironment) GetName() string {
	return e.Name
}

func (e BackupView) GetName() string {
	return e.Title
}

func (e BackupTemplate) GetName() string {
	return e.Name
}

func (e BackupSecretStorage) GetName() string {
	return e.Name
}

func (e BackupRole) GetName() string {
	return e.Name
}

func (e BackupRunner) GetName() string {
	return e.Name
}

func (e BackupWorkflow) GetName() string {
	return e.Name
}

func (e BackupEndpoint) GetName() string {
	return e.Name
}

func (e BackupIntegrationGroup) GetName() string {
	return e.Name
}

func (e BackupIntegration) GetName() string {
	return e.Name
}
