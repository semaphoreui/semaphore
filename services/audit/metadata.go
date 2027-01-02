package audit

import "github.com/semaphoreui/semaphore/db"

type AuthMethodMetadata struct {
	Method   string `json:"method"`
	Provider string `json:"provider,omitempty"`
}

type DenyMetadata struct {
	Method     string `json:"method"`
	Permission string `json:"permission,omitempty"`
}

type UserCreateMetadata struct {
	Admin    bool `json:"admin"`
	Pro      bool `json:"pro"`
	External bool `json:"external"`
}

type BoolChange struct {
	Old bool `json:"old"`
	New bool `json:"new"`
}

type UserUpdateMetadata struct {
	// Names only, never values.
	Fields []string    `json:"fields"`
	Admin  *BoolChange `json:"admin,omitempty"`
	Pro    *BoolChange `json:"pro,omitempty"`
}

// RoleRef names a role by its unique ID and by the slug it had at the time.
type RoleRef struct {
	ID   int    `json:"id"`
	Slug string `json:"slug"`
}

func NewRoleRef(r db.Role) RoleRef {
	return RoleRef{ID: r.ID, Slug: TruncateName(r.Slug, MaxNameBytes)}
}

func NewRoleRefs(roles []db.Role) []RoleRef {
	refs := make([]RoleRef, 0, len(roles))
	for _, role := range roles {
		refs = append(refs, NewRoleRef(role))
	}
	return refs
}

type MembershipMetadata struct {
	Roles       []RoleRef `json:"roles"`
	SelfRemoval bool      `json:"self_removal"`
	// Set when the member lost the last role because the role was deleted.
	DeletedRole RoleRef `json:"deleted_role,omitzero"`
}

type ProjectRoleMetadata struct {
	OldRoles []RoleRef `json:"old_roles"`
	NewRoles []RoleRef `json:"new_roles,omitzero"`
	// Set when the role was taken away because it was deleted.
	DeletedRole RoleRef `json:"deleted_role,omitzero"`
}

// RoleMetadata describes a role definition: project permission names for a project role, global permission
// ids for a global role.
type RoleMetadata struct {
	Slug        string   `json:"slug"`
	Permissions []string `json:"permissions"`
}

// GlobalRoleMetadata describes a global role given to or taken from a user; the target is the user.
type GlobalRoleMetadata struct {
	Role              RoleRef  `json:"role"`
	GlobalPermissions []string `json:"global_permissions"`
}

type RoleDeleteMetadata struct {
	Slug string `json:"slug"`
	// Set only when the role was deleted together with its assignments.
	Impact *db.RoleImpact `json:"impact,omitempty"`
}

// MappedRoleMetadata describes a role a member got or lost through a group mapping.
type MappedRoleMetadata struct {
	Role      RoleRef `json:"role"`
	Provider  string  `json:"provider"`
	Group     string  `json:"group"`
	MappingID int     `json:"mapping_id"`
	// Why the role changed: login, mapping_created, mapping_deleted or role_deleted.
	Cause string `json:"cause"`
}

const (
	MappedRoleCauseLogin          = "login"
	MappedRoleCauseMappingCreated = "mapping_created"
	MappedRoleCauseMappingDeleted = "mapping_deleted"
	MappedRoleCauseRoleDeleted    = "role_deleted"
)

// NewMappedRoleEvent describes one mapped assignment.
func NewMappedRoleEvent(kind Kind, m db.MappedRole, cause string) Event {
	return Event{
		Kind:      kind,
		Target:    UserTarget(m.UserID, m.Username),
		ProjectID: m.ProjectID,
		Metadata: MappedRoleMetadata{
			Role:      RoleRef{ID: m.RoleID, Slug: TruncateName(m.RoleSlug, MaxNameBytes)},
			Provider:  m.Provider,
			Group:     m.Group,
			MappingID: m.MappingID,
			Cause:     cause,
		},
	}
}

// RoleMappingMetadata describes a group mapping that an admin created, changed or deleted.
type RoleMappingMetadata struct {
	Provider string  `json:"provider"`
	Group    string  `json:"group"`
	Role     RoleRef `json:"role"`
	// The role the mapping gave before a change.
	OldRole RoleRef `json:"old_role,omitzero"`
}

type TemplatePermissionMetadata struct {
	TemplateID  int      `json:"template_id"`
	Role        RoleRef  `json:"role,omitzero"`
	Permissions []string `json:"permissions,omitempty"`
}

type WorkflowPermissionMetadata struct {
	WorkflowID  int      `json:"workflow_id"`
	Role        RoleRef  `json:"role,omitzero"`
	Permissions []string `json:"permissions,omitempty"`
}

type SettingsMetadata struct {
	// Keys only, never values.
	Keys []string `json:"keys"`
}

type LifecycleMetadata struct {
	Destinations []string `json:"destinations"`
}

// ExportMetadata describes a download of audit events: the query string filters and how many events were sent.
type ExportMetadata struct {
	Format   string              `json:"format"`
	Filters  map[string][]string `json:"filters"`
	Events   int64               `json:"events"`
	Complete bool                `json:"complete"`
}

type RetentionMetadata struct {
	Deleted       int64 `json:"deleted"`
	LastSeq       int64 `json:"last_seq"`
	RetentionDays int   `json:"retention_days"`
}

// GlobalPermissionNames lists the global permissions of a mask by their catalog ids.
func GlobalPermissionNames(p db.GlobalPermission) []string {
	names := []string{}
	for _, definition := range db.GlobalPermissionCatalog() {
		if p.Can(definition.Permission) {
			names = append(names, definition.ID)
		}
	}
	return names
}

func PermissionNames(p db.ProjectUserPermission) []string {
	names := []string{}
	if p&db.CanReadProject != 0 {
		names = append(names, "read_project")
	}
	if p&db.CanRunProjectTasks != 0 {
		names = append(names, "run_tasks")
	}
	if p&db.CanUpdateProject != 0 {
		names = append(names, "update_project")
	}
	if p&db.CanManageProjectResources != 0 {
		names = append(names, "manage_resources")
	}
	if p&db.CanManageProjectUsers != 0 {
		names = append(names, "manage_users")
	}
	if p&db.CanRunWorkflows != 0 {
		names = append(names, "run_workflows")
	}
	if p&db.CanEditWorkflows != 0 {
		names = append(names, "edit_workflows")
	}
	if p&db.CanApproveWorkflows != 0 {
		names = append(names, "approve_workflows")
	}
	return names
}

type ProjectCreateMetadata struct {
	Demo bool `json:"demo"`
}

type BackupRestoreMetadata struct {
	// Object counts per backup section, never the objects.
	Objects map[string]int `json:"objects"`
}

type TemplateMetadata struct {
	App                string `json:"app"`
	CreatedInventoryID int    `json:"created_inventory_id,omitempty"`
	Partial            bool   `json:"partial,omitempty"`
}

type TemplateInventoryMetadata struct {
	InventoryID int `json:"inventory_id"`
}

// ScheduleMetadata names what the schedule starts: exactly one of
// TemplateID and WorkflowID is set.
type ScheduleMetadata struct {
	TemplateID int `json:"template_id,omitempty"`
	WorkflowID int `json:"workflow_id,omitempty"`
}

// IntegrationMetadata names the integration's group and what it starts:
// exactly one of TemplateID and WorkflowID is set.
type IntegrationMetadata struct {
	GroupID    int `json:"group_id"`
	TemplateID int `json:"template_id,omitempty"`
	WorkflowID int `json:"workflow_id,omitempty"`
}

type IntegrationPartMetadata struct {
	IntegrationID int `json:"integration_id,omitempty"`
}

// EndpointMetadata says how an endpoint checks the webhooks it receives;
// auth_method=none lets anyone with a URL start its integrations.
type EndpointMetadata struct {
	AuthMethod string `json:"auth_method"`
}

// EndpointPartMetadata names the endpoint an alias belongs to. The alias
// value itself is a bearer secret and is never recorded.
type EndpointPartMetadata struct {
	EndpointID int `json:"endpoint_id,omitempty"`
}

// IntegrationGroupMetadata names the endpoint a group runs from and the auth
// it checks: the endpoint's, or its own when AuthOverride is set.
type IntegrationGroupMetadata struct {
	EndpointID   int    `json:"endpoint_id"`
	AuthOverride bool   `json:"auth_override"`
	AuthMethod   string `json:"auth_method,omitempty"`
}

type HostConfigMetadata struct {
	Type string `json:"type"`
}

// ExecutionEnvironmentMetadata names the image the tasks run in and the credential it is pulled
// with; never the login or the password.
type ExecutionEnvironmentMetadata struct {
	Image         string `json:"image"`
	PullPolicy    string `json:"pull_policy,omitempty"`
	RegistryKeyID int    `json:"registry_key_id,omitempty"`
}

// InventoryMetadata names the inventory type. For an mcp inventory it also
// counts its MCP servers after the save; never a URL or a token. For a managed
// inventory it names the top-level variable keys the save changed; never their
// values.
type InventoryMetadata struct {
	Type             string   `json:"type"`
	McpServers       int      `json:"mcp_servers,omitempty"`
	AddedVariables   []string `json:"added_variables,omitempty"`
	RemovedVariables []string `json:"removed_variables,omitempty"`
	ChangedVariables []string `json:"changed_variables,omitempty"`
}

type EnvironmentMetadata struct {
	SecretsCreated int  `json:"secrets_created"`
	SecretsUpdated int  `json:"secrets_updated"`
	SecretsDeleted int  `json:"secrets_deleted"`
	Partial        bool `json:"partial,omitempty"`
}

// DeleteMetadata marks a delete whose row is gone but whose secrets were not all removed.
type DeleteMetadata struct {
	Partial bool `json:"partial,omitempty"`
}

type CredentialMetadata struct {
	Type string `json:"type"`
}

type SecretStorageMetadata struct {
	Type string `json:"type"`
}

type TaskCreateMetadata struct {
	Trigger       string `json:"trigger"`
	TemplateID    int    `json:"template_id"`
	ScheduleID    int    `json:"schedule_id,omitempty"`
	IntegrationID int    `json:"integration_id,omitempty"`
	ParentTaskID  int    `json:"parent_task_id,omitempty"`
	WorkflowRunID int    `json:"workflow_run_id,omitempty"`
}

type TaskCompleteMetadata struct {
	// The final task status, for example success, error, stopped or stopping.
	Result      string `json:"result"`
	EndReason   string `json:"end_reason,omitempty"`
	TemplateID  int    `json:"template_id"`
	InitiatorID int    `json:"initiator_id,omitempty"`
	DurationMS  int64  `json:"duration_ms"`
}

type TaskMetadata struct {
	TemplateID int `json:"template_id"`
}

// The target of a workflow approval event is the workflow; the run and the node say which step.
type WorkflowApprovalMetadata struct {
	RunID  int `json:"run_id"`
	NodeID int `json:"node_id"`
}

type RunnerRegisterMetadata struct {
	Token string `json:"token"`
}

// InventoryVariablesMetadata names the top-level variable keys that changed, never their values.
// It is not the metadata of an event by itself: InventoryMetadata and InventoryHostMetadata carry its fields.
type InventoryVariablesMetadata struct {
	AddedVariables   []string `json:"added_variables,omitempty"`
	RemovedVariables []string `json:"removed_variables,omitempty"`
	ChangedVariables []string `json:"changed_variables,omitempty"`
}

type InventoryHostMetadata struct {
	InventoryID   int    `json:"inventory_id"`
	InventoryName string `json:"inventory_name"`
	// Field names only: name, description, variables.
	ChangedFields    []string `json:"changed_fields,omitempty"`
	OldName          string   `json:"old_name,omitempty"`
	AddedVariables   []string `json:"added_variables,omitempty"`
	RemovedVariables []string `json:"removed_variables,omitempty"`
	ChangedVariables []string `json:"changed_variables,omitempty"`
	// Names of the groups a deleted host was in.
	Groups []string `json:"groups,omitempty"`
	// A list too long for one record is split, part runs from 1 to parts.
	Part  int `json:"part,omitempty"`
	Parts int `json:"parts,omitempty"`
}

type InventoryGroupMetadata struct {
	InventoryID   int    `json:"inventory_id"`
	InventoryName string `json:"inventory_name"`
	// Field names only: name, description, variables.
	ChangedFields    []string `json:"changed_fields,omitempty"`
	OldName          string   `json:"old_name,omitempty"`
	AddedVariables   []string `json:"added_variables,omitempty"`
	RemovedVariables []string `json:"removed_variables,omitempty"`
	ChangedVariables []string `json:"changed_variables,omitempty"`
	// Names of the hosts whose link changed.
	Hosts []string `json:"hosts,omitempty"`
	// Names of the child groups whose link changed, or of all children of a deleted group.
	Children []string `json:"children,omitempty"`
	// Names of the groups a deleted group was a direct child of.
	Parents []string `json:"parents,omitempty"`
	// Direct hosts of a deleted group are only counted, there may be thousands.
	HostCount int `json:"host_count,omitempty"`
	// A list too long for one record is split, part runs from 1 to parts.
	Part  int `json:"part,omitempty"`
	Parts int `json:"parts,omitempty"`
}

type InventorySourceMetadata struct {
	InventoryID   int    `json:"inventory_id"`
	InventoryName string `json:"inventory_name"`
	Type          string `json:"type"`
	// Name of the repository, empty for a source without one.
	Repository string `json:"repository,omitempty"`
	// Settings of the type, the path for git. Secrets are not among them.
	Params       map[string]any `json:"params,omitempty"`
	SyncEnabled  bool           `json:"sync_enabled"`
	SyncInterval int            `json:"sync_interval,omitempty"`
	// Hosts and groups a deleted source took with it, only counted as there may be thousands.
	Hosts  int `json:"hosts,omitempty"`
	Groups int `json:"groups,omitempty"`
}

// InventorySourceSyncMetadata counts what a sync changed, adopted rows are also counted as changed.
type InventorySourceSyncMetadata struct {
	InventoryID   int    `json:"inventory_id"`
	InventoryName string `json:"inventory_name"`
	HostsAdded    int    `json:"hosts_added"`
	HostsChanged  int    `json:"hosts_changed"`
	HostsRemoved  int    `json:"hosts_removed"`
	GroupsAdded   int    `json:"groups_added"`
	GroupsChanged int    `json:"groups_changed"`
	GroupsRemoved int    `json:"groups_removed"`
	Adopted       int    `json:"adopted"`
	Skipped       int    `json:"skipped"`
	// VariablesChanged is true when the variables of the source changed
	VariablesChanged bool `json:"variables_changed"`
	// WorkflowID and WorkflowRunID name the workflow run whose node started the sync
	WorkflowID    int `json:"workflow_id,omitempty"`
	WorkflowRunID int `json:"workflow_run_id,omitempty"`
}

// NewInventorySourceSyncEvent describes what one sync of a source changed.
func NewInventorySourceSyncEvent(inventory db.Inventory, source db.InventorySource, result db.InventorySyncResult) Event {
	return Event{
		Kind:      ResourceInventorySourceSync,
		Target:    ResourceTarget(TargetInventorySource, source.ID, source.Name),
		ProjectID: inventory.ProjectID,
		Metadata: InventorySourceSyncMetadata{
			InventoryID:      inventory.ID,
			InventoryName:    inventory.Name,
			HostsAdded:       result.HostsAdded,
			HostsChanged:     result.HostsChanged,
			HostsRemoved:     result.HostsRemoved,
			GroupsAdded:      result.GroupsAdded,
			GroupsChanged:    result.GroupsChanged,
			GroupsRemoved:    result.GroupsRemoved,
			Adopted:          result.Adopted,
			Skipped:          result.SkippedCount,
			VariablesChanged: result.VariablesChanged,
		},
	}
}
