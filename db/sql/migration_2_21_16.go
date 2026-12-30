package sql

import (
	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/util"
)

// migration_2_21_16 moves the template an inventory belonged to from
// project__inventory.template_id to project__template_inventory, where an
// inventory is attached to any number of templates. The data moves in
// v2.21.16.sql; the hook does what SQL cannot.
type migration_2_21_16 struct {
	db *SqlDb
}

// PreApply drops the MySQL foreign key on project__inventory.template_id,
// which has no name the SQL could use, so the SQL can drop the column.
// Postgres drops the constraints of a column with it, and SQLite keeps the
// reference in the definition of the column.
func (m migration_2_21_16) PreApply(tx *gorp.Transaction) error {
	if m.db.GetDialect() != util.DbDriverMySQL {
		return nil
	}

	return dropMysqlForeignKey(tx, "project__inventory", "template_id")
}
