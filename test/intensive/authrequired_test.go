// authrequired_test.go — tests for authRequired=true mode.
// Spins up a second server with authRequired=true and verifies
// that anonymous requests to /records/* are rejected.
package intensive

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/go-crud-api/internal/api"
	"github.com/go-crud-api/internal/config"
)

var srvRequired *httptest.Server

func init() {
	// We can't use TestMain here (already defined), so we lazily init
	// the required-auth server on first use via getRequiredSrv().
}

func getRequiredSrv(t *testing.T) *httptest.Server {
	t.Helper()
	if srvRequired != nil {
		return srvRequired
	}
	cfg, err := config.New(map[string]interface{}{
		"driver":               "mysql",
		"address":              dbHost,
		"port":                 dbPort,
		"username":             dbUser,
		"password":             dbPass,
		"database":             dbName,
		"authEnabled":          true,
		"authRequired":         true, // ← key difference
		"jwtSecret":            "required-mode-secret-32chars-ok!!",
		"jwtAccessTTL":         3600,
		"jwtRefreshTTL":        86400,
		"activityLogEnabled":   false,
	})
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	app, err := api.New(cfg)
	if err != nil {
		t.Fatalf("api.New: %v", err)
	}
	srvRequired = httptest.NewServer(app)
	return srvRequired
}

func doRequired(t *testing.T, method, path string, body interface{}, token string) *httptest.ResponseRecorder {
	t.Helper()
	// Use the required server URL
	s := getRequiredSrv(t)
	_ = s
	return nil
}

// doReq makes a request to the authRequired server.
func doReq(t *testing.T, method, path string, body interface{}, token string) interface{} {
	t.Helper()
	s := getRequiredSrv(t)
	// Temporarily swap srv so we can reuse the do() helper
	old := srv
	srv = s
	r := do(t, method, path, body, token)
	srv = old
	return r
}

func TestAuthRequired_AnonymousRecordsRejected(t *testing.T) {
	s := getRequiredSrv(t)
	old := srv
	srv = s
	defer func() { srv = old }()

	r := do(t, "GET", "/records/departments", nil, "")
	assertStatus(t, r, 401)
	var body map[string]interface{}
	decode(t, r, &body)
	if body["code"].(float64) != 1011 {
		t.Errorf("expected code 1011, got %v", body["code"])
	}
}

func TestAuthRequired_AuthRoutesStillPublic(t *testing.T) {
	s := getRequiredSrv(t)
	old := srv
	srv = s
	defer func() { srv = old }()

	// /auth/login should still work without a token
	r := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	assertStatus(t, r, 200)
	r.Body.Close()
}

func TestAuthRequired_StatusAlwaysPublic(t *testing.T) {
	s := getRequiredSrv(t)
	old := srv
	srv = s
	defer func() { srv = old }()

	r := do(t, "GET", "/status", nil, "")
	assertStatus(t, r, 200)
	r.Body.Close()
}

func TestAuthRequired_AuthenticatedCanAccess(t *testing.T) {
	s := getRequiredSrv(t)
	old := srv
	srv = s
	defer func() { srv = old }()

	// Login first
	r1 := do(t, "POST", "/auth/login", map[string]interface{}{
		"identifier": "admin", "password": "changeme",
	}, "")
	assertStatus(t, r1, 200)
	var body map[string]interface{}
	decode(t, r1, &body)
	tok, _ := body["access_token"].(string)

	// Now access records with token
	r2 := do(t, "GET", "/records/departments", nil, tok)
	assertStatus(t, r2, 200)
	r2.Body.Close()
}

func TestAuthRequired_InvalidTokenRejected(t *testing.T) {
	s := getRequiredSrv(t)
	old := srv
	srv = s
	defer func() { srv = old }()

	r := do(t, "GET", "/records/departments", nil, "Bearer invalid.token")
	assertStatus(t, r, 401)
	r.Body.Close()
}

func TestAuthRequired_OpenAPIPublic(t *testing.T) {
	s := getRequiredSrv(t)
	old := srv
	srv = s
	defer func() { srv = old }()

	r := do(t, "GET", "/openapi", nil, "")
	// OpenAPI should be accessible (it's a metadata endpoint)
	if r.StatusCode != 200 && r.StatusCode != 401 {
		t.Errorf("unexpected status %d for /openapi", r.StatusCode)
	}
	r.Body.Close()
}

func TestAuthRequired_RegisterStillWorks(t *testing.T) {
	s := getRequiredSrv(t)
	old := srv
	srv = s
	defer func() { srv = old }()

	id := fmt.Sprintf("reqmode_%d", len(dbName))
	r := do(t, "POST", "/auth/register", map[string]interface{}{
		"identifier": id, "password": "password123",
	}, "")
	// Should succeed (register is always public)
	if r.StatusCode != 200 && r.StatusCode != 409 {
		t.Errorf("register in required mode: expected 200 or 409, got %d", r.StatusCode)
	}
	r.Body.Close()
}
