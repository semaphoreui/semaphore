package sql

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/go-gorp/gorp/v3"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
)

// mcpServerSelect reads the servers of an inventory. The join on the inventory
// scopes every query by project.
const mcpServerSelect = "select m.id, m.inventory_id, m.name, m.url, m.enabled, m.token_key_id " +
	"from project__inventory_mcp m " +
	"join project__inventory i on i.id = m.inventory_id " +
	"where i.id = ? and i.project_id = ? " +
	"order by m.id"

func (d *SqlDb) GetMcpServers(projectID int, inventoryID int) ([]db.McpServer, error) {
	servers := make([]db.McpServer, 0)

	_, err := d.selectAll(&servers, mcpServerSelect, inventoryID, projectID)

	return servers, err
}

// mcpServerWithTokenSelect reads servers and the keys of their tokens in one
// statement: two statements, even in one transaction, may see different
// commits (READ COMMITTED is the PostgreSQL default). It lists every column of
// access_key, each as key_<column>; mcpServerWithTokenRow maps them.
const mcpServerWithTokenSelect = "select m.id, m.inventory_id, m.name, m.url, m.enabled, m.token_key_id, " +
	"k.id as key_id, k.name as key_name, k.type as key_type, k.project_id as key_project_id, " +
	"k.secret as key_secret, k.plain as key_plain, k.storage_id as key_storage_id, " +
	"k.environment_id as key_environment_id, k.user_id as key_user_id, " +
	"k.task_id as key_task_id, k.expire_at as key_expire_at, k.owner as key_owner, " +
	"k.source_storage_id as key_source_storage_id, k.source_storage_key as key_source_storage_key, " +
	"k.source_storage_type as key_source_storage_type, k.synchronized as key_synchronized " +
	"from project__inventory_mcp m " +
	"join project__inventory i on i.id = m.inventory_id " +
	"left join access_key k on k.id = m.token_key_id and k.owner = ? and k.project_id = ? " +
	"where i.id = ? and i.project_id = ? " +
	"order by m.id"

// mcpServerWithTokenRow is a row of mcpServerWithTokenSelect. The key columns
// are all null for a server without a token.
type mcpServerWithTokenRow struct {
	ID          int    `db:"id"`
	InventoryID int    `db:"inventory_id"`
	Name        string `db:"name"`
	URL         string `db:"url"`
	Enabled     bool   `db:"enabled"`
	TokenKeyID  *int   `db:"token_key_id"`

	KeyID                *int                           `db:"key_id"`
	KeyName              *string                        `db:"key_name"`
	KeyType              *db.AccessKeyType              `db:"key_type"`
	KeyProjectID         *int                           `db:"key_project_id"`
	KeySecret            *string                        `db:"key_secret"`
	KeyPlain             *string                        `db:"key_plain"`
	KeyStorageID         *int                           `db:"key_storage_id"`
	KeyEnvironmentID     *int                           `db:"key_environment_id"`
	KeyUserID            *int                           `db:"key_user_id"`
	KeyTaskID            *int                           `db:"key_task_id"`
	KeyExpireAt          *time.Time                     `db:"key_expire_at"`
	KeyOwner             *db.AccessKeyOwner             `db:"key_owner"`
	KeySourceStorageID   *int                           `db:"key_source_storage_id"`
	KeySourceStorageKey  *string                        `db:"key_source_storage_key"`
	KeySourceStorageType *db.AccessKeySourceStorageType `db:"key_source_storage_type"`
	KeySynchronized      *bool                          `db:"key_synchronized"`
}

func (r mcpServerWithTokenRow) server() db.McpServer {
	return db.McpServer{
		ID:          r.ID,
		InventoryID: r.InventoryID,
		Name:        r.Name,
		URL:         r.URL,
		Enabled:     r.Enabled,
		TokenKeyID:  r.TokenKeyID,
	}
}

// token returns the key of the row, nil for a server without a token.
func (r mcpServerWithTokenRow) token() *db.AccessKey {
	if r.KeyID == nil {
		return nil
	}

	key := db.AccessKey{
		ID:                *r.KeyID,
		ProjectID:         r.KeyProjectID,
		Secret:            r.KeySecret,
		Plain:             r.KeyPlain,
		StorageID:         r.KeyStorageID,
		EnvironmentID:     r.KeyEnvironmentID,
		UserID:            r.KeyUserID,
		TaskID:            r.KeyTaskID,
		ExpireAt:          r.KeyExpireAt,
		SourceStorageID:   r.KeySourceStorageID,
		SourceStorageKey:  r.KeySourceStorageKey,
		SourceStorageType: r.KeySourceStorageType,
	}

	if r.KeyName != nil {
		key.Name = *r.KeyName
	}
	if r.KeyType != nil {
		key.Type = *r.KeyType
	}
	if r.KeyOwner != nil {
		key.Owner = *r.KeyOwner
	}
	if r.KeySynchronized != nil {
		key.Synchronized = *r.KeySynchronized
	}

	return &key
}

func (d *SqlDb) GetMcpServersWithTokens(projectID int, inventoryID int) ([]db.McpServerWithToken, error) {
	rows := make([]mcpServerWithTokenRow, 0)

	if _, err := d.selectAll(&rows, mcpServerWithTokenSelect,
		db.AccessKeyShared, projectID, inventoryID, projectID); err != nil {
		return nil, err
	}

	servers := make([]db.McpServerWithToken, 0, len(rows))
	for _, row := range rows {
		servers = append(servers, db.McpServerWithToken{Server: row.server(), Token: row.token()})
	}

	return servers, nil
}

func (d *SqlDb) SetMcpServers(projectID int, inventoryID int, servers []db.McpServer) (stored []db.McpServer, err error) {
	if err = db.ValidateMcpServers(servers); err != nil {
		return
	}

	err = d.mcpTx(func(tx *gorp.Transaction) error {
		if e := d.setMcpServers(tx, projectID, inventoryID, servers); e != nil {
			return e
		}
		var e error
		stored, e = d.selectMcpServersTx(tx, projectID, inventoryID)
		return e
	})

	return
}

func (d *SqlDb) CreateMcpInventory(inventory db.Inventory, servers []db.McpServer) (newInventory db.Inventory, stored []db.McpServer, err error) {
	if inventory.Type != db.InventoryMcp {
		err = common_errors.NewValidationError("inventory type must be mcp")
		return
	}

	if err = db.ValidateMcpServers(servers); err != nil {
		return
	}

	inventory.VariableCount = db.CountInventoryVariables(inventory.VariablesText())

	err = d.mcpTx(func(tx *gorp.Transaction) error {
		query, args, e := inventoryInsert(inventory)
		if e != nil {
			return e
		}
		id, e := d.connection.InsertTx(tx, "id", query, args...)
		if e != nil {
			return e
		}

		newInventory = inventory
		newInventory.ID = id

		if e = d.setMcpServers(tx, inventory.ProjectID, id, servers); e != nil {
			return e
		}

		stored, e = d.selectMcpServersTx(tx, inventory.ProjectID, id)
		return e
	})

	if err != nil {
		// The row was rolled back; do not hand out its ID.
		return db.Inventory{}, nil, err
	}

	return
}

func (d *SqlDb) UpdateMcpInventory(inventory db.Inventory, servers []db.McpServer) (stored []db.McpServer, err error) {
	if inventory.Type != db.InventoryMcp {
		err = common_errors.NewValidationError("inventory type must be mcp")
		return
	}

	if err = db.ValidateMcpServers(servers); err != nil {
		return
	}

	err = d.mcpTx(func(tx *gorp.Transaction) error {
		// The type check keeps an inventory of another type from being turned
		// into mcp here: its own data would stay behind, unseen.
		//
		// The number of affected rows does not tell whether the inventory
		// exists: MySQL counts changed rows, so an edit of the servers alone
		// reports 0 for a row that is there. setMcpServers looks the row up
		// itself, after this update holds it, and returns db.ErrNotFound.
		_, e := d.execTx(tx, inventoryUpdateQuery+" and type=?",
			append(inventoryUpdateArgs(inventory), db.InventoryMcp)...)
		if e != nil {
			return e
		}

		if e = d.setMcpServers(tx, inventory.ProjectID, inventory.ID, servers); e != nil {
			return e
		}

		stored, e = d.selectMcpServersTx(tx, inventory.ProjectID, inventory.ID)
		return e
	})

	if err != nil {
		return nil, err
	}

	return
}

// mcpTx runs fn in a transaction, committing only when fn succeeds.
func (d *SqlDb) mcpTx(fn func(tx *gorp.Transaction) error) (err error) {
	tx, err := d.Sql().Begin()
	if err != nil {
		return
	}

	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	if err = fn(tx); err != nil {
		return
	}

	err = tx.Commit()
	return
}

func (d *SqlDb) selectMcpServersTx(tx *gorp.Transaction, projectID int, inventoryID int) ([]db.McpServer, error) {
	servers := make([]db.McpServer, 0)
	_, err := tx.Select(&servers, d.PrepareQuery(mcpServerSelect), inventoryID, projectID)
	return servers, err
}

// setMcpServers replaces the servers of the inventory with the given list.
func (d *SqlDb) setMcpServers(tx *gorp.Transaction, projectID int, inventoryID int, servers []db.McpServer) error {
	count, err := tx.SelectInt(
		d.PrepareQuery("select count(*) from project__inventory where id = ? and project_id = ? and type = ?"),
		inventoryID, projectID, db.InventoryMcp)
	if err != nil {
		return err
	}
	if count == 0 {
		return db.ErrNotFound
	}

	if err = d.verifyMcpTokenKeys(tx, projectID, servers); err != nil {
		return err
	}

	existing, err := d.selectMcpServersTx(tx, projectID, inventoryID)
	if err != nil {
		return err
	}

	existingByID := make(map[int]db.McpServer, len(existing))
	for _, s := range existing {
		existingByID[s.ID] = s
	}

	kept := make(map[int]struct{}, len(servers))
	for _, s := range servers {
		if s.ID == 0 {
			continue
		}
		if _, ok := existingByID[s.ID]; !ok {
			return common_errors.NewValidationError(fmt.Sprintf("mcp server %d does not belong to the inventory", s.ID))
		}
		if _, ok := kept[s.ID]; ok {
			return common_errors.NewValidationError(fmt.Sprintf("mcp server %d is listed twice", s.ID))
		}
		kept[s.ID] = struct{}{}
	}

	for _, s := range existing {
		if _, ok := kept[s.ID]; ok {
			continue
		}
		if _, err = d.execTx(tx, "delete from project__inventory_mcp where id = ?", s.ID); err != nil {
			return err
		}
	}

	// Renamed servers first get a name no valid server can have ('~' is not
	// allowed), so that two servers can swap names within one request
	// without hitting the unique (inventory_id, name) index.
	for _, s := range servers {
		if s.ID == 0 || existingByID[s.ID].Name == s.Name {
			continue
		}
		if _, err = d.execTx(tx, "update project__inventory_mcp set name = ? where id = ?",
			"~"+strconv.Itoa(s.ID), s.ID); err != nil {
			return err
		}
	}

	for _, s := range servers {
		if s.ID == 0 {
			_, err = d.connection.InsertTx(tx, "id",
				"insert into project__inventory_mcp (inventory_id, name, url, enabled, token_key_id) values (?, ?, ?, ?, ?)",
				inventoryID, s.Name, s.URL, s.Enabled, s.TokenKeyID)
		} else {
			_, err = d.execTx(tx,
				"update project__inventory_mcp set name = ?, url = ?, enabled = ?, token_key_id = ? where id = ?",
				s.Name, s.URL, s.Enabled, s.TokenKeyID, s.ID)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

// verifyMcpTokenKeys checks that every token of the list is a shared secret of
// the project of type "string". The foreign key alone would also accept a key
// of another project, or an internal one: an environment secret, a storage
// credential or the survey secrets of a task.
func (d *SqlDb) verifyMcpTokenKeys(tx *gorp.Transaction, projectID int, servers []db.McpServer) error {
	for _, s := range servers {
		if s.TokenKeyID == nil {
			continue
		}

		var key struct {
			Type db.AccessKeyType `db:"type"`
		}
		err := tx.SelectOne(&key,
			d.PrepareQuery("select type from access_key where id = ? and project_id = ? and owner = ?"),
			*s.TokenKeyID, projectID, db.AccessKeyShared)

		if errors.Is(err, sql.ErrNoRows) {
			return common_errors.NewValidationError(fmt.Sprintf("mcp server %s: secret %d not found in the project", s.Name, *s.TokenKeyID))
		}
		if err != nil {
			return err
		}
		if key.Type != db.AccessKeyString {
			return common_errors.NewValidationError(fmt.Sprintf("mcp server %s: the token must be a secret of type %s", s.Name, db.AccessKeyString))
		}
	}

	return nil
}

// getMcpTokenKeyRefs lists the inventories whose MCP servers use the key as
// their token. The reference sits in project__inventory_mcp, which has no
// project_id, so getObjectRefsFrom does not find it.
func (d *SqlDb) getMcpTokenKeyRefs(projectID int, keyID int) ([]db.ObjectReferrer, error) {
	var rows []struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	_, err := d.selectAll(&rows,
		"select distinct i.id, i.name from project__inventory i "+
			"join project__inventory_mcp m on m.inventory_id = i.id "+
			"where i.project_id = ? and m.token_key_id = ? "+
			"order by i.name, i.id",
		projectID, keyID)
	if err != nil {
		return nil, err
	}

	refs := make([]db.ObjectReferrer, 0, len(rows))
	for _, row := range rows {
		refs = append(refs, db.ObjectReferrer{ID: row.ID, Name: row.Name})
	}

	return refs, nil
}
