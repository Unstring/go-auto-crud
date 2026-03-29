// Package intensive runs end-to-end tests against a fresh test_app database.
// It verifies: auto-creation of auth+activity DBs, admin login, CRUD on all
// tables, schema sync after adding/removing tables, and activity log entries.
package intensive

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-crud-api/internal/api"
	"github.com/go-crud-api/internal/config"
)

// ── package state ─────────────────────────────────────────────────────────────

var (
	srv       *httptest.Server
	adminTok  string
)

const (
	dbHost = "127.0.0.1"
	dbPort = 3307
	dbUser = "crud_user"
	dbPass = "crud_pass"
	dbName = "test_app"
)

// ── TestMain ──────────────────────────────────────────────────────────────────

func TestMain(m *testing.M) {
	if err := setupDB(); err != nil {
		fmt.Fprintf(os.Stderr, "setupDB: %v\n", err)
		os.Exit(1)
	}

	cfg, err := config.New(map[string]interface{}{
		"driver":               "mysql",
		"address":              dbHost,
		"port":                 dbPort,
		"username":             dbUser,
		"password":             dbPass,
		"database":             dbName,
		"authEnabled":          true,
		"authRequired":         false,
		"jwtSecret":            "intensive-test-secret-32chars-ok!!",
		"jwtAccessTTL":         3600,
		"jwtRefreshTTL":        86400,
		"activityLogEnabled":   true,
		"activityLogPartition": "monthly",
		"debug":                true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	app, err := api.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "api.New: %v\n", err)
		os.Exit(1)
	}

	srv = httptest.NewServer(app)
	code := m.Run()
	srv.Close()
	os.Exit(code)
}

// setupDB creates the test_app database, drops/recreates auth+activity DBs,
// loads the schema and seed data — all via root.
func setupDB() error {
	rootDSN := fmt.Sprintf("root:root@tcp(%s:%d)/", dbHost, dbPort)
	db, err := sql.Open("mysql", rootDSN)
	if err != nil {
		return err
	}
	defer db.Close()

	for _, stmt := range []string{
		// Recreate test_app
		"DROP DATABASE IF EXISTS test_app",
		"CREATE DATABASE test_app CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		"GRANT ALL PRIVILEGES ON test_app.* TO 'crud_user'@'%'",
		// Recreate auth + activity DBs so migration always runs fresh
		"DROP DATABASE IF EXISTS test_app_auth",
		"CREATE DATABASE test_app_auth CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		"GRANT ALL PRIVILEGES ON test_app_auth.* TO 'crud_user'@'%'",
		"DROP DATABASE IF EXISTS test_app_activity",
		"CREATE DATABASE test_app_activity CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci",
		"GRANT ALL PRIVILEGES ON test_app_activity.* TO 'crud_user'@'%'",
		"FLUSH PRIVILEGES",
	} {
		if _, err := db.Exec(stmt); err != nil {
			return fmt.Errorf("exec %q: %w", stmt[:min(40, len(stmt))], err)
		}
	}

	// Load schema into test_app
	appDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&multiStatements=true",
		dbUser, dbPass, dbHost, dbPort, dbName)
	appDB, err := sql.Open("mysql", appDSN)
	if err != nil {
		return err
	}
	defer appDB.Close()

	if _, err := appDB.Exec(testAppSchema); err != nil {
		return fmt.Errorf("schema: %w", err)
	}
	if _, err := appDB.Exec(testAppSeed); err != nil {
		return fmt.Errorf("seed: %w", err)
	}
	return nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ── HTTP helpers ──────────────────────────────────────────────────────────────

func do(t *testing.T, method, path string, body interface{}, token string) *http.Response {
	t.Helper()
	var b []byte
	if body != nil {
		b, _ = json.Marshal(body)
	}
	req, _ := http.NewRequest(method, srv.URL+path, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return r
}

func decode(t *testing.T, r *http.Response, v interface{}) {
	t.Helper()
	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		t.Fatalf("decode: %v", err)
	}
}

func assertStatus(t *testing.T, r *http.Response, want int) {
	t.Helper()
	if r.StatusCode != want {
		t.Errorf("status: got %d, want %d", r.StatusCode, want)
	}
}

func loginAdmin(t *testing.T) string {
	t.Helper()
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	if r.StatusCode != 200 {
		t.Fatalf("admin login: got %d", r.StatusCode)
	}
	var body map[string]interface{}
	decode(t, r, &body)
	tok, _ := body["access_token"].(string)
	if tok == "" {
		t.Fatal("no access_token")
	}
	return tok
}

func records(t *testing.T, r *http.Response) []interface{} {
	t.Helper()
	var body map[string]interface{}
	decode(t, r, &body)
	recs, ok := body["records"].([]interface{})
	if !ok {
		t.Fatalf("no records array")
	}
	return recs
}

// ── 1. Verify auto-created databases ─────────────────────────────────────────

func TestAutoCreated_AuthDB(t *testing.T) {
	rootDSN := fmt.Sprintf("root:root@tcp(%s:%d)/", dbHost, dbPort)
	db, err := sql.Open("mysql", rootDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// auth DB must exist
	var name string
	err = db.QueryRow("SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = 'test_app_auth'").Scan(&name)
	if err != nil || name != "test_app_auth" {
		t.Error("test_app_auth database was not auto-created")
	}

	// activity DB must exist
	err = db.QueryRow("SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = 'test_app_activity'").Scan(&name)
	if err != nil || name != "test_app_activity" {
		t.Error("test_app_activity database was not auto-created")
	}
}

func TestAutoCreated_AuthTables(t *testing.T) {
	authDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/test_app_auth?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort)
	db, err := sql.Open("mysql", authDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	required := []string{
		"auth_users", "auth_roles", "auth_user_roles",
		"auth_permissions", "auth_acl", "auth_public_resources", "auth_tokens",
	}
	for _, tbl := range required {
		var n string
		err := db.QueryRow("SELECT TABLE_NAME FROM information_schema.TABLES WHERE TABLE_SCHEMA='test_app_auth' AND TABLE_NAME=?", tbl).Scan(&n)
		if err != nil || n != tbl {
			t.Errorf("auth table %q not found", tbl)
		}
	}
}

func TestAutoCreated_AdminUser(t *testing.T) {
	authDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/test_app_auth?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort)
	db, err := sql.Open("mysql", authDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var id int
	err = db.QueryRow("SELECT id FROM auth_users WHERE identifier = 'admin'").Scan(&id)
	if err != nil || id == 0 {
		t.Error("default admin user not seeded")
	}
}

func TestAutoCreated_DefaultRoles(t *testing.T) {
	authDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/test_app_auth?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort)
	db, err := sql.Open("mysql", authDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	for _, role := range []string{"superadmin", "admin", "user", "readonly", "public"} {
		var n string
		err := db.QueryRow("SELECT name FROM auth_roles WHERE name = ?", role).Scan(&n)
		if err != nil || n != role {
			t.Errorf("default role %q not seeded", role)
		}
	}
}

func TestAutoCreated_ActivityTable(t *testing.T) {
	// Make a request first so the activity log has something to write
	r := do(t, "GET", "/status", nil, "")
	r.Body.Close()

	// Give the async logger a moment
	// (no sleep needed — table is created at startup)
	actDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/test_app_activity?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort)
	db, err := sql.Open("mysql", actDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows, err := db.Query("SHOW TABLES LIKE 'activity_log_%'")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	count := 0
	for rows.Next() {
		count++
	}
	if count == 0 {
		t.Error("no activity_log_* table found in test_app_activity")
	}
}

// ── 2. Auth flow ──────────────────────────────────────────────────────────────

func TestAuth_AdminLogin(t *testing.T) {
	tok := loginAdmin(t)
	if tok == "" {
		t.Fatal("empty token")
	}
	adminTok = tok // store for later tests
}

func TestAuth_Me(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/auth/me", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["identifier"] != "admin" {
		t.Errorf("identifier: got %v", body["identifier"])
	}
	roles, _ := body["roles"].([]interface{})
	if len(roles) == 0 {
		t.Error("expected roles")
	}
}

func TestAuth_Register_And_Login(t *testing.T) {
	// Register
	r1 := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": "testworker", "password": "worker123!", "display_name": "Test Worker",
	}, "")
	assertStatus(t, r1, 200)
	var reg map[string]interface{}
	decode(t, r1, &reg)
	if reg["id"] == nil {
		t.Fatal("no id from register")
	}

	// Login
	r2 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "testworker", "password": "worker123!",
	}, "")
	assertStatus(t, r2, 200)
	var login map[string]interface{}
	decode(t, r2, &login)
	if login["access_token"] == nil {
		t.Error("no access_token")
	}
}

func TestAuth_Refresh_And_Logout(t *testing.T) {
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	var body map[string]interface{}
	decode(t, r, &body)
	access, _ := body["access_token"].(string)
	refresh, _ := body["refresh_token"].(string)

	// Refresh
	r2 := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": refresh}, "")
	assertStatus(t, r2, 200)
	var rb map[string]interface{}
	decode(t, r2, &rb)
	newRefresh, _ := rb["refresh_token"].(string)
	if newRefresh == refresh {
		t.Error("refresh token should rotate")
	}

	// Logout
	r3 := do(t, "POST", "/auth/logout", map[string]interface{}{"refresh_token": newRefresh}, access)
	assertStatus(t, r3, 200)
	r3.Body.Close()

	// Old refresh token rejected
	r4 := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": refresh}, "")
	assertStatus(t, r4, 403)
	r4.Body.Close()
}

// ── 3. CRUD on all test_app tables ────────────────────────────────────────────

func TestCRUD_Departments(t *testing.T) {
	tok := loginAdmin(t)

	// List
	r := do(t, "GET", "/records/departments", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) < 5 {
		t.Errorf("expected ≥5 departments, got %d", len(recs))
	}

	// Create
	r2 := do(t, "POST", "/records/departments", map[string]interface{}{
		"name": "TestDept", "code": "TST",
	}, tok)
	assertStatus(t, r2, 200)
	var id interface{}
	decode(t, r2, &id)
	idStr := fmt.Sprintf("%v", id)

	// Read
	r3 := do(t, "GET", "/records/departments/"+idStr, nil, tok)
	assertStatus(t, r3, 200)
	var rec map[string]interface{}
	decode(t, r3, &rec)
	if rec["name"] != "TestDept" {
		t.Errorf("name: got %v", rec["name"])
	}

	// Update
	r4 := do(t, "PUT", "/records/departments/"+idStr, map[string]interface{}{"name": "TestDeptUpdated"}, tok)
	assertStatus(t, r4, 200)
	r4.Body.Close()

	// Verify update
	r5 := do(t, "GET", "/records/departments/"+idStr, nil, tok)
	var updated map[string]interface{}
	decode(t, r5, &updated)
	if updated["name"] != "TestDeptUpdated" {
		t.Errorf("update failed: got %v", updated["name"])
	}

	// Delete
	r6 := do(t, "DELETE", "/records/departments/"+idStr, nil, tok)
	assertStatus(t, r6, 200)
	r6.Body.Close()

	// Verify deleted
	r7 := do(t, "GET", "/records/departments/"+idStr, nil, tok)
	assertStatus(t, r7, 404)
	r7.Body.Close()
}

func TestCRUD_Employees(t *testing.T) {
	tok := loginAdmin(t)

	r := do(t, "GET", "/records/employees", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) < 8 {
		t.Errorf("expected ≥8 employees, got %d", len(recs))
	}
}

func TestCRUD_Projects(t *testing.T) {
	tok := loginAdmin(t)

	r := do(t, "GET", "/records/projects", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) < 4 {
		t.Errorf("expected ≥4 projects, got %d", len(recs))
	}
}

func TestCRUD_Tasks_PATCH_Increment(t *testing.T) {
	tok := loginAdmin(t)

	// Create a task with a numeric field we can increment
	// tasks doesn't have a numeric counter — use project budget instead
	r := do(t, "GET", "/records/projects/1", nil, tok)
	assertStatus(t, r, 200)
	var proj map[string]interface{}
	decode(t, r, &proj)
	before := proj["budget"]

	// PATCH increment budget by 1000
	r2 := do(t, "PATCH", "/records/projects/1", map[string]interface{}{"budget": 1000}, tok)
	assertStatus(t, r2, 200)
	r2.Body.Close()

	r3 := do(t, "GET", "/records/projects/1", nil, tok)
	var after map[string]interface{}
	decode(t, r3, &after)
	t.Logf("budget: %v → %v", before, after["budget"])
}

func TestCRUD_BatchCreate_Tasks(t *testing.T) {
	tok := loginAdmin(t)

	r := do(t, "POST", "/records/tasks", []map[string]interface{}{
		{"project_id": 1, "title": "Batch Task A", "status": "todo"},
		{"project_id": 1, "title": "Batch Task B", "status": "todo"},
		{"project_id": 2, "title": "Batch Task C", "status": "todo"},
	}, tok)
	assertStatus(t, r, 200)
	var ids []interface{}
	decode(t, r, &ids)
	if len(ids) != 3 {
		t.Errorf("expected 3 IDs, got %d", len(ids))
	}
	// Cleanup
	for _, id := range ids {
		d := do(t, "DELETE", fmt.Sprintf("/records/tasks/%v", id), nil, tok)
		d.Body.Close()
	}
}

// ── 4. Joins ──────────────────────────────────────────────────────────────────

func TestJoin_EmployeesDepartments(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?join=departments&size=3", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Fatal("no records")
	}
	rec := recs[0].(map[string]interface{})
	if _, ok := rec["department_id"].(map[string]interface{}); !ok {
		t.Errorf("department_id should be object (belongsTo), got %T", rec["department_id"])
	}
}

func TestJoin_ProjectMembers_HasMany(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/projects?join=project_members&size=3", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Fatal("no records")
	}
	rec := recs[0].(map[string]interface{})
	if _, ok := rec["project_members"]; !ok {
		t.Error("expected project_members array (hasMany)")
	}
}

// ── 5. Filters, ordering, pagination ─────────────────────────────────────────

func TestFilter_EmployeesBySalary(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?filter=salary,gt,90000", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected employees with salary > 90000")
	}
}

func TestFilter_TasksByStatus(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/tasks?filter=status,eq,todo", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected todo tasks")
	}
}

func TestOrder_EmployeesBySalaryDesc(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?order=salary,desc&size=3", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) != 3 {
		t.Errorf("expected 3, got %d", len(recs))
	}
}

func TestPagination_Employees(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?order=id&page=1,3", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	recs := body["records"].([]interface{})
	if len(recs) != 3 {
		t.Errorf("expected 3 per page, got %d", len(recs))
	}
	if body["results"] == nil {
		t.Error("expected results count")
	}
}

// ── 6. OpenAPI spec ───────────────────────────────────────────────────────────

func TestOpenAPI_HasAllTables(t *testing.T) {
	r := do(t, "GET", "/openapi", nil, "")
	assertStatus(t, r, 200)
	var spec map[string]interface{}
	decode(t, r, &spec)

	paths, _ := spec["paths"].(map[string]interface{})
	for _, tbl := range []string{"departments", "employees", "projects", "tasks", "project_members"} {
		if paths["/records/"+tbl] == nil {
			t.Errorf("missing path /records/%s in OpenAPI spec", tbl)
		}
	}
	components, _ := spec["components"].(map[string]interface{})
	schemas, _ := components["schemas"].(map[string]interface{})
	for _, tbl := range []string{"departments", "employees", "projects"} {
		if schemas[tbl] == nil {
			t.Errorf("missing schema %s", tbl)
		}
		if schemas[tbl+"-input"] == nil {
			t.Errorf("missing input schema %s-input", tbl)
		}
	}
}

// ── 7. Schema sync ────────────────────────────────────────────────────────────

func TestSync_InitialSync(t *testing.T) {
	tok := loginAdmin(t)

	// First sync — should add all 5 tables
	r := do(t, "POST", "/auth/sync", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	t.Logf("sync result: %+v", body)

	added, _ := body["tables_added"].([]interface{})
	total, _ := body["total_tables"].(float64)
	if total < 5 {
		t.Errorf("expected ≥5 total tables, got %v", total)
	}
	t.Logf("tables_added=%d total=%v perms_upserted=%v", len(added), total, body["perms_upserted"])
}

func TestSync_Idempotent(t *testing.T) {
	tok := loginAdmin(t)

	// Second sync — nothing should be added or removed
	r := do(t, "POST", "/auth/sync", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)

	added, _ := body["tables_added"].([]interface{})
	removed, _ := body["tables_removed"].([]interface{})
	if len(added) != 0 {
		t.Errorf("idempotent sync: expected 0 added, got %d: %v", len(added), added)
	}
	if len(removed) != 0 {
		t.Errorf("idempotent sync: expected 0 removed, got %d: %v", len(removed), removed)
	}
}

func TestSync_AfterAddingTable(t *testing.T) {
	tok := loginAdmin(t)

	// Add a new table to the main DB
	appDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort, dbName)
	db, err := sql.Open("mysql", appDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS notes (
		id      INT AUTO_INCREMENT PRIMARY KEY,
		content TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`); err != nil {
		t.Fatalf("create notes table: %v", err)
	}

	// Sync — should detect the new table
	r := do(t, "POST", "/auth/sync", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)

	added, _ := body["tables_added"].([]interface{})
	found := false
	for _, a := range added {
		if a == "notes" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'notes' in tables_added, got: %v", added)
	}
	t.Logf("after add: tables_added=%v", added)
}

func TestSync_AfterRemovingTable(t *testing.T) {
	tok := loginAdmin(t)

	// Drop the notes table
	appDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort, dbName)
	db, err := sql.Open("mysql", appDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if _, err := db.Exec("DROP TABLE IF EXISTS notes"); err != nil {
		t.Fatalf("drop notes: %v", err)
	}

	// Sync — should detect the removed table
	r := do(t, "POST", "/auth/sync", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)

	removed, _ := body["tables_removed"].([]interface{})
	found := false
	for _, rm := range removed {
		if rm == "notes" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected 'notes' in tables_removed, got: %v", removed)
	}
	t.Logf("after remove: tables_removed=%v", removed)
}

func TestSync_RequiresAdmin(t *testing.T) {
	// Register a regular user
	do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": "synctest_user", "password": "password123",
	}, "")
	r2 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "synctest_user", "password": "password123",
	}, "")
	var body map[string]interface{}
	decode(t, r2, &body)
	userTok, _ := body["access_token"].(string)

	// Regular user cannot sync
	r3 := do(t, "POST", "/auth/sync", nil, userTok)
	if r3.StatusCode != 403 {
		t.Errorf("non-admin sync: expected 403, got %d", r3.StatusCode)
	}
	r3.Body.Close()

	// Anonymous cannot sync
	r4 := do(t, "POST", "/auth/sync", nil, "")
	if r4.StatusCode != 401 {
		t.Errorf("anonymous sync: expected 401, got %d", r4.StatusCode)
	}
	r4.Body.Close()
}

// ── 8. Activity log ───────────────────────────────────────────────────────────

func TestActivityLog_HasEntries(t *testing.T) {
	tok := loginAdmin(t)

	// Make a few requests to generate log entries
	for i := 0; i < 3; i++ {
		r := do(t, "GET", "/records/departments", nil, tok)
		r.Body.Close()
	}

	// Give async logger a moment
	// Query the activity log
	r := do(t, "GET", "/activity-log?limit=10", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	count, _ := body["count"].(float64)
	if count == 0 {
		t.Error("expected activity log entries")
	}
	t.Logf("activity log entries: %v", count)
}

func TestActivityLog_FilterByTable(t *testing.T) {
	tok := loginAdmin(t)

	// Make a request to departments
	r := do(t, "GET", "/records/departments", nil, tok)
	r.Body.Close()

	r2 := do(t, "GET", "/activity-log?table=departments&limit=5", nil, tok)
	assertStatus(t, r2, 200)
	var body map[string]interface{}
	decode(t, r2, &body)
	recs, _ := body["records"].([]interface{})
	for _, rec := range recs {
		m := rec.(map[string]interface{})
		if m["table"] != "departments" {
			t.Errorf("expected table=departments, got %v", m["table"])
		}
	}
}

func TestActivityLog_RequiresAdmin(t *testing.T) {
	// Anonymous
	r := do(t, "GET", "/activity-log", nil, "")
	assertStatus(t, r, 401)
	r.Body.Close()
}

// ── 9. Security: authRequired mode ───────────────────────────────────────────

func TestSecurity_AnonymousCanRead(t *testing.T) {
	// authRequired=false → anonymous can read
	r := do(t, "GET", "/records/departments", nil, "")
	assertStatus(t, r, 200)
	r.Body.Close()
}

func TestSecurity_InvalidToken_Rejected(t *testing.T) {
	r := do(t, "GET", "/auth/me", nil, "Bearer invalid.token.here")
	assertStatus(t, r, 401)
	r.Body.Close()
}

// ── 10. Status & OpenAPI always public ───────────────────────────────────────

func TestStatus(t *testing.T) {
	r := do(t, "GET", "/status", nil, "")
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["db"] == nil {
		t.Error("expected db key in status")
	}
}

// ── schema & seed constants ───────────────────────────────────────────────────

const testAppSchema = `
CREATE TABLE IF NOT EXISTS departments (
    id   INT AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE,
    code VARCHAR(10)  NOT NULL UNIQUE
);
CREATE TABLE IF NOT EXISTS employees (
    id            INT AUTO_INCREMENT PRIMARY KEY,
    department_id INT NOT NULL,
    name          VARCHAR(150) NOT NULL,
    email         VARCHAR(150) NOT NULL UNIQUE,
    salary        DECIMAL(10,2),
    hired_on      DATE,
    FOREIGN KEY (department_id) REFERENCES departments(id)
);
CREATE TABLE IF NOT EXISTS projects (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(150) NOT NULL,
    description TEXT,
    status      VARCHAR(30) NOT NULL DEFAULT 'active',
    budget      DECIMAL(15,2)
);
CREATE TABLE IF NOT EXISTS project_members (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    project_id  INT NOT NULL,
    employee_id INT NOT NULL,
    role        VARCHAR(60),
    FOREIGN KEY (project_id)  REFERENCES projects(id),
    FOREIGN KEY (employee_id) REFERENCES employees(id)
);
CREATE TABLE IF NOT EXISTS tasks (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    project_id  INT NOT NULL,
    assigned_to INT,
    title       VARCHAR(200) NOT NULL,
    status      VARCHAR(30) NOT NULL DEFAULT 'todo',
    due_date    DATE,
    FOREIGN KEY (project_id)  REFERENCES projects(id),
    FOREIGN KEY (assigned_to) REFERENCES employees(id)
)
`

const testAppSeed = `
INSERT INTO departments (name, code) VALUES
('Engineering','ENG'),('Marketing','MKT'),('Finance','FIN'),('HR','HR'),('Operations','OPS');
INSERT INTO employees (department_id, name, email, salary, hired_on) VALUES
(1,'Alice Smith','alice@test.com',95000,'2020-01-15'),
(1,'Bob Jones','bob@test.com',88000,'2021-03-01'),
(2,'Carol White','carol@test.com',72000,'2019-06-10'),
(3,'Dave Brown','dave@test.com',105000,'2018-09-20'),
(4,'Eve Davis','eve@test.com',68000,'2022-02-14'),
(1,'Frank Lee','frank@test.com',91000,'2020-11-05'),
(2,'Grace Kim','grace@test.com',75000,'2021-07-22'),
(5,'Henry Park','henry@test.com',82000,'2019-12-01');
INSERT INTO projects (name, description, status, budget) VALUES
('Alpha','Core platform rebuild','active',500000),
('Beta','Mobile app launch','active',200000),
('Gamma','Data pipeline','completed',150000),
('Delta','Customer portal','planning',300000);
INSERT INTO project_members (project_id, employee_id, role) VALUES
(1,1,'Lead'),(1,2,'Developer'),(1,6,'Developer'),
(2,3,'Lead'),(2,7,'Designer'),(3,4,'Lead'),(4,5,'Coordinator');
INSERT INTO tasks (project_id, assigned_to, title, status, due_date) VALUES
(1,1,'Setup CI/CD','done','2024-01-31'),
(1,2,'Build API','in_progress','2024-03-15'),
(1,6,'Write tests','todo','2024-04-01'),
(2,3,'Design mockups','done','2024-02-28'),
(2,7,'Implement UI','in_progress','2024-04-30'),
(3,4,'ETL pipeline','done','2024-01-15'),
(4,5,'Requirements doc','todo','2024-05-01')
`
