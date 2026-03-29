package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/go-crud-api/internal/config"
	"github.com/go-crud-api/internal/controller"
)

// contextKey is used for request context values
type contextKey string

const (
	ContextKeyAllowedTables  contextKey = "auth.allowedTables"
	ContextKeyAllowedColumns contextKey = "auth.allowedColumns"
	ContextKeyDeniedTables   contextKey = "auth.deniedTables"
	ContextKeyDeniedColumns  contextKey = "auth.deniedColumns"
)

// AuthorizationMiddleware enforces table/column/operation permissions
// Config keys:
//   authorization.allowedTables  — comma-separated list of tables allowed (empty = all)
//   authorization.deniedTables   — comma-separated list of tables denied
//   authorization.allowedColumns — comma-separated "table.column" pairs allowed (empty = all)
//   authorization.deniedColumns  — comma-separated "table.column" pairs denied
//   authorization.allowedOperations — comma-separated: create,read,update,delete,list,increment
//   authorization.deniedOperations  — comma-separated operations to deny
type AuthorizationMiddleware struct {
	config    *config.Config
	responder *controller.Responder
}

func NewAuthorizationMiddleware(cfg *config.Config, responder *controller.Responder) *AuthorizationMiddleware {
	return &AuthorizationMiddleware{config: cfg, responder: responder}
}

func (m *AuthorizationMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Extract table from path: /records/{table}[/{id}]
		parts := splitPathParts(r.URL.Path)
		if len(parts) < 2 || parts[0] != "records" {
			next.ServeHTTP(w, r)
			return
		}
		tableName := parts[1]

		// Check denied tables
		deniedTables := m.config.GetProperty("authorization.deniedTables", "")
		if deniedTables != "" {
			for _, t := range splitTrimStr(deniedTables) {
				if strings.EqualFold(t, tableName) {
					m.responder.Error(w, controller.ErrOperationForbidden, "")
					return
				}
			}
		}

		// Check allowed tables (if set, only these are accessible)
		allowedTables := m.config.GetProperty("authorization.allowedTables", "")
		if allowedTables != "" {
			found := false
			for _, t := range splitTrimStr(allowedTables) {
				if strings.EqualFold(t, tableName) {
					found = true
					break
				}
			}
			if !found {
				m.responder.Error(w, controller.ErrOperationForbidden, "")
				return
			}
		}

		// Check operation permissions
		op := httpMethodToOperation(r.Method, len(parts))
		deniedOps := m.config.GetProperty("authorization.deniedOperations", "")
		if deniedOps != "" {
			for _, o := range splitTrimStr(deniedOps) {
				if strings.EqualFold(o, op) {
					m.responder.Error(w, controller.ErrOperationForbidden, "")
					return
				}
			}
		}

		allowedOps := m.config.GetProperty("authorization.allowedOperations", "")
		if allowedOps != "" {
			found := false
			for _, o := range splitTrimStr(allowedOps) {
				if strings.EqualFold(o, op) {
					found = true
					break
				}
			}
			if !found {
				m.responder.Error(w, controller.ErrOperationForbidden, "")
				return
			}
		}

		// Store allowed/denied columns in context for downstream use
		ctx := r.Context()
		if v := m.config.GetProperty("authorization.allowedColumns", ""); v != "" {
			ctx = context.WithValue(ctx, ContextKeyAllowedColumns, buildColumnSet(tableName, v))
		}
		if v := m.config.GetProperty("authorization.deniedColumns", ""); v != "" {
			ctx = context.WithValue(ctx, ContextKeyDeniedColumns, buildColumnSet(tableName, v))
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetAllowedColumns returns the set of allowed columns for a table from context (nil = all allowed)
func GetAllowedColumns(ctx context.Context, tableName string) map[string]bool {
	if v := ctx.Value(ContextKeyAllowedColumns); v != nil {
		if m, ok := v.(map[string]bool); ok {
			return m
		}
	}
	return nil
}

// GetDeniedColumns returns the set of denied columns for a table from context
func GetDeniedColumns(ctx context.Context, tableName string) map[string]bool {
	if v := ctx.Value(ContextKeyDeniedColumns); v != nil {
		if m, ok := v.(map[string]bool); ok {
			return m
		}
	}
	return nil
}

func buildColumnSet(tableName, spec string) map[string]bool {
	result := map[string]bool{}
	for _, entry := range splitTrimStr(spec) {
		if strings.Contains(entry, ".") {
			parts := strings.SplitN(entry, ".", 2)
			if strings.EqualFold(parts[0], tableName) || parts[0] == "*" {
				result[parts[1]] = true
			}
		} else {
			result[entry] = true
		}
	}
	return result
}

func httpMethodToOperation(method string, pathParts int) string {
	switch method {
	case http.MethodGet:
		if pathParts >= 3 {
			return "read"
		}
		return "list"
	case http.MethodPost:
		return "create"
	case http.MethodPut:
		return "update"
	case http.MethodDelete:
		return "delete"
	case http.MethodPatch:
		return "increment"
	}
	return method
}

func splitPathParts(path string) []string {
	var parts []string
	for _, p := range strings.Split(strings.Trim(path, "/"), "/") {
		if p != "" {
			parts = append(parts, p)
		}
	}
	return parts
}

func splitTrimStr(s string) []string {
	var result []string
	for _, p := range strings.Split(s, ",") {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
