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

	// The inventories of a template are the ones attached to it
	templateID := params.Ownership.TemplateID

	err := d.getObjects(projectID, db.InventoryProps, params, func(builder squirrel.SelectBuilder) squirrel.SelectBuilder {
		if templateID != nil {
			builder = builder.Where(
				"pe.id in (select inventory_id from project__template_inventory where project_id=? and template_id=?)",
				projectID, *templateID)
		}

		if len(types) == 0 {
			return builder
		}

		return builder.Where(squirrel.Eq{"type": types})
	}, &inventories)
	return inventories, err
}

func (d *SqlDb) GetInventoryRefs(projectID int, inventoryID int) (refs db.ObjectReferrers, err error) {
	refs, err = d.getObjectRefs(projectID, db.InventoryProps, inventoryID)
	if err != nil {
		return
	}

	// An inventory is used by every template attached to it, and
	// getObjectRefs knows only the templates it is the default inventory of.
	var attached []struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}
	_, err = d.selectAll(&attached,
		"select t.id, t.name from project__template t "+
			"join project__template_inventory ti on ti.template_id = t.id "+
			"where t.project_id = ? and ti.project_id = ? and ti.inventory_id = ? "+
			"order by t.name, t.id",
		projectID, projectID, inventoryID)
	if err != nil {
		return
	}

	known := make(map[int]bool, len(refs.Templates))
	for _, template := range refs.Templates {
		known[template.ID] = true
	}

	for _, template := range attached {
		// Attached and the default workspace at once: one template, listed once.
		if !known[template.ID] {
			refs.Templates = append(refs.Templates, db.ObjectReferrer{ID: template.ID, Name: template.Name})
		}
	}

	schedules, err := d.getInventoryOverrideRefs(projectID, db.ScheduleProps, inventoryID)
	if err != nil {
		return
	}
	refs.Schedules = append(refs.Schedules, schedules...)

	integrations, err := d.getInventoryOverrideRefs(projectID, db.IntegrationProps, inventoryID)
	if err != nil {
		return
	}
	refs.Integrations = append(refs.Integrations, integrations...)

	return
}

// getInventoryOverrideRefs lists the schedules or integrations whose task
// params override the inventory of their template with this one.
func (d *SqlDb) getInventoryOverrideRefs(projectID int, props db.ObjectProps, inventoryID int) (refs []db.ObjectReferrer, err error) {
	_, err = d.selectAll(&refs,
		"select o.id, o.name from "+props.TableName+" o "+
			"join project__task_params tp on tp.id = o.task_params_id "+
			"where o.project_id = ? and tp.inventory_id = ? "+
			"order by o.name, o.id",
		projectID, inventoryID)
	return
}

func (d *SqlDb) DeleteInventory(projectID int, inventoryID int) error {
	return d.deleteObject(projectID, db.InventoryProps, inventoryID)
}

// inventoryUpdateQuery and inventoryInsert are shared by the plain and
// the transactional (MCP) writes of an inventory row.
const inventoryUpdateQuery = "update project__inventory set " +
	"name=?, type=?, runner_tag=?, ssh_key_id=?, inventory=?, " +
	"become_key_id=?, repository_id=? " +
	"where id=? and project_id=?"

func inventoryUpdateArgs(inventory db.Inventory) []any {
	return []any{
		inventory.Name,
		inventory.Type,
		inventory.RunnerTag,
		inventory.SSHKeyID,
		inventory.Inventory,
		inventory.BecomeKeyID,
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
