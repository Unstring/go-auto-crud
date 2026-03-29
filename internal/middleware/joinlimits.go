package middleware

import (
	"net/http"
	"strings"

	"github.com/go-crud-api/internal/config"
	"github.com/go-crud-api/internal/controller"
)

// JoinLimitsMiddleware enforces limits on join parameters to prevent scraping
// Config keys:
//   joinLimits.depth   — max nesting depth of joins (default 3)
//   joinLimits.tables  — max number of joined tables per request (default 5)
//   joinLimits.records — max records fetched per joined table (default 25)
type JoinLimitsMiddleware struct {
	config    *config.Config
	responder *controller.Responder
}

func NewJoinLimitsMiddleware(cfg *config.Config, responder *controller.Responder) *JoinLimitsMiddleware {
	return &JoinLimitsMiddleware{config: cfg, responder: responder}
}

func (m *JoinLimitsMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		joins := r.URL.Query()["join"]
		if len(joins) == 0 {
			next.ServeHTTP(w, r)
			return
		}

		maxDepth := m.config.GetPropertyInt("joinLimits.depth", 3)
		maxTables := m.config.GetPropertyInt("joinLimits.tables", 5)

		// Count total unique tables and max depth across all join params
		totalTables := 0
		for _, joinStr := range joins {
			tables := strings.Split(joinStr, ",")
			depth := len(tables)
			if depth > maxDepth {
				m.responder.Error(w, controller.ErrOperationForbidden, "join depth exceeds limit")
				return
			}
			totalTables += depth
		}

		if totalTables > maxTables {
			m.responder.Error(w, controller.ErrOperationForbidden, "join tables exceed limit")
			return
		}

		next.ServeHTTP(w, r)
	})
}
