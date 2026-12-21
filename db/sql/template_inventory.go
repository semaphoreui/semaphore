package sql

import (
	"database/sql"
	"errors"

	sq "github.com/Masterminds/squirrel"
	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/db"
)

// An inventory belongs to its project and to no template. The templates
// attached to it are the rows of project__template_inventory, any number of
// them; a workspace template runs its tasks in one of the workspaces attached
// to it, its default inventory.

func (d *SqlDb) IsTemplateInventoryAttached(projectID, templateID, inventoryID int) (bool, error) {
	count, err := d.Sql().SelectInt(d.PrepareQuery(
		"select count(*) from project__template_inventory "+
			"where project_id=? and template_id=? and inventory_id=?"),
		projectID, templateID, inventoryID)

	return count > 0, err
}

func (d *SqlDb) AttachTemplateInventory(projectID, templateID, inventoryID int) error {
	return d.mcpTx(func(tx *gorp.Transaction) error {
		return d.attachTemplateInventoryTx(tx, projectID, templateID, inventoryID)
	})
}

// attachTemplateInventoryTx checks both ends in the project itself, so a
// caller can never tie a template to an inventory of another project.
func (d *SqlDb) attachTemplateInventoryTx(tx *gorp.Transaction, projectID, templateID, inventoryID int) error {
	// The insert below waits for the rows of both ends, as its foreign keys
	// are checked. The row of the template is taken here, ahead of it: the
	// template comes first in every write that needs both rows.
	if _, err := d.lockTemplateDefaultTx(tx, projectID, templateID); err != nil {
		return err
	}

	inventories, err := tx.SelectInt(d.PrepareQuery(
		"select count(*) from project__inventory where project_id=? and id=?"),
		projectID, inventoryID)
	if err != nil {
		return err
	}

	if inventories == 0 {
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

// templateDefault is what decides which workspaces a template may lose or
// take as its default: its app and its default inventory, as they are stored.
type templateDefault struct {
	App         db.TemplateApp `db:"app"`
	InventoryID *int           `db:"inventory_id"`
}

// lockTemplateDefaultTx reads the default inventory of a template and holds
// the row of the template to the end of the transaction. Every write that
// sets the default writes this row, and a detach locks it here, so the two
// come one after the other: the copy of the template a request has read at
// its start may be older than either.
func (d *SqlDb) lockTemplateDefaultTx(tx *gorp.Transaction, projectID, templateID int) (templateDefault, error) {
	var stored templateDefault

	err := tx.SelectOne(&stored, d.PrepareQuery(
		"select app, inventory_id from project__template where id=? and project_id=?"+d.forUpdate()),
		templateID, projectID)
	if errors.Is(err, sql.ErrNoRows) {
		return stored, db.ErrNotFound
	}

	return stored, err
}

func (d *SqlDb) DetachTemplateInventory(projectID, templateID, inventoryID int) error {
	return d.mcpTx(func(tx *gorp.Transaction) error {
		template, err := d.lockTemplateDefaultTx(tx, projectID, templateID)
		if err != nil {
			return err
		}

		if template.App.IsTerraform() && template.InventoryID != nil && *template.InventoryID == inventoryID {
			return db.ErrDefaultWorkspaceDetach
		}

		return requireDeletedRow(d.execTx(tx,
			"delete from project__template_inventory where project_id=? and template_id=? and inventory_id=?",
			projectID, templateID, inventoryID))
	})
}

func (d *SqlDb) SetTemplateInventory(projectID, templateID, inventoryID int) error {
	return d.mcpTx(func(tx *gorp.Transaction) error {
		template, err := d.lockTemplateDefaultTx(tx, projectID, templateID)
		if err != nil {
			return err
		}

		// Read in the project itself: an id taken from a request never makes
		// an inventory of another project the default one.
		inventories, err := tx.SelectInt(d.PrepareQuery(
			"select count(*) from project__inventory where project_id=? and id=?"),
			projectID, inventoryID)
		if err != nil {
			return err
		}

		if inventories == 0 {
			return db.ErrNotFound
		}

		if template.App.IsTerraform() {
			var links int64
			links, err = tx.SelectInt(d.PrepareQuery(
				"select count(*) from project__template_inventory "+
					"where project_id=? and template_id=? and inventory_id=?"),
				projectID, templateID, inventoryID)
			if err != nil {
				return err
			}

			if links == 0 {
				return db.ErrInventoryNotAttached
			}
		}

		_, err = d.execTx(tx,
			"update project__template set inventory_id=? where id=? and project_id=?",
			inventoryID, templateID, projectID)

		return err
	})
}

// attachDefaultWorkspaceTx attaches a workspace template to the workspace it
// is created or saved with as its default. The tasks of the template run
// there: left as it was, that workspace would be missing from the workspaces
// of the template, and the template would have a default it could not be given
// again. An inventory the app of the template does not run in is left alone.
func (d *SqlDb) attachDefaultWorkspaceTx(tx *gorp.Transaction, tmpl db.Template) error {
	if !tmpl.App.IsTerraform() || tmpl.InventoryID == nil {
		return nil
	}

	query, args, err := sq.Select("count(*)").
		From("project__inventory").
		Where(sq.Eq{
			"id":         *tmpl.InventoryID,
			"project_id": tmpl.ProjectID,
			"type":       tmpl.App.InventoryTypes(),
		}).
		ToSql()
	if err != nil {
		return err
	}

	workspaces, err := tx.SelectInt(d.PrepareQuery(query), args...)
	if err != nil || workspaces == 0 {
		return err
	}

	return d.attachTemplateInventoryTx(tx, tmpl.ProjectID, tmpl.ID, *tmpl.InventoryID)
}

// GetInventoriesWithAttachments reads the inventories and the links in one
// snapshot. Read apart, an inventory created and attached between the two
// reads would be among the links and not among the inventories.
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
