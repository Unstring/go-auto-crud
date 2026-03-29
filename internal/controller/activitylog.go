package controller

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-crud-api/internal/activitylog"
	"github.com/go-crud-api/internal/reqctx"
)

// ActivityLogController handles GET /activity-log
type ActivityLogController struct {
	log       *activitylog.ActivityLog
	responder *Responder
}

func NewActivityLogController(log *activitylog.ActivityLog, responder *Responder) *ActivityLogController {
	return &ActivityLogController{log: log, responder: responder}
}

func (c *ActivityLogController) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		c.responder.Error(w, ErrOperationNotSupported, r.Method)
		return
	}

	// Only superadmin/admin can query logs
	claims := reqctx.GetClaims(r.Context())
	if claims == nil {
		c.responder.Error(w, ErrAuthenticationRequired, "")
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
		c.responder.Error(w, ErrOperationForbidden, "")
		return
	}

	q := r.URL.Query()

	// Parse time range (default: last 30 days)
	now := time.Now()
	from := now.AddDate(0, -1, 0)
	to := now

	if v := q.Get("from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			from = t
		} else if t, err := time.Parse("2006-01-02", v); err == nil {
			from = t
		}
	}
	if v := q.Get("to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			to = t
		} else if t, err := time.Parse("2006-01-02", v); err == nil {
			to = t.Add(24*time.Hour - time.Second)
		}
	}

	var userID *int
	if v := q.Get("user_id"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			userID = &n
		}
	}

	tableFilter := q.Get("table")

	limit := 100
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 1000 {
			limit = n
		}
	}

	entries, err := c.log.Query(from, to, userID, tableFilter, limit)
	if err != nil {
		c.responder.ErrorWithException(w, ErrUnknown, err.Error(), err)
		return
	}
	if entries == nil {
		entries = []map[string]interface{}{}
	}

	c.responder.Success(w, map[string]interface{}{
		"records": entries,
		"from":    from.Format(time.RFC3339),
		"to":      to.Format(time.RFC3339),
		"count":   len(entries),
	})
}
