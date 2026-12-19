package db

import "github.com/semaphoreui/semaphore/pkg/common_errors"

type InventoryType string

const (
	InventoryStatic     InventoryType = "static"
	InventoryStaticYaml InventoryType = "static-yaml"
	// InventoryFile means that it is path to the Ansible inventory file
	InventoryFile                InventoryType = "file"
	InventoryManaged             InventoryType = "managed"
	InventoryTerraformWorkspace  InventoryType = "terraform-workspace"
	InventoryTofuWorkspace       InventoryType = "tofu-workspace"
	InventoryTerragruntWorkspace InventoryType = "terragrunt-workspace"
	// InventoryMcp is a list of MCP servers available to an AI agent. The
	// servers are rows of project__inventory_mcp (McpServer); the inventory
	// field itself stays empty.
	InventoryMcp InventoryType = "mcp"
)

func (i InventoryType) IsStatic() bool {
	return i == InventoryStatic || i == InventoryStaticYaml
}

// IsWorkspace reports whether the inventory is a workspace of Terraform,
// OpenTofu or Terragrunt.
func (i InventoryType) IsWorkspace() bool {
	return i == InventoryTerraformWorkspace || i == InventoryTofuWorkspace || i == InventoryTerragruntWorkspace
}

// Inventory is the model of an ansible inventory file
type Inventory struct {
	ID        int    `db:"id" json:"id" backup:"-"`
	Name      string `db:"name" json:"name" binding:"required"`
	ProjectID int    `db:"project_id" json:"project_id" backup:"-"`
	Inventory string `db:"inventory" json:"inventory"`

	// Variables are the group variables of a managed inventory, YAML or JSON
	Variables *string `db:"variables" json:"variables"`
	// VariableCount is the number of top-level variables, set when they are saved
	VariableCount int `db:"variable_count" json:"variable_count" backup:"-"`

	// accesses hosts in inventory
	SSHKeyID *int      `db:"ssh_key_id" json:"ssh_key_id" backup:"-"`
	SSHKey   AccessKey `db:"-" json:"-" backup:"-"`

	BecomeKeyID *int      `db:"become_key_id" json:"become_key_id" backup:"-"`
	BecomeKey   AccessKey `db:"-" json:"-" backup:"-"`

	// static/file
	Type InventoryType `db:"type" json:"type"`

	// TemplateID is an ID of template which holds the inventory
	// It is not used now but can be used in feature for
	// inventories which can not be used more than one template
	// at once.
	TemplateID *int `db:"template_id" json:"template_id" backup:"-"`

	// Shared marks a workspace several templates can be attached to at once,
	// through InventoryManager.AttachSharedInventory. A shared workspace has
	// no TemplateID and never gets one again: the templates attached to it
	// would lose it. A workspace with neither is free: one template can take
	// it for its own.
	Shared bool `db:"shared" json:"shared"`

	// RepositoryID is an ID of repo where inventory stored.
	// If null than inventory will be got from template repository.
	RepositoryID *int        `db:"repository_id" json:"repository_id" backup:"-"`
	Repository   *Repository `db:"-" json:"-" backup:"-"`

	// RunnerTag is a tag which allow join inventory to the runner.
	RunnerTag *string `db:"runner_tag" json:"runner_tag,omitempty"`

	// McpServers are the servers of an InventoryMcp inventory, filled by the
	// API when it returns one inventory. Not a column: servers are rows of
	// project__inventory_mcp. Tokens are never included, only HasToken.
	McpServers []McpServer `db:"-" json:"mcp_servers,omitempty" backup:"-"`
}

// The refusals of the store to change which workspaces a template runs in.
// They are validation errors, so the API answers them with 400 and their text.
var (
	// ErrInventoryNotAttached: a workspace template takes as its default
	// only a workspace it owns or is attached to.
	ErrInventoryNotAttached error = common_errors.NewValidationError("Inventory is not attached to this template")
	// ErrDefaultWorkspaceDetach: a workspace template runs its tasks in the
	// default workspace, so without it among its workspaces it could not
	// start one.
	ErrDefaultWorkspaceDetach error = common_errors.NewValidationError("The default workspace of a template can not be detached")
)

// InventoriesWithAttachments is the inventories of a project at one moment,
// with the templates attached to the shared workspaces among them: every
// workspace of Attachments is in Inventories and is shared there.
type InventoriesWithAttachments struct {
	Inventories []Inventory
	// Attachments are the ids of the shared workspaces attached to each
	// template, by the id of the template.
	Attachments map[int][]int
}

func (e Inventory) GetFilename() string {
	if e.Type != InventoryFile {
		return ""
	}

	return e.Inventory
}

// VariablesText is the variables text, empty when the column is null
func (e Inventory) VariablesText() string {
	if e.Variables == nil {
		return ""
	}

	return *e.Variables
}

// ValidateSharing checks the Shared flag of an inventory about to be saved;
// old is the stored inventory, nil when the inventory is created. Sharing is
// one-way: several templates may already run in a shared workspace, so it can
// be neither taken back nor given to one template for its own.
func (e Inventory) ValidateSharing(old *Inventory) error {
	if old != nil && old.Shared && !e.Shared {
		return common_errors.NewValidationError("a shared workspace can not be made not shared")
	}

	if !e.Shared {
		return nil
	}

	if !e.Type.IsWorkspace() {
		return common_errors.NewValidationError("only a workspace can be shared")
	}

	if e.TemplateID != nil {
		return common_errors.NewValidationError("a shared workspace can not be owned by a template")
	}

	return nil
}

func (e Inventory) Validate() error {
	if e.RunnerTag == nil && *e.RunnerTag == "" {
		return common_errors.NewValidationError("template runner tag can not be empty")
	}

	return nil
}
