package activitylog

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// Partition controls how activity log tables are named/partitioned.
type Partition string

const (
	PartitionDaily   Partition = "daily"
	PartitionWeekly  Partition = "weekly"
	PartitionMonthly Partition = "monthly"
)

// Entry is a single activity log record.
type Entry struct {
	UserID     *int
	Identifier string // username or "anonymous"
	Method     string // GET POST PUT DELETE PATCH
	Table      string
	RecordID   string
	Operation  string // list read create update delete increment
	OldValues  interface{}
	NewValues  interface{}
	IPAddress  string
	UserAgent  string
	StatusCode int
	DurationMs int64
	Timestamp  time.Time
}

// ActivityLog manages the activity log database.
type ActivityLog struct {
	db          *sql.DB
	driver      string
	database    string
	partition   Partition
	tablePrefix string
}

// NewActivityLog opens/creates the activity log database and returns an ActivityLog.
func NewActivityLog(driver, dsn, dbName string, partition Partition, tablePrefix string) (*ActivityLog, error) {
	db, err := sql.Open(driverName(driver), dsn)
	if err != nil {
		return nil, fmt.Errorf("activity log db open: %w", err)
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		// Try creating the database via a no-db connection
		rootDSN := dsnWithoutDB(driver, dsn, dbName)
		if rootDB, rootErr := sql.Open(driverName(driver), rootDSN); rootErr == nil {
			_, _ = rootDB.Exec(fmt.Sprintf(
				"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
			rootDB.Close()
		}
		if err2 := db.Ping(); err2 != nil {
			db.Close()
			return nil, fmt.Errorf("activity log connect to %q: %w", dbName, err2)
		}
	}

	al := &ActivityLog{
		db:          db,
		driver:      driver,
		database:    dbName,
		partition:   partition,
		tablePrefix: tablePrefix,
	}
	if err := al.ensureTable(time.Now()); err != nil {
		return nil, fmt.Errorf("activity log ensure table: %w", err)
	}
	return al, nil
}

// Log writes an entry to the current partition table, creating it if needed.
func (al *ActivityLog) Log(e Entry) {
	if e.Timestamp.IsZero() {
		e.Timestamp = time.Now()
	}
	tableName := al.tableName(e.Timestamp)
	// Ensure table exists (cheap: CREATE TABLE IF NOT EXISTS)
	_ = al.ensureTable(e.Timestamp)

	oldJSON, _ := json.Marshal(e.OldValues)
	newJSON, _ := json.Marshal(e.NewValues)

	_, _ = al.db.Exec(fmt.Sprintf(`
		INSERT INTO %s
		  (user_id, identifier, method, table_name, record_id, operation,
		   old_values, new_values, ip_address, user_agent, status_code, duration_ms, created_at)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		al.quoteIdent(tableName)),
		nullableInt(e.UserID), e.Identifier, e.Method, e.Table, e.RecordID, e.Operation,
		string(oldJSON), string(newJSON), e.IPAddress, e.UserAgent,
		e.StatusCode, e.DurationMs, e.Timestamp,
	)
}

// Query fetches log entries across partition tables for a time range.
func (al *ActivityLog) Query(from, to time.Time, userID *int, table string, limit int) ([]map[string]interface{}, error) {
	tables := al.tablesInRange(from, to)
	if len(tables) == 0 {
		return nil, nil
	}

	var results []map[string]interface{}
	for _, t := range tables {
		rows, err := al.queryTable(t, from, to, userID, table, limit-len(results))
		if err != nil {
			continue // table may not exist yet
		}
		results = append(results, rows...)
		if limit > 0 && len(results) >= limit {
			break
		}
	}
	return results, nil
}

func (al *ActivityLog) queryTable(tableName string, from, to time.Time, userID *int, tableFilter string, limit int) ([]map[string]interface{}, error) {
	where := []string{"created_at BETWEEN ? AND ?"}
	args := []interface{}{from, to}

	if userID != nil {
		where = append(where, "user_id = ?")
		args = append(args, *userID)
	}
	if tableFilter != "" {
		where = append(where, "table_name = ?")
		args = append(args, tableFilter)
	}

	q := fmt.Sprintf(`SELECT id, user_id, identifier, method, table_name, record_id, operation,
		old_values, new_values, ip_address, status_code, duration_ms, created_at
		FROM %s WHERE %s ORDER BY created_at DESC`,
		al.quoteIdent(tableName), strings.Join(where, " AND "))
	if limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", limit)
	}

	rows, err := al.db.Query(q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []map[string]interface{}
	for rows.Next() {
		var id, statusCode, durationMs int
		var userIDVal sql.NullInt64
		var identifier, method, tbl, recordID, operation, oldVals, newVals, ip string
		var createdAt time.Time
		if err := rows.Scan(&id, &userIDVal, &identifier, &method, &tbl, &recordID, &operation,
			&oldVals, &newVals, &ip, &statusCode, &durationMs, &createdAt); err != nil {
			continue
		}
		row := map[string]interface{}{
			"id": id, "identifier": identifier, "method": method,
			"table": tbl, "record_id": recordID, "operation": operation,
			"old_values": tryParseJSON(oldVals), "new_values": tryParseJSON(newVals),
			"ip_address": ip, "status_code": statusCode,
			"duration_ms": durationMs, "created_at": createdAt.Format(time.RFC3339),
		}
		if userIDVal.Valid {
			row["user_id"] = userIDVal.Int64
		}
		result = append(result, row)
	}
	return result, rows.Err()
}

// ── table naming ──────────────────────────────────────────────────────────────

func (al *ActivityLog) tableName(t time.Time) string {
	prefix := al.tablePrefix
	if prefix == "" {
		prefix = "activity_log"
	}
	switch al.partition {
	case PartitionDaily:
		return fmt.Sprintf("%s_%s", prefix, t.Format("2006_01_02"))
	case PartitionWeekly:
		year, week := t.ISOWeek()
		return fmt.Sprintf("%s_%d_W%02d", prefix, year, week)
	default: // monthly
		return fmt.Sprintf("%s_%s", prefix, t.Format("2006_01"))
	}
}

// tablesInRange returns all partition table names that could contain data in [from, to].
func (al *ActivityLog) tablesInRange(from, to time.Time) []string {
	var tables []string
	seen := map[string]bool{}
	cur := from
	for !cur.After(to) {
		name := al.tableName(cur)
		if !seen[name] {
			tables = append(tables, name)
			seen[name] = true
		}
		switch al.partition {
		case PartitionDaily:
			cur = cur.AddDate(0, 0, 1)
		case PartitionWeekly:
			cur = cur.AddDate(0, 0, 7)
		default:
			cur = cur.AddDate(0, 1, 0)
		}
	}
	// Always include the table for 'to' date
	name := al.tableName(to)
	if !seen[name] {
		tables = append(tables, name)
	}
	return tables
}

func (al *ActivityLog) ensureTable(t time.Time) error {
	name := al.tableName(t)
	_, err := al.db.Exec(fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %s (
			id          BIGINT AUTO_INCREMENT PRIMARY KEY,
			user_id     INT,
			identifier  VARCHAR(255) NOT NULL DEFAULT 'anonymous',
			method      VARCHAR(10)  NOT NULL,
			table_name  VARCHAR(255) NOT NULL DEFAULT '',
			record_id   VARCHAR(255) NOT NULL DEFAULT '',
			operation   VARCHAR(30)  NOT NULL DEFAULT '',
			old_values  JSON,
			new_values  JSON,
			ip_address  VARCHAR(45)  NOT NULL DEFAULT '',
			user_agent  VARCHAR(300) NOT NULL DEFAULT '',
			status_code SMALLINT     NOT NULL DEFAULT 200,
			duration_ms INT          NOT NULL DEFAULT 0,
			created_at  TIMESTAMP(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			INDEX idx_user    (user_id),
			INDEX idx_table   (table_name),
			INDEX idx_created (created_at),
			INDEX idx_op      (operation)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`, al.quoteIdent(name)))
	return err
}

func (al *ActivityLog) quoteIdent(name string) string {
	if al.driver == "mysql" {
		return "`" + name + "`"
	}
	return `"` + name + `"`
}

// ── helpers ───────────────────────────────────────────────────────────────────

func dsnWithoutDB(driver, dsn, dbName string) string {
	if driver == "mysql" {
		if idx := strings.LastIndex(dsn, "/"); idx >= 0 {
			base := dsn[:idx+1]
			rest := dsn[idx+1:]
			if q := strings.Index(rest, "?"); q >= 0 {
				return base + rest[q:]
			}
			return base
		}
	}
	return dsn
}

func driverName(driver string) string {
	if driver == "pgsql" {
		return "postgres"
	}
	return driver
}

func nullableInt(v *int) interface{} {
	if v == nil {
		return nil
	}
	return *v
}

func tryParseJSON(s string) interface{} {
	if s == "" || s == "null" {
		return nil
	}
	var v interface{}
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return s
	}
	return v
}
