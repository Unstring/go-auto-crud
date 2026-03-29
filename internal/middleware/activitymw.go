package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/go-crud-api/internal/activitylog"
	"github.com/go-crud-api/internal/reqctx"
)

// ActivityMiddleware logs every request to the activity log database asynchronously.
type ActivityMiddleware struct {
	log *activitylog.ActivityLog
}

func NewActivityMiddleware(log *activitylog.ActivityLog) *ActivityMiddleware {
	return &ActivityMiddleware{log: log}
}

func (m *ActivityMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, code: 200}

		next.ServeHTTP(rw, r)

		claims := reqctx.GetClaims(r.Context())

		entry := activitylog.Entry{
			Method:     r.Method,
			IPAddress:  clientIPFrom(r, false),
			UserAgent:  r.Header.Get("User-Agent"),
			StatusCode: rw.code,
			DurationMs: time.Since(start).Milliseconds(),
			Timestamp:  start,
			Identifier: "anonymous",
		}

		if claims != nil {
			uid := claims.UserID
			entry.UserID = &uid
			entry.Identifier = claims.Identifier
		}

		parts := splitPathParts(r.URL.Path)
		if len(parts) >= 2 && parts[0] == "records" {
			entry.Table = parts[1]
			if len(parts) >= 3 {
				entry.RecordID = parts[2]
			}
			entry.Operation = methodToOp(r.Method, len(parts))
		} else {
			entry.Operation = strings.ToLower(r.Method)
		}

		go m.log.Log(entry)
	})
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (sw *statusWriter) WriteHeader(code int) {
	sw.code = code
	sw.ResponseWriter.WriteHeader(code)
}

func methodToOp(method string, parts int) string {
	switch method {
	case http.MethodGet:
		if parts >= 3 {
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
	return strings.ToLower(method)
}
