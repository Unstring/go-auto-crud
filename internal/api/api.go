package api

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-crud-api/internal/activitylog"
	"github.com/go-crud-api/internal/auth"
	"github.com/go-crud-api/internal/cache"
	"github.com/go-crud-api/internal/config"
	"github.com/go-crud-api/internal/controller"
	"github.com/go-crud-api/internal/database"
	"github.com/go-crud-api/internal/middleware"
	"github.com/go-crud-api/internal/record"
)

// API is the main application handler
type API struct {
	handler http.Handler
}

// New creates a new API instance from config
func New(cfg *config.Config) (*API, error) {
	// ── Main database ─────────────────────────────────────────────────────────
	db, err := database.NewDB(database.DBConfig{
		Driver:           cfg.Driver,
		Address:          cfg.Address,
		Port:             cfg.Port,
		Database:         cfg.Database,
		Username:         cfg.Username,
		Password:         cfg.Password,
		Command:          cfg.Command,
		Tables:           cfg.Tables,
		Mapping:          cfg.Mapping,
		GeometrySRID:     cfg.GeometrySRID,
		PoolMaxOpen:      cfg.PoolMaxOpen,
		PoolMaxIdle:      cfg.PoolMaxIdle,
		PoolMaxLife:      cfg.PoolMaxLife,
		SoftDelete:       cfg.SoftDelete,
		SoftDeleteColumn: cfg.SoftDeleteColumn,
	})
	if err != nil {
		return nil, err
	}

	_ = cache.New(cfg.CacheType)

	reflection, err := record.NewReflectionCache(db)
	if err != nil {
		return nil, err
	}

	svc := record.NewService(db, reflection)
	responder := controller.NewResponder(cfg.Debug)

	// ── Auth database ─────────────────────────────────────────────────────────
	var authDB *auth.AuthDB
	var jwtSvc *auth.JWTService

	if cfg.AuthEnabled {
		authDSN := buildAuthDSN(cfg)
		authCfg := auth.AuthConfig{
			UsersTable:          cfg.AuthUsersTable,
			RolesTable:          cfg.AuthRolesTable,
			UserRolesTable:      cfg.AuthUserRolesTable,
			PermissionsTable:    cfg.AuthPermissionsTable,
			ACLTable:            cfg.AuthACLTable,
			PublicResourcesTable: cfg.AuthPublicResourcesTable,
			TokensTable:         cfg.AuthTokensTable,
			IdentifierColumn:  cfg.AuthIdentifierColumn,
			PasswordColumn:    cfg.AuthPasswordColumn,
			DisplayNameColumn: cfg.AuthDisplayNameColumn,
			IsActiveColumn:    cfg.AuthIsActiveColumn,
			DefaultAdminUser:     cfg.AuthDefaultAdminUser,
			DefaultAdminPassword: cfg.AuthDefaultAdminPassword,
			DefaultAdminRole:     cfg.AuthDefaultAdminRole,
		}
		authDB, err = auth.NewAuthDB(cfg.Driver, authDSN, cfg.AuthDatabase, authCfg)
		if err != nil {
			return nil, fmt.Errorf("auth db: %w", err)
		}
		secret := cfg.JWTSecret
		if secret == "" {
			secret = "change-me-in-production-use-env-var"
		}
		jwtSvc = auth.NewJWTService(secret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL, "go-crud-api")
	}

	// ── Activity log database ─────────────────────────────────────────────────
	var actLog *activitylog.ActivityLog

	if cfg.ActivityLogEnabled {
		actDSN := buildActivityDSN(cfg)
		partition := activitylog.Partition(cfg.ActivityLogPartition)
		if partition != activitylog.PartitionDaily && partition != activitylog.PartitionWeekly {
			partition = activitylog.PartitionMonthly
		}
		actLog, err = activitylog.NewActivityLog(cfg.Driver, actDSN, cfg.ActivityLogDatabase, partition, cfg.ActivityLogTablePrefix)
		if err != nil {
			return nil, fmt.Errorf("activity log db: %w", err)
		}
	}

	// ── Router ────────────────────────────────────────────────────────────────
	mux := http.NewServeMux()
	basePath := strings.TrimRight(cfg.BasePath, "/")

	// Auth routes (always registered when auth is enabled)
	if cfg.AuthEnabled && authDB != nil && jwtSvc != nil {
		ac := controller.NewAuthController(authDB, jwtSvc, responder, cfg.AuthMinPasswordLength)
		mux.Handle(basePath+cfg.AuthLoginRoute, ac)
		mux.Handle(basePath+cfg.AuthRegisterRoute, ac)
		mux.Handle(basePath+cfg.AuthMeRoute, ac)
		mux.Handle(basePath+cfg.AuthRefreshRoute, ac)
		mux.Handle(basePath+cfg.AuthLogoutRoute, ac)

		// Schema sync route
		sc := controller.NewSyncController(authDB, reflection, responder)
		mux.Handle(basePath+cfg.AuthSyncRoute, sc)
	}

	// Activity log query route
	if cfg.ActivityLogEnabled && actLog != nil {
		alc := controller.NewActivityLogController(actLog, responder)
		mux.Handle(basePath+cfg.ActivityLogRoute, alc)
	}

	// Data controllers
	for _, ctrl := range cfg.Controllers {
		switch ctrl {
		case "records":
			rc := controller.NewRecordController(svc, responder)
			mux.Handle(basePath+cfg.RecordsRoute+"/", rc)
		case "status":
			sc := controller.NewStatusController(svc, responder)
			mux.Handle(basePath+cfg.StatusRoute, sc)
		case "openapi":
			oc := controller.NewOpenAPIController(reflection, responder, cfg.OpenAPIBase, cfg.BasePath)
			mux.Handle(basePath+cfg.OpenAPIRoute, oc)
		}
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		responder.Error(w, controller.ErrRouteNotFound, r.URL.Path)
	})

	// ── Middleware stack (outermost first in cfg.Middlewares list) ────────────
	var handler http.Handler = mux

	// Activity log wraps everything (innermost, runs after auth sets context)
	if cfg.ActivityLogEnabled && actLog != nil {
		handler = middleware.NewActivityMiddleware(actLog).Handle(handler)
	}

	// Auth middleware (validates JWT, loads enforcer into context)
	if cfg.AuthEnabled && authDB != nil && jwtSvc != nil {
		handler = middleware.NewAuthMiddleware(authDB, jwtSvc, responder, cfg.AuthRequired).Handle(handler)
	}

	// User-configured middlewares
	for i := len(cfg.Middlewares) - 1; i >= 0; i-- {
		switch cfg.Middlewares[i] {
		case "cors":
			handler = middleware.NewCORSMiddleware(cfg, responder).Handle(handler)
		case "firewall":
			handler = middleware.NewFirewallMiddleware(cfg, responder).Handle(handler)
		case "apiKeyAuth":
			handler = middleware.NewAPIKeyMiddleware(cfg, responder).Handle(handler)
		case "authorization":
			handler = middleware.NewAuthorizationMiddleware(cfg, responder).Handle(handler)
		case "joinLimits":
			handler = middleware.NewJoinLimitsMiddleware(cfg, responder).Handle(handler)
		case "pageLimits":
			handler = middleware.NewPageLimitsMiddleware(cfg, responder).Handle(handler)
		}
	}

	return &API{handler: handler}, nil
}

func (a *API) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.handler.ServeHTTP(w, r)
}

// ── DSN builders for secondary databases ─────────────────────────────────────

func buildAuthDSN(cfg *config.Config) string {
	return buildDSN(cfg.Driver, cfg.Address, cfg.Port, cfg.AuthDatabase, cfg.Username, cfg.Password)
}

func buildActivityDSN(cfg *config.Config) string {
	return buildDSN(cfg.Driver, cfg.Address, cfg.Port, cfg.ActivityLogDatabase, cfg.Username, cfg.Password)
}

func buildDSN(driver, address string, port int, dbName, username, password string) string {
	switch driver {
	case "mysql":
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=true&multiStatements=true",
			username, password, address, port, dbName)
	case "pgsql", "postgres":
		return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			address, port, username, password, dbName)
	}
	return ""
}
