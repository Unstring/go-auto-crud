package controller

import (
	"net/http"

	"github.com/go-crud-api/internal/auth"
	"github.com/go-crud-api/internal/record"
	"github.com/go-crud-api/internal/reqctx"
)

// SyncController handles POST /auth/sync
// It re-reflects the main database schema and updates auth_permissions
// so every current table has the correct permission entries per role.
type SyncController struct {
	authDB     *auth.AuthDB
	reflection *record.ReflectionCache
	responder  *Responder
}

func NewSyncController(authDB *auth.AuthDB, reflection *record.ReflectionCache, responder *Responder) *SyncController {
	return &SyncController{authDB: authDB, reflection: reflection, responder: responder}
}

func (sc *SyncController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		sc.responder.Error(w, ErrOperationNotSupported, r.Method)
		return
	}

	// Only superadmin/admin can trigger a sync
	claims := reqctx.GetClaims(r.Context())
	if claims == nil {
		sc.responder.Error(w, ErrAuthenticationRequired, "")
		return
	}
	isAdmin := false
	for _, role := range claims.Roles {
		if role == "superadmin" || role == "admin" {
			isAdmin = true
			break
		}
	}
	if !isAdmin {
		sc.responder.Error(w, ErrOperationForbidden, "")
		return
	}

	// Refresh the reflection cache so we see the latest schema
	if err := sc.reflection.Refresh(); err != nil {
		sc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
		return
	}

	tableNames := sc.reflection.GetTableNames()
	result, err := sc.authDB.SyncSchema(tableNames)
	if err != nil {
		sc.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
		return
	}

	sc.responder.Success(w, map[string]interface{}{
		"message":        "schema sync complete",
		"tables_added":   result.TablesAdded,
		"tables_removed": result.TablesRemoved,
		"perms_upserted": result.PermsUpserted,
		"total_tables":   len(tableNames),
	})
}
