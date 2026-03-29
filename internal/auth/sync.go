package auth

import (
	"fmt"
	"strings"
)

// SyncResult summarises what the sync operation did.
type SyncResult struct {
	TablesAdded   []string `json:"tables_added"`
	TablesRemoved []string `json:"tables_removed"`
	PermsUpserted int      `json:"perms_upserted"`
}

// SyncSchema compares the current main-DB table list against what is already
// in auth_permissions and:
//   - Adds allow-all entries for new tables (for every existing role)
//   - Removes permission entries for tables that no longer exist
//   - Returns a summary of changes
//
// tableNames is the current list of tables from the main database.
func (a *AuthDB) SyncSchema(tableNames []string) (*SyncResult, error) {
	result := &SyncResult{}

	// ── 1. Fetch existing table-level permissions ─────────────────────────────
	query := fmt.Sprintf(
		`SELECT DISTINCT resource FROM %s WHERE resource_type = 'table' AND resource != '*'`,
		a.permissionsTable,
	)
	rows, err := a.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("fetch existing perms: %w", err)
	}
	existing := map[string]bool{}
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err == nil {
			existing[r] = true
		}
	}
	rows.Close()

	// ── 2. Build set of current tables ───────────────────────────────────────
	current := map[string]bool{}
	for _, t := range tableNames {
		current[t] = true
	}

	// ── 3. Add permissions for new tables ────────────────────────────────────
	// Fetch all roles
	roleQuery := fmt.Sprintf(`SELECT id, name FROM %s`, a.rolesTable)
	roleRows, err := a.db.Query(roleQuery)
	if err != nil {
		return nil, fmt.Errorf("fetch roles: %w", err)
	}
	type role struct {
		id   int
		name string
	}
	var roles []role
	for roleRows.Next() {
		var r role
		if err := roleRows.Scan(&r.id, &r.name); err == nil {
			roles = append(roles, r)
		}
	}
	roleRows.Close()

	for _, table := range tableNames {
		if existing[table] {
			continue // already has permissions
		}
		result.TablesAdded = append(result.TablesAdded, table)

		for _, r := range roles {
			ops := tableOpsForRole(r.name)
			insertQuery := fmt.Sprintf(`
				INSERT IGNORE INTO %s
				  (role_id, resource_type, resource, operations, effect, priority)
				VALUES (?, 'table', ?, ?, 'allow', ?)`,
				a.permissionsTable)
			_, err := a.db.Exec(insertQuery, r.id, table, ops, rolePriority(r.name))
			if err != nil {
				return nil, fmt.Errorf("insert perm for %s/%s: %w", r.name, table, err)
			}
			result.PermsUpserted++
		}
	}

	// ── 4. Remove permissions for deleted tables ──────────────────────────────
	for table := range existing {
		if current[table] {
			continue
		}
		result.TablesRemoved = append(result.TablesRemoved, table)
		deleteQuery := fmt.Sprintf(
			`DELETE FROM %s WHERE resource_type = 'table' AND resource = ?`,
			a.permissionsTable,
		)
		if _, err := a.db.Exec(deleteQuery, table); err != nil {
			return nil, fmt.Errorf("delete perm for %s: %w", table, err)
		}
		// Also remove column-level perms for this table
		deleteColQuery := fmt.Sprintf(
			`DELETE FROM %s WHERE resource_type = 'column' AND resource LIKE ?`,
			a.permissionsTable,
		)
		if _, err := a.db.Exec(deleteColQuery, table+".%"); err != nil {
			return nil, fmt.Errorf("delete col perms for %s: %w", table, err)
		}
	}

	return result, nil
}

// tableOpsForRole returns the default operations string for a given role name.
func tableOpsForRole(roleName string) string {
	switch strings.ToLower(roleName) {
	case "superadmin", "admin":
		return "*"
	case "user":
		return "create,read,update,delete,list,increment"
	case "readonly", "public":
		return "read,list"
	default:
		return "read,list"
	}
}

func rolePriority(roleName string) int {
	switch strings.ToLower(roleName) {
	case "superadmin":
		return 100
	case "admin":
		return 90
	case "user":
		return 50
	case "readonly":
		return 10
	case "public":
		return 5
	default:
		return 10
	}
}
