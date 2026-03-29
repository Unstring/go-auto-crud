package auth

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// AuthDB manages the auth database connection and operations.
type AuthDB struct {
	db       *sql.DB
	driver   string
	database string
	// Configurable table names
	usersTable          string
	rolesTable          string
	userRolesTable      string
	permissionsTable    string
	aclTable            string
	publicResourcesTable string
	tokensTable         string
	// Configurable column names
	identifierColumn  string
	passwordColumn    string
	displayNameColumn string
	isActiveColumn    string
	// Default values
	defaultAdminUser     string
	defaultAdminPassword string
	defaultAdminRole     string
}

// AuthConfig holds configuration for the auth database.
type AuthConfig struct {
	UsersTable          string
	RolesTable          string
	UserRolesTable      string
	PermissionsTable    string
	ACLTable            string
	PublicResourcesTable string
	TokensTable         string
	IdentifierColumn  string
	PasswordColumn    string
	DisplayNameColumn string
	IsActiveColumn    string
	DefaultAdminUser     string
	DefaultAdminPassword string
	DefaultAdminRole     string
}

// NewAuthDB opens a connection to the auth database, runs the schema DDL,
// and seeds default data. The database must already exist.
// Use the provided DSN which should point directly to the auth database.
func NewAuthDB(driver, dsn, dbName string, cfg AuthConfig) (*AuthDB, error) {
	db, err := sql.Open(driverName(driver), dsn)
	if err != nil {
		return nil, fmt.Errorf("auth db open: %w", err)
	}
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		// Database may not exist — try to create it via a root-less approach:
		// connect without a database name and issue CREATE DATABASE
		rootDSN := dsnWithoutDB(driver, dsn, dbName)
		rootDB, rootErr := sql.Open(driverName(driver), rootDSN)
		if rootErr == nil {
			_, _ = rootDB.Exec(fmt.Sprintf(
				"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", dbName))
			rootDB.Close()
		}
		// Retry ping
		if err2 := db.Ping(); err2 != nil {
			db.Close()
			return nil, fmt.Errorf("auth db connect to %q: %w", dbName, err2)
		}
	}

	a := &AuthDB{
		db:       db,
		driver:   driver,
		database: dbName,
		usersTable:          cfg.UsersTable,
		rolesTable:          cfg.RolesTable,
		userRolesTable:      cfg.UserRolesTable,
		permissionsTable:    cfg.PermissionsTable,
		aclTable:            cfg.ACLTable,
		publicResourcesTable: cfg.PublicResourcesTable,
		tokensTable:         cfg.TokensTable,
		identifierColumn:  cfg.IdentifierColumn,
		passwordColumn:    cfg.PasswordColumn,
		displayNameColumn: cfg.DisplayNameColumn,
		isActiveColumn:    cfg.IsActiveColumn,
		defaultAdminUser:     cfg.DefaultAdminUser,
		defaultAdminPassword: cfg.DefaultAdminPassword,
		defaultAdminRole:     cfg.DefaultAdminRole,
	}
	if err := a.migrate(); err != nil {
		return nil, fmt.Errorf("auth db migrate: %w", err)
	}
	return a, nil
}

func (a *AuthDB) migrate() error {
	// Generate schema with configurable names
	schema := a.generateSchema()
	seed := a.generateSeed()
	
	// Split on semicolons and execute each statement
	for _, stmt := range splitStatements(schema) {
		if _, err := a.db.Exec(stmt); err != nil {
			return fmt.Errorf("auth schema: %w (stmt: %.80s)", err, stmt)
		}
	}
	for _, stmt := range splitStatements(seed) {
		if _, err := a.db.Exec(stmt); err != nil {
			return fmt.Errorf("auth seed: %w (stmt: %.80s)", err, stmt)
		}
	}
	return nil
}

func (a *AuthDB) generateSchema() string {
	return fmt.Sprintf(`
CREATE TABLE IF NOT EXISTS %s (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    %s  VARCHAR(255) NOT NULL UNIQUE,
    %s    VARCHAR(255) NOT NULL,
    %s VARCHAR(255),
    %s   TINYINT(1) NOT NULL DEFAULT 1,
    created_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at  TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS %s (
    id          INT AUTO_INCREMENT PRIMARY KEY,
    name        VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,
    %s   TINYINT(1) NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS %s (
    id      INT AUTO_INCREMENT PRIMARY KEY,
    user_id INT NOT NULL,
    role_id INT NOT NULL,
    UNIQUE KEY uq_user_role (user_id, role_id),
    FOREIGN KEY (user_id) REFERENCES %s(id) ON DELETE CASCADE,
    FOREIGN KEY (role_id) REFERENCES %s(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS %s (
    id            INT AUTO_INCREMENT PRIMARY KEY,
    role_id       INT NOT NULL,
    resource_type ENUM('table','column','row') NOT NULL DEFAULT 'table',
    resource      VARCHAR(255) NOT NULL,
    operations    VARCHAR(255) NOT NULL DEFAULT '*',
    effect        ENUM('allow','deny') NOT NULL DEFAULT 'allow',
    condition_sql TEXT,
    priority      INT NOT NULL DEFAULT 0,
    FOREIGN KEY (role_id) REFERENCES %s(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS %s (
    id            INT AUTO_INCREMENT PRIMARY KEY,
    user_id       INT NOT NULL,
    resource_type ENUM('table','column','row') NOT NULL DEFAULT 'table',
    resource      VARCHAR(255) NOT NULL,
    operations    VARCHAR(255) NOT NULL DEFAULT '*',
    effect        ENUM('allow','deny') NOT NULL DEFAULT 'allow',
    condition_sql TEXT,
    FOREIGN KEY (user_id) REFERENCES %s(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS %s (
    id         INT AUTO_INCREMENT PRIMARY KEY,
    resource   VARCHAR(255) NOT NULL UNIQUE,
    operations VARCHAR(255) NOT NULL DEFAULT 'read,list'
);

CREATE TABLE IF NOT EXISTS %s (
    id         INT AUTO_INCREMENT PRIMARY KEY,
    user_id    INT NOT NULL,
    token_hash VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMP NOT NULL,
    revoked    TINYINT(1) NOT NULL DEFAULT 0,
    ip_address VARCHAR(45),
    user_agent VARCHAR(300),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES %s(id) ON DELETE CASCADE
);
`,
		a.usersTable,
		a.identifierColumn, a.passwordColumn, a.displayNameColumn, a.isActiveColumn,
		a.rolesTable,
		a.isActiveColumn,
		a.userRolesTable,
		a.usersTable, a.rolesTable,
		a.permissionsTable,
		a.rolesTable,
		a.aclTable,
		a.usersTable,
		a.publicResourcesTable,
		a.tokensTable,
		a.usersTable,
	)
}

func (a *AuthDB) generateSeed() string {
	return fmt.Sprintf(`
INSERT IGNORE INTO %s (name, description) VALUES
    ('superadmin', 'Full unrestricted access to everything'),
    ('admin',      'Administrative access'),
    ('user',       'Standard authenticated user — read/write own data'),
    ('readonly',   'Read-only access to all non-restricted tables'),
    ('public',     'Unauthenticated / anonymous access');

INSERT IGNORE INTO %s (%s, %s, %s)
VALUES ('%s', '$2a$10$03NbB6pYQiXfW0IqoebfQed/rqg/jjdVVHAOqaw1WYBqKtydXNSt2', 'Administrator');

INSERT IGNORE INTO %s (user_id, role_id)
SELECT u.id, r.id FROM %s u, %s r
WHERE u.%s = '%s' AND r.name = '%s';

INSERT IGNORE INTO %s (role_id, resource_type, resource, operations, effect, priority)
SELECT id, 'table', '*', '*', 'allow', 100 FROM %s WHERE name = 'superadmin';

INSERT IGNORE INTO %s (role_id, resource_type, resource, operations, effect, priority)
SELECT id, 'table', '*', 'read,list', 'allow', 10 FROM %s WHERE name = 'readonly';

INSERT IGNORE INTO %s (role_id, resource_type, resource, operations, effect, priority)
SELECT id, 'table', '*', '*', 'allow', 50 FROM %s WHERE name = 'user';
`,
		a.rolesTable,
		a.usersTable, a.identifierColumn, a.passwordColumn, a.displayNameColumn,
		a.defaultAdminUser,
		a.userRolesTable,
		a.usersTable, a.rolesTable,
		a.identifierColumn, a.defaultAdminUser, a.defaultAdminRole,
		a.permissionsTable,
		a.rolesTable,
		a.permissionsTable,
		a.rolesTable,
		a.permissionsTable,
		a.rolesTable,
	)
}

func (a *AuthDB) DB() *sql.DB { return a.db }

// ── User operations ───────────────────────────────────────────────────────────

type User struct {
	ID          int
	Identifier  string
	Password    string // bcrypt hash
	DisplayName string
	IsActive    bool
}

func (a *AuthDB) GetUserByIdentifier(identifier string) (*User, error) {
	query := fmt.Sprintf(
		`SELECT id, %s, %s, COALESCE(%s,''), %s FROM %s WHERE %s = ? AND %s = 1`,
		a.identifierColumn, a.passwordColumn, a.displayNameColumn, a.isActiveColumn,
		a.usersTable, a.identifierColumn, a.isActiveColumn,
	)
	row := a.db.QueryRow(query, identifier)
	u := &User{}
	var active int
	if err := row.Scan(&u.ID, &u.Identifier, &u.Password, &u.DisplayName, &active); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	u.IsActive = active == 1
	return u, nil
}

func (a *AuthDB) GetUserByID(id int) (*User, error) {
	query := fmt.Sprintf(
		`SELECT id, %s, %s, COALESCE(%s,''), %s FROM %s WHERE id = ? AND %s = 1`,
		a.identifierColumn, a.passwordColumn, a.displayNameColumn, a.isActiveColumn,
		a.usersTable, a.isActiveColumn,
	)
	row := a.db.QueryRow(query, id)
	u := &User{}
	var active int
	if err := row.Scan(&u.ID, &u.Identifier, &u.Password, &u.DisplayName, &active); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	u.IsActive = active == 1
	return u, nil
}

func (a *AuthDB) CreateUser(identifier, passwordHash, displayName string) (int64, error) {
	query := fmt.Sprintf(
		`INSERT INTO %s (%s, %s, %s) VALUES (?, ?, ?)`,
		a.usersTable, a.identifierColumn, a.passwordColumn, a.displayNameColumn,
	)
	res, err := a.db.Exec(query, identifier, passwordHash, displayName)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (a *AuthDB) AssignRole(userID int, roleName string) error {
	query := fmt.Sprintf(
		`INSERT IGNORE INTO %s (user_id, role_id)
		 SELECT ?, id FROM %s WHERE name = ?`,
		a.userRolesTable, a.rolesTable,
	)
	_, err := a.db.Exec(query, userID, roleName)
	return err
}

// ── Role & permission loading ─────────────────────────────────────────────────

type Permission struct {
	RoleID        int
	ResourceType  string // table | column | row
	Resource      string
	Operations    []string
	Effect        string // allow | deny
	ConditionSQL  string
	Priority      int
}

// LoadUserPermissions returns all permissions for a user (role-based + ACL overrides).
func (a *AuthDB) LoadUserPermissions(userID int) ([]Permission, error) {
	// Role-based permissions
	query := fmt.Sprintf(`
		SELECT p.role_id, p.resource_type, p.resource, p.operations, p.effect,
		       COALESCE(p.condition_sql,''), p.priority
		FROM %s p
		JOIN %s ur ON ur.role_id = p.role_id
		WHERE ur.user_id = ?
		ORDER BY p.priority DESC`, a.permissionsTable, a.userRolesTable)
	
	rows, err := a.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var perms []Permission
	for rows.Next() {
		var p Permission
		var ops string
		if err := rows.Scan(&p.RoleID, &p.ResourceType, &p.Resource, &ops, &p.Effect, &p.ConditionSQL, &p.Priority); err != nil {
			return nil, err
		}
		p.Operations = splitTrimOps(ops)
		perms = append(perms, p)
	}

	// ACL overrides (user-specific, highest priority)
	aclQuery := fmt.Sprintf(`
		SELECT 0, resource_type, resource, operations, effect, COALESCE(condition_sql,'')
		FROM %s WHERE user_id = ?`, a.aclTable)
	
	aclRows, err := a.db.Query(aclQuery, userID)
	if err != nil {
		return nil, err
	}
	defer aclRows.Close()
	for aclRows.Next() {
		var p Permission
		var ops string
		p.Priority = 999 // ACL always wins
		if err := aclRows.Scan(&p.RoleID, &p.ResourceType, &p.Resource, &ops, &p.Effect, &p.ConditionSQL); err != nil {
			return nil, err
		}
		p.Operations = splitTrimOps(ops)
		perms = append(perms, p)
	}

	return perms, nil
}

// LoadPublicResources returns all public resource definitions.
func (a *AuthDB) LoadPublicResources() (map[string][]string, error) {
	query := fmt.Sprintf(`SELECT resource, operations FROM %s`, a.publicResourcesTable)
	rows, err := a.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string][]string{}
	for rows.Next() {
		var res, ops string
		if err := rows.Scan(&res, &ops); err != nil {
			return nil, err
		}
		result[res] = splitTrimOps(ops)
	}
	return result, nil
}

// ── Token operations ──────────────────────────────────────────────────────────

func (a *AuthDB) StoreRefreshToken(userID int, tokenHash string, expiresAt time.Time, ip, ua string) error {
	query := fmt.Sprintf(
		`INSERT INTO %s (user_id, token_hash, expires_at, ip_address, user_agent) VALUES (?,?,?,?,?)`,
		a.tokensTable,
	)
	_, err := a.db.Exec(query, userID, tokenHash, expiresAt, ip, ua)
	return err
}

func (a *AuthDB) ValidateRefreshToken(tokenHash string) (int, error) {
	query := fmt.Sprintf(
		`SELECT user_id FROM %s WHERE token_hash = ? AND revoked = 0 AND expires_at > NOW()`,
		a.tokensTable,
	)
	var userID int
	err := a.db.QueryRow(query, tokenHash).Scan(&userID)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	return userID, err
}

func (a *AuthDB) RevokeRefreshToken(tokenHash string) error {
	query := fmt.Sprintf(`UPDATE %s SET revoked = 1 WHERE token_hash = ?`, a.tokensTable)
	_, err := a.db.Exec(query, tokenHash)
	return err
}

func (a *AuthDB) RevokeAllUserTokens(userID int) error {
	query := fmt.Sprintf(`UPDATE %s SET revoked = 1 WHERE user_id = ?`, a.tokensTable)
	_, err := a.db.Exec(query, userID)
	return err
}

// GetUserRoles returns the list of role names for a user.
func (a *AuthDB) GetUserRoles(userID int) ([]string, error) {
	query := fmt.Sprintf(
		`SELECT r.name FROM %s r JOIN %s ur ON ur.role_id = r.id WHERE ur.user_id = ?`,
		a.rolesTable, a.userRolesTable,
	)
	rows, err := a.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	var roles []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		roles = append(roles, name)
	}
	return roles, rows.Err()
}

// ── helpers ───────────────────────────────────────────────────────────────────

func dsnWithoutDB(driver, dsn, dbName string) string {
	// For MySQL: strip the database name from the DSN
	if driver == "mysql" {
		// DSN format: user:pass@tcp(host:port)/dbname?params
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

func splitStatements(sql string) []string {
	var stmts []string
	for _, s := range strings.Split(sql, ";") {
		// Strip leading comment lines and whitespace
		var lines []string
		for _, line := range strings.Split(s, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed != "" && !strings.HasPrefix(trimmed, "--") {
				lines = append(lines, line)
			}
		}
		s = strings.TrimSpace(strings.Join(lines, "\n"))
		if s != "" {
			stmts = append(stmts, s)
		}
	}
	return stmts
}

func splitTrimOps(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
