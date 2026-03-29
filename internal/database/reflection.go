package database

import (
	"database/sql"
	"fmt"
	"strings"
)

// Column represents a reflected database column
type Column struct {
	Name     string
	RealName string
	Type     string // JDBC-style type
	Length   int
	Precision int
	Scale    int
	Nullable bool
	IsPK     bool
	FK       string // referenced table name
}

// Table represents a reflected database table
type Table struct {
	Name     string
	RealName string
	Type     string // "table" or "view"
	Columns  map[string]*Column
	PK       *Column
	FKs      map[string]string // columnName -> referencedTable
}

func (t *Table) HasColumn(name string) bool {
	_, ok := t.Columns[name]
	return ok
}

func (t *Table) GetColumn(name string) *Column {
	return t.Columns[name]
}

func (t *Table) ColumnNames() []string {
	names := make([]string, 0, len(t.Columns))
	for n := range t.Columns {
		names = append(names, n)
	}
	return names
}

func (t *Table) GetFKsTo(tableName string) []*Column {
	var cols []*Column
	for colName, refTable := range t.FKs {
		if refTable == tableName {
			if col, ok := t.Columns[colName]; ok {
				cols = append(cols, col)
			}
		}
	}
	return cols
}

// Reflector handles database schema reflection
type Reflector struct {
	db       *sql.DB
	driver   string
	database string
	tables   []string
	mapper   *NameMapper
	typeConv *TypeConverter
}

func NewReflector(db *sql.DB, driver, database string, tables []string, mapper *NameMapper) *Reflector {
	return &Reflector{
		db:       db,
		driver:   driver,
		database: database,
		tables:   tables,
		mapper:   mapper,
		typeConv: NewTypeConverter(driver),
	}
}

func (r *Reflector) GetTables() ([]*Table, error) {
	rows, err := r.queryTables()
	if err != nil {
		return nil, err
	}
	var result []*Table
	for _, row := range rows {
		tableRealName := row["TABLE_REAL_NAME"]
		tableType := row["TABLE_TYPE"]

		// filter by allowed tables
		if !r.isAllowed(tableRealName) {
			continue
		}

		mappedName := r.mapper.GetTableName(tableRealName)
		result = append(result, &Table{
			Name:     mappedName,
			RealName: tableRealName,
			Type:     tableType,
		})
	}
	return result, nil
}

func (r *Reflector) isAllowed(tableName string) bool {
	if len(r.tables) == 0 || (len(r.tables) == 1 && r.tables[0] == "all") {
		return true
	}
	for _, t := range r.tables {
		if t == tableName {
			return true
		}
	}
	return false
}

func (r *Reflector) ReflectTable(tableName, tableRealName, tableType string) (*Table, error) {
	columns, err := r.getColumns(tableName, tableRealName, tableType)
	if err != nil {
		return nil, err
	}

	pks, err := r.getPrimaryKeys(tableName, tableRealName)
	if err != nil {
		return nil, err
	}

	fks, err := r.getForeignKeys(tableName, tableRealName)
	if err != nil {
		return nil, err
	}

	table := &Table{
		Name:     tableName,
		RealName: tableRealName,
		Type:     tableType,
		Columns:  columns,
		FKs:      fks,
	}

	// Set PK
	if len(pks) == 1 {
		if col, ok := columns[pks[0]]; ok {
			col.IsPK = true
			table.PK = col
		}
	}

	// Set FK references
	for colName, refTable := range fks {
		if col, ok := columns[colName]; ok {
			col.FK = refTable
		}
	}

	return table, nil
}

func (r *Reflector) getColumns(_, tableRealName, tableType string) (map[string]*Column, error) {
	sql := r.getTableColumnsSQL()
	rows, err := r.query(sql, tableRealName, r.database)
	if err != nil {
		return nil, err
	}

	columns := make(map[string]*Column)
	for _, row := range rows {
		colRealName := row["COLUMN_NAME"]
		colName := r.mapper.GetColumnName(tableRealName, colRealName)
		dataType := strings.ToLower(row["DATA_TYPE"])
		charLen := toIntStr(row["CHARACTER_MAXIMUM_LENGTH"])
		numPrec := toIntStr(row["NUMERIC_PRECISION"])
		numScale := toIntStr(row["NUMERIC_SCALE"])
		colType := row["COLUMN_TYPE"]
		isNullable := strings.ToUpper(row["IS_NULLABLE"])

		// Parse column type for size info
		length, precision, scale := parseColumnType(colType, charLen, numPrec, numScale)
		dataSize := getDataSize(length, precision, scale)
		jdbcType := r.typeConv.ToJDBC(dataType, dataSize)

		nullable := isNullable == "YES" || isNullable == "TRUE" || isNullable == "Y" || isNullable == "T" || isNullable == "1"
		if tableType == "view" {
			nullable = false
		}

		col := &Column{
			Name:      colName,
			RealName:  colRealName,
			Type:      jdbcType,
			Length:    length,
			Precision: precision,
			Scale:     scale,
			Nullable:  nullable,
		}
		columns[colName] = col
	}
	return columns, nil
}

func (r *Reflector) getPrimaryKeys(tableName, tableRealName string) ([]string, error) {
	sql := r.getTablePrimaryKeysSQL()
	rows, err := r.query(sql, tableRealName, r.database)
	if err != nil {
		return nil, err
	}
	var pks []string
	for _, row := range rows {
		colName := r.mapper.GetColumnName(tableRealName, row["COLUMN_NAME"])
		pks = append(pks, colName)
	}
	return pks, nil
}

func (r *Reflector) getForeignKeys(tableName, tableRealName string) (map[string]string, error) {
	sql := r.getTableForeignKeysSQL()
	rows, err := r.query(sql, tableRealName, r.database)
	if err != nil {
		return nil, err
	}
	fks := make(map[string]string)
	for _, row := range rows {
		colName := r.mapper.GetColumnName(tableRealName, row["COLUMN_NAME"])
		refTable := r.mapper.GetTableName(row["REFERENCED_TABLE_NAME"])
		fks[colName] = refTable
	}
	return fks, nil
}

func (r *Reflector) queryTables() ([]map[string]string, error) {
	sql := r.getTablesSQL()
	rows, err := r.query(sql, r.database)
	if err != nil {
		return nil, err
	}

	typeMap := map[string]string{}
	switch r.driver {
	case "mysql":
		typeMap = map[string]string{"BASE TABLE": "table", "VIEW": "view"}
	case "pgsql", "postgres":
		typeMap = map[string]string{"r": "table", "v": "view"}
	case "sqlsrv":
		typeMap = map[string]string{"U": "table", "V": "view"}
	case "sqlite":
		typeMap = map[string]string{"table": "table", "view": "view"}
	}

	for i, row := range rows {
		rows[i]["TABLE_REAL_NAME"] = row["TABLE_NAME"]
		rows[i]["TABLE_NAME"] = r.mapper.GetTableName(row["TABLE_NAME"])
		if mapped, ok := typeMap[strings.TrimSpace(row["TABLE_TYPE"])]; ok {
			rows[i]["TABLE_TYPE"] = mapped
		}
	}
	return rows, nil
}

func (r *Reflector) getTablesSQL() string {
	switch r.driver {
	case "mysql":
		return `SELECT TABLE_NAME, TABLE_TYPE FROM INFORMATION_SCHEMA.TABLES WHERE TABLE_TYPE IN ('BASE TABLE','VIEW') AND TABLE_SCHEMA = ? ORDER BY TABLE_NAME`
	case "pgsql", "postgres":
		return `SELECT c.relname as TABLE_NAME, c.relkind as TABLE_TYPE FROM pg_catalog.pg_class c WHERE c.relkind IN ('r','v') AND c.relnamespace::regnamespace::text !~ '^pg_|information_schema' AND '' <> ? ORDER BY TABLE_NAME`
	case "sqlsrv":
		return `SELECT o.name as TABLE_NAME, o.xtype as TABLE_TYPE FROM sysobjects o WHERE o.xtype IN ('U','V') ORDER BY TABLE_NAME`
	case "sqlite":
		return `SELECT t.name as TABLE_NAME, t.type as TABLE_TYPE FROM sqlite_master t WHERE t.type IN ('table','view') AND '' IN ('', ?) ORDER BY TABLE_NAME`
	}
	return ""
}

func (r *Reflector) getTableColumnsSQL() string {
	switch r.driver {
	case "mysql":
		return `SELECT COLUMN_NAME, IS_NULLABLE, DATA_TYPE, CHARACTER_MAXIMUM_LENGTH, NUMERIC_PRECISION, NUMERIC_SCALE, COLUMN_TYPE FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_NAME = ? AND TABLE_SCHEMA = ? ORDER BY ORDINAL_POSITION`
	case "pgsql", "postgres":
		return `SELECT a.attname AS COLUMN_NAME, case when a.attnotnull then 'NO' else 'YES' end as IS_NULLABLE, pg_catalog.format_type(a.atttypid, -1) as DATA_TYPE, case when a.atttypmod < 0 then NULL else a.atttypmod-4 end as CHARACTER_MAXIMUM_LENGTH, case when a.atttypid != 1700 then NULL else ((a.atttypmod - 4) >> 16) & 65535 end as NUMERIC_PRECISION, case when a.atttypid != 1700 then NULL else (a.atttypmod - 4) & 65535 end as NUMERIC_SCALE, '' AS COLUMN_TYPE FROM pg_attribute a JOIN pg_class pgc ON pgc.oid = a.attrelid WHERE pgc.relname = ? AND '' <> ? AND pgc.relnamespace::regnamespace::text !~ '^pg_|information_schema' AND a.attnum > 0 AND NOT a.attisdropped ORDER BY a.attnum`
	case "sqlsrv":
		return `SELECT c.name AS COLUMN_NAME, c.is_nullable AS IS_NULLABLE, t.Name AS DATA_TYPE, (c.max_length/2) AS CHARACTER_MAXIMUM_LENGTH, c.precision AS NUMERIC_PRECISION, c.scale AS NUMERIC_SCALE, '' AS COLUMN_TYPE FROM sys.columns c INNER JOIN sys.types t ON c.user_type_id = t.user_type_id WHERE c.object_id = OBJECT_ID(?) AND '' <> ? ORDER BY c.column_id`
	case "sqlite":
		return `SELECT "name" AS COLUMN_NAME, case when "notnull"==1 then 'no' else 'yes' end as IS_NULLABLE, lower("type") AS DATA_TYPE, 2147483647 AS CHARACTER_MAXIMUM_LENGTH, 0 AS NUMERIC_PRECISION, 0 AS NUMERIC_SCALE, '' AS COLUMN_TYPE FROM pragma_table_info(?) WHERE '' IN ('', ?) ORDER BY "cid"`
	}
	return ""
}

func (r *Reflector) getTablePrimaryKeysSQL() string {
	switch r.driver {
	case "mysql":
		return `SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE WHERE CONSTRAINT_NAME = 'PRIMARY' AND TABLE_NAME = ? AND TABLE_SCHEMA = ?`
	case "pgsql", "postgres":
		return `SELECT a.attname AS COLUMN_NAME FROM pg_attribute a JOIN pg_constraint c ON (c.conrelid, c.conkey[1]) = (a.attrelid, a.attnum) JOIN pg_class pgc ON pgc.oid = a.attrelid WHERE pgc.relname = ? AND '' <> ? AND pgc.relnamespace::regnamespace::text !~ '^pg_|information_schema' AND c.contype = 'p'`
	case "sqlsrv":
		return `SELECT c.NAME as COLUMN_NAME FROM sys.key_constraints kc inner join sys.objects t on t.object_id = kc.parent_object_id INNER JOIN sys.index_columns ic ON kc.parent_object_id = ic.object_id and kc.unique_index_id = ic.index_id INNER JOIN sys.columns c ON ic.object_id = c.object_id AND ic.column_id = c.column_id WHERE kc.type = 'PK' and t.object_id = OBJECT_ID(?) and '' <> ?`
	case "sqlite":
		return `SELECT "name" as COLUMN_NAME FROM pragma_table_info(?) WHERE "pk"=1 AND '' IN ('', ?)`
	}
	return ""
}

func (r *Reflector) getTableForeignKeysSQL() string {
	switch r.driver {
	case "mysql":
		return `SELECT COLUMN_NAME, REFERENCED_TABLE_NAME FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE WHERE REFERENCED_TABLE_NAME IS NOT NULL AND TABLE_NAME = ? AND TABLE_SCHEMA = ?`
	case "pgsql", "postgres":
		return `SELECT a.attname AS COLUMN_NAME, c.confrelid::regclass::text AS REFERENCED_TABLE_NAME FROM pg_attribute a JOIN pg_constraint c ON (c.conrelid, c.conkey[1]) = (a.attrelid, a.attnum) JOIN pg_class pgc ON pgc.oid = a.attrelid WHERE pgc.relname = ? AND '' <> ? AND pgc.relnamespace::regnamespace::text !~ '^pg_|information_schema' AND c.contype = 'f'`
	case "sqlsrv":
		return `SELECT COL_NAME(fc.parent_object_id, fc.parent_column_id) AS COLUMN_NAME, OBJECT_NAME(f.referenced_object_id) AS REFERENCED_TABLE_NAME FROM sys.foreign_keys AS f INNER JOIN sys.foreign_key_columns AS fc ON f.OBJECT_ID = fc.constraint_object_id WHERE f.parent_object_id = OBJECT_ID(?) and '' <> ?`
	case "sqlite":
		return `SELECT "from" AS COLUMN_NAME, "table" AS REFERENCED_TABLE_NAME FROM pragma_foreign_key_list(?) WHERE '' IN ('', ?)`
	}
	return ""
}

func (r *Reflector) query(sqlStr string, args ...interface{}) ([]map[string]string, error) {
	// Replace ? with driver-specific placeholders for pgsql
	if r.driver == "pgsql" || r.driver == "postgres" {
		sqlStr = replacePlaceholders(sqlStr)
	}
	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		return nil, fmt.Errorf("reflection query error: %w", err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	var result []map[string]string
	for rows.Next() {
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		row := make(map[string]string)
		for i, col := range cols {
			if vals[i] == nil {
				row[col] = ""
			} else if b, ok := vals[i].([]byte); ok {
				row[col] = string(b)
			} else {
				row[col] = fmt.Sprintf("%v", vals[i])
			}
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

func replacePlaceholders(sql string) string {
	n := 1
	result := strings.Builder{}
	for _, c := range sql {
		if c == '?' {
			result.WriteString(fmt.Sprintf("$%d", n))
			n++
		} else {
			result.WriteRune(c)
		}
	}
	return result.String()
}

func parseColumnType(colType string, charLen, numPrec, numScale int) (int, int, int) {
	return charLen, numPrec, numScale
}

func getDataSize(length, precision, scale int) string {
	if length > 0 {
		return fmt.Sprintf("%d", length)
	}
	if precision > 0 {
		if scale > 0 {
			return fmt.Sprintf("%d,%d", precision, scale)
		}
		return fmt.Sprintf("%d", precision)
	}
	return ""
}

func toIntStr(s string) int {
	if s == "" {
		return 0
	}
	n := 0
	fmt.Sscanf(s, "%d", &n)
	return n
}
