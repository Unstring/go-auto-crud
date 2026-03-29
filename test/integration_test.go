package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/go-crud-api/internal/api"
	"github.com/go-crud-api/internal/config"
)

var testServer *httptest.Server

func TestMain(m *testing.M) {
	cfg, err := config.New(map[string]interface{}{
		"driver":   getEnv("TEST_DB_DRIVER", "mysql"),
		"address":  getEnv("TEST_DB_HOST", "127.0.0.1"),
		"port":     getEnvInt("TEST_DB_PORT", 3307),
		"username": getEnv("TEST_DB_USER", "crud_user"),
		"password": getEnv("TEST_DB_PASS", "crud_pass"),
		"database": getEnv("TEST_DB_NAME", "crud_api"),
		"debug":    true,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Config error: %v\n", err)
		os.Exit(1)
	}

	app, err := api.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "API init error: %v\n", err)
		os.Exit(1)
	}

	testServer = httptest.NewServer(app)
	defer testServer.Close()

	os.Exit(m.Run())
}

func TestStatus(t *testing.T) {
	resp := get(t, "/status")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	if _, ok := body["db"]; !ok {
		t.Error("expected 'db' key in status response")
	}
}

func TestListPosts(t *testing.T) {
	resp := get(t, "/records/products")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	records, ok := body["records"].([]interface{})
	if !ok {
		t.Fatal("expected records array")
	}
	if len(records) < 2 {
		t.Errorf("expected at least 2 products, got %d", len(records))
	}
}

func TestReadPost(t *testing.T) {
	resp := get(t, "/records/products/1")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	if body["id"] == nil {
		t.Error("expected id field")
	}
}

func TestReadNotFound(t *testing.T) {
	resp := get(t, "/records/products/99999")
	assertStatus(t, resp, 404)
}

func TestTableNotFound(t *testing.T) {
	resp := get(t, "/records/nonexistent")
	assertStatus(t, resp, 404)
	var body map[string]interface{}
	decode(t, resp, &body)
	if body["code"].(float64) != 1001 {
		t.Errorf("expected error code 1001, got %v", body["code"])
	}
}

func TestCreateAndDelete(t *testing.T) {
	payload := map[string]interface{}{"name": "TestBrand_xyz", "logo_url": "", "website": ""}
	resp := post(t, "/records/brands", payload)
	assertStatus(t, resp, 200)
	var id interface{}
	decode(t, resp, &id)
	if id == nil {
		t.Fatal("expected ID from create")
	}
	idStr := fmt.Sprintf("%v", id)
	resp = get(t, "/records/brands/"+idStr)
	assertStatus(t, resp, 200)
	var rec map[string]interface{}
	decode(t, resp, &rec)
	if rec["name"] != "TestBrand_xyz" {
		t.Errorf("expected name TestBrand_xyz, got %v", rec["name"])
	}
	resp = del(t, "/records/brands/"+idStr)
	assertStatus(t, resp, 200)
}

func TestUpdate(t *testing.T) {
	payload := map[string]interface{}{"name": "UpdateBrand_xyz"}
	resp := post(t, "/records/brands", payload)
	assertStatus(t, resp, 200)
	var id interface{}
	decode(t, resp, &id)
	idStr := fmt.Sprintf("%v", id)
	resp = put(t, "/records/brands/"+idStr, map[string]interface{}{"name": "UpdatedBrand_xyz"})
	assertStatus(t, resp, 200)
	resp = get(t, "/records/brands/"+idStr)
	var rec map[string]interface{}
	decode(t, resp, &rec)
	if rec["name"] != "UpdatedBrand_xyz" {
		t.Errorf("expected UpdatedBrand_xyz, got %v", rec["name"])
	}
	del(t, "/records/brands/"+idStr)
}

func TestFilter(t *testing.T) {
	resp := get(t, "/records/countries?filter=code,eq,US")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	records := body["records"].([]interface{})
	if len(records) != 1 {
		t.Errorf("expected 1 record, got %d", len(records))
	}
}

func TestPagination(t *testing.T) {
	resp := get(t, "/records/products?order=id&page=1,1")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	records := body["records"].([]interface{})
	if len(records) != 1 {
		t.Errorf("expected 1 record per page, got %d", len(records))
	}
	if body["results"] == nil {
		t.Error("expected results count with pagination")
	}
}

func TestJoinBelongsTo(t *testing.T) {
	resp := get(t, "/records/products?join=categories")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	records := body["records"].([]interface{})
	if len(records) == 0 {
		t.Fatal("expected records")
	}
	first := records[0].(map[string]interface{})
	catID := first["category_id"]
	if _, ok := catID.(map[string]interface{}); !ok {
		t.Errorf("expected category_id to be an object (belongsTo), got %T", catID)
	}
}

func TestJoinHasMany(t *testing.T) {
	resp := get(t, "/records/products?join=product_images")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	records := body["records"].([]interface{})
	if len(records) == 0 {
		t.Fatal("expected records")
	}
	first := records[0].(map[string]interface{})
	if _, ok := first["product_images"]; !ok {
		t.Error("expected product_images array (hasMany)")
	}
}

func TestJoinHABTM(t *testing.T) {
	resp := get(t, "/records/products?join=tags")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	records := body["records"].([]interface{})
	if len(records) == 0 {
		t.Fatal("expected records")
	}
	hasTags := false
	for _, r := range records {
		rec := r.(map[string]interface{})
		if tags, ok := rec["tags"].([]interface{}); ok && len(tags) > 0 {
			hasTags = true
			break
		}
	}
	if !hasTags {
		t.Error("expected at least one product with tags (HABTM)")
	}
}

func TestBatchCreate(t *testing.T) {
	payload := []map[string]interface{}{
		{"name": "BatchBrand1_xyz"},
		{"name": "BatchBrand2_xyz"},
	}
	resp := postSlice(t, "/records/brands", payload)
	assertStatus(t, resp, 200)
	var ids []interface{}
	decode(t, resp, &ids)
	if len(ids) != 2 {
		t.Errorf("expected 2 IDs, got %d", len(ids))
	}
	for _, id := range ids {
		del(t, fmt.Sprintf("/records/brands/%v", id))
	}
}

func TestOpenAPI(t *testing.T) {
	resp := get(t, "/openapi")
	assertStatus(t, resp, 200)
	var body map[string]interface{}
	decode(t, resp, &body)
	if body["openapi"] != "3.0.0" {
		t.Errorf("expected openapi 3.0.0, got %v", body["openapi"])
	}
	if body["paths"] == nil {
		t.Error("expected paths in OpenAPI spec")
	}
}

func TestCORSPreflight(t *testing.T) {
	req, _ := http.NewRequest("OPTIONS", testServer.URL+"/records/products", nil)
	req.Header.Set("Origin", "http://example.com")
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("expected 200 for OPTIONS, got %d", resp.StatusCode)
	}
	if resp.Header.Get("Access-Control-Allow-Origin") == "" {
		t.Error("expected Access-Control-Allow-Origin header")
	}
}

// helpers

func get(t *testing.T, path string) *http.Response {
	t.Helper()
	resp, err := http.Get(testServer.URL + path)
	if err != nil {
		t.Fatalf("GET %s failed: %v", path, err)
	}
	return resp
}

func post(t *testing.T, path string, body interface{}) *http.Response {
	t.Helper()
	data, _ := json.Marshal(body)
	resp, err := http.Post(testServer.URL+path, "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("POST %s failed: %v", path, err)
	}
	return resp
}

func postSlice(t *testing.T, path string, body interface{}) *http.Response {
	return post(t, path, body)
}

func put(t *testing.T, path string, body interface{}) *http.Response {
	t.Helper()
	data, _ := json.Marshal(body)
	req, _ := http.NewRequest("PUT", testServer.URL+path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT %s failed: %v", path, err)
	}
	return resp
}

func del(t *testing.T, path string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("DELETE", testServer.URL+path, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("DELETE %s failed: %v", path, err)
	}
	return resp
}

func assertStatus(t *testing.T, resp *http.Response, expected int) {
	t.Helper()
	if resp.StatusCode != expected {
		t.Errorf("expected status %d, got %d", expected, resp.StatusCode)
	}
}

func decode(t *testing.T, resp *http.Response, v interface{}) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		n := def
		fmt.Sscanf(v, "%d", &n)
		return n
	}
	return def
}
