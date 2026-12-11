package db

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pkg/task_logger"

	log "github.com/sirupsen/logrus"
)

const databaseTimeFormat = "2006-01-02T15:04:05:99Z"

// GetParsedTime returns the timestamp as it will retrieved from the database
// This allows us to create timestamp consistency on return values from create requests
func GetParsedTime(t time.Time) time.Time {
	parsedTime, err := time.Parse(databaseTimeFormat, t.Format(databaseTimeFormat))
	if err != nil {
		log.Error(err)
	}
	return parsedTime
}

func ObjectToJSON(obj any) *string {
	if obj == nil ||
		(reflect.ValueOf(obj).Kind() == reflect.Pointer && reflect.ValueOf(obj).IsNil()) ||
		(reflect.ValueOf(obj).Kind() == reflect.Slice && reflect.ValueOf(obj).IsZero()) {
		return nil
	}
	bytes, err := json.Marshal(obj)
	if err != nil {
		return nil
	}
	str := string(bytes)
	return &str
}

type OwnershipFilter struct {
	WithoutOwnerOnly bool
	TemplateID       *int
	EnvironmentID    *int
}

type RetrieveQueryParams struct {
	Offset       int
	Count        int
	SortBy       string
	SortInverted bool
	Filter       string
	Ownership    OwnershipFilter
	TaskFilter   *TaskFilter

	// BeforeID enables keyset (cursor) pagination for id-ordered lists.
	// When greater than zero, only rows with primary key id strictly less
	// than BeforeID are returned. It is an alternative to Offset that does
	// not get more expensive as the caller paginates deeper.
	BeforeID int
}

type ObjectReferrer struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type ObjectReferrers struct {
	Templates         []ObjectReferrer `json:"templates"`
	Inventories       []ObjectReferrer `json:"inventories"`
	Repositories      []ObjectReferrer `json:"repositories"`
	Integrations      []ObjectReferrer `json:"integrations"`
	Endpoints         []ObjectReferrer `json:"endpoints"`
	IntegrationGroups []ObjectReferrer `json:"integration_groups"`
	Schedules         []ObjectReferrer `json:"schedules"`
	AccessKeys        []ObjectReferrer `json:"access_keys"`
	Proxies           []ObjectReferrer `json:"proxies"`
	HostConfigs       []ObjectReferrer `json:"host_configs"`

	InventorySources []ObjectReferrer `json:"inventory_sources"`
}

type IntegrationReferrers struct {
	IntegrationMatchers      []ObjectReferrer `json:"matchers"`
	IntegrationExtractValues []ObjectReferrer `json:"values"`
}

type IntegrationExtractorChildReferrers struct {
	Integrations []ObjectReferrer `json:"integrations"`
}

// EndpointReferrers are the groups that run from an endpoint; an endpoint
// with any cannot be deleted.
type EndpointReferrers struct {
	IntegrationGroups []ObjectReferrer `json:"integration_groups"`
}

// IntegrationGroupReferrers are the integrations of a group; deleting the
// group deletes them.
type IntegrationGroupReferrers struct {
	Integrations []ObjectReferrer `json:"integrations"`
}

func containsStr(arr []string, str string) bool {
	return slices.Contains(arr, str)
}

func (p *RetrieveQueryParams) Validate(props ObjectProps) (res RetrieveQueryParams, err error) {

	if p.Offset > 0 && p.Count <= 0 {
		err = common_errors.NewValidationError("offset cannot be without limit")
		return
	}

	if p.Count < 0 {
		err = common_errors.NewValidationError("count must be positive")
		return
	}

	if p.Offset < 0 {
		err = common_errors.NewValidationError("offset must be positive")
		return
	}

	if p.SortBy != "" {
		if !containsStr(props.SortableColumns, p.SortBy) {
			err = common_errors.NewValidationError("invalid sort column")
			return
		}
	}

	res = *p
	return
}

func (f *OwnershipFilter) GetOwnerID(ownership ObjectProps) *int {
	switch ownership.ReferringColumnSuffix {
	case "template_id":
		return f.TemplateID
	case "environment_id":
		return f.EnvironmentID
	default:
		return nil
	}
}

func (f *OwnershipFilter) SetOwnerID(ownership ObjectProps, ownerID int) {
	switch ownership.ReferringColumnSuffix {
	case "template_id":
		f.TemplateID = &ownerID
	case "environment_id":
		f.EnvironmentID = &ownerID
	}
}

// ObjectProps describe database entities.
// It mainly used for NoSQL implementations (currently BoltDB) to preserve same
// data structure of different implementations and easy change it if required.
type ObjectProps struct {
	TableName             string
	Type                  reflect.Type // to which type the table bust be mapped.
	IsGlobal              bool         // doesn't belong to other table, for example to project or user.
	ReferringColumnSuffix string
	PrimaryColumnName     string
	SortableColumns       []string
	DefaultSortingColumn  string
	SortInverted          bool // sort from high to low object ID by default. It is useful for some NoSQL implementations.
	Ownerships            []*ObjectProps
	SelectColumns         []string
}

var ErrNotFound = errors.New("no rows in result set")
var ErrInvalidOperation = errors.New("invalid operation")
var ErrRunnerAlreadyRegistered = errors.New("runner is already registered")
var ErrRegistrationTokenExpired = errors.New("registration token expired")

type TaskStatUnit string

const TaskStatUnitDay TaskStatUnit = "day"
const TaskStatUnitWeek TaskStatUnit = "week"
const TaskStatUnitMonth TaskStatUnit = "month"

type TaskFilter struct {
	Start  *time.Time `json:"start"`
	End    *time.Time `json:"end"`
	UserID *int       `json:"user_id"`
	Status []task_logger.TaskStatus
	// Viewer keeps only the tasks this member may see; nil lists them all.
	Viewer *Viewer `json:"-"`
}

type TaskStat struct {
	Date          string                         `json:"date"`
	CountByStatus map[task_logger.TaskStatus]int `json:"count_by_status"`
	AvgDuration   int                            `json:"avg_duration"`
}

// ConnectionManager handles database connection lifecycle
type ConnectionManager interface {
	// Connect connects to the database.
	// Token parameter used if PermanentConnection returns false.
	// Token used for debugging of session connections.
	Connect()
	Close()
}

// MigrationManager handles database migrations
type MigrationManager interface {
	GetDialect() string
	// IsInitialized indicates is database already initialized, or it is empty.
	// The method is useful for creating required entities in database during first run.
	IsInitialized() (bool, error)
	// IsMigrationApplied queries the database to see if a migration table with
	// this version id exists already
	IsMigrationApplied(version Migration) (bool, error)
	// ApplyMigration runs executes a database migration
	ApplyMigration(version Migration) error
	// TryRollbackMigration attempts to roll back the database to an earlier version
	// if a rollback exists. The error says why the version is still applied.
	TryRollbackMigration(version Migration) error
}

// OptionsManager handles system options
type OptionsManager interface {
	GetOptions(params RetrieveQueryParams) (map[string]string, error)
	GetOption(key string) (string, error)
	SetOption(key string, value string) error
	DeleteOption(key string) error
	DeleteOptions(filter string) error
}

// UserManager handles user-related operations
type UserManager interface {
	GetProUserCount() (int, error)
	GetUserCount() (int, error)
	GetUsers(params RetrieveQueryParams) ([]User, error)
	CreateUserWithoutPassword(user User) (User, error)
	CreateUser(user UserWithPwd) (User, error)
	DeleteUser(userID int) error
	UpdateUser(user UserWithPwd) error
	ImportUser(user UserWithPwd) (User, error)
	SetUserPassword(userID int, password string) error
	AddTotpVerification(userID int, url string, recoveryHash string) (UserTotp, error)
	DeleteTotpVerification(userID int, totpID int) error
	AddEmailOtpVerification(userID int, code string) (UserEmailOtp, error)
	DeleteEmailOtpVerification(userID int, totpID int) error
	IncrementEmailOtpAttempts(userID int) error
	GetUser(userID int) (User, error)
	GetUserByLoginOrEmail(login string, email string) (User, error)
	GetAllAdmins() ([]User, error)

	GetUiCount() (int, error)
}

// ProjectStore handles project-related operations
type ProjectStore interface {
	GetProject(projectID int) (Project, error)
	GetAllProjects() ([]Project, error)
	GetProjects(userID int) ([]Project, error)
	CreateProject(project Project) (Project, error)
	DeleteProject(projectID int) error
	UpdateProject(project Project) error
	GetProjectUsers(projectID int, params RetrieveQueryParams) ([]UserWithProjectRoles, error)
	CreateProjectUser(projectID int, userID int, roleIDs []int) error
	DeleteProjectUser(projectID int, userID int) error
	GetProjectUser(projectID int, userID int) (ProjectUser, error)
	SetProjectUserRoles(projectID int, userID int, roleIDs []int) error
	GetProjectMember(projectID int, userID int) (ProjectMember, error)
	CountProjectOwners(projectID int) (int, error)
}

type ProjectInviteRepository interface {
	// Project invites
	GetProjectInvites(projectID int, params RetrieveQueryParams) ([]ProjectInviteWithUser, error)
	CreateProjectInvite(invite ProjectInvite) (ProjectInvite, error)
	GetProjectInvite(projectID int, inviteID int) (ProjectInvite, error)
	GetProjectInviteByToken(token string) (ProjectInvite, error)
	UpdateProjectInvite(invite ProjectInvite) error
	DeleteProjectInvite(projectID int, inviteID int) error
}

// TemplateManager handles template-related operations
type TemplateManager interface {
	GetTemplates(projectID int, filter TemplateFilter, params RetrieveQueryParams) ([]Template, error)
	GetTemplatesWithPermissions(projectID int, userID int, filter TemplateFilter, params RetrieveQueryParams) ([]TemplateWithPerms, error)
	GetTemplateRefs(projectID int, templateID int) (ObjectReferrers, error)
	CreateTemplate(template Template) (Template, error)
	UpdateTemplate(template Template) error
	GetTemplate(projectID int, templateID int) (Template, error)
	GetTemplateByName(projectID int, name string) (Template, error)
	DeleteTemplate(projectID int, templateID int) error
	SetTemplateDescription(projectID int, templateID int, description string) error
	GetTemplateVaults(projectID int, templateID int) ([]TemplateVault, error)
	CreateTemplateVault(vault TemplateVault) (TemplateVault, error)
	UpdateTemplateVaults(projectID int, templateID int, vaults []TemplateVault) error

	GetTemplateEnvironments(projectID int, templateID int) ([]int, error)
	UpdateTemplateEnvironments(projectID int, templateID int, environmentIDs []int) error

	GetTemplatePermission(projectID int, templateID int, userID int) (ProjectUserPermission, error)
	GetTemplateRoles(projectID int, templateID int) ([]TemplateRolePerm, error)
	CreateTemplateRole(role TemplateRolePerm) (TemplateRolePerm, error)
	DeleteTemplateRole(projectID int, templateID int, permID int) error
	UpdateTemplateRole(role TemplateRolePerm) error
	GetTemplateRole(projectID int, templateID int, permID int) (TemplateRolePerm, error)
}

// InventoryManager handles inventory-related operations
type InventoryManager interface {
	GetProxy(projectID int, proxyID int) (Proxy, error)
	GetProxies(projectID int, params RetrieveQueryParams) ([]Proxy, error)
	GetProxyRefs(projectID int, proxyID int) (ObjectReferrers, error)
	CreateProxy(proxy Proxy) (Proxy, error)
	UpdateProxy(proxy Proxy) error
	DeleteProxy(projectID int, proxyID int) error

	GetInventory(projectID int, inventoryID int) (Inventory, error)
	GetInventoryRefs(projectID int, inventoryID int) (ObjectReferrers, error)
	GetInventories(projectID int, params RetrieveQueryParams, types []InventoryType) ([]Inventory, error)
	// UpdateInventory leaves the variables as they are
	UpdateInventory(inventory Inventory) error
	SetInventoryVariables(projectID, inventoryID int, variables string) error
	CreateInventory(inventory Inventory) (Inventory, error)
	DeleteInventory(projectID int, inventoryID int) error
}

// McpServerManager handles the MCP servers of InventoryMcp inventories and
// their tokens. Every method is scoped by the project of the inventory, so an
// ID taken from a request never reaches a server of another project.
type McpServerManager interface {
	// GetMcpServers returns the servers of an inventory, with HasToken filled.
	GetMcpServers(projectID int, inventoryID int) ([]McpServer, error)
	// GetMcpServerTokens returns the token keys of the servers of an inventory,
	// each with McpID set. The secret is still encrypted. Never pair them
	// with the result of GetMcpServers: an edit between the two reads would
	// give a server's old URL the new token. Use GetMcpServersWithTokens.
	GetMcpServerTokens(projectID int, inventoryID int) ([]AccessKey, error)
	// GetMcpServersWithTokens returns the servers of an inventory, each with
	// the key of its token, read by one statement and so from one snapshot of
	// the database. The secret is still encrypted.
	GetMcpServersWithTokens(projectID int, inventoryID int) ([]McpServerWithToken, error)
	// SetMcpServers replaces the servers of an inventory and applies the token
	// changes in one transaction: a listed server with an ID is updated, one
	// without an ID is created, a server missing from the list is deleted
	// together with its token. It returns the stored servers.
	SetMcpServers(projectID int, inventoryID int, changes []McpServerChange) ([]McpServer, error)
	// CreateMcpInventory creates an InventoryMcp inventory together with its
	// servers and tokens in one transaction: either all of it is stored or
	// nothing is.
	CreateMcpInventory(inventory Inventory, changes []McpServerChange) (Inventory, []McpServer, error)
	// UpdateMcpInventory updates an InventoryMcp inventory and replaces its
	// servers in one transaction, like SetMcpServers. An inventory of another
	// type is not found: the type can not be switched to mcp. It returns the
	// stored servers and the number of tokens deleted together with the
	// servers missing from the list, counted in the same transaction.
	UpdateMcpInventory(inventory Inventory, changes []McpServerChange) (servers []McpServer, removedTokens int, err error)
}

// InventoryHostListParams selects a page of the hosts of a managed inventory
type InventoryHostListParams struct {
	Search    string
	Offset    int
	Count     int // 0 means no limit
	GroupID   int // hosts of the group and of its descendants
	Ungrouped bool
	IDs       []int // only these hosts, nil means any
	SourceID  int   // hosts owned by the source
	Manual    bool  // hosts without a source
}

// InventoryHostManager handles hosts of managed inventories
type InventoryHostManager interface {
	GetInventoryHosts(projectID, inventoryID int, params InventoryHostListParams) (hosts []InventoryHost, total int, err error)
	GetInventoryHost(projectID, inventoryID, hostID int) (InventoryHost, error)
	// GetInventoryContent reads the inventory as one state, a sync can not come between its parts
	GetInventoryContent(projectID, inventoryID int) (InventoryContent, error)
	CreateInventoryHost(host InventoryHost, addGroups []int) (InventoryHost, error)
	// UpdateInventoryHost leaves the enabled flag as it is and reports the groups whose link changed, host.SourceID is the owner the caller saw
	UpdateInventoryHost(host InventoryHost, addGroups, removeGroups []int) (added, removed []int, err error)
	// SetInventoryHostEnabled reports whether the flag was different before
	SetInventoryHostEnabled(projectID, inventoryID, hostID int, enabled bool) (changed bool, err error)
	// DeleteInventoryHost deletes a manual host only
	DeleteInventoryHost(projectID, inventoryID, hostID int) error
}

// InventorySourceManager handles the sources a managed inventory imports from
type InventorySourceManager interface {
	// GetInventorySources fills the host and group counts
	GetInventorySources(projectID, inventoryID int) ([]InventorySource, error)
	GetInventorySource(projectID, inventoryID, sourceID int) (InventorySource, error)
	CreateInventorySource(source InventorySource) (InventorySource, error)
	// UpdateInventorySource changes the name, the repository, the path and the schedule only
	UpdateInventorySource(source InventorySource) error
	DeleteInventorySource(projectID, inventoryID, sourceID int) error
	// GetScheduledInventorySources returns the sources of all projects with the schedule on, without the counts
	GetScheduledInventorySources() ([]InventorySource, error)
	// StartInventorySourceSync returns the number of the new run, 0 when the source is syncing and started after staleBefore
	StartInventorySourceSync(projectID, inventoryID, sourceID int, now, staleBefore time.Time) (int, error)
	// StartScheduledInventorySourceSync also returns 0 when a sync of the source started or ended or its schedule was changed after it was read
	StartScheduledInventorySourceSync(source InventorySource, now, staleBefore time.Time) (int, error)
	// ApplyInventoryDocument reads the inventory, plans the sync, writes it and the success of the run in one transaction
	// It returns ErrNotFound when run is not the current run of the source
	ApplyInventoryDocument(projectID, inventoryID, sourceID, run int, doc InventoryDocument) (InventorySyncResult, error)
	// FailInventorySourceSync records the error of the current run
	FailInventorySourceSync(projectID, inventoryID, sourceID, run int, now time.Time, message string) error
}

// InventoryGroupManager handles groups of managed inventories, every change of links is applied whole or not at all, an unknown id to remove is ignored
type InventoryGroupManager interface {
	GetInventoryGroups(projectID, inventoryID int) ([]InventoryGroup, error)
	GetInventoryGroup(projectID, inventoryID, groupID int) (InventoryGroup, error)
	CreateInventoryGroup(group InventoryGroup, addChildren []int) (InventoryGroup, error)
	// UpdateInventoryGroup reports the child groups whose link changed, group.SourceID is the owner the caller saw
	UpdateInventoryGroup(group InventoryGroup, addChildren, removeChildren []int) (added, removed []int, err error)
	// DeleteInventoryGroup deletes a manual group only
	DeleteInventoryGroup(projectID, inventoryID, groupID int) error
	// ChangeInventoryHostGroups reports by group the hosts whose link changed, manual refuses the groups of a source
	ChangeInventoryHostGroups(projectID, inventoryID int, hostIDs, add, remove []int, manual bool) (added, removed map[int][]int, err error)
	GetInventoryGroupHosts(projectID, inventoryID int) ([]InventoryGroupHost, error)
}

// RepositoryManager handles repository-related operations
type RepositoryManager interface {
	GetRepository(projectID int, repositoryID int) (Repository, error)
	GetRepositoryRefs(projectID int, repositoryID int) (ObjectReferrers, error)
	GetRepositories(projectID int, params RetrieveQueryParams) ([]Repository, error)
	UpdateRepository(repository Repository) error
	CreateRepository(repository Repository) (Repository, error)
	DeleteRepository(projectID int, repositoryID int) error
}

// HostConfigManager handles the per-project credential mappings for ssh hosts
// and git URLs.
type HostConfigManager interface {
	GetHostConfig(projectID int, hostConfigID int) (HostConfig, error)
	GetHostConfigs(projectID int, params RetrieveQueryParams) ([]HostConfig, error)
	UpdateHostConfig(hostConfig HostConfig) error
	CreateHostConfig(hostConfig HostConfig) (HostConfig, error)
	DeleteHostConfig(projectID int, hostConfigID int) error
}

// EnvironmentManager handles environment-related operations
type EnvironmentManager interface {
	GetEnvironment(projectID int, environmentID int) (Environment, error)
	GetEnvironmentRefs(projectID int, environmentID int) (ObjectReferrers, error)
	GetEnvironments(projectID int, params RetrieveQueryParams) ([]Environment, error)
	UpdateEnvironment(env Environment) error
	CreateEnvironment(env Environment) (Environment, error)
	DeleteEnvironment(projectID int, templateID int) error
	GetEnvironmentSecrets(projectID int, environmentID int) ([]AccessKey, error)
}

type GetAccessKeyOptions struct {
	// Owner restricts the result to keys of a single owner type.
	// The zero value is meaningful: it is AccessKeyShared, i.e. plain
	// project keys created by the user. Because of that, "no owner filter"
	// cannot be expressed by leaving Owner empty — use IgnoreOwner instead.
	Owner AccessKeyOwner

	// IgnoreOwner disables the Owner filter entirely, returning keys of
	// every owner type (shared, environment, variable, vault, task).
	// Needed by callers that must see all keys regardless of who owns
	// them, e.g. vault rekeying and secret storage sync cleanup.
	IgnoreOwner bool

	EnvironmentID   *int
	StorageID       *int
	SourceStorageID *int
	TaskID          *int
	McpID           *int
}

// Validate ensures that querying keys of an owned type always includes the
// ID that scopes them; without it a query could return keys outside the
// caller's scope.
func (o GetAccessKeyOptions) Validate() error {
	if o.IgnoreOwner {
		return nil
	}

	var value *int
	var name string

	switch o.Owner {
	case AccessKeyVariable, AccessKeyEnvironment:
		value, name = o.EnvironmentID, "environment_id"
	case AccessKeySecretStorage:
		value, name = o.StorageID, "storage_id"
	case AccessKeyTaskSecret:
		value, name = o.TaskID, "task_id"
	case AccessKeyMcp:
		value, name = o.McpID, "mcp_id"
	default:
		return nil
	}

	if value == nil {
		return fmt.Errorf("%s is required for owner %q", name, o.Owner)
	}

	return nil
}

// AccessKeyManager handles access key-related operations
type AccessKeyManager interface {
	GetAccessKey(projectID int, accessKeyID int) (AccessKey, error)
	GetAccessKeyRefs(projectID int, accessKeyID int) (ObjectReferrers, error)
	GetAccessKeys(projectID int, options GetAccessKeyOptions, params RetrieveQueryParams) ([]AccessKey, error)
	UpdateAccessKey(accessKey AccessKey) error
	CreateAccessKey(accessKey AccessKey) (AccessKey, error)
	DeleteAccessKey(projectID int, accessKeyID int) error
	// GetTaskAccessKey returns the AccessKeyTaskSecret-owned key of a task
	// (survey secret variables), or ErrNotFound when the task has none.
	GetTaskAccessKey(projectID int, taskID int) (AccessKey, error)
	// DeleteTaskAccessKeys removes all AccessKeyTaskSecret-owned keys of a task.
	// Deleting for a task without such keys is not an error.
	DeleteTaskAccessKeys(projectID int, taskID int) error
	// DeleteExpiredTaskAccessKeys removes all AccessKeyTaskSecret-owned keys
	// whose expire_at is in the past, across all projects. Idempotent, safe to
	// run concurrently on several HA nodes.
	DeleteExpiredTaskAccessKeys() error
}

// EndpointManager handles the project's webhook endpoints and their aliases.
type EndpointManager interface {
	CreateEndpoint(endpoint Endpoint) (Endpoint, error)
	GetEndpoints(projectID int, params RetrieveQueryParams) ([]Endpoint, error)
	GetEndpoint(projectID int, endpointID int) (Endpoint, error)
	UpdateEndpoint(endpoint Endpoint) error
	// DeleteEndpoint refuses with a validation error while an integration
	// group still uses the endpoint.
	DeleteEndpoint(projectID int, endpointID int) error
	GetEndpointRefs(projectID int, endpointID int) (EndpointReferrers, error)

	CreateEndpointAlias(alias EndpointAlias) (EndpointAlias, error)
	GetEndpointAliases(projectID int, endpointID int) ([]EndpointAlias, error)
	// GetProjectEndpointAliases reads the aliases of every endpoint of the
	// project in one query, ordered by endpoint and then by id.
	GetProjectEndpointAliases(projectID int) ([]EndpointAlias, error)
	DeleteEndpointAlias(projectID int, endpointID int, aliasID int) error
	// GetEndpointByAlias resolves a public alias to its endpoint; the webhook
	// receiver starts here. It returns ErrNotFound for an unknown alias.
	GetEndpointByAlias(alias string) (Endpoint, error)
}

// IntegrationGroupManager handles the groups integrations belong to.
type IntegrationGroupManager interface {
	CreateIntegrationGroup(group IntegrationGroup) (IntegrationGroup, error)
	GetIntegrationGroups(projectID int, params RetrieveQueryParams) ([]IntegrationGroup, error)
	GetIntegrationGroup(projectID int, groupID int) (IntegrationGroup, error)
	GetIntegrationGroupsByEndpoint(projectID int, endpointID int) ([]IntegrationGroup, error)
	UpdateIntegrationGroup(group IntegrationGroup) error
	// DeleteIntegrationGroup deletes the group's integrations with it.
	DeleteIntegrationGroup(projectID int, groupID int) error
	GetIntegrationGroupRefs(projectID int, groupID int) (IntegrationGroupReferrers, error)
}

// IntegrationManager handles integration-related operations
type IntegrationManager interface {
	CreateIntegration(integration Integration) (newIntegration Integration, err error)
	GetIntegrations(projectID int, params RetrieveQueryParams, includeTaskParams bool) ([]Integration, error)
	GetIntegrationsByGroup(projectID int, groupID int, includeTaskParams bool) ([]Integration, error)
	GetIntegration(projectID int, integrationID int) (integration Integration, err error)
	UpdateIntegration(integration Integration) error
	GetIntegrationRefs(projectID int, integrationID int) (IntegrationReferrers, error)
	DeleteIntegration(projectID int, integrationID int) error

	CreateIntegrationExtractValue(projectId int, value IntegrationExtractValue) (newValue IntegrationExtractValue, err error)
	GetIntegrationExtractValues(projectID int, params RetrieveQueryParams, integrationID int) ([]IntegrationExtractValue, error)
	GetIntegrationExtractValue(projectID int, valueID int, integrationID int) (value IntegrationExtractValue, err error)
	UpdateIntegrationExtractValue(projectID int, integrationExtractValue IntegrationExtractValue) error
	GetIntegrationExtractValueRefs(projectID int, valueID int, integrationID int) (IntegrationExtractorChildReferrers, error)
	DeleteIntegrationExtractValue(projectID int, valueID int, integrationID int) error

	CreateIntegrationMatcher(projectID int, matcher IntegrationMatcher) (newMatcher IntegrationMatcher, err error)
	GetIntegrationMatchers(projectID int, params RetrieveQueryParams, integrationID int) ([]IntegrationMatcher, error)
	GetIntegrationMatcher(projectID int, matcherID int, integrationID int) (matcher IntegrationMatcher, err error)
	UpdateIntegrationMatcher(projectID int, integrationMatcher IntegrationMatcher) error
	GetIntegrationMatcherRefs(projectID int, matcherID int, integrationID int) (IntegrationExtractorChildReferrers, error)
	DeleteIntegrationMatcher(projectID int, matcherID int, integrationID int) error

	CreateIntegrationCall(call IntegrationCall) error
	GetIntegrationCalls(projectID int, params RetrieveQueryParams, alias string, integrationID *int, includeBody bool) ([]IntegrationCall, error)
	GetIntegrationCall(projectID int, callID int) (IntegrationCall, error)
}

// SessionManager handles session-related operations
type SessionManager interface {
	GetSession(userID int, sessionID int) (Session, error)
	CreateSession(session Session) (Session, error)
	ExpireSession(userID int, sessionID int) error
	TouchSession(userID int, sessionID int) error
	SetSessionVerificationMethod(userID int, sessionID int, verificationMethod SessionVerificationMethod) error
	VerifySession(userID int, sessionID int) error
}

// TokenManager handles token-related operations. Methods that take a token
// type see the tokens of that type only, or of every type when the type is
// APITokenTypeAny. GetAPIToken and DeleteAPIToken take the exact token, of any type.
type TokenManager interface {
	// GetAPITokens lists the user's tokens, newest first.
	GetAPITokens(userID int, tokenType APITokenType) ([]APIToken, error)
	// CreateAPIToken stores the token with the given type, whatever token.Type
	// holds; a type that is not valid is refused.
	CreateAPIToken(tokenType APITokenType, token APIToken) (APIToken, error)
	GetAPIToken(tokenID string) (APIToken, error)
	ExpireAPIToken(userID int, tokenID string) error
	GetAPITokensByPrefix(userID int, tokenPrefix string, tokenType APITokenType) ([]APIToken, error)
	DeleteAPIToken(userID int, tokenID string) error
}

// ExternalIdentityManager handles external identity-related operations
type ExternalIdentityManager interface {
	GetExternalIdentity(idType string, provider string, externalUID string) (UserExternalIdentity, error)
	GetUserExternalIdentities(userID int) ([]UserExternalIdentity, error)
	CreateExternalIdentity(identity UserExternalIdentity) (UserExternalIdentity, error)
	DeleteExternalIdentity(userID int, idType string, provider string) error
}

// TaskManager handles task-related operations
type TaskManager interface {
	CreateTask(task Task, maxTasks int) (Task, error)
	UpdateTask(task Task) error
	UpdateTaskArtifacts(projectID int, taskID int, artifacts *string) error
	UpdateTaskEffectiveInventory(projectID int, taskID int, inventoryID *int) error
	SetWaitingTasksToStopped(projectID int, templateID int) error
	GetTemplateTasks(projectID int, templateID int, params RetrieveQueryParams) ([]TaskWithTpl, error)
	GetProjectTasks(projectID int, params RetrieveQueryParams) ([]TaskWithTpl, error)
	GetTask(projectID int, taskID int) (Task, error)
	GetTaskByID(taskID int) (Task, error)
	DeleteTaskWithOutputs(projectID int, taskID int) error
	GetTaskOutputs(projectID int, taskID int, params RetrieveQueryParams) ([]TaskOutput, error)
	CreateTaskOutput(output TaskOutput) (TaskOutput, error)
	InsertTaskOutputBatch(output []TaskOutput) error
	CreateTaskStage(stage TaskStage) (TaskStage, error)
	EndTaskStage(taskID int, stageID int, end time.Time) error
	CreateTaskStageResult(taskID int, stageID int, result map[string]any) error
	GetTaskStages(projectID int, taskID int) ([]TaskStageWithResult, error)
	GetTaskStageResult(projectID int, taskID int, stageID int) (TaskStageResult, error)
	GetTaskStageOutputs(projectID int, taskID int, stageID int) ([]TaskOutput, error)
	GetTaskStats(projectID int, templateID *int, unit TaskStatUnit, filter TaskFilter) ([]TaskStat, error)
}

type AnsibleTaskRepository interface {
	CreateAnsibleTaskError(error AnsibleTaskError) error
	GetAnsibleTaskHosts(projectID int, taskID int) ([]AnsibleTaskHost, error)
	GetAnsibleTaskErrors(projectID int, taskID int) ([]AnsibleTaskError, error)
	// ReplaceAnsibleTaskHosts clears the task's rows and inserts the given ones, an empty slice only clears.
	// A nil inventoryID means the task has no inventory.
	ReplaceAnsibleTaskHosts(projectID int, taskID int, inventoryID *int, hosts []AnsibleTaskHost) error
}

// ScheduleManager handles schedule-related operations
type ScheduleManager interface {
	GetSchedules() ([]Schedule, error)
	GetProjectSchedules(projectID int, includeTaskParams bool, includeCommitCheckers bool) ([]ScheduleWithTpl, error)
	GetTemplateSchedules(projectID int, templateID int, onlyCommitCheckers bool) ([]Schedule, error)
	CreateSchedule(schedule Schedule) (Schedule, error)
	UpdateSchedule(schedule Schedule) error
	SetScheduleCommitHash(projectID int, scheduleID int, hash string) error
	SetScheduleActive(projectID int, scheduleID int, active bool) error
	GetSchedule(projectID int, scheduleID int) (Schedule, error)
	DeleteSchedule(projectID int, scheduleID int) error
}

// ViewManager handles view-related operations
type ViewManager interface {
	GetView(projectID int, viewID int) (View, error)
	// GetViews returns the views of a project; a non-empty types narrows the
	// list to the views of those types.
	GetViews(projectID int, types []ViewType) ([]View, error)
	// GetViewTemplateCounts groups the templates of a project that are in the
	// scope by their view and by the status of their last task; an empty scope
	// costs no query. viewer keeps only the templates this member may see; nil
	// counts them all.
	GetViewTemplateCounts(projectID int, scope ViewTemplateCountScope, viewer *Viewer) ([]ViewTemplateCount, error)
	UpdateView(view View) error
	CreateView(view View) (View, error)
	DeleteView(projectID int, viewID int) error
	SetViewPositions(projectID int, viewPositions map[int]int) error
}

// RunnerManager handles runner-related operations
type RunnerManager interface {
	GetRunner(projectID int, runnerID int) (Runner, error)
	GetRunners(projectID int, activeAndRegisteredOnly bool, tagFilterMode RunnerTagFilterMode, tag *string) ([]Runner, error)
	DeleteRunner(projectID int, runnerID int) error
	GetRunnerByToken(token string) (Runner, error)
	GetGlobalRunner(runnerID int) (Runner, error)
	GetAllRunners(activeAndRegisteredOnly bool, globalOnly bool, tagFilterMode RunnerTagFilterMode, tag *string) ([]Runner, error)
	DeleteGlobalRunner(runnerID int) error
	UpdateRunner(runner Runner) error
	CreateRunner(runner Runner) (Runner, error)
	// RegisterRunner finalizes a previously created tokenless ("unregistered")
	// runner, looked up by the hash of the one-time registration token it presents:
	// it generates the runner's auth token, stores its public key, activates it and
	// clears the registration token. It fails if no matching runner exists, the
	// token has expired, or the runner is already registered.
	RegisterRunner(registrationTokenHash string, publicKey *string) (Runner, error)
	// ResetRunnerRegistration moves a runner (back) to the unregistered state: it
	// clears the auth token, public key and active flag, and stores a new one-time
	// registration token hash and its expiry.
	ResetRunnerRegistration(runnerID int, registrationTokenHash string, expiresAt time.Time) error
	TouchRunner(runner Runner) (err error)
	ClearRunnerCache(runner Runner) (err error)
	GetRunnerTags(projectID int) ([]RunnerTag, error)
	GetGlobalRunnerTags() ([]RunnerTag, error)
	GetRunnerCount() (int, error)
}

// EventManager handles event-related operations
type EventManager interface {
	CreateEvent(event Event) (Event, error)
	GetUserEvents(userID int, params RetrieveQueryParams) ([]Event, error)
	GetEvents(projectID int, params RetrieveQueryParams) ([]Event, error)
	GetAllEvents(params RetrieveQueryParams) ([]Event, error)
}

type SecretStorageRepository interface {
	GetSecretStorages(projectID int) ([]SecretStorage, error)
	CreateSecretStorage(storage SecretStorage) (SecretStorage, error)
	GetSecretStorage(projectID int, storageID int) (SecretStorage, error)
	UpdateSecretStorage(storage SecretStorage) error
	GetSecretStorageRefs(projectID int, storageID int) (ObjectReferrers, error)
	DeleteSecretStorage(projectID int, storageID int) error
}

type SecretSyncRepository interface {
	// GetSyncEnabledSecretSyncs returns every sync config (storage-level
	// and env-scoped) that is enabled with a positive interval.
	GetSyncEnabledSecretSyncs() ([]SecretSync, error)
	MarkSecretSyncSynced(syncID int, success bool, at time.Time) error

	// GetStorageSecretSync returns the storage-level sync (EnvironmentID=nil)
	// for the given storage, or ErrNotFound.
	GetStorageSecretSync(storageID int) (SecretSync, error)
	// GetEnvironmentSecretSync returns the env-scoped sync for the env,
	// or ErrNotFound.
	GetEnvironmentSecretSync(environmentID int) (SecretSync, error)

	// SaveSecretSync upserts a sync config (and its paths) identified by
	// (StorageID, EnvironmentID) on the passed struct. When SyncEnabled
	// is false, SyncInterval is zero, and Paths is empty, the row is
	// deleted instead of being written.
	SaveSecretSync(sync SecretSync) error
}

// GlobalRoleStore holds the global roles and who has which. The community edition keeps it empty: there
// global permissions come from the admin flag alone.
type GlobalRoleStore interface {
	GetGlobalRoles() ([]GlobalRole, error)
	GetGlobalRole(roleID int) (GlobalRole, error)
	CreateGlobalRole(role GlobalRole) (GlobalRole, error)
	// UpdateGlobalRole changes the name and the permissions. Taking CanManageGlobalRoles away from a role
	// is refused when its holders are the only administrators left.
	UpdateGlobalRole(role GlobalRole) error
	// DeleteGlobalRole removes a role nobody holds; a held role is refused with ErrGlobalRoleAssigned.
	DeleteGlobalRole(roleID int) error
	// DeleteGlobalRoleWithAssignments removes the role together with its assignments and returns them.
	// The role is kept when its holders are the only administrators left.
	DeleteGlobalRoleWithAssignments(roleID int) ([]GlobalRoleAssignment, error)
	// GetGlobalRoleHolders lists the assignments of one role.
	GetGlobalRoleHolders(roleID int) ([]GlobalRoleAssignment, error)

	GetGlobalRoleAssignments(userID int) ([]GlobalRoleAssignment, error)
	GetGlobalRoleAssignment(userID int, assignmentID int) (GlobalRoleAssignment, error)
	CreateGlobalRoleAssignment(userID int, roleID int) (GlobalRoleAssignment, error)
	DeleteGlobalRoleAssignment(userID int, assignmentID int) error
	// GetEffectiveGlobalPermissions is everything for an admin, otherwise the union of the assigned global roles.
	GetEffectiveGlobalPermissions(userID int) (GlobalPermission, error)
}

// RoleRepository holds the project roles. A shared role has no project and can be given in every project;
// the built-in roles are shared.
type RoleRepository interface {
	GetSharedRoleBySlug(slug string) (Role, error)
	GetProjectOrSharedRoleBySlug(projectID int, slug string) (Role, error)
	GetProjectRole(projectID int, slug string) (Role, error)
	GetProjectRoles(projectID int) ([]Role, error)
	GetSharedRoles() ([]Role, error)
	UpdateRole(role Role) error
	CreateRole(role Role) (Role, error)
	DeleteRole(roleID int) error
	GetRoleAssignments(roleID int) (RoleAssignments, error)
	DeleteRoleWithAssignments(roleID int, withMappings bool) (RoleAssignments, error)
}

// Role grants on workflows: the table is in the community schema, the workflows are a Pro store.
type WorkflowRoleManager interface {
	GetWorkflowPermission(projectID int, workflowID int, userID int) (ProjectUserPermission, error)
	GetWorkflowRunPermission(projectID int, runID int, userID int) (ProjectUserPermission, error)
	GetTaskViewers(projectID int, templateID int, workflowRunID *int) ([]int, error)
	GetWorkflowGrantsForUser(projectID int, userID int) (map[int]ProjectUserPermission, error)
	GetWorkflowRoles(projectID int, workflowID int) ([]WorkflowRolePerm, error)
	GetWorkflowRole(projectID int, workflowID int, permID int) (WorkflowRolePerm, error)
	CreateWorkflowRole(perm WorkflowRolePerm) (WorkflowRolePerm, error)
	UpdateWorkflowRole(perm WorkflowRolePerm) error
	DeleteWorkflowRole(projectID int, workflowID int, permID int) error
}

// Store is the main interface that aggregates all specialized interfaces
type Store interface {
	ConnectionManager
	MigrationManager
	OptionsManager
	UserManager
	ProjectStore
	ProjectInviteRepository
	TemplateManager
	WorkflowRoleManager
	InventoryManager
	McpServerManager
	InventoryHostManager
	InventoryGroupManager
	InventorySourceManager
	RepositoryManager
	HostConfigManager
	EnvironmentManager
	AccessKeyManager
	EndpointManager
	IntegrationGroupManager
	IntegrationManager
	SessionManager
	TokenManager
	ExternalIdentityManager
	TaskManager
	ScheduleManager
	ViewManager
	RunnerManager
	EventManager
	SecretStorageRepository
	SecretSyncRepository
	RoleRepository
	AuditEventManager
}

var AccessKeyProps = ObjectProps{
	TableName:             "access_key",
	Type:                  reflect.TypeFor[AccessKey](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "key_id",
	SortableColumns:       []string{"name", "type"},
	DefaultSortingColumn:  "name",
}

var IntegrationProps = ObjectProps{
	TableName:             "project__integration",
	Type:                  reflect.TypeFor[Integration](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "integration_id",
	SortableColumns:       []string{"name"},
	DefaultSortingColumn:  "name",
}

var TaskParamsProps = ObjectProps{
	TableName:             "project__task_params",
	Type:                  reflect.TypeFor[TaskParams](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "params_id",
}

var IntegrationExtractValueProps = ObjectProps{
	TableName:            "project__integration_extract_value",
	Type:                 reflect.TypeFor[IntegrationExtractValue](),
	PrimaryColumnName:    "id",
	SortableColumns:      []string{"name"},
	DefaultSortingColumn: "name",
}

var IntegrationMatcherProps = ObjectProps{
	TableName:            "project__integration_matcher",
	Type:                 reflect.TypeFor[IntegrationMatcher](),
	PrimaryColumnName:    "id",
	SortableColumns:      []string{"name"},
	DefaultSortingColumn: "name",
}

var EndpointProps = ObjectProps{
	TableName:             "project__endpoint",
	Type:                  reflect.TypeFor[Endpoint](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "endpoint_id",
	SortableColumns:       []string{"name"},
	DefaultSortingColumn:  "name",
}

var EndpointAliasProps = ObjectProps{
	TableName:         "project__endpoint_alias",
	Type:              reflect.TypeFor[EndpointAlias](),
	PrimaryColumnName: "id",
}

var IntegrationGroupProps = ObjectProps{
	TableName:             "project__integration_group",
	Type:                  reflect.TypeFor[IntegrationGroup](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "group_id",
	SortableColumns:       []string{"name"},
	DefaultSortingColumn:  "name",
}

var EnvironmentProps = ObjectProps{
	TableName:             "project__environment",
	Type:                  reflect.TypeFor[Environment](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "environment_id",
	SortableColumns:       []string{"name"},
	DefaultSortingColumn:  "name",
}

var ProxyProps = ObjectProps{
	TableName:             "project__proxy",
	Type:                  reflect.TypeOf(Proxy{}),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "proxy_id",
	SortableColumns:       []string{"name"},
	DefaultSortingColumn:  "name",
	Ownerships:            []*ObjectProps{&InventoryProps},
}

var InventoryProps = ObjectProps{
	TableName:             "project__inventory",
	Type:                  reflect.TypeFor[Inventory](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "inventory_id",
	SortableColumns:       []string{"name"},
	DefaultSortingColumn:  "name",
	Ownerships:            []*ObjectProps{&TemplateProps},
}

var RepositoryProps = ObjectProps{
	TableName:             "project__repository",
	Type:                  reflect.TypeFor[Repository](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "repository_id",
	DefaultSortingColumn:  "name",
}

var TemplateProps = ObjectProps{
	TableName:             "project__template",
	Type:                  reflect.TypeFor[Template](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "template_id",
	SortableColumns:       []string{"name", "playbook", "inventory", "repository"},
	DefaultSortingColumn:  "name",
}

var WorkflowTemplateProps = ObjectProps{
	TableName:             "project__workflow_template",
	Type:                  reflect.TypeFor[WorkflowTemplate](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "workflow_template_id",
	SortableColumns:       []string{"name"},
	DefaultSortingColumn:  "name",
}

var ProjectInviteProps = ObjectProps{
	TableName:             "project__invite",
	Type:                  reflect.TypeFor[ProjectInvite](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "invite_id",
	SortableColumns:       []string{"created", "status", "role"},
	DefaultSortingColumn:  "created",
}

var ProjectProps = ObjectProps{
	TableName:             "project",
	Type:                  reflect.TypeFor[Project](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "project_id",
	DefaultSortingColumn:  "name",
	IsGlobal:              true,
}

var ScheduleProps = ObjectProps{
	TableName:         "project__schedule",
	Type:              reflect.TypeFor[Schedule](),
	PrimaryColumnName: "id",
	Ownerships:        []*ObjectProps{&ProjectProps},
}

var SecretStorageProps = ObjectProps{
	TableName:             "project__secret_storage",
	ReferringColumnSuffix: "storage_id",
	Type:                  reflect.TypeFor[SecretStorage](),
	PrimaryColumnName:     "id",
	Ownerships:            []*ObjectProps{&ProjectProps},
}

var UserProps = ObjectProps{
	TableName:         "user",
	Type:              reflect.TypeFor[User](),
	PrimaryColumnName: "id",
	IsGlobal:          true,
	SortableColumns:   []string{"name", "username", "email", "role"},
}

var SessionProps = ObjectProps{
	TableName:         "session",
	Type:              reflect.TypeFor[Session](),
	PrimaryColumnName: "id",
}

var TokenProps = ObjectProps{
	TableName:         "user__token",
	Type:              reflect.TypeFor[APIToken](),
	PrimaryColumnName: "id",
}

var UserExternalIdentityProps = ObjectProps{
	TableName:         "user__external_identity",
	Type:              reflect.TypeFor[UserExternalIdentity](),
	PrimaryColumnName: "id",
}

var TaskProps = ObjectProps{
	TableName:         "task",
	Type:              reflect.TypeFor[Task](),
	PrimaryColumnName: "id",
	IsGlobal:          true,
	SortInverted:      true,
}

var TaskOutputProps = ObjectProps{
	TableName: "task__output",
	Type:      reflect.TypeFor[TaskOutput](),
}

var TaskStageProps = ObjectProps{
	TableName: "task__stage",
	Type:      reflect.TypeFor[TaskStage](),
}

var TaskStageResultProps = ObjectProps{
	TableName: "task__stage_result",
	Type:      reflect.TypeFor[TaskStageResult](),
}

var ViewProps = ObjectProps{
	TableName:            "project__view",
	Type:                 reflect.TypeFor[View](),
	PrimaryColumnName:    "id",
	DefaultSortingColumn: "position",
}

var HostConfigProps = ObjectProps{
	TableName:            "project__host_config",
	Type:                 reflect.TypeFor[HostConfig](),
	PrimaryColumnName:    "id",
	SortableColumns:      []string{"name"},
	DefaultSortingColumn: "name",
}

var InventorySourceProps = ObjectProps{
	TableName:            "project__inventory_source",
	Type:                 reflect.TypeFor[InventorySource](),
	PrimaryColumnName:    "id",
	SortableColumns:      []string{"name"},
	DefaultSortingColumn: "name",
}

var GlobalRunnerProps = ObjectProps{
	TableName:            "runner",
	Type:                 reflect.TypeFor[Runner](),
	PrimaryColumnName:    "id",
	DefaultSortingColumn: "id",
	SortInverted:         true,
	IsGlobal:             true,
}

var OptionProps = ObjectProps{
	TableName:         "option",
	Type:              reflect.TypeFor[Option](),
	PrimaryColumnName: "key",
	IsGlobal:          true,
}

var TemplateVaultProps = ObjectProps{
	TableName:             "project__template_vault",
	Type:                  reflect.TypeFor[TemplateVault](),
	PrimaryColumnName:     "id",
	ReferringColumnSuffix: "template_id",
}

var UserTotpProps = ObjectProps{
	TableName:         "user__totp",
	Type:              reflect.TypeFor[UserTotp](),
	PrimaryColumnName: "id",
}

func (p ObjectProps) GetReferringFieldsFrom(t reflect.Type) (fields []string, err error) {
	if p.ReferringColumnSuffix == "" {
		err = errors.New("referring column suffix is not set")
		return
	}

	n := t.NumField()
	for i := range n {
		if !strings.HasSuffix(t.Field(i).Tag.Get("db"), p.ReferringColumnSuffix) {
			continue
		}
		fields = append(fields, t.Field(i).Tag.Get("db"))
	}

	for i := range n {
		if t.Field(i).Tag != "" || t.Field(i).Type.Kind() != reflect.Struct {
			continue
		}
		var nested []string
		nested, err = p.GetReferringFieldsFrom(t.Field(i).Type)
		if err != nil {
			return
		}
		fields = append(fields, nested...)
	}

	return
}

func ValidateRepository(store Store, repo *Repository) (err error) {
	_, err = store.GetAccessKey(repo.ProjectID, repo.SSHKeyID)

	if err != nil {
		return
	}

	// The foreign key of proxy_id only points at project__proxy, so the proxy
	// must be resolved in the project of the repository to reject proxies of
	// other projects, which GetRepository would then fail to load.
	if repo.ProxyID != nil {
		var proxy Proxy

		proxy, err = store.GetProxy(repo.ProjectID, *repo.ProxyID)
		if err != nil {
			return
		}

		// An http(s) remote is proxied by git itself, which speaks SOCKS and
		// HTTP but has no way through an ssh jump host. Accepting the pair would
		// store a proxy the clone silently ignores.
		if repo.GetType() == RepositoryHTTP && proxy.Type.IsSSH() {
			err = common_errors.NewValidationError(
				"an http repository can not be reached through an ssh proxy")
		}
	}

	return
}

// ValidateProxy checks the references of a proxy. The foreign key of the key
// only points at access_key, so the key must be resolved in the project of the
// proxy to reject keys of other projects.
func ValidateProxy(store Store, proxy *Proxy) (err error) {
	if proxy.SSHKeyID != nil {
		var key AccessKey

		key, err = store.GetAccessKey(proxy.ProjectID, *proxy.SSHKeyID)
		if err != nil {
			return
		}

		// A jump host is reached with an ssh key; a SOCKS or HTTP proxy
		// authenticates with a login and a password instead.
		if proxy.Type.IsSSH() {
			if key.Type != AccessKeySSH {
				return common_errors.NewValidationError("proxy key must be an SSH key")
			}
		} else if key.Type != AccessKeyLoginPassword {
			return common_errors.NewValidationError("proxy key must be a login/password key")
		}
	}

	// Runs for a proxy without a key too: the chain is what a task follows, so
	// it must be valid whether or not the proxy authenticates with a key.
	return validateProxyChain(store, proxy)
}

// validateProxyChain rejects a chain which loops back on itself or is longer
// than a connection can use, so that a task cannot be given a proxy it would
// never finish connecting through.
func validateProxyChain(store Store, proxy *Proxy) error {
	if proxy.RequiresProxyID == nil {
		return nil
	}

	if *proxy.RequiresProxyID == proxy.ID {
		return common_errors.NewValidationError("proxy can not require itself")
	}

	seen := map[int]bool{proxy.ID: true}

	for id := proxy.RequiresProxyID; id != nil; {
		if seen[*id] {
			return common_errors.NewValidationError("proxies can not require each other in a loop")
		}
		seen[*id] = true

		if len(seen) > MaxProxyChainLength {
			return common_errors.NewValidationError(
				fmt.Sprintf("a proxy chain can not be longer than %d proxies", MaxProxyChainLength))
		}

		// The proxy is resolved in the project of the chain, so a proxy of
		// another project can not be pulled into it.
		required, err := store.GetProxy(proxy.ProjectID, *id)
		if err != nil {
			return err
		}

		// Every hop of a chain is reached with ssh -W, so a SOCKS or HTTP proxy
		// would be given to ssh as a destination instead of carrying the
		// connection. It can still be the proxy a repository selects.
		if !required.Type.IsSSH() {
			return common_errors.NewValidationError(
				"only an ssh proxy can be required by another proxy")
		}

		id = required.RequiresProxyID
	}

	return nil
}

// ValidateHostConfig resolves the credential in the project of the mapping. The
// foreign key of ssh_key_id points at access_key without a project condition, so
// a key of another project would be stored and only fail when a task uses it.
func ValidateHostConfig(store Store, hostConfig *HostConfig) error {
	key, err := store.GetAccessKey(hostConfig.ProjectID, hostConfig.SSHKeyID)
	if err != nil {
		return err
	}

	if err = hostConfig.ValidateCredential(key.Type); err != nil {
		return err
	}

	// The unique index catches this too, but only as a constraint violation with
	// nothing a user can act on.
	existing, err := store.GetHostConfigs(hostConfig.ProjectID, RetrieveQueryParams{})
	if err != nil {
		return err
	}

	for _, other := range existing {
		if other.ID != hostConfig.ID && other.Type == hostConfig.Type && other.Name == hostConfig.Name {
			return common_errors.NewValidationError(
				"a mapping for " + hostConfig.Name + " already exists")
		}
	}

	return nil
}

func ValidateInventory(store Store, inventory *Inventory) (err error) {
	if inventory.SSHKeyID != nil {
		_, err = store.GetAccessKey(inventory.ProjectID, *inventory.SSHKeyID)
	}

	if err != nil {
		return
	}

	if inventory.BecomeKeyID != nil {
		_, err = store.GetAccessKey(inventory.ProjectID, *inventory.BecomeKeyID)
	}

	if err != nil {
		return
	}

	if inventory.TemplateID != nil {
		_, err = store.GetTemplate(inventory.ProjectID, *inventory.TemplateID)
	}

	if err != nil {
		return
	}

	// See ValidateRepository: proxy_id is not scoped to the project by its
	// foreign key.
	if inventory.ProxyID != nil {
		_, err = store.GetProxy(inventory.ProjectID, *inventory.ProxyID)
	}

	if err != nil {
		return
	}

	// Only a "file" inventory lives in a repository. The UI keeps the hidden
	// repository_id when the type is switched to static, and API clients may
	// send it too — drop it so the inventory is never routed through the
	// repository path at run time.
	if inventory.Type != InventoryFile {
		inventory.RepositoryID = nil
	}

	if inventory.RepositoryID != nil {
		_, err = store.GetRepository(inventory.ProjectID, *inventory.RepositoryID)
	}

	return
}

type StringArrayField []string

func (m *StringArrayField) Scan(value any) error {
	if value == nil {
		*m = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, m)
	case string:
		return json.Unmarshal([]byte(v), m)
	default:
		return errors.New("unsupported type for MapStringAnyField")
	}
}

// Value implements the driver.Valuer interface for MapStringAnyField
func (m *StringArrayField) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}

type MapStringAnyField map[string]any

func (m *MapStringAnyField) Scan(value any) error {
	if value == nil {
		*m = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, m)
	case string:
		return json.Unmarshal([]byte(v), m)
	default:
		return errors.New("unsupported type for MapStringAnyField")
	}
}

// Value implements the driver.Valuer interface for MapStringAnyField
// DO NOT ADD *, It breaks method call
func (m MapStringAnyField) Value() (driver.Value, error) {
	if m == nil {
		return nil, nil
	}
	return json.Marshal(m)
}
