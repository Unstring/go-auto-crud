package config

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds all configuration for the API.
// Priority (lowest → highest): defaults → config.yaml → .env → OS env vars → CLI flags
type Config struct {
	// ── Database ──────────────────────────────────────────────────────────────
	Driver   string `yaml:"driver"`
	Address  string `yaml:"address"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"` // sensitive → .env
	Password string `yaml:"password"` // sensitive → .env
	Database string `yaml:"database"`
	Command  string `yaml:"command"`

	// ── Table access ──────────────────────────────────────────────────────────
	Tables  []string          `yaml:"tables"`
	Mapping map[string]string `yaml:"mapping"`

	// ── Middleware & controllers ───────────────────────────────────────────────
	Middlewares []string `yaml:"middlewares"`
	Controllers []string `yaml:"controllers"`

	// ── Cache ─────────────────────────────────────────────────────────────────
	CacheType string `yaml:"cacheType"`
	CachePath string `yaml:"cachePath"`
	CacheTime int    `yaml:"cacheTime"`

	// ── Server ────────────────────────────────────────────────────────────────
	Debug       bool   `yaml:"debug"`
	BasePath    string `yaml:"basePath"`
	ListenAddr  string `yaml:"listenAddr"`
	OpenAPIBase string `yaml:"openApiBase"`

	// ── Spatial ───────────────────────────────────────────────────────────────
	GeometrySRID int `yaml:"geometrySrid"`

	// ── Connection pool ───────────────────────────────────────────────────────
	PoolMaxOpen int `yaml:"poolMaxOpen"`
	PoolMaxIdle int `yaml:"poolMaxIdle"`
	PoolMaxLife int `yaml:"poolMaxLife"` // seconds

	// ── Soft delete ───────────────────────────────────────────────────────────
	SoftDelete       bool   `yaml:"softDelete"`
	SoftDeleteColumn string `yaml:"softDeleteColumn"`

	// ── External list files ───────────────────────────────────────────────────
	// CORSFile: path to a text file with one allowed origin per line.
	// FirewallFile: path to a text file with one allowed IP/CIDR per line.
	CORSFile     string `yaml:"corsFile"`
	FirewallFile string `yaml:"firewallFile"`

	// ── Resolved lists (populated at load time from the files above) ──────────
	AllowedOrigins []string
	AllowedIPs     []string

	// ── Auth database ─────────────────────────────────────────────────────────
	AuthEnabled   bool   `yaml:"authEnabled"`
	AuthDatabase  string `yaml:"authDatabase"`  // default: {database}_auth
	AuthRequired  bool   `yaml:"authRequired"`  // false = anonymous allowed
	JWTSecret     string `yaml:"jwtSecret"`     // sensitive → .env
	JWTAccessTTL  int    `yaml:"jwtAccessTTL"`  // seconds, default 3600
	JWTRefreshTTL int    `yaml:"jwtRefreshTTL"` // seconds, default 604800

	// Auth table names (configurable)
	AuthUsersTable          string `yaml:"authUsersTable"`          // default: auth_users
	AuthRolesTable          string `yaml:"authRolesTable"`          // default: auth_roles
	AuthUserRolesTable      string `yaml:"authUserRolesTable"`      // default: auth_user_roles
	AuthPermissionsTable    string `yaml:"authPermissionsTable"`    // default: auth_permissions
	AuthACLTable            string `yaml:"authACLTable"`            // default: auth_acl
	AuthPublicResourcesTable string `yaml:"authPublicResourcesTable"` // default: auth_public_resources
	AuthTokensTable         string `yaml:"authTokensTable"`         // default: auth_tokens

	// Auth column names (configurable)
	AuthIdentifierColumn  string `yaml:"authIdentifierColumn"`  // default: identifier
	AuthPasswordColumn    string `yaml:"authPasswordColumn"`    // default: password
	AuthDisplayNameColumn string `yaml:"authDisplayNameColumn"` // default: display_name
	AuthIsActiveColumn    string `yaml:"authIsActiveColumn"`    // default: is_active

	// Auth default values
	AuthDefaultAdminUser     string `yaml:"authDefaultAdminUser"`     // default: admin
	AuthDefaultAdminPassword string `yaml:"authDefaultAdminPassword"` // default: changeme
	AuthDefaultAdminRole     string `yaml:"authDefaultAdminRole"`     // default: superadmin
	AuthMinPasswordLength    int    `yaml:"authMinPasswordLength"`    // default: 8

	// Auth routes (configurable)
	AuthLoginRoute    string `yaml:"authLoginRoute"`    // default: /auth/login
	AuthRegisterRoute string `yaml:"authRegisterRoute"` // default: /auth/register
	AuthMeRoute       string `yaml:"authMeRoute"`       // default: /auth/me
	AuthRefreshRoute  string `yaml:"authRefreshRoute"`  // default: /auth/refresh
	AuthLogoutRoute   string `yaml:"authLogoutRoute"`   // default: /auth/logout
	AuthSyncRoute     string `yaml:"authSyncRoute"`     // default: /auth/sync

	// ── Activity log database ─────────────────────────────────────────────────
	ActivityLogEnabled   bool   `yaml:"activityLogEnabled"`
	ActivityLogDatabase  string `yaml:"activityLogDatabase"`  // default: {database}_activity
	ActivityLogPartition string `yaml:"activityLogPartition"` // daily|weekly|monthly
	ActivityLogTablePrefix string `yaml:"activityLogTablePrefix"` // default: activity_log

	// Activity log route
	ActivityLogRoute string `yaml:"activityLogRoute"` // default: /activity-log

	// ── API routes (configurable) ─────────────────────────────────────────────
	RecordsRoute string `yaml:"recordsRoute"` // default: /records
	OpenAPIRoute string `yaml:"openAPIRoute"` // default: /openapi
	StatusRoute  string `yaml:"statusRoute"`  // default: /status

	// ── All dotted middleware/feature properties ───────────────────────────────
	Properties map[string]string `yaml:"properties"`
}

// defaults returns a Config with all default values set.
func defaults() *Config {
	return &Config{
		Driver:           "mysql",
		Address:          "localhost",
		Port:             3306,
		Tables:           []string{"all"},
		Mapping:          map[string]string{},
		Middlewares:      []string{"cors"},
		Controllers:      []string{"records", "openapi", "status"},
		CacheType:        "NoCache",
		CacheTime:        10,
		ListenAddr:       ":8080",
		OpenAPIBase:      `{"info":{"title":"Go-CRUD-API","version":"1.0.0"}}`,
		GeometrySRID:     4326,
		PoolMaxOpen:      25,
		PoolMaxIdle:      5,
		PoolMaxLife:      300,
		SoftDelete:           false,
		SoftDeleteColumn:     "is_active",
		CORSFile:             "cors.txt",
		FirewallFile:         "firewall.txt",
		AuthEnabled:          false,
		AuthRequired:         false,
		JWTAccessTTL:         3600,
		JWTRefreshTTL:        604800,
		AuthUsersTable:          "auth_users",
		AuthRolesTable:          "auth_roles",
		AuthUserRolesTable:      "auth_user_roles",
		AuthPermissionsTable:    "auth_permissions",
		AuthACLTable:            "auth_acl",
		AuthPublicResourcesTable: "auth_public_resources",
		AuthTokensTable:         "auth_tokens",
		AuthIdentifierColumn:  "identifier",
		AuthPasswordColumn:    "password",
		AuthDisplayNameColumn: "display_name",
		AuthIsActiveColumn:    "is_active",
		AuthDefaultAdminUser:     "admin",
		AuthDefaultAdminPassword: "changeme",
		AuthDefaultAdminRole:     "superadmin",
		AuthMinPasswordLength:    8,
		AuthLoginRoute:    "/auth/login",
		AuthRegisterRoute: "/auth/register",
		AuthMeRoute:       "/auth/me",
		AuthRefreshRoute:  "/auth/refresh",
		AuthLogoutRoute:   "/auth/logout",
		AuthSyncRoute:     "/auth/sync",
		ActivityLogEnabled:   false,
		ActivityLogPartition: "monthly",
		ActivityLogTablePrefix: "activity_log",
		ActivityLogRoute: "/activity-log",
		RecordsRoute: "/records",
		OpenAPIRoute: "/openapi",
		StatusRoute:  "/status",
		Properties: map[string]string{
			// CORS behaviour (origins come from cors.txt)
			"cors.allowHeaders":     "Content-Type, X-XSRF-TOKEN, X-Authorization, X-API-Key",
			"cors.allowMethods":     "OPTIONS, GET, PUT, POST, DELETE, PATCH",
			"cors.allowCredentials": "true",
			"cors.exposeHeaders":    "",
			"cors.maxAge":           "1728000",
			// Firewall
			"firewall.reverseProxy": "false",
			// API Key Auth
			"apiKeyAuth.mode":   "optional",
			"apiKeyAuth.header": "X-API-Key",
			"apiKeyAuth.keys":   "", // sensitive → .env
			// Basic Auth
			"basicAuth.mode":     "optional",
			"basicAuth.realm":    "Go-CRUD-API",
			"basicAuth.username": "", // sensitive → .env
			"basicAuth.password": "", // sensitive → .env
			// JWT Auth
			"jwtAuth.mode":      "optional",
			"jwtAuth.secret":    "", // sensitive → .env
			"jwtAuth.algorithm": "HS256",
			"jwtAuth.header":    "X-Authorization",
			// Join limits
			"joinLimits.depth":   "3",
			"joinLimits.tables":  "5",
			"joinLimits.records": "25",
			// Page limits
			"pageLimits.pages":   "10",
			"pageLimits.records": "25",
			// Authorization
			"authorization.allowedTables":     "",
			"authorization.deniedTables":      "",
			"authorization.allowedColumns":    "",
			"authorization.deniedColumns":     "",
			"authorization.allowedOperations": "",
			"authorization.deniedOperations":  "",
			// Text search
			"textSearch.parameter": "search",
			"textSearch.columns":   "",
			// XSRF
			"xsrf.excludeMethods": "OPTIONS,GET",
			"xsrf.cookieName":     "XSRF-TOKEN",
			"xsrf.headerName":     "X-XSRF-TOKEN",
			// SSL redirect
			"sslRedirect.httpsPort": "443",
		},
	}
}

// LoadFiles loads config from a YAML/JSON file and a .env file, then applies
// OS environment variables, then resolves the CORS and firewall list files.
// Priority: defaults → config file → .env → OS env vars
func LoadFiles(configFile, envFile string) (*Config, error) {
	c := defaults()

	if configFile != "" {
		if err := c.loadConfigFile(configFile); err != nil {
			return nil, fmt.Errorf("config file %q: %w", configFile, err)
		}
	}
	if envFile != "" {
		if err := c.loadDotEnv(envFile); err != nil {
			return nil, fmt.Errorf("env file %q: %w", envFile, err)
		}
	}

	c.applyOSEnv()
	c.applyDriverDefaults()

	// Resolve list files after all other config is settled
	c.AllowedOrigins = c.loadListFile(c.CORSFile)
	c.AllowedIPs = c.loadListFile(c.FirewallFile)

	return c, nil
}

// New creates a Config from a plain map (used in tests / programmatic setup).
func New(values map[string]interface{}) (*Config, error) {
	c := defaults()
	for k, v := range values {
		c.setKV(k, fmt.Sprintf("%v", v))
	}
	c.applyOSEnv()
	c.applyDriverDefaults()
	c.AllowedOrigins = c.loadListFile(c.CORSFile)
	c.AllowedIPs = c.loadListFile(c.FirewallFile)
	return c, nil
}

// ── list file loader ──────────────────────────────────────────────────────────

// loadListFile reads a text file where each non-blank, non-comment line is one
// entry (origin or IP/CIDR). Returns nil if the file doesn't exist.
func (c *Config) loadListFile(path string) []string {
	if path == "" {
		return nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil // file is optional
	}
	defer f.Close()

	var entries []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		entries = append(entries, line)
	}
	return entries
}

// ── config file loaders ───────────────────────────────────────────────────────

func (c *Config) loadConfigFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
		return c.loadYAML(f)
	}
	return c.loadJSON(f)
}

func (c *Config) loadYAML(f *os.File) error {
	var raw map[string]interface{}
	if err := yaml.NewDecoder(f).Decode(&raw); err != nil {
		return fmt.Errorf("invalid YAML: %w", err)
	}
	c.applyRawMap(raw)
	return nil
}

func (c *Config) loadJSON(f *os.File) error {
	var raw map[string]interface{}
	if err := json.NewDecoder(f).Decode(&raw); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	c.applyRawMap(raw)
	return nil
}

// applyRawMap flattens nested maps with dot notation before calling setKV.
func (c *Config) applyRawMap(raw map[string]interface{}) {
	for k, v := range raw {
		switch val := v.(type) {
		case map[string]interface{}:
			for subK, subV := range val {
				c.setKV(k+"."+subK, fmt.Sprintf("%v", subV))
			}
		case map[interface{}]interface{}:
			for subK, subV := range val {
				c.setKV(fmt.Sprintf("%v.%v", k, subK), fmt.Sprintf("%v", subV))
			}
		default:
			c.setKV(k, fmt.Sprintf("%v", v))
		}
	}
}

// loadDotEnv reads KEY=VALUE lines from a .env file.
func (c *Config) loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.Trim(strings.TrimSpace(parts[1]), `"'`)
		if mapped, ok := envVarToKey(key); ok {
			c.setKV(mapped, val)
		} else {
			c.setKV(key, val)
		}
	}
	return scanner.Err()
}

// applyOSEnv reads all GO_CRUD_API_* OS environment variables.
func (c *Config) applyOSEnv() {
	for _, env := range os.Environ() {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) != 2 {
			continue
		}
		if mapped, ok := envVarToKey(parts[0]); ok {
			c.setKV(mapped, parts[1])
		}
	}
}

// ── setKV ─────────────────────────────────────────────────────────────────────

func (c *Config) setKV(key, value string) {
	switch key {
	case "driver":
		c.Driver = value
	case "address":
		c.Address = value
	case "port":
		c.Port, _ = strconv.Atoi(value)
	case "username":
		c.Username = value
	case "password":
		c.Password = value
	case "database":
		c.Database = value
	case "command":
		c.Command = value
	case "tables":
		c.Tables = splitTrim(value)
	case "mapping":
		c.Mapping = parseMapping(value)
	case "middlewares":
		c.Middlewares = splitTrim(value)
	case "controllers":
		c.Controllers = splitTrim(value)
	case "cacheType":
		c.CacheType = value
	case "cachePath":
		c.CachePath = value
	case "cacheTime":
		c.CacheTime, _ = strconv.Atoi(value)
	case "debug":
		c.Debug = value == "1" || strings.ToLower(value) == "true"
	case "basePath":
		c.BasePath = value
	case "listenAddr":
		c.ListenAddr = value
	case "openApiBase":
		c.OpenAPIBase = value
	case "geometrySrid":
		c.GeometrySRID, _ = strconv.Atoi(value)
	case "poolMaxOpen":
		c.PoolMaxOpen, _ = strconv.Atoi(value)
	case "poolMaxIdle":
		c.PoolMaxIdle, _ = strconv.Atoi(value)
	case "poolMaxLife":
		c.PoolMaxLife, _ = strconv.Atoi(value)
	case "softDelete":
		c.SoftDelete = value == "1" || strings.ToLower(value) == "true"
	case "softDeleteColumn":
		c.SoftDeleteColumn = value
	case "corsFile":
		c.CORSFile = value
	case "firewallFile":
		c.FirewallFile = value
	case "authEnabled":
		c.AuthEnabled = value == "1" || strings.ToLower(value) == "true"
	case "authDatabase":
		c.AuthDatabase = value
	case "authRequired":
		c.AuthRequired = value == "1" || strings.ToLower(value) == "true"
	case "jwtSecret":
		c.JWTSecret = value
	case "jwtAccessTTL":
		c.JWTAccessTTL, _ = strconv.Atoi(value)
	case "jwtRefreshTTL":
		c.JWTRefreshTTL, _ = strconv.Atoi(value)
	case "authUsersTable":
		c.AuthUsersTable = value
	case "authRolesTable":
		c.AuthRolesTable = value
	case "authUserRolesTable":
		c.AuthUserRolesTable = value
	case "authPermissionsTable":
		c.AuthPermissionsTable = value
	case "authACLTable":
		c.AuthACLTable = value
	case "authPublicResourcesTable":
		c.AuthPublicResourcesTable = value
	case "authTokensTable":
		c.AuthTokensTable = value
	case "authIdentifierColumn":
		c.AuthIdentifierColumn = value
	case "authPasswordColumn":
		c.AuthPasswordColumn = value
	case "authDisplayNameColumn":
		c.AuthDisplayNameColumn = value
	case "authIsActiveColumn":
		c.AuthIsActiveColumn = value
	case "authDefaultAdminUser":
		c.AuthDefaultAdminUser = value
	case "authDefaultAdminPassword":
		c.AuthDefaultAdminPassword = value
	case "authDefaultAdminRole":
		c.AuthDefaultAdminRole = value
	case "authMinPasswordLength":
		c.AuthMinPasswordLength, _ = strconv.Atoi(value)
	case "authLoginRoute":
		c.AuthLoginRoute = value
	case "authRegisterRoute":
		c.AuthRegisterRoute = value
	case "authMeRoute":
		c.AuthMeRoute = value
	case "authRefreshRoute":
		c.AuthRefreshRoute = value
	case "authLogoutRoute":
		c.AuthLogoutRoute = value
	case "authSyncRoute":
		c.AuthSyncRoute = value
	case "activityLogEnabled":
		c.ActivityLogEnabled = value == "1" || strings.ToLower(value) == "true"
	case "activityLogDatabase":
		c.ActivityLogDatabase = value
	case "activityLogPartition":
		c.ActivityLogPartition = value
	case "activityLogTablePrefix":
		c.ActivityLogTablePrefix = value
	case "activityLogRoute":
		c.ActivityLogRoute = value
	case "recordsRoute":
		c.RecordsRoute = value
	case "openAPIRoute":
		c.OpenAPIRoute = value
	case "statusRoute":
		c.StatusRoute = value
	default:
		if strings.Contains(key, ".") {
			c.Properties[key] = value
		}
	}
}

func (c *Config) applyDriverDefaults() {
	if c.Port == 0 {
		switch c.Driver {
		case "mysql":
			c.Port = 3306
		case "pgsql", "postgres":
			c.Port = 5432
		case "sqlsrv":
			c.Port = 1433
		}
	}
	if c.SoftDeleteColumn == "" {
		c.SoftDeleteColumn = "is_active"
	}
	if c.AuthDatabase == "" && c.Database != "" {
		c.AuthDatabase = c.Database + "_auth"
	}
	if c.ActivityLogDatabase == "" && c.Database != "" {
		c.ActivityLogDatabase = c.Database + "_activity"
	}
	if c.ActivityLogPartition == "" {
		c.ActivityLogPartition = "monthly"
	}
	if c.ActivityLogTablePrefix == "" {
		c.ActivityLogTablePrefix = "activity_log"
	}
	// Auth defaults
	if c.AuthUsersTable == "" {
		c.AuthUsersTable = "auth_users"
	}
	if c.AuthRolesTable == "" {
		c.AuthRolesTable = "auth_roles"
	}
	if c.AuthUserRolesTable == "" {
		c.AuthUserRolesTable = "auth_user_roles"
	}
	if c.AuthPermissionsTable == "" {
		c.AuthPermissionsTable = "auth_permissions"
	}
	if c.AuthACLTable == "" {
		c.AuthACLTable = "auth_acl"
	}
	if c.AuthPublicResourcesTable == "" {
		c.AuthPublicResourcesTable = "auth_public_resources"
	}
	if c.AuthTokensTable == "" {
		c.AuthTokensTable = "auth_tokens"
	}
	if c.AuthIdentifierColumn == "" {
		c.AuthIdentifierColumn = "identifier"
	}
	if c.AuthPasswordColumn == "" {
		c.AuthPasswordColumn = "password"
	}
	if c.AuthDisplayNameColumn == "" {
		c.AuthDisplayNameColumn = "display_name"
	}
	if c.AuthIsActiveColumn == "" {
		c.AuthIsActiveColumn = "is_active"
	}
	if c.AuthDefaultAdminUser == "" {
		c.AuthDefaultAdminUser = "admin"
	}
	if c.AuthDefaultAdminPassword == "" {
		c.AuthDefaultAdminPassword = "changeme"
	}
	if c.AuthDefaultAdminRole == "" {
		c.AuthDefaultAdminRole = "superadmin"
	}
	if c.AuthMinPasswordLength == 0 {
		c.AuthMinPasswordLength = 8
	}
	// Route defaults
	if c.AuthLoginRoute == "" {
		c.AuthLoginRoute = "/auth/login"
	}
	if c.AuthRegisterRoute == "" {
		c.AuthRegisterRoute = "/auth/register"
	}
	if c.AuthMeRoute == "" {
		c.AuthMeRoute = "/auth/me"
	}
	if c.AuthRefreshRoute == "" {
		c.AuthRefreshRoute = "/auth/refresh"
	}
	if c.AuthLogoutRoute == "" {
		c.AuthLogoutRoute = "/auth/logout"
	}
	if c.AuthSyncRoute == "" {
		c.AuthSyncRoute = "/auth/sync"
	}
	if c.ActivityLogRoute == "" {
		c.ActivityLogRoute = "/activity-log"
	}
	if c.RecordsRoute == "" {
		c.RecordsRoute = "/records"
	}
	if c.OpenAPIRoute == "" {
		c.OpenAPIRoute = "/openapi"
	}
	if c.StatusRoute == "" {
		c.StatusRoute = "/status"
	}
}

// ── property accessors ────────────────────────────────────────────────────────

func (c *Config) GetProperty(key, defaultVal string) string {
	if v, ok := c.Properties[key]; ok && v != "" {
		return v
	}
	return defaultVal
}

func (c *Config) GetPropertyInt(key string, defaultVal int) int {
	if v, ok := c.Properties[key]; ok && v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return defaultVal
}

func (c *Config) GetPropertyBool(key string, defaultVal bool) bool {
	if v, ok := c.Properties[key]; ok && v != "" {
		return v == "1" || strings.ToLower(v) == "true"
	}
	return defaultVal
}

// ── env var → config key map ──────────────────────────────────────────────────

func envVarToKey(envVar string) (string, bool) {
	m := map[string]string{
		"GO_CRUD_API_DRIVER":        "driver",
		"GO_CRUD_API_ADDRESS":       "address",
		"GO_CRUD_API_PORT":          "port",
		"GO_CRUD_API_USERNAME":      "username",
		"GO_CRUD_API_PASSWORD":      "password",
		"GO_CRUD_API_DATABASE":      "database",
		"GO_CRUD_API_COMMAND":       "command",
		"GO_CRUD_API_TABLES":        "tables",
		"GO_CRUD_API_MAPPING":       "mapping",
		"GO_CRUD_API_MIDDLEWARES":   "middlewares",
		"GO_CRUD_API_CONTROLLERS":   "controllers",
		"GO_CRUD_API_CACHE_TYPE":    "cacheType",
		"GO_CRUD_API_CACHE_PATH":    "cachePath",
		"GO_CRUD_API_CACHE_TIME":    "cacheTime",
		"GO_CRUD_API_DEBUG":         "debug",
		"GO_CRUD_API_BASE_PATH":     "basePath",
		"GO_CRUD_API_LISTEN_ADDR":   "listenAddr",
		"GO_CRUD_API_OPENAPI_BASE":  "openApiBase",
		"GO_CRUD_API_GEOMETRY_SRID": "geometrySrid",
		"GO_CRUD_API_POOL_MAX_OPEN": "poolMaxOpen",
		"GO_CRUD_API_POOL_MAX_IDLE": "poolMaxIdle",
		"GO_CRUD_API_POOL_MAX_LIFE": "poolMaxLife",
		"GO_CRUD_API_SOFT_DELETE":        "softDelete",
		"GO_CRUD_API_SOFT_DELETE_COLUMN": "softDeleteColumn",
		"GO_CRUD_API_CORS_FILE":          "corsFile",
		"GO_CRUD_API_FIREWALL_FILE":      "firewallFile",
		// Auth
		"GO_CRUD_API_AUTH_ENABLED":             "authEnabled",
		"GO_CRUD_API_AUTH_DATABASE":            "authDatabase",
		"GO_CRUD_API_AUTH_REQUIRED":            "authRequired",
		"GO_CRUD_API_JWT_SECRET":               "jwtSecret",
		"GO_CRUD_API_JWT_ACCESS_TTL":           "jwtAccessTTL",
		"GO_CRUD_API_JWT_REFRESH_TTL":          "jwtRefreshTTL",
		"GO_CRUD_API_AUTH_USERS_TABLE":          "authUsersTable",
		"GO_CRUD_API_AUTH_ROLES_TABLE":          "authRolesTable",
		"GO_CRUD_API_AUTH_USER_ROLES_TABLE":     "authUserRolesTable",
		"GO_CRUD_API_AUTH_PERMISSIONS_TABLE":    "authPermissionsTable",
		"GO_CRUD_API_AUTH_ACL_TABLE":            "authACLTable",
		"GO_CRUD_API_AUTH_PUBLIC_RESOURCES_TABLE": "authPublicResourcesTable",
		"GO_CRUD_API_AUTH_TOKENS_TABLE":         "authTokensTable",
		"GO_CRUD_API_AUTH_IDENTIFIER_COLUMN":  "authIdentifierColumn",
		"GO_CRUD_API_AUTH_PASSWORD_COLUMN":    "authPasswordColumn",
		"GO_CRUD_API_AUTH_DISPLAY_NAME_COLUMN": "authDisplayNameColumn",
		"GO_CRUD_API_AUTH_IS_ACTIVE_COLUMN":   "authIsActiveColumn",
		"GO_CRUD_API_AUTH_DEFAULT_ADMIN_USER":     "authDefaultAdminUser",
		"GO_CRUD_API_AUTH_DEFAULT_ADMIN_PASSWORD": "authDefaultAdminPassword",
		"GO_CRUD_API_AUTH_DEFAULT_ADMIN_ROLE":     "authDefaultAdminRole",
		"GO_CRUD_API_AUTH_MIN_PASSWORD_LENGTH":    "authMinPasswordLength",
		"GO_CRUD_API_AUTH_LOGIN_ROUTE":    "authLoginRoute",
		"GO_CRUD_API_AUTH_REGISTER_ROUTE": "authRegisterRoute",
		"GO_CRUD_API_AUTH_ME_ROUTE":       "authMeRoute",
		"GO_CRUD_API_AUTH_REFRESH_ROUTE":  "authRefreshRoute",
		"GO_CRUD_API_AUTH_LOGOUT_ROUTE":   "authLogoutRoute",
		"GO_CRUD_API_AUTH_SYNC_ROUTE":     "authSyncRoute",
		"GO_CRUD_API_ACTIVITY_LOG_ENABLED":     "activityLogEnabled",
		"GO_CRUD_API_ACTIVITY_LOG_DATABASE":    "activityLogDatabase",
		"GO_CRUD_API_ACTIVITY_LOG_PARTITION":   "activityLogPartition",
		"GO_CRUD_API_ACTIVITY_LOG_TABLE_PREFIX": "activityLogTablePrefix",
		"GO_CRUD_API_ACTIVITY_LOG_ROUTE": "activityLogRoute",
		"GO_CRUD_API_RECORDS_ROUTE": "recordsRoute",
		"GO_CRUD_API_OPENAPI_ROUTE": "openAPIRoute",
		"GO_CRUD_API_STATUS_ROUTE":  "statusRoute",
		// CORS behaviour
		"GO_CRUD_API_CORS_ALLOW_HEADERS":     "cors.allowHeaders",
		"GO_CRUD_API_CORS_ALLOW_METHODS":     "cors.allowMethods",
		"GO_CRUD_API_CORS_ALLOW_CREDENTIALS": "cors.allowCredentials",
		"GO_CRUD_API_CORS_EXPOSE_HEADERS":    "cors.exposeHeaders",
		"GO_CRUD_API_CORS_MAX_AGE":           "cors.maxAge",
		// Firewall
		"GO_CRUD_API_FIREWALL_REVERSE_PROXY": "firewall.reverseProxy",
		// API Key Auth
		"GO_CRUD_API_API_KEY_AUTH_MODE":   "apiKeyAuth.mode",
		"GO_CRUD_API_API_KEY_AUTH_HEADER": "apiKeyAuth.header",
		"GO_CRUD_API_API_KEY_AUTH_KEYS":   "apiKeyAuth.keys",
		// Basic Auth
		"GO_CRUD_API_BASIC_AUTH_MODE":     "basicAuth.mode",
		"GO_CRUD_API_BASIC_AUTH_USERNAME": "basicAuth.username",
		"GO_CRUD_API_BASIC_AUTH_PASSWORD": "basicAuth.password",
		// JWT Auth
		"GO_CRUD_API_JWT_AUTH_MODE":      "jwtAuth.mode",
		"GO_CRUD_API_JWT_AUTH_SECRET":    "jwtAuth.secret",
		"GO_CRUD_API_JWT_AUTH_ALGORITHM": "jwtAuth.algorithm",
		// Limits
		"GO_CRUD_API_JOIN_LIMITS_DEPTH":   "joinLimits.depth",
		"GO_CRUD_API_JOIN_LIMITS_TABLES":  "joinLimits.tables",
		"GO_CRUD_API_JOIN_LIMITS_RECORDS": "joinLimits.records",
		"GO_CRUD_API_PAGE_LIMITS_PAGES":   "pageLimits.pages",
		"GO_CRUD_API_PAGE_LIMITS_RECORDS": "pageLimits.records",
		// Authorization
		"GO_CRUD_API_AUTHORIZATION_ALLOWED_TABLES":     "authorization.allowedTables",
		"GO_CRUD_API_AUTHORIZATION_DENIED_TABLES":      "authorization.deniedTables",
		"GO_CRUD_API_AUTHORIZATION_ALLOWED_COLUMNS":    "authorization.allowedColumns",
		"GO_CRUD_API_AUTHORIZATION_DENIED_COLUMNS":     "authorization.deniedColumns",
		"GO_CRUD_API_AUTHORIZATION_ALLOWED_OPERATIONS": "authorization.allowedOperations",
		"GO_CRUD_API_AUTHORIZATION_DENIED_OPERATIONS":  "authorization.deniedOperations",
		// Misc
		"GO_CRUD_API_TEXT_SEARCH_PARAMETER": "textSearch.parameter",
		"GO_CRUD_API_TEXT_SEARCH_COLUMNS":   "textSearch.columns",
		"GO_CRUD_API_XSRF_EXCLUDE_METHODS":  "xsrf.excludeMethods",
		"GO_CRUD_API_XSRF_COOKIE_NAME":      "xsrf.cookieName",
		"GO_CRUD_API_XSRF_HEADER_NAME":      "xsrf.headerName",
	}
	v, ok := m[envVar]
	return v, ok
}

// ── helpers ───────────────────────────────────────────────────────────────────

func splitTrim(s string) []string {
	var result []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			result = append(result, p)
		}
	}
	return result
}

func parseMapping(s string) map[string]string {
	m := map[string]string{}
	for _, pair := range splitTrim(s) {
		if parts := strings.SplitN(pair, "=", 2); len(parts) == 2 {
			m[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return m
}
