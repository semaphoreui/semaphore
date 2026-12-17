package sql

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/go-gorp/gorp/v3"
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

func (d *SqlDb) GetInventoryRefs(projectID int, inventoryID int) (refs db.ObjectReferrers, err error) {
	refs, err = d.getObjectRefs(projectID, db.InventoryProps, inventoryID)
	if err != nil {
		return
	}

	// A shared workspace is used by every template attached to it, and
	// getObjectRefs knows only the templates it is the default workspace of.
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

	return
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

// errInventoryOwnerChanged ends a save that shares a workspace when the
// workspace is stored with another owner than the template the save has
// locked. UpdateInventory starts the save again.
var errInventoryOwnerChanged = errors.New("the owner of the inventory has changed")

// inventoryShareAttempts is how many times a save that shares a workspace
// starts before it gives up. One more start needs the workspace to change its
// owner again, within the two statements that read the owner and lock it.
const inventoryShareAttempts = 3

func (d *SqlDb) UpdateInventory(inventory db.Inventory) (err error) {
	for attempt := 0; attempt < inventoryShareAttempts; attempt++ {
		err = d.mcpTx(func(tx *gorp.Transaction) error {
			var owner *int

			// Sharing a workspace attaches the template that owns it, and that
			// write waits for the row of the template. Every write that needs
			// the rows of a template and of a workspace takes the template
			// first, so this one does too: with the workspace taken first, it
			// would wait for a detach that waits for it.
			if inventory.Shared {
				var e error
				if owner, e = d.lockInventoryOwnerTx(tx, inventory.ProjectID, inventory.ID); e != nil {
					return e
				}
			}

			return d.updateInventoryTx(tx, inventory, owner)
		})

		if !errors.Is(err, errInventoryOwnerChanged) {
			return
		}
	}

	return fmt.Errorf("%w: the workspace changed its template while it was saved", db.ErrInvalidOperation)
}

// updateInventoryTx writes the inventory while it holds its row, and checks
// the sharing against the row as it is stored at that moment. The copy the
// caller has validated may be older than a save that shared the workspace
// meanwhile: writing shared=false or a template_id taken from that copy would
// take the workspace from the templates attached to it.
//
// lockedOwner is the template whose row the transaction already holds, nil
// when it holds none. A save that shares the workspace of another template
// than that one returns errInventoryOwnerChanged and writes nothing.
func (d *SqlDb) updateInventoryTx(tx *gorp.Transaction, inventory db.Inventory, lockedOwner *int) error {
	var stored struct {
		Shared     bool `db:"shared"`
		TemplateID *int `db:"template_id"`
	}

	err := tx.SelectOne(&stored, d.PrepareQuery(
		"select shared, template_id from project__inventory where id=? and project_id=?"+d.forUpdate()),
		inventory.ID, inventory.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return db.ErrNotFound
	}
	if err != nil {
		return err
	}

	err = inventory.ValidateSharing(&db.Inventory{Shared: stored.Shared, TemplateID: stored.TemplateID})
	if err != nil {
		return err
	}

	// The template that owned the workspace stays attached to the workspace it
	// has just shared: it may be the default workspace of that template. The
	// owner is the stored one, the caller may know an older.
	sharesOwned := inventory.Shared && !stored.Shared && stored.TemplateID != nil

	// The row of that template had to be taken before the row of the
	// workspace. Taking it now, after a detach or a save of a template gave
	// the workspace this owner, would be the order that deadlocks.
	if sharesOwned && (lockedOwner == nil || *lockedOwner != *stored.TemplateID) {
		return errInventoryOwnerChanged
	}

	_, err = d.execTx(tx, inventoryUpdateQuery, inventoryUpdateArgs(inventory)...)
	if err != nil {
		return err
	}

	if sharesOwned {
		return d.attachSharedInventoryTx(tx, inventory.ProjectID, *stored.TemplateID, inventory.ID)
	}

	return nil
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
