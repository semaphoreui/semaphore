package sql

import (
	"github.com/Masterminds/squirrel"
	"github.com/semaphoreui/semaphore/db"
)

func (d *SqlDb) GetInventory(projectID int, inventoryID int) (inventory db.Inventory, err error) {
	err = d.getObject(projectID, db.InventoryProps, inventoryID, &inventory)

	return
}

func (d *SqlDb) GetInventories(projectID int, params db.RetrieveQueryParams, types []db.InventoryType) ([]db.Inventory, error) {
	var inventories []db.Inventory

	// The inventories of a template are the ones it owns and the shared
	// workspaces attached to it, so this filter replaces the owner filter of
	// getObjects, which knows the template_id column only.
	templateID := params.Ownership.TemplateID
	if params.Ownership.WithoutOwnerOnly {
		templateID = nil
	}
	params.Ownership.TemplateID = nil

	err := d.getObjects(projectID, db.InventoryProps, params, func(builder squirrel.SelectBuilder) squirrel.SelectBuilder {
		if templateID != nil {
			builder = builder.Where(squirrel.Or{
				squirrel.Eq{"pe.template_id": *templateID},
				squirrel.Expr(
					"pe.id in (select inventory_id from project__template_inventory where project_id=? and template_id=?)",
					projectID, *templateID),
			})
		}

		if len(types) == 0 {
			return builder
		}

		return builder.Where(squirrel.Eq{"type": types})
	}, &inventories)
	return inventories, err
}

func (d *SqlDb) GetInventoryRefs(projectID int, inventoryID int) (db.ObjectReferrers, error) {
	return d.getObjectRefs(projectID, db.InventoryProps, inventoryID)
}

func (d *SqlDb) DeleteInventory(projectID int, inventoryID int) error {
	return d.deleteObject(projectID, db.InventoryProps, inventoryID)
}

// inventoryUpdateQuery and inventoryInsert are shared by the plain and
// the transactional (MCP) writes of an inventory row.
const inventoryUpdateQuery = "update project__inventory set " +
	"name=?, type=?, runner_tag=?, ssh_key_id=?, inventory=?, " +
	"become_key_id=?, template_id=?, shared=?, repository_id=? " +
	"where id=? and project_id=?"

func inventoryUpdateArgs(inventory db.Inventory) []any {
	return []any{
		inventory.Name,
		inventory.Type,
		inventory.RunnerTag,
		inventory.SSHKeyID,
		inventory.Inventory,
		inventory.BecomeKeyID,
		inventory.TemplateID,
		inventory.Shared,
		inventory.RepositoryID,
		inventory.ID,
		inventory.ProjectID,
	}
}

func inventoryInsert(inventory db.Inventory) (string, []any, error) {
	return squirrel.Insert("project__inventory").
		SetMap(map[string]any{
			"project_id":     inventory.ProjectID,
			"name":           inventory.Name,
			"type":           inventory.Type,
			"ssh_key_id":     inventory.SSHKeyID,
			"inventory":      inventory.Inventory,
			"become_key_id":  inventory.BecomeKeyID,
			"template_id":    inventory.TemplateID,
			"shared":         inventory.Shared,
			"repository_id":  inventory.RepositoryID,
			"runner_tag":     inventory.RunnerTag,
			"variables":      inventory.Variables,
			"variable_count": inventory.VariableCount,
		}).
		ToSql()
}

func (d *SqlDb) UpdateInventory(inventory db.Inventory) error {
	_, err := d.exec(inventoryUpdateQuery, inventoryUpdateArgs(inventory)...)

	return err
}

func (d *SqlDb) SetInventoryVariables(projectID, inventoryID int, variables string) error {
	_, err := d.exec("update project__inventory set variables=?, variable_count=? where id=? and project_id=?",
		variables, db.CountInventoryVariables(variables), inventoryID, projectID)
	return err
}

func (d *SqlDb) CreateInventory(inventory db.Inventory) (newInventory db.Inventory, err error) {
	inventory.VariableCount = db.CountInventoryVariables(inventory.VariablesText())

	query, args, err := inventoryInsert(inventory)
	if err != nil {
		return
	}

	insertID, err := d.insert("id", query, args...)
	if err != nil {
		return
	}

	newInventory = inventory
	newInventory.ID = insertID
	return
}
