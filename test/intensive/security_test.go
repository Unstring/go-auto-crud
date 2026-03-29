// security_test.go — tests for authRequired mode, RBAC enforcement,
// error codes, edge cases, and activity log advanced queries.
package intensive

import (
	"database/sql"
	"fmt"
	"testing"
	"time"
)

// ── Error code validation ─────────────────────────────────────────────────────

func TestErrorCode_RouteNotFound(t *testing.T) {
	r := do(t, "GET", "/nonexistent/path", nil, "")
	assertStatus(t, r, 404)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1000 {
		t.Errorf("expected code 1000, got %v", body["code"])
	}
}

func TestErrorCode_TableNotFound(t *testing.T) {
	r := do(t, "GET", "/records/no_such_table", nil, "")
	assertStatus(t, r, 404)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1001 {
		t.Errorf("expected code 1001, got %v", body["code"])
	}
}

func TestErrorCode_RecordNotFound(t *testing.T) {
	r := do(t, "GET", "/records/departments/999999", nil, "")
	assertStatus(t, r, 404)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1003 {
		t.Errorf("expected code 1003, got %v", body["code"])
	}
}

func TestErrorCode_MethodNotAllowed(t *testing.T) {
	// PATCH on a specific record with an unsupported method via auth route
	r := do(t, "DELETE", "/auth/me", nil, "")
	assertStatus(t, r, 405)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1015 {
		t.Errorf("expected code 1015, got %v", body["code"])
	}
}

func TestErrorCode_UnreadableBody(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "POST", "/records/departments", "not-json", tok)
	assertStatus(t, r, 422)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1008 {
		t.Errorf("expected code 1008, got %v", body["code"])
	}
}

func TestErrorCode_AuthRequired(t *testing.T) {
	r := do(t, "GET", "/auth/me", nil, "")
	assertStatus(t, r, 401)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1011 {
		t.Errorf("expected code 1011, got %v", body["code"])
	}
}

func TestErrorCode_AuthFailed(t *testing.T) {
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "wrongpass",
	}, "")
	assertStatus(t, r, 403)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1012 {
		t.Errorf("expected code 1012, got %v", body["code"])
	}
}

func TestErrorCode_UserAlreadyExists(t *testing.T) {
	id := fmt.Sprintf("dup_sec_%d", time.Now().UnixNano())
	r1 := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": id, "password": "password123",
	}, "")
	r1.Body.Close()
	r2 := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": id, "password": "password456",
	}, "")
	assertStatus(t, r2, 409)
	var body map[string]interface{}
	decode(t, r2, &body)
	if body["code"].(float64) != 1020 {
		t.Errorf("expected code 1020, got %v", body["code"])
	}
}

func TestErrorCode_PasswordTooShort(t *testing.T) {
	r := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": "shortpw_user", "password": "abc",
	}, "")
	assertStatus(t, r, 422)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1021 {
		t.Errorf("expected code 1021, got %v", body["code"])
	}
}

// ── RBAC: role-based access control ──────────────────────────────────────────

// registerAndLogin creates a fresh user and returns their access token.
func registerAndLogin(t *testing.T, suffix string) string {
	t.Helper()
	id := fmt.Sprintf("rbac_%s_%d", suffix, time.Now().UnixNano())
	r1 := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": id, "password": "password123",
	}, "")
	if r1.StatusCode != 200 {
		t.Fatalf("register %s: got %d", id, r1.StatusCode)
	}
	r1.Body.Close()
	r2 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": id, "password": "password123",
	}, "")
	if r2.StatusCode != 200 {
		t.Fatalf("login %s: got %d", id, r2.StatusCode)
	}
	var body map[string]interface{}
	decode(t, r2, &body)
	tok, _ := body["access_token"].(string)
	return tok
}

func TestRBAC_RegularUserCanRead(t *testing.T) {
	tok := registerAndLogin(t, "reader")
	r := do(t, "GET", "/records/departments", nil, tok)
	assertStatus(t, r, 200)
	r.Body.Close()
}

func TestRBAC_RegularUserCanCreate(t *testing.T) {
	tok := registerAndLogin(t, "creator")
	r := do(t, "POST", "/records/departments", map[string]interface{}{
		"name": fmt.Sprintf("RBACDept_%d", time.Now().UnixNano()), "code": "RBC",
	}, tok)
	// user role has create permission — should succeed
	if r.StatusCode != 200 {
		t.Errorf("user create: expected 200, got %d", r.StatusCode)
	}
	var id interface{}
	decode(t, r, &id)
	// cleanup
	if id != nil {
		d := do(t, "DELETE", fmt.Sprintf("/records/departments/%v", id), nil, loginAdmin(t))
		d.Body.Close()
	}
}

func TestRBAC_AdminCanDoEverything(t *testing.T) {
	tok := loginAdmin(t)

	// Create
	r1 := do(t, "POST", "/records/departments", map[string]interface{}{
		"name": "AdminTestDept", "code": "ADM",
	}, tok)
	assertStatus(t, r1, 200)
	var id interface{}
	decode(t, r1, &id)
	idStr := fmt.Sprintf("%v", id)

	// Read
	r2 := do(t, "GET", "/records/departments/"+idStr, nil, tok)
	assertStatus(t, r2, 200)
	r2.Body.Close()

	// Update
	r3 := do(t, "PUT", "/records/departments/"+idStr, map[string]interface{}{"name": "AdminTestDeptUpdated"}, tok)
	assertStatus(t, r3, 200)
	r3.Body.Close()

	// Delete
	r4 := do(t, "DELETE", "/records/departments/"+idStr, nil, tok)
	assertStatus(t, r4, 200)
	r4.Body.Close()
}

func TestRBAC_ActivityLogForbiddenForRegularUser(t *testing.T) {
	tok := registerAndLogin(t, "nolog")
	r := do(t, "GET", "/activity-log", nil, tok)
	assertStatus(t, r, 403)
	r.Body.Close()
}

func TestRBAC_SyncForbiddenForRegularUser(t *testing.T) {
	tok := registerAndLogin(t, "nosync")
	r := do(t, "POST", "/auth/sync", nil, tok)
	assertStatus(t, r, 403)
	r.Body.Close()
}

// ── Activity log advanced queries ─────────────────────────────────────────────

func TestActivityLog_TimeRange(t *testing.T) {
	tok := loginAdmin(t)

	// Make some requests to generate entries
	for i := 0; i < 3; i++ {
		r := do(t, "GET", "/records/employees", nil, tok)
		r.Body.Close()
	}

	now := time.Now()
	from := now.Add(-5 * time.Minute).Format(time.RFC3339)
	to := now.Add(time.Minute).Format(time.RFC3339)

	r := do(t, "GET", fmt.Sprintf("/activity-log?from=%s&to=%s&limit=50", from, to), nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	count, _ := body["count"].(float64)
	if count == 0 {
		t.Error("expected entries in time range")
	}
}

func TestActivityLog_FilterByUserID(t *testing.T) {
	tok := loginAdmin(t)

	// Make a request as admin (user_id=1)
	r := do(t, "GET", "/records/projects", nil, tok)
	r.Body.Close()

	r2 := do(t, "GET", "/activity-log?user_id=1&limit=10", nil, tok)
	assertStatus(t, r2, 200)
	var body map[string]interface{}
	decode(t, r2, &body)
	recs, _ := body["records"].([]interface{})
	for _, rec := range recs {
		m := rec.(map[string]interface{})
		uid, _ := m["user_id"].(float64)
		if uid != 1 {
			t.Errorf("expected user_id=1, got %v", m["user_id"])
		}
	}
}

func TestActivityLog_LimitRespected(t *testing.T) {
	tok := loginAdmin(t)

	// Generate several entries
	for i := 0; i < 5; i++ {
		r := do(t, "GET", "/records/tasks", nil, tok)
		r.Body.Close()
	}

	r := do(t, "GET", "/activity-log?limit=3", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	recs, _ := body["records"].([]interface{})
	if len(recs) > 3 {
		t.Errorf("limit=3 but got %d records", len(recs))
	}
}

func TestActivityLog_OperationField(t *testing.T) {
	tok := loginAdmin(t)

	// Create a record so we get a "create" operation logged
	r1 := do(t, "POST", "/records/departments", map[string]interface{}{
		"name": fmt.Sprintf("LogOpDept_%d", time.Now().UnixNano()), "code": "LGO",
	}, tok)
	var id interface{}
	decode(t, r1, &id)
	if id != nil {
		d := do(t, "DELETE", fmt.Sprintf("/records/departments/%v", id), nil, tok)
		d.Body.Close()
	}

	// Query log for departments
	r2 := do(t, "GET", "/activity-log?table=departments&limit=20", nil, tok)
	assertStatus(t, r2, 200)
	var body map[string]interface{}
	decode(t, r2, &body)
	recs, _ := body["records"].([]interface{})

	ops := map[string]bool{}
	for _, rec := range recs {
		m := rec.(map[string]interface{})
		if op, ok := m["operation"].(string); ok {
			ops[op] = true
		}
	}
	if !ops["create"] {
		t.Error("expected 'create' operation in activity log")
	}
}

// ── Edge cases ────────────────────────────────────────────────────────────────

func TestEdge_BatchReadMultipleIDs(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/departments/1,2,3", nil, tok)
	assertStatus(t, r, 200)
	var body []interface{}
	decode(t, r, &body)
	if len(body) != 3 {
		t.Errorf("expected 3 records, got %d", len(body))
	}
}

func TestEdge_BatchReadMixedExistingMissing(t *testing.T) {
	tok := loginAdmin(t)
	// 1 exists, 999999 doesn't
	r := do(t, "GET", "/records/departments/1,999999", nil, tok)
	// Should return 207 or 200 with mixed results
	var body []interface{}
	decode(t, r, &body)
	if len(body) != 2 {
		t.Errorf("expected 2 results (one record, one error), got %d", len(body))
	}
}

func TestEdge_FilterWithMultipleConditions(t *testing.T) {
	tok := loginAdmin(t)
	// AND: salary > 70000 AND salary < 100000
	r := do(t, "GET", "/records/employees?filter=salary,gt,70000&filter=salary,lt,100000", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected employees in salary range 70k-100k")
	}
}

func TestEdge_FilterOR(t *testing.T) {
	tok := loginAdmin(t)
	// OR: status=active OR status=planning
	r := do(t, "GET", "/records/projects?filter1=status,eq,active&filter2=status,eq,planning", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected projects with status active or planning")
	}
}

func TestEdge_IncludeColumns(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?include=id,name,salary", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Fatal("no records")
	}
	rec := recs[0].(map[string]interface{})
	// Should only have id, name, salary
	if rec["email"] != nil {
		t.Error("email should be excluded")
	}
	if rec["id"] == nil {
		t.Error("id should be included")
	}
}

func TestEdge_ExcludeColumns(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?exclude=salary,hired_on", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Fatal("no records")
	}
	rec := recs[0].(map[string]interface{})
	if rec["salary"] != nil {
		t.Error("salary should be excluded")
	}
	if rec["name"] == nil {
		t.Error("name should be present")
	}
}

func TestEdge_OrderMultipleColumns(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?order=department_id,asc&order=salary,desc&size=5", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected records")
	}
}

func TestEdge_PaginationWithCount(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?order=id&page=1,3", nil, tok)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	recs := body["records"].([]interface{})
	if len(recs) != 3 {
		t.Errorf("expected 3 per page, got %d", len(recs))
	}
	total, _ := body["results"].(float64)
	if total < 8 {
		t.Errorf("expected total ≥8 employees, got %v", total)
	}
}

func TestEdge_SizeLimit(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?size=2", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) != 2 {
		t.Errorf("expected exactly 2, got %d", len(recs))
	}
}

func TestEdge_FilterIsNull(t *testing.T) {
	tok := loginAdmin(t)
	// tasks with no assigned_to (NULL)
	r := do(t, "GET", "/records/tasks?filter=assigned_to,is,", nil, tok)
	assertStatus(t, r, 200)
	r.Body.Close()
}

func TestEdge_FilterContains(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?filter=name,cs,Smith", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected employee with 'Smith' in name")
	}
}

func TestEdge_FilterStartsWith(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?filter=name,sw,Alice", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected employee starting with 'Alice'")
	}
}

func TestEdge_FilterBetween(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/employees?filter=salary,bt,80000,100000", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected employees with salary between 80k-100k")
	}
}

func TestEdge_FilterIn(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/projects?filter=status,in,active,planning", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	if len(recs) == 0 {
		t.Error("expected projects with status in (active, planning)")
	}
}

func TestEdge_FilterNotEqual(t *testing.T) {
	tok := loginAdmin(t)
	r := do(t, "GET", "/records/projects?filter=status,neq,completed", nil, tok)
	assertStatus(t, r, 200)
	recs := records(t, r)
	for _, rec := range recs {
		m := rec.(map[string]interface{})
		if m["status"] == "completed" {
			t.Error("completed project should be excluded by neq filter")
		}
	}
}

// ── Auth token edge cases ─────────────────────────────────────────────────────

func TestAuth_ExpiredTokenRejected(t *testing.T) {
	// A clearly malformed/expired JWT should return 401
	fakeToken := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsInN1YiI6ImFkbWluIiwiZXhwIjoxfQ.invalid"
	r := do(t, "GET", "/auth/me", nil, fakeToken)
	assertStatus(t, r, 401)
	r.Body.Close()
}

func TestAuth_RefreshTokenRotation(t *testing.T) {
	// Login, refresh, verify old refresh token is revoked
	r1 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	var login map[string]interface{}
	decode(t, r1, &login)
	oldRefresh, _ := login["refresh_token"].(string)

	// Use refresh token
	r2 := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": oldRefresh}, "")
	assertStatus(t, r2, 200)
	var refreshed map[string]interface{}
	decode(t, r2, &refreshed)
	newRefresh, _ := refreshed["refresh_token"].(string)

	if newRefresh == oldRefresh {
		t.Error("refresh token should be rotated")
	}

	// Old token should now be rejected
	r3 := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": oldRefresh}, "")
	assertStatus(t, r3, 403)
	r3.Body.Close()

	// New token should still work
	r4 := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": newRefresh}, "")
	assertStatus(t, r4, 200)
	r4.Body.Close()
}

func TestAuth_MultipleSessionsIndependent(t *testing.T) {
	// Two logins should produce independent sessions (different refresh tokens)
	r1 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	var s1 map[string]interface{}
	decode(t, r1, &s1)

	r2 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	var s2 map[string]interface{}
	decode(t, r2, &s2)

	refresh1, _ := s1["refresh_token"].(string)
	refresh2, _ := s2["refresh_token"].(string)
	tok1, _ := s1["access_token"].(string)
	tok2, _ := s2["access_token"].(string)

	// Refresh tokens must be unique (random)
	if refresh1 == refresh2 {
		t.Error("two logins should produce different refresh tokens")
	}

	// Both access tokens should work for /auth/me
	r3 := do(t, "GET", "/auth/me", nil, tok1)
	assertStatus(t, r3, 200)
	r3.Body.Close()

	r4 := do(t, "GET", "/auth/me", nil, tok2)
	assertStatus(t, r4, 200)
	r4.Body.Close()
}

// ── DB-level verification ─────────────────────────────────────────────────────

func TestDB_ActivityLogTableExists(t *testing.T) {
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
	var tables []string
	for rows.Next() {
		var name string
		rows.Scan(&name)
		tables = append(tables, name)
	}
	if len(tables) == 0 {
		t.Error("no activity_log_* tables found")
	}
	t.Logf("activity log tables: %v", tables)
}

func TestDB_AuthTokensStoredOnLogin(t *testing.T) {
	authDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/test_app_auth?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort)
	db, err := sql.Open("mysql", authDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Count tokens before
	var before int
	db.QueryRow("SELECT COUNT(*) FROM auth_tokens WHERE revoked=0").Scan(&before)

	// Login
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	r.Body.Close()

	// Count tokens after
	var after int
	db.QueryRow("SELECT COUNT(*) FROM auth_tokens WHERE revoked=0").Scan(&after)

	if after <= before {
		t.Error("expected a new token to be stored after login")
	}
}

func TestDB_TokenRevokedOnLogout(t *testing.T) {
	authDSN := fmt.Sprintf("%s:%s@tcp(%s:%d)/test_app_auth?charset=utf8mb4",
		dbUser, dbPass, dbHost, dbPort)
	db, err := sql.Open("mysql", authDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	// Login
	r1 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	var login map[string]interface{}
	decode(t, r1, &login)
	access, _ := login["access_token"].(string)
	refresh, _ := login["refresh_token"].(string)

	// Logout
	r2 := do(t, "POST", "/auth/logout", map[string]interface{}{"refresh_token": refresh}, access)
	assertStatus(t, r2, 200)
	r2.Body.Close()

	// Verify token is revoked in DB
	var revoked int
	db.QueryRow("SELECT COUNT(*) FROM auth_tokens WHERE revoked=1 AND user_id=1").Scan(&revoked)
	if revoked == 0 {
		t.Error("expected at least one revoked token after logout")
	}
}
