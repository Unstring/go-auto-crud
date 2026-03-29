package database

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"
)

// DB wraps the database connection and provides CRUD operations
type DB struct {
	db               *sql.DB
	driver           string
	database         string
	mapper           *NameMapper
	reflector        *Reflector
	conditions       *ConditionsBuilder
	geometrySRID     int
	softDelete       bool
	softDeleteColumn string // logical (mapped) column name
}

// DBConfig holds parameters for opening a database connection
type DBConfig struct {
	Driver           string
	Address          string
	Port             int
	Database         string
	Username         string
	Password         string
	Command          string
	Tables           []string
	Mapping          map[string]string
	GeometrySRID     int
	PoolMaxOpen      int
	PoolMaxIdle      int
	PoolMaxLife      int
	SoftDelete       bool
	SoftDeleteColumn string
}

func NewDB(cfg DBConfig) (*DB, error) {
	dsn := buildDSN(cfg)
	driverName := cfg.Driver
	if driverName == "pgsql" {
		driverName = "postgres"
	}

	sqlDB, err := sql.Open(driverName, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.PoolMaxOpen)
	sqlDB.SetMaxIdleConns(cfg.PoolMaxIdle)
	sqlDB.SetConnMaxLifetime(time.Duration(cfg.PoolMaxLife) * time.Second)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	for _, cmd := range getInitCommands(cfg.Driver, cfg.Command) {
		if _, err := sqlDB.Exec(cmd); err != nil {
			return nil, fmt.Errorf("init command failed: %w", err)
		}
	}

	sdCol := cfg.SoftDeleteColumn
	if sdCol == "" {
		sdCol = "is_active"
	}

	mapper := NewNameMapper(cfg.Mapping)
	reflector := NewReflector(sqlDB, cfg.Driver, cfg.Database, cfg.Tables, mapper)
	conditions := NewConditionsBuilder(cfg.Driver, cfg.GeometrySRID)

	return &DB{
		db:               sqlDB,
		driver:           cfg.Driver,
		database:         cfg.Database,
		mapper:           mapper,
		reflector:        reflector,
		conditions:       conditions,
		geometrySRID:     cfg.GeometrySRID,
		softDelete:       cfg.SoftDelete,
		softDeleteColumn: sdCol,
	}, nil
}

func buildDSN(cfg DBConfig) string {
	switch cfg.Driver {
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&multiStatements=true",
			cfg.Username, cfg.Password, cfg.Address, cfg.Port, cfg.Database)
	case "pgsql", "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			cfg.Address, cfg.Port, cfg.Username, cfg.Password, cfg.Database)
	case "sqlsrv":
		return fmt.Sprintf("server=%s;port=%d;database=%s;user id=%s;password=%s",
			cfg.Address, cfg.Port, cfg.Database, cfg.Username, cfg.Password)
	case "sqlite":
		return cfg.Address
	}
	return ""
}

func getInitCommands(driver, extra string) []string {
	var cmds []string
	switch driver {
	case "mysql":
		cmds = []string{
			"SET SESSION sql_warnings=1",
			"SET NAMES utf8mb4",
			`SET SESSION sql_mode = "ANSI,TRADITIONAL"`,
		}
	case "pgsql", "postgres":
		cmds = []string{"SET NAMES 'UTF8'"}
	case "sqlite":
		cmds = []string{"PRAGMA foreign_keys = on"}
	}
	if extra != "" {
		cmds = append(cmds, extra)
	}
	return cmds
}

// ── accessors ─────────────────────────────────────────────────────────────────

func (d *DB) Reflector() *Reflector    { return d.reflector }
func (d *DB) SoftDeleteEnabled() bool  { return d.softDelete }
func (d *DB) SoftDeleteColumn() string { return d.softDeleteColumn }

func (d *DB) Ping() int64 {
	start := time.Now()
	d.db.Ping()
	return time.Since(start).Microseconds()
}

func (d *DB) BeginTx() (*sql.Tx, error) { return d.db.Begin() }

// ── soft-delete helpers ───────────────────────────────────────────────────────

// activeCondition returns a condition that filters out soft-deleted rows,
// or NoCondition{} when soft-delete is off or the table lacks the column.
func (d *DB) activeCondition(table *Table) Condition {
	if !d.softDelete {
		return NoCondition{}
	}
	col := table.GetColumn(d.softDeleteColumn)
	if col == nil {
		return NoCondition{}
	}
	return ColumnCondition{Column: col, Operator: "eq", Value: "1"}
}

// ensureSoftDeleteCol adds the soft-delete column to an explicit select list
// so the WHERE clause can reference it; mapRecord will strip it from output.
// When columnNames is empty (SELECT *) nothing needs to be added.
func (d *DB) ensureSoftDeleteCol(table *Table, columnNames []string) []string {
	if !d.softDelete || len(columnNames) == 0 {
		return columnNames
	}
	if table.GetColumn(d.softDeleteColumn) == nil {
		return columnNames
	}
	for _, n := range columnNames {
		if n == d.softDeleteColumn {
			return columnNames
		}
	}
	return append(columnNames, d.softDeleteColumn)
}

// SoftDeleteSingle sets the soft-delete column to 0 for a record.
func (d *DB) SoftDeleteSingle(table *Table, id string, extraCond Condition) (int64, error) {
	if table.PK == nil {
		return 0, fmt.Errorf("no primary key")
	}
	col := table.GetColumn(d.softDeleteColumn)
	if col == nil {
		return 0, fmt.Errorf("soft-delete column %q not found in table %q", d.softDeleteColumn, table.Name)
	}

	// We intentionally do NOT add activeCondition here — we want to be able
	// to soft-delete a record even if it was already soft-deleted (idempotent).
	vals := []interface{}{0}
	pkCond := ColumnCondition{Column: table.PK, Operator: "eq", Value: id}
	cond := AndOf([]Condition{pkCond, extraCond})
	where := d.conditions.GetWhereClause(cond, &vals)

	realCol := d.mapper.GetColumnRealName(table.RealName, d.softDeleteColumn)
	sqlStr := fmt.Sprintf(`UPDATE %s SET %s = %s%s`,
		d.quoteIdent(table.RealName),
		d.quoteIdent(realCol),
		d.placeholder(1),
		where,
	)
	result, err := d.exec(sqlStr, vals...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ── CRUD operations ───────────────────────────────────────────────────────────

// CreateSingle inserts a record and returns the new primary key.
// When soft-delete is enabled, is_active is automatically set to 1.
func (d *DB) CreateSingle(table *Table, columnValues map[string]interface{}) (interface{}, error) {
	if len(columnValues) == 0 {
		return nil, fmt.Errorf("no column values provided")
	}

	// Auto-set soft-delete column to active on create
	if d.softDelete && table.GetColumn(d.softDeleteColumn) != nil {
		if _, exists := columnValues[d.softDeleteColumn]; !exists {
			columnValues[d.softDeleteColumn] = 1
		}
	}

	cols := make([]string, 0, len(columnValues))
	vals := make([]interface{}, 0, len(columnValues))
	for col, val := range columnValues {
		realCol := d.mapper.GetColumnRealName(table.RealName, col)
		cols = append(cols, d.quoteIdent(realCol))
		vals = append(vals, val)
	}

	placeholders := make([]string, len(vals))
	for i := range vals {
		placeholders[i] = d.placeholder(i + 1)
	}

	sqlStr := fmt.Sprintf(`INSERT INTO %s (%s) VALUES (%s)`,
		d.quoteIdent(table.RealName),
		strings.Join(cols, ", "),
		strings.Join(placeholders, ", "),
	)

	if table.PK != nil {
		if pkVal, ok := columnValues[table.PK.Name]; ok {
			if _, err := d.exec(sqlStr, vals...); err != nil {
				return nil, err
			}
			return pkVal, nil
		}
	}

	switch d.driver {
	case "mysql", "sqlite":
		result, err := d.exec(sqlStr, vals...)
		if err != nil {
			return nil, err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}
		return id, nil
	case "pgsql", "postgres":
		if table.PK != nil {
			sqlStr += fmt.Sprintf(` RETURNING %s`, d.quoteIdent(table.PK.RealName))
			var id interface{}
			if err := d.db.QueryRow(sqlStr, vals...).Scan(&id); err != nil {
				return nil, err
			}
			return id, nil
		}
	}

	if _, err := d.exec(sqlStr, vals...); err != nil {
		return nil, err
	}
	return nil, nil
}

// SelectSingle fetches a single active record by primary key.
func (d *DB) SelectSingle(table *Table, columnNames []string, id string, extraCond Condition) (map[string]interface{}, error) {
	if table.PK == nil {
		return nil, fmt.Errorf("no primary key")
	}

	pkCond := ColumnCondition{Column: table.PK, Operator: "eq", Value: id}
	cond := AndOf([]Condition{pkCond, d.activeCondition(table), extraCond})
	colNames := d.ensureSoftDeleteCol(table, columnNames)

	args := []interface{}{}
	where := d.conditions.GetWhereClause(cond, &args)
	selectCols := d.buildSelectCols(table, colNames)

	sqlStr := fmt.Sprintf(`SELECT %s FROM %s%s`, selectCols, d.quoteIdent(table.RealName), where)
	rows, err := d.query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return d.mapRecord(table.RealName, rows[0]), nil
}

// SelectMultiple fetches active records by a set of IDs — single DB call.
func (d *DB) SelectMultiple(table *Table, columnNames []string, ids []string, extraCond Condition) ([]map[string]interface{}, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	if table.PK == nil {
		return nil, fmt.Errorf("no primary key")
	}

	pkCond := ColumnCondition{Column: table.PK, Operator: "in", Value: strings.Join(ids, ",")}
	cond := AndOf([]Condition{pkCond, d.activeCondition(table), extraCond})
	colNames := d.ensureSoftDeleteCol(table, columnNames)

	args := []interface{}{}
	where := d.conditions.GetWhereClause(cond, &args)
	selectCols := d.buildSelectCols(table, colNames)

	sqlStr := fmt.Sprintf(`SELECT %s FROM %s%s`, selectCols, d.quoteIdent(table.RealName), where)
	rows, err := d.query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	return d.mapRecords(table.RealName, rows), nil
}

// SelectCount returns the count of active records matching the condition.
func (d *DB) SelectCount(table *Table, cond Condition) (int64, error) {
	cond = AndOf([]Condition{cond, d.activeCondition(table)})
	args := []interface{}{}
	where := d.conditions.GetWhereClause(cond, &args)
	sqlStr := fmt.Sprintf(`SELECT COUNT(*) FROM %s%s`, d.quoteIdent(table.RealName), where)

	var count int64
	if err := d.db.QueryRow(d.normSQL(sqlStr), args...).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

// SelectAll fetches active records with filtering, ordering, and pagination.
func (d *DB) SelectAll(table *Table, columnNames []string, cond Condition, ordering [][]string, offset, limit int64) ([]map[string]interface{}, error) {
	if limit == 0 {
		return nil, nil
	}

	cond = AndOf([]Condition{cond, d.activeCondition(table)})
	colNames := d.ensureSoftDeleteCol(table, columnNames)

	args := []interface{}{}
	where := d.conditions.GetWhereClause(cond, &args)
	selectCols := d.buildSelectCols(table, colNames)
	orderBy := d.buildOrderBy(table, ordering)
	offsetLimit := d.buildOffsetLimit(offset, limit)

	sqlStr := fmt.Sprintf(`SELECT %s FROM %s%s%s%s`, selectCols, d.quoteIdent(table.RealName), where, orderBy, offsetLimit)
	rows, err := d.query(sqlStr, args...)
	if err != nil {
		return nil, err
	}
	return d.mapRecords(table.RealName, rows), nil
}

// UpdateSingle updates an active record by primary key.
func (d *DB) UpdateSingle(table *Table, columnValues map[string]interface{}, id string, extraCond Condition) (int64, error) {
	if table.PK == nil {
		return 0, fmt.Errorf("no primary key")
	}
	// Prevent callers from overwriting the soft-delete column
	if d.softDelete {
		delete(columnValues, d.softDeleteColumn)
	}
	if len(columnValues) == 0 {
		return 0, nil
	}

	setClauses := make([]string, 0, len(columnValues))
	vals := make([]interface{}, 0, len(columnValues))
	i := 1
	for col, val := range columnValues {
		realCol := d.mapper.GetColumnRealName(table.RealName, col)
		setClauses = append(setClauses, fmt.Sprintf(`%s = %s`, d.quoteIdent(realCol), d.placeholder(i)))
		vals = append(vals, val)
		i++
	}

	pkCond := ColumnCondition{Column: table.PK, Operator: "eq", Value: id}
	cond := AndOf([]Condition{pkCond, d.activeCondition(table), extraCond})
	where := d.conditions.GetWhereClause(cond, &vals)

	sqlStr := fmt.Sprintf(`UPDATE %s SET %s%s`, d.quoteIdent(table.RealName), strings.Join(setClauses, ", "), where)
	result, err := d.exec(sqlStr, vals...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// DeleteSingle hard-deletes a record. When soft-delete is enabled, use SoftDeleteSingle.
func (d *DB) DeleteSingle(table *Table, id string, extraCond Condition) (int64, error) {
	if table.PK == nil {
		return 0, fmt.Errorf("no primary key")
	}

	pkCond := ColumnCondition{Column: table.PK, Operator: "eq", Value: id}
	cond := AndOf([]Condition{pkCond, d.activeCondition(table), extraCond})
	args := []interface{}{}
	where := d.conditions.GetWhereClause(cond, &args)

	sqlStr := fmt.Sprintf(`DELETE FROM %s%s`, d.quoteIdent(table.RealName), where)
	result, err := d.exec(sqlStr, args...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// IncrementSingle atomically increments column values on an active record.
func (d *DB) IncrementSingle(table *Table, columnValues map[string]interface{}, id string, extraCond Condition) (int64, error) {
	if table.PK == nil {
		return 0, fmt.Errorf("no primary key")
	}
	if d.softDelete {
		delete(columnValues, d.softDeleteColumn)
	}
	if len(columnValues) == 0 {
		return 0, nil
	}

	setClauses := make([]string, 0, len(columnValues))
	vals := make([]interface{}, 0, len(columnValues))
	i := 1
	for col, val := range columnValues {
		realCol := d.mapper.GetColumnRealName(table.RealName, col)
		setClauses = append(setClauses, fmt.Sprintf(`%s = %s + %s`, d.quoteIdent(realCol), d.quoteIdent(realCol), d.placeholder(i)))
		vals = append(vals, val)
		i++
	}

	pkCond := ColumnCondition{Column: table.PK, Operator: "eq", Value: id}
	cond := AndOf([]Condition{pkCond, d.activeCondition(table), extraCond})
	where := d.conditions.GetWhereClause(cond, &vals)

	sqlStr := fmt.Sprintf(`UPDATE %s SET %s%s`, d.quoteIdent(table.RealName), strings.Join(setClauses, ", "), where)
	result, err := d.exec(sqlStr, vals...)
	if err != nil {
		return 0, err
	}
	return result.RowsAffected()
}

// ── SQL builders ──────────────────────────────────────────────────────────────

func (d *DB) buildSelectCols(table *Table, columnNames []string) string {
	if len(columnNames) == 0 {
		return "*"
	}
	cols := make([]string, len(columnNames))
	for i, name := range columnNames {
		realName := d.mapper.GetColumnRealName(table.RealName, name)
		cols[i] = d.quoteIdent(realName)
	}
	return strings.Join(cols, ", ")
}

func (d *DB) buildOrderBy(table *Table, ordering [][]string) string {
	if len(ordering) == 0 {
		return ""
	}
	parts := make([]string, 0, len(ordering))
	for _, o := range ordering {
		if len(o) == 2 {
			realName := d.mapper.GetColumnRealName(table.RealName, o[0])
			parts = append(parts, fmt.Sprintf(`%s %s`, d.quoteIdent(realName), o[1]))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return " ORDER BY " + strings.Join(parts, ", ")
}

func (d *DB) buildOffsetLimit(offset, limit int64) string {
	if limit < 0 {
		if offset > 0 {
			switch d.driver {
			case "mysql", "sqlite":
				return fmt.Sprintf(" LIMIT %d, 18446744073709551615", offset)
			case "pgsql", "postgres":
				return fmt.Sprintf(" OFFSET %d", offset)
			}
		}
		return ""
	}
	switch d.driver {
	case "mysql", "sqlite":
		return fmt.Sprintf(" LIMIT %d, %d", offset, limit)
	case "pgsql", "postgres":
		return fmt.Sprintf(" LIMIT %d OFFSET %d", limit, offset)
	case "sqlsrv":
		return fmt.Sprintf(" OFFSET %d ROWS FETCH NEXT %d ROWS ONLY", offset, limit)
	}
	return ""
}

// ── record mapping ────────────────────────────────────────────────────────────

// mapRecord maps real column names to logical names and strips the soft-delete column.
func (d *DB) mapRecord(tableRealName string, row map[string]interface{}) map[string]interface{} {
	mapped := make(map[string]interface{}, len(row))
	for colReal, val := range row {
		colName := d.mapper.GetColumnName(tableRealName, colReal)
		// Strip soft-delete column from all responses
		if d.softDelete && colName == d.softDeleteColumn {
			continue
		}
		mapped[colName] = val
	}
	return mapped
}

func (d *DB) mapRecords(tableRealName string, rows []map[string]interface{}) []map[string]interface{} {
	result := make([]map[string]interface{}, len(rows))
	for i, row := range rows {
		result[i] = d.mapRecord(tableRealName, row)
	}
	return result
}

// ── low-level helpers ─────────────────────────────────────────────────────────

func (d *DB) quoteIdent(name string) string {
	if d.driver == "mysql" {
		return "`" + name + "`"
	}
	return `"` + name + `"`
}

func (d *DB) placeholder(n int) string {
	if d.driver == "pgsql" || d.driver == "postgres" {
		return fmt.Sprintf("$%d", n)
	}
	return "?"
}

func (d *DB) normSQL(sqlStr string) string {
	if d.driver == "pgsql" || d.driver == "postgres" {
		return replacePlaceholders(sqlStr)
	}
	return sqlStr
}

func (d *DB) exec(sqlStr string, args ...interface{}) (sql.Result, error) {
	return d.db.Exec(d.normSQL(sqlStr), args...)
}

func (d *DB) ExecTx(tx *sql.Tx, sqlStr string, args ...interface{}) (sql.Result, error) {
	return tx.Exec(d.normSQL(sqlStr), args...)
}

func (d *DB) query(sqlStr string, args ...interface{}) ([]map[string]interface{}, error) {
	rows, err := d.db.Query(d.normSQL(sqlStr), args...)
	if err != nil {
		return nil, fmt.Errorf("query error [%s]: %w", sqlStr, err)
	}
	defer rows.Close()
	return scanRows(rows)
}

func scanRows(rows *sql.Rows) ([]map[string]interface{}, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var result []map[string]interface{}
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]interface{}, len(cols))
		for i, col := range cols {
			row[col] = normalizeValue(vals[i])
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// normalizeValue converts []byte to string (MySQL returns strings as []byte)
func normalizeValue(v interface{}) interface{} {
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}
