// Package authtest runs auth integration tests in isolation.
// It has its own TestMain so the auth DB is always freshly migrated.
package authtest

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/go-crud-api/internal/api"
	"github.com/go-crud-api/internal/config"
)

// ── package-level state ───────────────────────────────────────────────────────

var srv *httptest.Server

func TestMain(m *testing.M) {
	// Wipe and recreate the auth database so every test run starts clean
	if err := resetAuthDB(); err != nil {
		fmt.Fprintf(os.Stderr, "reset auth db: %v\n", err)
		os.Exit(1)
	}

	cfg, err := config.New(map[string]interface{}{
		"driver":        env("TEST_DB_DRIVER", "mysql"),
		"address":       env("TEST_DB_HOST", "127.0.0.1"),
		"port":          envInt("TEST_DB_PORT", 3307),
		"username":      env("TEST_DB_USER", "crud_user"),
		"password":      env("TEST_DB_PASS", "crud_pass"),
		"database":      env("TEST_DB_NAME", "crud_api"),
		"authEnabled":   true,
		"authRequired":  false,
		"jwtSecret":     "test-secret-at-least-32-chars-long!!",
		"jwtAccessTTL":  3600,
		"jwtRefreshTTL": 86400,
		"debug":         true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	app, err := api.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "api: %v\n", err)
		os.Exit(1)
	}

	srv = httptest.NewServer(app)
	code := m.Run()
	srv.Close()
	os.Exit(code)
}

// resetAuthDB drops and recreates the auth database using root credentials,
// so the migration always runs fresh with the correct seed data.
func resetAuthDB() error {
	rootDSN := fmt.Sprintf("root:root@tcp(%s:%d)/",
		env("TEST_DB_HOST", "127.0.0.1"),
		envInt("TEST_DB_PORT", 3307),
	)
	db, err := sql.Open("mysql", rootDSN)
	if err != nil {
		return err
	}
	defer db.Close()

	authDB := env("TEST_DB_NAME", "crud_api") + "_auth"
	if _, err := db.Exec("DROP DATABASE IF EXISTS `" + authDB + "`"); err != nil {
		return fmt.Errorf("drop: %w", err)
	}
	if _, err := db.Exec("CREATE DATABASE `" + authDB + "` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		return fmt.Errorf("create: %w", err)
	}
	user := env("TEST_DB_USER", "crud_user")
	if _, err := db.Exec(fmt.Sprintf("GRANT ALL PRIVILEGES ON `%s`.* TO '%s'@'%%'", authDB, user)); err != nil {
		return fmt.Errorf("grant: %w", err)
	}
	if _, err := db.Exec("FLUSH PRIVILEGES"); err != nil {
		return fmt.Errorf("flush: %w", err)
	}
	return nil
}

// ── helpers ───────────────────────────────────────────────────────────────────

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

// loginAs logs in and returns the access token.
func loginAs(t *testing.T, id, pw string) string {
	t.Helper()
	r := do(t, "POST", "/auth/login", map[string]interface{}{"identifier": id, "password": pw}, "")
	if r.StatusCode != 200 {
		t.Fatalf("login %s: got %d", id, r.StatusCode)
	}
	var body map[string]interface{}
	decode(t, r, &body)
	tok, _ := body["access_token"].(string)
	if tok == "" {
		t.Fatalf("login %s: no access_token", id)
	}
	return tok
}

// loginFull returns both tokens.
func loginFull(t *testing.T, id, pw string) (access, refresh string) {
	t.Helper()
	r := do(t, "POST", "/auth/login", map[string]interface{}{"identifier": id, "password": pw}, "")
	if r.StatusCode != 200 {
		t.Fatalf("login %s: got %d", id, r.StatusCode)
	}
	var body map[string]interface{}
	decode(t, r, &body)
	access, _ = body["access_token"].(string)
	refresh, _ = body["refresh_token"].(string)
	return
}

var (
	idMu  sync.Mutex
	idCtr int
)

func uid() int {
	idMu.Lock()
	defer idMu.Unlock()
	idCtr++
	return idCtr
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		n := def
		fmt.Sscanf(v, "%d", &n)
		return n
	}
	return def
}

// ── Register ──────────────────────────────────────────────────────────────────

func TestRegister_OK(t *testing.T) {
	r := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier":   fmt.Sprintf("user_%d", uid()),
		"password":     "password123",
		"display_name": "Test User",
	}, "")
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["id"] == nil {
		t.Error("expected id in response")
	}
}

func TestRegister_ShortPassword(t *testing.T) {
	r := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": fmt.Sprintf("user_%d", uid()),
		"password":   "abc",
	}, "")
	assertStatus(t, r, 422)
	r.Body.Close()
}

func TestRegister_Duplicate(t *testing.T) {
	id := fmt.Sprintf("dup_%d", uid())
	r1 := do(t, "POST", "/auth/register", map[string]interface{}{"identifier": id, "password": "password123"}, "")
	r1.Body.Close()
	r2 := do(t, "POST", "/auth/register", map[string]interface{}{"identifier": id, "password": "password456"}, "")
	assertStatus(t, r2, 409)
	r2.Body.Close()
}

func TestRegister_MissingPassword(t *testing.T) {
	r := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": fmt.Sprintf("user_%d", uid()),
	}, "")
	if r.StatusCode == 200 {
		t.Error("register without password should fail")
	}
	r.Body.Close()
}

func TestRegister_WrongMethod(t *testing.T) {
	r := do(t, "GET", "/auth/register", nil, "")
	assertStatus(t, r, 405)
	r.Body.Close()
}

// ── Login ─────────────────────────────────────────────────────────────────────

func TestLogin_Admin(t *testing.T) {
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin",
		"password":   "changeme",
	}, "")
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["access_token"] == nil {
		t.Error("expected access_token")
	}
	if body["refresh_token"] == nil {
		t.Error("expected refresh_token")
	}
	if body["token_type"] != "Bearer" {
		t.Errorf("token_type: got %v, want Bearer", body["token_type"])
	}
	if body["expires_in"] == nil {
		t.Error("expected expires_in")
	}
}

func TestLogin_WrongPassword(t *testing.T) {
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "wrongpassword",
	}, "")
	assertStatus(t, r, 403)
	r.Body.Close()
}

func TestLogin_UnknownUser(t *testing.T) {
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "nobody_xyz_99999", "password": "password123",
	}, "")
	assertStatus(t, r, 403)
	r.Body.Close()
}

func TestLogin_MissingPassword(t *testing.T) {
	r := do(t, "POST", "/auth/login", map[string]interface{}{"identifier": "admin"}, "")
	if r.StatusCode == 200 {
		t.Error("login without password should fail")
	}
	r.Body.Close()
}

func TestLogin_WrongMethod(t *testing.T) {
	r := do(t, "GET", "/auth/login", nil, "")
	assertStatus(t, r, 405)
	r.Body.Close()
}

// ── Me ────────────────────────────────────────────────────────────────────────

func TestMe_Authenticated(t *testing.T) {
	token := loginAs(t, "admin", "changeme")
	r := do(t, "GET", "/auth/me", nil, token)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["identifier"] != "admin" {
		t.Errorf("identifier: got %v, want admin", body["identifier"])
	}
	roles, ok := body["roles"].([]interface{})
	if !ok || len(roles) == 0 {
		t.Error("expected non-empty roles")
	}
}

func TestMe_Unauthenticated(t *testing.T) {
	r := do(t, "GET", "/auth/me", nil, "")
	assertStatus(t, r, 401)
	r.Body.Close()
}

func TestMe_InvalidToken(t *testing.T) {
	r := do(t, "GET", "/auth/me", nil, "not.a.valid.jwt")
	assertStatus(t, r, 401)
	r.Body.Close()
}

func TestMe_WrongMethod(t *testing.T) {
	r := do(t, "POST", "/auth/me", nil, "")
	assertStatus(t, r, 405)
	r.Body.Close()
}

// ── Refresh ───────────────────────────────────────────────────────────────────

func TestRefresh_Valid(t *testing.T) {
	_, refresh := loginFull(t, "admin", "changeme")
	if refresh == "" {
		t.Fatal("no refresh token from login")
	}
	r := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": refresh}, "")
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["access_token"] == nil {
		t.Error("expected new access_token")
	}
	newRefresh, _ := body["refresh_token"].(string)
	if newRefresh == refresh {
		t.Error("refresh token should be rotated")
	}
}

func TestRefresh_InvalidToken(t *testing.T) {
	r := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": "invalid-xyz"}, "")
	assertStatus(t, r, 403)
	r.Body.Close()
}

func TestRefresh_MissingBody(t *testing.T) {
	r := do(t, "POST", "/auth/refresh", nil, "")
	if r.StatusCode == 200 {
		t.Error("refresh with no body should fail")
	}
	r.Body.Close()
}

// ── Logout ────────────────────────────────────────────────────────────────────

func TestLogout(t *testing.T) {
	access, refresh := loginFull(t, "admin", "changeme")

	r := do(t, "POST", "/auth/logout", map[string]interface{}{"refresh_token": refresh}, access)
	assertStatus(t, r, 200)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["message"] != "logged out" {
		t.Errorf("message: got %v", body["message"])
	}

	// Revoked refresh token must be rejected
	r2 := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": refresh}, "")
	assertStatus(t, r2, 403)
	r2.Body.Close()
}

// ── Full register → login → me → refresh → logout ────────────────────────────

func TestFullFlow(t *testing.T) {
	id := fmt.Sprintf("flow_%d", uid())
	pw := "securepassword123"

	// Register
	r1 := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": id, "password": pw, "display_name": "Flow User",
	}, "")
	assertStatus(t, r1, 200)
	var reg map[string]interface{}
	decode(t, r1, &reg)
	if reg["id"] == nil {
		t.Fatal("no id from register")
	}

	// Login
	access, refresh := loginFull(t, id, pw)
	if access == "" || refresh == "" {
		t.Fatal("missing tokens from login")
	}

	// Me
	r3 := do(t, "GET", "/auth/me", nil, access)
	assertStatus(t, r3, 200)
	var me map[string]interface{}
	decode(t, r3, &me)
	if me["identifier"] != id {
		t.Errorf("me identifier: got %v, want %s", me["identifier"], id)
	}

	// Refresh
	r4 := do(t, "POST", "/auth/refresh", map[string]interface{}{"refresh_token": refresh}, "")
	assertStatus(t, r4, 200)
	var rb map[string]interface{}
	decode(t, r4, &rb)
	newAccess, _ := rb["access_token"].(string)
	if newAccess == "" {
		t.Fatal("no new access token from refresh")
	}

	// Me with new token
	r5 := do(t, "GET", "/auth/me", nil, newAccess)
	assertStatus(t, r5, 200)
	r5.Body.Close()

	// Logout
	r6 := do(t, "POST", "/auth/logout", map[string]interface{}{"refresh_token": rb["refresh_token"]}, newAccess)
	assertStatus(t, r6, 200)
	r6.Body.Close()
}

// ── Records accessible without auth (authRequired=false) ─────────────────────

func TestRecords_AnonymousRead(t *testing.T) {
	r := do(t, "GET", "/records/countries", nil, "")
	assertStatus(t, r, 200)
	r.Body.Close()
}

func TestRecords_AuthenticatedRead(t *testing.T) {
	token := loginAs(t, "admin", "changeme")
	r := do(t, "GET", "/records/products", nil, token)
	assertStatus(t, r, 200)
	r.Body.Close()
}

// ── Status & OpenAPI ──────────────────────────────────────────────────────────

func TestStatus(t *testing.T) {
	r := do(t, "GET", "/status", nil, "")
	assertStatus(t, r, 200)
	r.Body.Close()
}

func TestOpenAPI(t *testing.T) {
	r := do(t, "GET", "/openapi", nil, "")
	assertStatus(t, r, 200)
	var spec map[string]interface{}
	decode(t, r, &spec)
	if spec["openapi"] != "3.0.0" {
		t.Errorf("openapi: got %v", spec["openapi"])
	}
}
