package sql

import (
	"database/sql"
	"errors"

	sq "github.com/Masterminds/squirrel"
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
	// The insert below waits for the rows of both ends, as its foreign keys
	// are checked. The row of the template is taken here, ahead of it: the
	// template comes first in every write that needs both rows.
	if _, err := d.lockTemplateDefaultTx(tx, projectID, templateID); err != nil {
		return err
	}

	inventories, err := tx.SelectInt(d.PrepareQuery(
		"select count(*) from project__inventory where project_id=? and id=? and shared=? and template_id is null"),
		projectID, inventoryID, true)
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

// lockInventoryOwnerTx holds the row of the template that owns a workspace and
// returns the id of that template, nil when no template owns the workspace.
// The workspace itself is read without a lock, so that the template is locked
// first: the caller locks the workspace next and compares the owner stored
// then with the one returned here.
func (d *SqlDb) lockInventoryOwnerTx(tx *gorp.Transaction, projectID, inventoryID int) (*int, error) {
	owner, err := tx.SelectNullInt(d.PrepareQuery(
		"select template_id from project__inventory where id=? and project_id=?"),
		inventoryID, projectID)
	if err != nil || !owner.Valid {
		return nil, err
	}

	templateID := int(owner.Int64)

	_, err = d.lockTemplateDefaultTx(tx, projectID, templateID)
	if errors.Is(err, db.ErrNotFound) {
		// Deleted since the read above: there is no owner left to lock.
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &templateID, nil
}

func (d *SqlDb) DetachSharedInventory(projectID, templateID, inventoryID int) error {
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
		var inventory struct {
			Shared     bool `db:"shared"`
			TemplateID *int `db:"template_id"`
		}

		err = tx.SelectOne(&inventory, d.PrepareQuery(
			"select shared, template_id from project__inventory where id=? and project_id=?"),
			inventoryID, projectID)
		if errors.Is(err, sql.ErrNoRows) {
			return db.ErrNotFound
		}
		if err != nil {
			return err
		}

		if template.App.IsTerraform() {
			attached := inventory.TemplateID != nil && *inventory.TemplateID == templateID

			if inventory.TemplateID == nil && inventory.Shared {
				var links int64
				links, err = tx.SelectInt(d.PrepareQuery(
					"select count(*) from project__template_inventory "+
						"where project_id=? and template_id=? and inventory_id=?"),
					projectID, templateID, inventoryID)
				if err != nil {
					return err
				}
				attached = links > 0
			}

			if !attached {
				return db.ErrInventoryNotAttached
			}
		}

		_, err = d.execTx(tx,
			"update project__template set inventory_id=? where id=? and project_id=?",
			inventoryID, templateID, projectID)

		return err
	})
}

// DetachOwnedInventory checks the workspace as it is stored, not as the
// request has read it: shared meanwhile, it is not written back as the
// workspace of no template, which would take it from the templates attached
// to it.
func (d *SqlDb) DetachOwnedInventory(projectID, templateID, inventoryID int) error {
	return d.mcpTx(func(tx *gorp.Transaction) error {
		template, err := d.lockTemplateDefaultTx(tx, projectID, templateID)
		if err != nil {
			return err
		}

		if template.App.IsTerraform() && template.InventoryID != nil && *template.InventoryID == inventoryID {
			return db.ErrDefaultWorkspaceDetach
		}

		var stored struct {
			Shared     bool `db:"shared"`
			TemplateID *int `db:"template_id"`
		}

		err = tx.SelectOne(&stored, d.PrepareQuery(
			"select shared, template_id from project__inventory where id=? and project_id=?"+d.forUpdate()),
			inventoryID, projectID)
		if errors.Is(err, sql.ErrNoRows) {
			return db.ErrNotFound
		}
		if err != nil {
			return err
		}

		if err = (db.Inventory{}).ValidateSharing(&db.Inventory{Shared: stored.Shared}); err != nil {
			return err
		}

		if stored.TemplateID == nil || *stored.TemplateID != templateID {
			return db.ErrInventoryNotAttached
		}

		_, err = d.execTx(tx,
			"update project__inventory set template_id=null where id=? and project_id=?",
			inventoryID, projectID)

		return err
	})
}

// takeDefaultWorkspaceTx makes the workspace a workspace template is saved
// with as its default one of the workspaces of the template. The editor of a
// template offers the workspaces of the project that have no owner, and the
// tasks of the template run in the one it is saved with: left as it was, that
// workspace would be missing from the workspaces of the template. A free
// workspace becomes the template's own and a shared one gets the template
// attached, as when a template is created with either. A workspace another
// template owns is left to it.
func (d *SqlDb) takeDefaultWorkspaceTx(tx *gorp.Transaction, tmpl db.Template) error {
	if !tmpl.App.IsTerraform() || tmpl.InventoryID == nil {
		return nil
	}

	// The conditions are those of a free workspace of this app, in the
	// project itself; the write, not a read before it, decides who takes a
	// workspace two templates are saved with at once.
	query, args, err := sq.Update("project__inventory").
		Set("template_id", tmpl.ID).
		Where(sq.Eq{
			"id":          *tmpl.InventoryID,
			"project_id":  tmpl.ProjectID,
			"template_id": nil,
			"shared":      false,
			"type":        tmpl.App.InventoryTypes(),
		}).
		ToSql()
	if err != nil {
		return err
	}

	if _, err = d.execTx(tx, query, args...); err != nil {
		return err
	}

	shared, err := tx.SelectInt(d.PrepareQuery(
		"select count(*) from project__inventory where project_id=? and id=? and shared=? and template_id is null"),
		tmpl.ProjectID, *tmpl.InventoryID, true)
	if err != nil || shared == 0 {
		return err
	}

	return d.attachSharedInventoryTx(tx, tmpl.ProjectID, tmpl.ID, *tmpl.InventoryID)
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
