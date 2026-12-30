package sql

import (
	"fmt"

	"github.com/go-gorp/gorp/v3"
)

type migration_2_21_17 struct {
	db *SqlDb
}

// The old inventory form updates only type and secret. An external source
// would still take precedence over every replacement saved through that form.
func (m migration_2_21_17) PreRollback(tx *gorp.Transaction) error {
	serverID, err := tx.SelectNullInt(m.db.PrepareQuery(`
		select m.id
		from project__inventory_mcp m
		join access_key k on k.id = m.token_key_id
		where k.source_storage_type is not null
		order by m.id limit 1`))
	if err != nil {
		return err
	}
	if serverID.Valid {
		return fmt.Errorf("MCP server %d uses an external token source. Switch to a local secret or detach the token before rolling back", serverID.Int64)
	}
	return nil
}
