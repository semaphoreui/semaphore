package projects

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/semaphoreui/semaphore/api/helpers"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/services/audit"

	"os"
	"path/filepath"
	"strings"
)

// InventoryMiddleware ensures an inventory exists and loads it to the context
func InventoryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		project := helpers.GetFromContext(r, "project").(db.Project)
		inventoryID, ok := helpers.GetIntParamOrAbort("inventory_id", w, r)
		if !ok {
			return
		}

		inventory, err := helpers.Store(r).GetInventory(project.ID, inventoryID)

		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		r = helpers.SetContextValue(r, "inventory", inventory)
		next.ServeHTTP(w, r)
	})
}

func GetInventoryRefs(w http.ResponseWriter, r *http.Request) {
	inventory := helpers.GetFromContext(r, "inventory").(db.Inventory)
	refs, err := helpers.Store(r).GetInventoryRefs(inventory.ProjectID, inventory.ID)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.WriteJSON(w, http.StatusOK, refs)
}

// GetInventory returns an inventory from the database
func GetInventory(w http.ResponseWriter, r *http.Request) {
	if inventory := helpers.GetFromContext(r, "inventory"); inventory != nil {
		inv := inventory.(db.Inventory)

		if inv.Type == db.InventoryMcp {
			servers, err := helpers.Store(r).GetMcpServers(inv.ProjectID, inv.ID)
			if err != nil {
				helpers.WriteError(w, err)
				return
			}
			inv.McpServers = servers
		}

		helpers.WriteJSON(w, http.StatusOK, inv)
		return
	}

	project := helpers.GetFromContext(r, "project").(db.Project)

	// With template_id, the inventories attached to that template; without
	// it, every inventory of the project
	params := helpers.QueryParamsOfTemplate(r.URL, db.InventoryProps)

	app := r.URL.Query().Get("app")

	var types []db.InventoryType

	if app != "" {
		types = db.TemplateApp(app).InventoryTypes()
	}

	inventories, err := helpers.Store(r).GetInventories(project.ID, params, types)

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	// The nil field hides the variables text, a list row carries only the count
	rows := make([]struct {
		db.Inventory
		Variables *string `json:"variables,omitempty"`
	}, len(inventories))
	for i, inventory := range inventories {
		rows[i].Inventory = inventory
	}

	helpers.WriteJSON(w, http.StatusOK, rows)
}

// validateMcpInventoryFields rejects the fields that make no sense for an mcp
// inventory: it has no inventory text, hosts or repository.
func validateMcpInventoryFields(inventory db.Inventory) error {
	if inventory.Inventory != "" {
		return common_errors.NewValidationError("mcp inventory must not have the inventory field, use mcp_servers")
	}
	if inventory.SSHKeyID != nil || inventory.BecomeKeyID != nil {
		return common_errors.NewValidationError("mcp inventory must not have ssh_key_id or become_key_id")
	}
	if inventory.RepositoryID != nil {
		return common_errors.NewValidationError("mcp inventory must not have repository_id")
	}
	return nil
}

// inventoryMetadata is the audit metadata of an inventory that is not mcp: its
// type and the variable keys a save of a managed inventory changed.
func inventoryMetadata(inventoryType db.InventoryType, diff audit.InventoryVariablesMetadata) audit.InventoryMetadata {
	return audit.InventoryMetadata{
		Type:             string(inventoryType),
		AddedVariables:   diff.AddedVariables,
		RemovedVariables: diff.RemovedVariables,
		ChangedVariables: diff.ChangedVariables,
	}
}

// AddInventory creates an inventory in the database
func AddInventory(w http.ResponseWriter, r *http.Request) {
	project := helpers.GetFromContext(r, "project").(db.Project)

	var inventory db.Inventory

	if !helpers.Bind(w, r, &inventory) {
		return
	}

	mcpServers := inventory.McpServers
	inventory.McpServers = nil

	if inventory.ProjectID != project.ID {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Project ID in body and URL must be the same",
		})
		return
	}

	switch inventory.Type {
	case db.InventoryStatic,
		db.InventoryStaticYaml,
		db.InventoryFile,
		db.InventoryTofuWorkspace,
		db.InventoryTerraformWorkspace,
		db.InventoryManaged,
		db.InventoryMcp:
		break
	default:
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Not supported inventory type",
		})
		return
	}

	if inventory.Type != db.InventoryMcp && len(mcpServers) > 0 {
		helpers.WriteErrorStatus(w, "mcp_servers is allowed only for an mcp inventory", http.StatusBadRequest)
		return
	}

	if inventory.Type == db.InventoryMcp {
		if err := validateMcpInventoryFields(inventory); err != nil {
			helpers.WriteError(w, err)
			return
		}
	}

	if inventory.Type == db.InventoryManaged {
		if _, err := db.ParseInventoryVariables(inventory.VariablesText()); err != nil {
			helpers.WriteError(w, err)
			return
		}
		inventory.Inventory = ""
	} else {
		inventory.Variables = nil
	}

	err := db.ValidateInventory(helpers.Store(r), &inventory)
	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	var newInventory db.Inventory
	meta := audit.InventoryMetadata{Type: string(inventory.Type)}

	if inventory.Type == db.InventoryMcp {
		newInventory, newInventory.McpServers, err = helpers.Store(r).CreateMcpInventory(inventory, mcpServers)
		meta.McpServers = len(newInventory.McpServers)
	} else {
		newInventory, err = helpers.Store(r).CreateInventory(inventory)
	}

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	if newInventory.Type == db.InventoryManaged {
		meta = inventoryMetadata(newInventory.Type, diffVariables("", newInventory.VariablesText()))
	}

	helpers.EventLog(r, helpers.EventLogCreate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   project.ID,
		ObjectType:  db.EventInventory,
		ObjectID:    newInventory.ID,
		Description: fmt.Sprintf("Inventory %s created", inventory.Name),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceInventoryCreate,
		Target:    audit.ResourceTarget(audit.TargetInventory, newInventory.ID, newInventory.Name),
		ProjectID: project.ID,
		Metadata:  meta,
	})

	helpers.WriteJSON(w, http.StatusCreated, newInventory)
}

// IsValidInventoryPath tests a path to ensure it is below the cwd
func IsValidInventoryPath(path string) bool {

	currentPath, err := os.Getwd()
	if err != nil {
		return false
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	relPath, err := filepath.Rel(currentPath, absPath)
	if err != nil {
		return false
	}

	return !strings.HasPrefix(relPath, "..")
}

// UpdateInventory writes updated values to an existing inventory item in the database
func UpdateInventory(w http.ResponseWriter, r *http.Request) {
	oldInventory := helpers.GetFromContext(r, "inventory").(db.Inventory)

	var inventory db.Inventory

	if !helpers.Bind(w, r, &inventory) {
		return
	}

	// A nil list keeps the servers as they are, an empty one removes them all.
	mcpServers := inventory.McpServers
	inventory.McpServers = nil

	if inventory.ID != oldInventory.ID {
		helpers.WriteErrorStatus(w,
			"Inventory ID in body and URL must be the same",
			http.StatusBadRequest)
		return
	}

	if inventory.ProjectID != oldInventory.ProjectID {
		helpers.WriteErrorStatus(w,
			"project ID in body and URL must be the same",
			http.StatusBadRequest)
		return
	}

	// An mcp inventory keeps its servers in another table, and other
	// types are used by templates that can not run with MCP servers.
	if (inventory.Type == db.InventoryMcp) != (oldInventory.Type == db.InventoryMcp) {
		helpers.WriteErrorStatus(w,
			"inventory type can not be changed to or from mcp",
			http.StatusBadRequest)
		return
	}

	if inventory.Type != oldInventory.Type &&
		(inventory.Type == db.InventoryManaged || oldInventory.Type == db.InventoryManaged) {
		helpers.WriteErrorStatus(w,
			"the type of a managed inventory can not be changed",
			http.StatusBadRequest)
		return
	}

	switch inventory.Type {
	case db.InventoryTerraformWorkspace, db.InventoryTofuWorkspace:
	case db.InventoryStatic, db.InventoryStaticYaml:
	case db.InventoryManaged:
		inventory.Inventory = ""
	case db.InventoryMcp:
		if err := validateMcpInventoryFields(inventory); err != nil {
			helpers.WriteError(w, err)
			return
		}
	case db.InventoryFile:
		if !IsValidInventoryPath(inventory.Inventory) {
			helpers.WriteErrorStatus(w, "Invalid inventory file pathname. Must be: path/to/inventory.", http.StatusBadRequest)
			return
		}
	default:
		helpers.WriteErrorStatus(w,
			"unknown inventory type: "+string(inventory.Type),
			http.StatusBadRequest)
		return
	}

	if inventory.Type != db.InventoryMcp && len(mcpServers) > 0 {
		helpers.WriteErrorStatus(w, "mcp_servers is allowed only for an mcp inventory", http.StatusBadRequest)
		return
	}

	if err := db.ValidateInventory(helpers.Store(r), &inventory); err != nil {
		helpers.WriteError(w, err)
		return
	}

	meta := audit.InventoryMetadata{Type: string(inventory.Type)}

	if inventory.Type == db.InventoryMcp && mcpServers != nil {
		servers, err := helpers.Store(r).UpdateMcpInventory(inventory, mcpServers)
		if err != nil {
			helpers.WriteError(w, err)
			return
		}

		meta.McpServers = len(servers)
	} else if err := helpers.Store(r).UpdateInventory(inventory); err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogUpdate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   oldInventory.ProjectID,
		ObjectType:  db.EventInventory,
		ObjectID:    oldInventory.ID,
		Description: fmt.Sprintf("Inventory %s updated", inventory.Name),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceInventoryUpdate,
		Target:    audit.ResourceTarget(audit.TargetInventory, oldInventory.ID, inventory.Name),
		ProjectID: oldInventory.ProjectID,
		Metadata:  meta,
	})

	w.WriteHeader(http.StatusNoContent)
}

// SetInventoryVariables replaces the variables of a managed inventory and leaves its other fields alone.
func SetInventoryVariables(w http.ResponseWriter, r *http.Request) {
	inventory, ok := managedInventory(w, r)
	if !ok {
		return
	}

	var body struct {
		Variables *string `json:"variables"`
	}
	if !helpers.Bind(w, r, &body) {
		return
	}

	// An empty body would otherwise clear the variables
	if body.Variables == nil {
		helpers.WriteErrorStatus(w, "variables are required", http.StatusBadRequest)
		return
	}

	if _, err := db.ParseInventoryVariables(*body.Variables); err != nil {
		helpers.WriteError(w, err)
		return
	}

	if err := helpers.Store(r).SetInventoryVariables(inventory.ProjectID, inventory.ID, *body.Variables); err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogUpdate, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   inventory.ProjectID,
		ObjectType:  db.EventInventory,
		ObjectID:    inventory.ID,
		Description: fmt.Sprintf("Inventory %s updated", inventory.Name),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceInventoryUpdate,
		Target:    audit.ResourceTarget(audit.TargetInventory, inventory.ID, inventory.Name),
		ProjectID: inventory.ProjectID,
		Metadata:  inventoryMetadata(inventory.Type, diffVariables(inventory.VariablesText(), *body.Variables)),
	})

	w.WriteHeader(http.StatusNoContent)
}

// RemoveInventory deletes an inventory from the database
func RemoveInventory(w http.ResponseWriter, r *http.Request) {
	inventory := helpers.GetFromContext(r, "inventory").(db.Inventory)
	err := helpers.Store(r).DeleteInventory(inventory.ProjectID, inventory.ID)
	if errors.Is(err, db.ErrInvalidOperation) {
		helpers.WriteJSON(w, http.StatusBadRequest, map[string]any{
			"error": "Inventory is in use by a template, schedule, integration or workflow revision",
			"inUse": true,
		})
		return
	}

	if err != nil {
		helpers.WriteError(w, err)
		return
	}

	helpers.EventLog(r, helpers.EventLogDelete, helpers.EventLogItem{
		UserID:      helpers.UserFromContext(r).ID,
		ProjectID:   inventory.ProjectID,
		ObjectType:  db.EventInventory,
		ObjectID:    inventory.ID,
		Description: fmt.Sprintf("Inventory %s deleted", inventory.Name),
	})

	helpers.Audit(r).Record(r.Context(), audit.Event{
		Kind:      audit.ResourceInventoryDelete,
		Target:    audit.ResourceTarget(audit.TargetInventory, inventory.ID, inventory.Name),
		ProjectID: inventory.ProjectID,
	})

	w.WriteHeader(http.StatusNoContent)
}
