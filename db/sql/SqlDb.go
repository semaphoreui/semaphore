package sql

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/go-gorp/gorp/v3"
	_ "github.com/go-sql-driver/mysql" // imports mysql driver
	_ "github.com/lib/pq"
	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/task_logger"
	"github.com/semaphoreui/semaphore/util"
	log "github.com/sirupsen/logrus"
	_ "modernc.org/sqlite" // Import the driver
)

type SqlDbConnection struct {
	sql     *gorp.DbMap
	tx      *gorp.Transaction
	dialect string
}

type SqlDb struct {
	connection  SqlDbConnection
	runnerCache db.RunnerCache
}

func (d *SqlDb) Sql() *gorp.DbMap {
	return d.connection.sql
}

func (d *SqlDbConnection) Connect() {
	sqlDb, err := connect()
	if err != nil {
		panic(err)
	}

	err = sqlDb.Ping()
	if err != nil {
		if err = sqlDb.Close(); err != nil {
			log.Warn("Cannot close database connection: " + err.Error())
		}

		if err = createDb(); err != nil {
			panic(err)
		}

		sqlDb, err = connect()
		if err != nil {
			panic(err)
		}

		if err = sqlDb.Ping(); err != nil {
			panic(err)
		}
	}

	cfg, err := util.Config.GetDBConfig()
	if err != nil {
		panic(err)
	}

	var dialect gorp.Dialect

	switch cfg.Dialect {
	case util.DbDriverMySQL:
		dialect = gorp.MySQLDialect{Engine: "InnoDB", Encoding: "UTF8"}
	case util.DbDriverPostgres:
		dialect = gorp.PostgresDialect{}
	case util.DbDriverSQLite:
		dialect = gorp.SqliteDialect{}
	}

	d.sql = &gorp.DbMap{Db: sqlDb, Dialect: dialect}

	if d.GetDialect() == util.DbDriverSQLite {
		sqlDb.SetMaxOpenConns(1)
	}

	d.sql.AddTableWithName(db.APIToken{}, "user__token").SetKeys(false, "id")
	d.sql.AddTableWithName(db.AuditEvent{}, "audit_event").SetKeys(false, "seq")
	d.sql.AddTableWithName(db.AccessKey{}, "access_key").SetKeys(true, "id")
	d.sql.AddTableWithName(db.Environment{}, "project__environment").SetKeys(true, "id")
	d.sql.AddTableWithName(db.Inventory{}, "project__inventory").SetKeys(true, "id")
	d.sql.AddTableWithName(db.Project{}, "project").SetKeys(true, "id")
	d.sql.AddTableWithName(db.Repository{}, "project__repository").SetKeys(true, "id")
	d.sql.AddTableWithName(db.Task{}, "task").SetKeys(true, "id")
	d.sql.AddTableWithName(db.TaskOutput{}, "task__output").SetUniqueTogether("task_id", "time")
	d.sql.AddTableWithName(db.Template{}, "project__template").SetKeys(true, "id")
	d.sql.AddTableWithName(db.User{}, "user").SetKeys(true, "id")
	d.sql.AddTableWithName(db.Session{}, "session").SetKeys(true, "id")
	d.sql.AddTableWithName(db.TaskParams{}, "project__task_params").SetKeys(true, "id")
	d.sql.AddTableWithName(db.UserExternalIdentity{}, "user__external_identity").SetKeys(true, "id")

	if d.GetDialect() == util.DbDriverSQLite {
		_, err = d.Exec("PRAGMA foreign_keys = ON")
		if err != nil {
			panic(err)
		}

		_, err = d.Exec("PRAGMA busy_timeout = 5000")
		if err != nil {
			panic(err)
		}

		_, err = d.Exec("PRAGMA journal_mode = WAL")
		if err != nil {
			panic(err)
		}
	}
}

func (d *SqlDbConnection) Close() {
	if d.sql.Db == nil {
		return
	}
	err := d.sql.Db.Close()
	if err != nil {
		panic(err)
	}
}

func InitConfigCreateTestStore() *SqlDb {
	return InitConfigCreateTestStoreAt(nil)
}

// InitConfigCreateTestStoreAt creates a test store migrated up to
// targetVersion (or fully when nil), so tests can seed data on an older
// schema and then apply the remaining migrations with db.Migrate.
func InitConfigCreateTestStoreAt(targetVersion *string) *SqlDb {
	util.Config = &util.ConfigType{
		SQLite: &util.DbConfig{
			Hostname: ":memory:",
		},
		Dialect: "sqlite",
		Log: &util.ConfigLog{
			Events: &util.EventLogType{},
			Tasks:  &util.TaskLogType{},
		},
		Runners: &util.RunnersConfig{},
		Apps: map[string]util.App{
			"ansible": {},
			"bash":    {},
		},
	}
	store := CreateDb(util.DbDriverSQLite)

	store.Connect()

	err := db.Migrate(store, targetVersion)
	if err != nil {
		panic(err)
	}

	return store
}

func (d *SqlDbConnection) prepareQueryWithDialect(query string, dialect gorp.Dialect) string {
	switch dialect.(type) {
	case gorp.PostgresDialect:
		var queryBuilder strings.Builder
		argNum := 1
		for _, r := range query {
			switch r {
			case '?':
				queryBuilder.WriteString("$" + strconv.Itoa(argNum))
				argNum++
			case '`':
				queryBuilder.WriteRune('"')
			default:
				queryBuilder.WriteRune(r)
			}
		}
		query = queryBuilder.String()
	}
	return query
}

func (d *SqlDbConnection) PrepareDateQueryParam(paramName string) string {
	if d.dialect == util.DbDriverSQLite {
		return "substr(" + paramName + ", 1, 25)"
	}

	return paramName
}

func (d *SqlDbConnection) PrepareQuery(query string) string {
	return d.prepareQueryWithDialect(query, d.sql.Dialect)
}

func formatArgs(args []any) (formattedArgs []any) {
	for _, arg := range args {
		switch typedArg := arg.(type) {
		case time.Time:
			formattedArgs = append(formattedArgs, typedArg.Format("2006-01-02 15:04:05.000000"))
		default:
			formattedArgs = append(formattedArgs, arg)
		}
	}
	return
}

func (d *SqlDbConnection) executor() gorp.SqlExecutor {
	if d.tx != nil {
		return d.tx
	}
	return d.sql
}

func (d *SqlDbConnection) Insert(primaryKeyColumnName string, query string, args ...any) (int, error) {
	var insertId int64

	formattedArgs := formatArgs(args)

	switch d.sql.Dialect.(type) {
	case gorp.PostgresDialect:
		var err error
		if primaryKeyColumnName != "" {
			query += " returning " + primaryKeyColumnName
			err = d.executor().QueryRow(d.PrepareQuery(query), formattedArgs...).Scan(&insertId)
		} else {
			_, err = d.executor().Exec(d.PrepareQuery(query), formattedArgs...)
		}

		if err != nil {
			return 0, err
		}
	default:
		res, err := d.executor().Exec(d.PrepareQuery(query), formattedArgs...)
		if err != nil {
			return 0, err
		}

		insertId, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	}

	return int(insertId), nil
}

// Begin opens a transaction on the underlying connection for callers outside
// this package (the Pro stores) that must write several rows atomically.
func (d *SqlDbConnection) Begin() (*gorp.Transaction, error) {
	return d.sql.Begin()
}

// InsertTx is Insert inside a transaction: it returns the generated primary
// key on every dialect (Postgres through "returning", the rest through
// LastInsertId).
func (d *SqlDbConnection) InsertTx(tx *gorp.Transaction, primaryKeyColumnName string, query string, args ...any) (int, error) {
	var insertId int64

	formattedArgs := formatArgs(args)

	switch d.sql.Dialect.(type) {
	case gorp.PostgresDialect:
		var err error
		if primaryKeyColumnName != "" {
			query += " returning " + primaryKeyColumnName
			err = tx.QueryRow(d.PrepareQuery(query), formattedArgs...).Scan(&insertId)
		} else {
			_, err = tx.Exec(d.PrepareQuery(query), formattedArgs...)
		}

		if err != nil {
			return 0, err
		}
	default:
		res, err := tx.Exec(d.PrepareQuery(query), formattedArgs...)
		if err != nil {
			return 0, err
		}

		insertId, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
	}

	return int(insertId), nil
}

func (d *SqlDbConnection) Exec(query string, args ...any) (sql.Result, error) {
	q := d.PrepareQuery(query)
	return d.executor().Exec(q, args...)
}

func (d *SqlDbConnection) ExecTx(tx *gorp.Transaction, query string, args ...any) (sql.Result, error) {
	q := d.PrepareQuery(query)
	return tx.Exec(q, args...)
}

func (d *SqlDbConnection) SelectOne(holder any, query string, args ...any) error {
	err := d.executor().SelectOne(holder, d.PrepareQuery(query), args...)

	if errors.Is(err, sql.ErrNoRows) {
		err = db.ErrNotFound
	}

	return err
}

func (d *SqlDbConnection) SelectAll(i any, query string, args ...any) ([]any, error) {
	q := d.PrepareQuery(query)
	return d.executor().Select(i, q, args...)
}

func (d *SqlDbConnection) DeleteObject(projectID int, props db.ObjectProps, objectID any) error {
	primaryColumnName := "id"

	if props.PrimaryColumnName != "" {
		primaryColumnName = props.PrimaryColumnName
	}

	if props.IsGlobal {
		return requireDeletedRow(
			d.Exec(
				"delete from "+props.TableName+" where `"+primaryColumnName+"`=?",
				objectID))
	} else {
		return requireDeletedRow(
			d.Exec(
				"delete from "+props.TableName+" where project_id=? and `"+primaryColumnName+"`=?",
				projectID,
				objectID))
	}
}

func (d *SqlDbConnection) GetObject(projectID int, props db.ObjectProps, objectID int, object any) (err error) {
	q := squirrel.Select("*").
		From(props.TableName).
		Where("id=?", objectID)

	if props.IsGlobal {
		q = q.Where("project_id is null")
	} else {
		q = q.Where("project_id=?", projectID)
	}

	query, args, err := q.ToSql()
	if err != nil {
		return
	}

	err = d.SelectOne(object, query, args...)

	return
}

func (d *SqlDbConnection) GetObjectsByReferrer(
	referrerID int,
	referringObjectProps db.ObjectProps,
	props db.ObjectProps,
	params db.RetrieveQueryParams,
	objects any,
) (err error) {
	referringColumn := referringObjectProps.ReferringColumnSuffix

	columns := []string{"*"}
	if len(props.SelectColumns) > 0 {
		columns = props.SelectColumns
	}

	q := squirrel.Select(columns...).From(props.TableName + " pe")

	if props.IsGlobal {
		q = q.Where("pe." + referringColumn + " is null")
	} else {
		q = q.Where("pe."+referringColumn+"=?", referrerID)
	}

	q, err = getQueryForParams(q, "pe.", props, params)
	if err != nil {
		return
	}

	query, args, err := q.ToSql()
	if err != nil {
		return
	}

	_, err = d.SelectAll(objects, query, args...)

	return
}

var initialSQL = `
create table ` + "`migrations`" + ` (
	` + "`version`" + ` varchar(255) not null primary key,
	` + "`upgraded_date`" + ` datetime null,
	` + "`notes`" + ` text null
);
`

//go:embed migrations/*.sql
var dbAssets embed.FS

func CreateDb(dialect string) *SqlDb {
	return &SqlDb{
		connection: SqlDbConnection{
			dialect: dialect,
		},
		runnerCache: newMemoryRunnerCache(),
	}
}

// SetRunnerCache replaces the in-memory runner cache, which is only correct
// on a single node. Call it before the store serves requests.
func (d *SqlDb) SetRunnerCache(cache db.RunnerCache) {
	d.runnerCache = cache
}

func (d *SqlDbConnection) GetDialect() string {
	return d.dialect
}

func (d *SqlDb) GetConnection() *SqlDbConnection {
	return &d.connection
}

func (d *SqlDb) GetDialect() string {
	return d.connection.GetDialect()
}

func (d *SqlDb) Close() {
	d.connection.Close()
}

func getQueryForParams(q squirrel.SelectBuilder, prefix string, props db.ObjectProps, params db.RetrieveQueryParams) (res squirrel.SelectBuilder, err error) {
	pp, err := params.Validate(props)
	if err != nil {
		return
	}

	orderDirection := "ASC"
	if pp.SortInverted {
		orderDirection = "DESC"
	}

	var orderColumn string
	if pp.SortBy == "" {
		orderColumn = props.DefaultSortingColumn
		if props.SortInverted {
			orderDirection = "DESC"
		}
	} else {
		orderColumn = pp.SortBy
	}

	if orderColumn != "" {
		q = q.OrderBy(prefix + orderColumn + " " + orderDirection)
	}

	if pp.Count > 0 {
		q = q.Limit(uint64(pp.Count))
	}

	if pp.Offset > 0 {
		q = q.Offset(uint64(pp.Offset))
	}

	res = q
	return
}

func handleRollbackError(err error) {
	if err != nil {
		log.Warn(err.Error())
	}
}

var identifierQuoteRE = regexp.MustCompile("`")

// validateMutationResult checks the success of the update query
func validateMutationResult(res sql.Result, err error) error {
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "foreign key") {
			err = db.ErrInvalidOperation
		}
		return err
	}

	return nil
}

// requireDeletedRow returns db.ErrNotFound when the statement removed no row, so the audit records only real deletes.
func requireDeletedRow(res sql.Result, err error) error {
	if err = validateMutationResult(res, err); err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return db.ErrNotFound
	}
	return nil
}

// updateProjectObject runs an UPDATE of one row of a project and returns
// db.ErrNotFound when the project has no such row. The row count of the
// UPDATE cannot tell: MySQL counts changed rows unless clientFoundRows is set,
// so saving an object without changing it reports 0 for a row that exists.
// When nothing was changed the row is looked up, in the same transaction, so
// the answer is about the row the UPDATE saw.
func (d *SqlDb) updateProjectObject(props db.ObjectProps, projectID int, objectID int, query string, args ...any) error {
	tx, err := d.Sql().Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck

	res, err := d.execTx(tx, query, args...)
	if err = validateMutationResult(res, err); err != nil {
		return err
	}

	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if changed == 0 {
		count, err := tx.SelectInt(
			d.PrepareQuery("select count(1) from "+props.TableName+" where project_id=? and `id`=?"),
			projectID,
			objectID)
		if err != nil {
			return err
		}

		if count == 0 {
			return db.ErrNotFound
		}
	}

	return tx.Commit()
}

// forUpdate is the clause that makes a SELECT in a transaction lock the rows
// it reads until the transaction ends, so what was read still holds when the
// transaction writes. SQLite has no such clause and needs none: its pool has
// one connection, so an open transaction keeps every other statement waiting.
func (d *SqlDb) forUpdate() string {
	if d.GetDialect() == util.DbDriverSQLite {
		return ""
	}

	return " for update"
}

// beginSnapshot starts a transaction whose reads all see the database at one
// moment and wait for no write. MySQL gives one snapshot for a transaction by
// default, SQLite has one connection. The caller rolls the transaction back
// or commits it.
func (d *SqlDb) beginSnapshot() (*gorp.Transaction, error) {
	tx, err := d.Sql().Begin()
	if err != nil {
		return nil, err
	}

	if d.GetDialect() == util.DbDriverPostgres {
		if _, err = tx.Exec("set transaction isolation level repeatable read"); err != nil {
			handleRollbackError(tx.Rollback())
			return nil, err
		}
	}

	return tx, nil
}

func (d *SqlDb) PrepareQuery(query string) string {
	return d.connection.PrepareQuery(query)
}

func (d *SqlDb) insert(primaryKeyColumnName string, query string, args ...any) (int, error) {
	return d.connection.Insert(primaryKeyColumnName, query, args...)
}

func (d *SqlDb) exec(query string, args ...any) (sql.Result, error) {
	return d.connection.Exec(query, args...)
}

func (d *SqlDb) execTx(tx *gorp.Transaction, query string, args ...any) (sql.Result, error) {
	q := d.PrepareQuery(query)
	return tx.Exec(q, args...)
}

func (d *SqlDb) selectOne(holder any, query string, args ...any) error {
	return d.connection.SelectOne(holder, query, args...)
}

func (d *SqlDb) selectAll(i any, query string, args ...any) ([]any, error) {
	return d.connection.SelectAll(i, query, args...)
}

func connect() (*sql.DB, error) {
	cfg, err := util.Config.GetDBConfig()
	if err != nil {
		return nil, err
	}

	connectionString, err := cfg.GetConnectionString(true)
	if err != nil {
		return nil, err
	}

	dialect := cfg.Dialect
	return sql.Open(dialect, connectionString)
}

func createDb() error {
	cfg, err := util.Config.GetDBConfig()
	if err != nil {
		return err
	}

	if !cfg.HasSupportMultipleDatabases() {
		return nil
	}

	connectionString, err := cfg.GetConnectionString(false)
	if err != nil {
		return err
	}

	conn, err := sql.Open(cfg.Dialect, connectionString)
	if err != nil {
		return err
	}

	defer conn.Close() //nolint:errcheck

	_, err = conn.Exec("create database " + cfg.GetDbName())
	if err != nil {
		log.Warn(err.Error())
	}

	return nil
}

func (d *SqlDb) getObject(projectID int, props db.ObjectProps, objectID int, object any) (err error) {
	return d.connection.GetObject(projectID, props, objectID, object)
}

func (d *SqlDb) makeObjectsQuery(projectID int, props db.ObjectProps, params db.RetrieveQueryParams) (q squirrel.SelectBuilder, err error) {
	columns := []string{"*"}
	if len(props.SelectColumns) > 0 {
		columns = props.SortableColumns
	}

	q = squirrel.Select(columns...).From("`" + props.TableName + "` pe")

	if !props.IsGlobal {
		q = q.Where("pe.project_id=?", projectID)
	}

	if len(props.Ownerships) > 0 {
		for _, ownership := range props.Ownerships {
			ownerID := params.Ownership.GetOwnerID(*ownership)
			if ownerID != nil {
				q = q.Where(squirrel.Eq{
					"pe." + string(ownership.ReferringColumnSuffix): *ownerID,
				})
			}
		}
	}

	q, err = getQueryForParams(q, "pe.", props, params)

	//if params.Count > 0 {
	//	q = q.Limit(uint64(params.Count))
	//}
	//
	//if params.Offset > 0 {
	//	q = q.Offset(uint64(params.Offset))
	//}

	return
}

func (d *SqlDb) getObjects(
	projectID int,
	props db.ObjectProps,
	params db.RetrieveQueryParams,
	prepare func(squirrel.SelectBuilder) squirrel.SelectBuilder,
	objects any,
) (err error) {
	q, err := d.makeObjectsQuery(projectID, props, params)
	if err != nil {
		return
	}

	if prepare != nil {
		q = prepare(q)
	}

	query, args, err := q.ToSql()
	if err != nil {
		return
	}

	_, err = d.selectAll(objects, query, args...)

	return
}

func (d *SqlDb) deleteObject(projectID int, props db.ObjectProps, objectID any) error {
	return d.connection.DeleteObject(projectID, props, objectID)
}

func (d *SqlDb) Connect() {
	d.connection.Connect()
}

func (d *SqlDb) getObjectRefs(projectID int, objectProps db.ObjectProps, objectID int) (refs db.ObjectReferrers, err error) {
	refs.Templates, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.TemplateProps)
	if err != nil {
		return
	}

	refs.Repositories, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.RepositoryProps)
	if err != nil {
		return
	}

	refs.Inventories, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.InventoryProps)
	if err != nil {
		return
	}

	refs.Schedules, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.ScheduleProps)
	if err != nil {
		return
	}

	refs.Integrations, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.IntegrationProps)
	if err != nil {
		return
	}

	refs.AccessKeys, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.AccessKeyProps)
	if err != nil {
		return
	}

	// Endpoints and integration groups verify webhooks with a key through
	// auth_secret_id, a column the key_id suffix convention does not cover.
	refs.Endpoints = make([]db.ObjectReferrer, 0)
	refs.IntegrationGroups = make([]db.ObjectReferrer, 0)
	if objectProps.Type == db.AccessKeyProps.Type {
		refs.Endpoints, err = d.getObjectRefsByColumn(projectID, db.EndpointProps, "auth_secret_id", objectID)
		if err != nil {
			return
		}

		refs.IntegrationGroups, err = d.getObjectRefsByColumn(projectID, db.IntegrationGroupProps, "auth_secret_id", objectID)
		if err != nil {
			return
		}

		// An mcp inventory has no keys of its own, so it is not in the list yet.
		var mcpInventories []db.ObjectReferrer
		mcpInventories, err = d.getMcpTokenKeyRefs(projectID, objectID)
		if err != nil {
			return
		}
		refs.Inventories = append(refs.Inventories, mcpInventories...)

		var aliasInventories []db.ObjectReferrer
		aliasInventories, err = d.getTerraformAliasKeyRefs(projectID, objectID)
		if err != nil {
			return
		}
		for _, inventory := range aliasInventories {
			// The workspace can use the key itself, besides its alias.
			if !slices.Contains(refs.Inventories, inventory) {
				refs.Inventories = append(refs.Inventories, inventory)
			}
		}
	}

	// A host config refers to a key through ssh_key_id. Without this, deleting
	// the key reports no reference and the mapping disappears with it.
	refs.HostConfigs, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.HostConfigProps)
	if err != nil {
		return
	}

	refs.InventorySources = make([]db.ObjectReferrer, 0)

	// Sources go with their inventory, so only a repository and an access key are held by them.
	if objectProps.Type == db.RepositoryProps.Type || objectProps.Type == db.AccessKeyProps.Type {
		refs.InventorySources, err = d.getObjectRefsFrom(projectID, objectProps, objectID, db.InventorySourceProps)
		if err != nil {
			return
		}
	}

	refs.Environments = make([]db.ObjectReferrer, 0)

	// A variable group bound to a secret storage holds its row through
	// secret_storage_id, so the storage cannot be deleted while the group exists.
	if objectProps.Type == db.SecretStorageProps.Type {
		refs.Environments, err = d.getObjectRefsByColumn(projectID, db.EnvironmentProps, "secret_storage_id", objectID)
	}

	return
}

func (d *SqlDb) getObjectRefsFrom(
	projectID int,
	objectProps db.ObjectProps,
	objectID int,
	referringObjectProps db.ObjectProps,
) (referringObjs []db.ObjectReferrer, err error) {
	referringObjs = make([]db.ObjectReferrer, 0)

	fields, err := objectProps.GetReferringFieldsFrom(referringObjectProps.Type)

	cond := ""
	vals := []any{projectID}

	for _, f := range fields {
		if cond != "" {
			cond += " or "
		}

		cond += f + " = ?"

		vals = append(vals, objectID)
	}

	if cond == "" {
		return
	}

	cond = "(" + cond + ")"

	// do not check access keys which belong to the owner.
	if referringObjectProps.Type == db.AccessKeyProps.Type {
		cond += " and owner = ''"
	}

	var referringObjects reflect.Value

	if referringObjectProps.Type == db.ScheduleProps.Type {
		var referringSchedules []db.Schedule
		_, err = d.selectAll(&referringSchedules, "select template_id id from project__schedule where project_id = ? and template_id is not null and ("+cond+")", vals...)
		if err != nil {
			return
		}

		if len(referringSchedules) == 0 {
			return
		}

		var ids []string
		for _, schedule := range referringSchedules {
			ids = append(ids, strconv.Itoa(schedule.ID))
		}

		referringObjects = reflect.New(reflect.SliceOf(db.TemplateProps.Type))
		_, err = d.selectAll(referringObjects.Interface(),
			"select id, name from project__template where id in ("+strings.Join(ids, ",")+")")
	} else {
		referringObjects = reflect.New(reflect.SliceOf(referringObjectProps.Type))
		_, err = d.selectAll(
			referringObjects.Interface(),
			"select id, name from "+referringObjectProps.TableName+" where project_id = ? and "+cond,
			vals...)
	}

	if err != nil {
		return
	}

	for i := 0; i < referringObjects.Elem().Len(); i++ {
		id := int(referringObjects.Elem().Index(i).FieldByName("ID").Int())
		name := referringObjects.Elem().Index(i).FieldByName("Name").String()
		referringObjs = append(referringObjs, db.ObjectReferrer{ID: id, Name: name})
	}

	return
}

// getObjectRefsByColumn lists the rows of a project-owned table whose given
// column holds objectID, for references the ReferringColumnSuffix convention
// cannot express.
func (d *SqlDb) getObjectRefsByColumn(
	projectID int,
	referringObjectProps db.ObjectProps,
	column string,
	objectID int,
) (referringObjs []db.ObjectReferrer, err error) {
	referringObjs = make([]db.ObjectReferrer, 0)

	var rows []struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}
	_, err = d.selectAll(&rows,
		"select id, name from "+referringObjectProps.TableName+" where project_id = ? and "+column+" = ?",
		projectID,
		objectID)
	if err != nil {
		return
	}

	for _, row := range rows {
		referringObjs = append(referringObjs, db.ObjectReferrer{ID: row.ID, Name: row.Name})
	}

	return
}

func (d *SqlDb) IsInitialized() (bool, error) {
	_, err := d.Sql().SelectInt(d.PrepareQuery("select count(1) from migrations"))
	return err == nil, nil
}

func (d *SqlDb) getObjectByReferrer(referrerID int, referringObjectProps db.ObjectProps, props db.ObjectProps, objectID int, object any) (err error) {
	query, args, err := squirrel.Select("*").
		From(props.TableName).
		Where("id=?", objectID).
		Where(referringObjectProps.ReferringColumnSuffix+"=?", referrerID).
		ToSql()
	if err != nil {
		return
	}

	err = d.selectOne(object, query, args...)

	return
}

func (d *SqlDb) deleteByReferrer(referrerID int, referringObjectProps db.ObjectProps, props db.ObjectProps, objectID int) error {
	referringColumn := referringObjectProps.ReferringColumnSuffix

	return validateMutationResult(
		d.exec(
			"delete from "+props.TableName+" where "+referringColumn+"=? and id=?",
			referrerID,
			objectID))
}

func (d *SqlDb) deleteObjectByReferencedID(referencedID int, referencedProps db.ObjectProps, props db.ObjectProps, objectID int) error {
	field := referencedProps.ReferringColumnSuffix

	return validateMutationResult(
		d.exec("delete from "+props.TableName+" t where t."+field+"=? and t.id=?", referencedID, objectID))
}

/**
  GENERIC IMPLEMENTATION
  **/

func InsertTemplateFromType(typeInstance any) (string, []any) {
	val := reflect.Indirect(reflect.ValueOf(typeInstance))
	typeFieldSize := val.Type().NumField()

	fields := ""
	values := ""
	args := make([]any, 0)

	if typeFieldSize > 1 {
		fields += "("
		values += "("
	}

	for i := 0; i < typeFieldSize; i++ {
		if val.Type().Field(i).Name == "ID" {
			continue
		}
		fields += val.Type().Field(i).Tag.Get("db")
		values += "?"
		args = append(args, val.Field(i))
		if i != (typeFieldSize - 1) {
			fields += ", "
			values += ", "
		}
	}

	if typeFieldSize > 1 {
		fields += ")"
		values += ")"
	}

	return fields + " values " + values, args
}

func (d *SqlDb) GetObject(props db.ObjectProps, ID int) (object any, err error) {
	query, args, err := squirrel.Select("t.*").
		From(props.TableName + " as t").
		Where(squirrel.Eq{"t.id": ID}).
		OrderBy("t.id").
		ToSql()
	if err != nil {
		return
	}
	err = d.selectOne(&object, query, args...)

	return
}

func (d *SqlDb) CreateObject(props db.ObjectProps, object any) (newObject any, err error) {
	// err = newObject.Validate()

	if err != nil {
		return
	}

	template, args := InsertTemplateFromType(object)
	insertID, err := d.insert(
		"id",
		"insert into "+props.TableName+" "+template, args...)
	if err != nil {
		return
	}

	newObject = object

	v := reflect.ValueOf(newObject)
	field := v.FieldByName("ID")
	field.SetInt(int64(insertID))

	return
}

func (d *SqlDb) GetObjectsByForeignKeyQuery(props db.ObjectProps, foreignID int, foreignProps db.ObjectProps, params db.RetrieveQueryParams, objects any) (err error) {
	q := squirrel.Select("*").
		From(props.TableName+" as t").
		Where(foreignProps.ReferringColumnSuffix+"=?", foreignID)

	q, err = getQueryForParams(q, "t.", props, params)
	if err != nil {
		return
	}

	query, args, err := q.
		OrderBy("t.id").
		ToSql()
	if err != nil {
		return
	}
	err = d.selectOne(&objects, query, args...)

	return
}

func (d *SqlDb) GetAllObjectsByForeignKey(props db.ObjectProps, foreignID int, foreignProps db.ObjectProps) (objects any, err error) {
	query, args, err := squirrel.Select("*").
		From(props.TableName+" as t").
		Where(foreignProps.ReferringColumnSuffix+"=?", foreignID).
		OrderBy("t.id").
		ToSql()
	if err != nil {
		return
	}

	results, errQuery := d.selectAll(&objects, query, args...)

	return results, errQuery
}

func (d *SqlDb) GetAllObjects(props db.ObjectProps) (objects any, err error) {
	query, args, err := squirrel.Select("*").
		From(props.TableName + " as t").
		OrderBy("t.id").
		ToSql()
	if err != nil {
		return
	}
	var results []any
	results, err = d.selectAll(&objects, query, args...)

	return results, err
}

// Retrieve the Matchers & Values referencing `id' from WebhookExtractor
// --
// Examples:
// referrerCollection := db.ObjectReferrers{}
//
//	d.GetReferencesForForeignKey(db.ProjectProps, id, map[string]db.ObjectProps{
//	  'Templates': db.TemplateProps,
//	  'Inventories': db.InventoryProps,
//	  'Repositories': db.RepositoryProps
//	}, &referrerCollection)
//
// //
//
// referrerCollection := db.WebhookExtractorReferrers{}
//
//	d.GetReferencesForForeignKey(db.WebhookProps, id, map[string]db.ObjectProps{
//	  "Matchers": db.WebhookMatcherProps,
//	  "Values": db.WebhookExtractValueProps
//	}, &referrerCollection)
func (d *SqlDb) GetReferencesForForeignKey(objectProps db.ObjectProps, objectID int, referrerMapping map[string]db.ObjectProps, referrerCollection *any) (err error) {
	for key, value := range referrerMapping {
		// v := reflect.ValueOf(referrerCollection)
		referrers, errRef := d.GetObjectReferences(objectProps, value, objectID)

		if errRef != nil {
			return errRef
		}
		reflect.ValueOf(referrerCollection).FieldByName(key).Set(reflect.ValueOf(referrers))
	}

	return
}

// Find Object Referrers for objectID based on referring column taken from referringObjectProps
// Example:
// GetObjectReferences(db.WebhookMatchers, db.WebhookExtractorProps, integrationID)
func (d *SqlDb) GetObjectReferences(objectProps db.ObjectProps, referringObjectProps db.ObjectProps, objectID int) (referringObjs []db.ObjectReferrer, err error) {
	referringObjs = make([]db.ObjectReferrer, 0)

	fields, err := objectProps.GetReferringFieldsFrom(objectProps.Type)

	cond := ""
	vals := []any{}

	for _, f := range fields {
		if cond != "" {
			cond += " or "
		}

		cond += f + " = ?"

		vals = append(vals, objectID)
	}

	if cond == "" {
		return
	}

	referringObjects := reflect.New(reflect.SliceOf(referringObjectProps.Type))
	_, err = d.selectAll(
		referringObjects.Interface(),
		"select id, name from "+referringObjectProps.TableName+" where "+objectProps.ReferringColumnSuffix+" = ? and "+cond,
		vals...)
	if err != nil {
		return
	}

	for i := 0; i < referringObjects.Elem().Len(); i++ {
		id := int(referringObjects.Elem().Index(i).FieldByName("ID").Int())
		name := referringObjects.Elem().Index(i).FieldByName("Name").String()
		referringObjs = append(referringObjs, db.ObjectReferrer{ID: id, Name: name})
	}

	return
}

func (d *SqlDb) GetTaskStats(projectID int, templateID *int, unit db.TaskStatUnit, filter db.TaskFilter) (stats []db.TaskStat, err error) {
	stats = make([]db.TaskStat, 0)

	if unit != db.TaskStatUnitDay {
		err = fmt.Errorf("only day unit is supported")
		return
	}

	var res []struct {
		Date   string                 `db:"date"`
		Status task_logger.TaskStatus `db:"status"`
		Count  int                    `db:"count"`
	}

	q := squirrel.Select("DATE("+d.connection.PrepareDateQueryParam("created")+") AS date, status, COUNT(*) AS count").
		From("task").
		Where("project_id=?", projectID).
		GroupBy("date, status").
		OrderBy("date DESC")

	if templateID != nil {
		q = q.Where("template_id=?", *templateID)
	}

	if filtered(filter.Viewer) {
		where, args := visibleTasksWhere(projectID, filter.Viewer.UserID)
		q = q.Where(where, args...)
	}

	if filter.UserID != nil {
		q = q.Where("user_id=?", *filter.UserID)
	}

	if filter.Start != nil {
		q = q.Where("start>=?", *filter.Start)
	}

	if filter.End != nil {
		q = q.Where("end<?", *filter.End)
	}

	query, args, err := q.ToSql()
	if err != nil {
		return
	}

	_, err = d.connection.SelectAll(&res, query, args...)

	if err != nil {
		return
	}

	var date string
	var stat *db.TaskStat

	for _, r := range res {

		if date != r.Date {
			date = r.Date
			stat = &db.TaskStat{
				Date:          date,
				CountByStatus: make(map[task_logger.TaskStatus]int),
			}
			stats = append(stats, *stat)
		}

		stat.CountByStatus[r.Status] = r.Count
	}

	return
}
