package sql

import (
	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/db"
)

// A shared workspace is an inventory with the shared flag, which has no
// template_id. The templates attached to it are the rows of
// project__template_inventory.

func (d *SqlDb) IsSharedInventoryAttached(projectID, templateID, inventoryID int) (bool, error) {
	count, err := d.Sql().SelectInt(d.PrepareQuery(
		"select count(*) from project__template_inventory "+
			"where project_id=? and template_id=? and inventory_id=?"),
		projectID, templateID, inventoryID)

	return count > 0, err
}

func (d *SqlDb) AttachSharedInventory(projectID, templateID, inventoryID int) error {
	return d.mcpTx(func(tx *gorp.Transaction) error {
		return d.attachSharedInventoryTx(tx, projectID, templateID, inventoryID)
	})
}

// attachSharedInventoryTx checks both ends in the project itself, so a caller
// can never tie a template to an inventory of another project or to one that
// is not shared.
func (d *SqlDb) attachSharedInventoryTx(tx *gorp.Transaction, projectID, templateID, inventoryID int) error {
	templates, err := tx.SelectInt(d.PrepareQuery(
		"select count(*) from project__template where project_id=? and id=?"),
		projectID, templateID)
	if err != nil {
		return err
	}

	inventories, err := tx.SelectInt(d.PrepareQuery(
		"select count(*) from project__inventory where project_id=? and id=? and shared=? and template_id is null"),
		projectID, inventoryID, true)
	if err != nil {
		return err
	}

	if templates == 0 || inventories == 0 {
		return db.ErrNotFound
	}

	// Delete first: attaching twice leaves one row instead of failing on the key.
	_, err = d.execTx(tx,
		"delete from project__template_inventory where project_id=? and template_id=? and inventory_id=?",
		projectID, templateID, inventoryID)
	if err != nil {
		return err
	}

	_, err = d.execTx(tx,
		"insert into project__template_inventory (project_id, template_id, inventory_id) values (?, ?, ?)",
		projectID, templateID, inventoryID)

	return err
}

func (d *SqlDb) DetachSharedInventory(projectID, templateID, inventoryID int) error {
	return requireDeletedRow(d.exec(
		"delete from project__template_inventory where project_id=? and template_id=? and inventory_id=?",
		projectID, templateID, inventoryID))
}

// GetInventoriesWithAttachments reads the inventories and the links in one
// snapshot. Read apart, a save that shares a workspace between the two reads
// would give the workspace as not shared and yet attached to its templates.
func (d *SqlDb) GetInventoriesWithAttachments(projectID int) (db.InventoriesWithAttachments, error) {
	builder, err := d.makeObjectsQuery(projectID, db.InventoryProps, db.RetrieveQueryParams{})
	if err != nil {
		return db.InventoriesWithAttachments{}, err
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return db.InventoriesWithAttachments{}, err
	}

	tx, err := d.beginSnapshot()
	if err != nil {
		return db.InventoriesWithAttachments{}, err
	}
	defer tx.Rollback() //nolint:errcheck

	var inventories []db.Inventory
	if _, err = tx.Select(&inventories, d.PrepareQuery(query), args...); err != nil {
		return db.InventoriesWithAttachments{}, err
	}

	var links []struct {
		TemplateID  int `db:"template_id"`
		InventoryID int `db:"inventory_id"`
	}

	_, err = tx.Select(&links, d.PrepareQuery(
		"select template_id, inventory_id from project__template_inventory "+
			"where project_id=? order by template_id, inventory_id"),
		projectID)
	if err != nil {
		return db.InventoriesWithAttachments{}, err
	}

	attachments := make(map[int][]int)
	for _, link := range links {
		attachments[link.TemplateID] = append(attachments[link.TemplateID], link.InventoryID)
	}

	return db.InventoriesWithAttachments{Inventories: inventories, Attachments: attachments}, tx.Commit()
}
