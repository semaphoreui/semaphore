package pro_interfaces

type Features struct {
	ProjectRunners            bool `json:"project_runners"`
	TerraformBackend          bool `json:"terraform_backend"`
	TaskSummary               bool `json:"task_summary"`
	SecretStorages            bool `json:"secret_storages"`
	SecretStorageManagement   bool `json:"secret_storage_management"`
	SecretStorageManagementEx bool `json:"secret_storage_management_ex"`
	CustomRolesManagement     bool `json:"custom_roles_management"`
	// GlobalRolesManagement enables instance-level roles with global permissions and their assignment to
	// users. In a Pro plan only Pro users have it; in Enterprise everyone.
	GlobalRolesManagement bool `json:"global_roles_management"`
	HighAvailability      bool `json:"high_availability"`
	Workflows             bool `json:"workflows"`
	// WorkflowIntegrationsManagement lets an integration (webhook) start a workflow instead of a
	// template. In a Pro plan only Pro users have it; in Enterprise everyone. Without it the API
	// refuses to create an integration with a workflow target or to point an existing one at a
	// different workflow.
	WorkflowIntegrationsManagement bool `json:"workflow_integrations_management"`
	// WorkflowSchedulesManagement lets a schedule start a workflow instead of a template. In a
	// Pro plan only Pro users have it; in Enterprise everyone. Without it the API refuses to
	// create a schedule with a workflow target or to point an existing one at a different
	// workflow.
	WorkflowSchedulesManagement bool `json:"workflow_schedules_management"`
	DockerExecutor              bool `json:"docker_executor"`
	K8sExecutor                 bool `json:"k8s_executor"`
	AuditLogFilters             bool `json:"audit_log_filters"`
	// Hosts opens the hosts registry: the hosts the tasks ran on, per project and for the whole
	// instance. In a Pro plan only Pro users have it; in Enterprise everyone. Without it the API
	// refuses to list or show hosts; the hosts are still recorded.
	Hosts bool `json:"hosts"`
	// IntegrationHistory lets project members read the history of integration (webhook) calls.
	// In a Pro plan only Pro users have it; in Enterprise everyone. Without it the API refuses
	// to list or show calls; the calls are still recorded, so the history is there once the user
	// gets the feature.
	IntegrationHistory bool `json:"integration_history"`
	// MCP lets the user work with the built-in MCP server: issue MCP tokens
	// and connect an MCP client. In a Pro plan only Pro users have it; in
	// Enterprise everyone. The server must also have mcp.enabled set.
	MCP bool `json:"mcp"`
	// InventoryExternalSources lets a managed inventory take hosts from an outside system other
	// than Git. Without it the API refuses to create or change such a source and its sync fails;
	// the hosts it brought stay.
	InventoryExternalSources bool `json:"inventory_external_sources"`
	// GalaxyServer opens the built-in Galaxy server: its administration and the use of it in tasks. In
	// a Pro plan only Pro users administer it; in Enterprise everyone with the permission. A task needs
	// only the plan.
	GalaxyServer bool `json:"galaxy_server"`
}

// A refusal of MCP for want of the license names MCPLicenseFeature in the audit record and
// answers MCPNeedsLicense; the MCP endpoint and the MCP token routes share both.
const (
	MCPLicenseFeature = "mcp"
	MCPNeedsLicense   = "The MCP server needs a Pro seat on a Semaphore Pro license, or a Semaphore Enterprise license"
)
