package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-crud-api/internal/config"
	"github.com/go-crud-api/internal/controller"
)

// PageLimitsMiddleware enforces pagination limits to prevent database scraping
// Config keys:
//   pageLimits.pages   — max page number allowed (default 10, 0 = unlimited)
//   pageLimits.records — max records per page / max size (default 25, 0 = unlimited)
type PageLimitsMiddleware struct {
	config    *config.Config
	responder *controller.Responder
}

func NewPageLimitsMiddleware(cfg *config.Config, responder *controller.Responder) *PageLimitsMiddleware {
	return &PageLimitsMiddleware{config: cfg, responder: responder}
}

func (m *PageLimitsMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		maxPages := m.config.GetPropertyInt("pageLimits.pages", 10)
		maxRecords := m.config.GetPropertyInt("pageLimits.records", 25)

		q := r.URL.Query()

		// Enforce page limit
		if pages, ok := q["page"]; ok && len(pages) > 0 && maxPages > 0 {
			parts := strings.SplitN(pages[0], ",", 2)
			pageNum, _ := strconv.Atoi(parts[0])
			if pageNum > maxPages {
				m.responder.Error(w, controller.ErrPaginationForbidden, "")
				return
			}
		}

		// Enforce records-per-page limit
		if maxRecords > 0 {
			// Check ?size=N
			if sizes, ok := q["size"]; ok && len(sizes) > 0 {
				sz, _ := strconv.Atoi(sizes[0])
				if sz > maxRecords {
					// Clamp to max rather than reject
					newQ := r.URL.Query()
					newQ.Set("size", strconv.Itoa(maxRecords))
					r.URL.RawQuery = newQ.Encode()
				}
			}

			// Check page size in ?page=N,SIZE
			if pages, ok := q["page"]; ok && len(pages) > 0 {
				parts := strings.SplitN(pages[0], ",", 2)
				if len(parts) == 2 {
					sz, _ := strconv.Atoi(parts[1])
					if sz > maxRecords {
						newQ := r.URL.Query()
						newQ.Set("page", parts[0]+","+strconv.Itoa(maxRecords))
						r.URL.RawQuery = newQ.Encode()
					}
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}
