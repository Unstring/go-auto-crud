package middleware

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/go-crud-api/internal/config"
	"github.com/go-crud-api/internal/controller"
)

// CORSMiddleware handles CORS headers.
// Allowed origins are loaded from cors.txt (one per line).
// If cors.txt is absent or empty, all origins are allowed ("*" behaviour).
type CORSMiddleware struct {
	cfg       *config.Config
	responder *controller.Responder
}

func NewCORSMiddleware(cfg *config.Config, responder *controller.Responder) *CORSMiddleware {
	return &CORSMiddleware{cfg: cfg, responder: responder}
}

func (m *CORSMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin != "" && !m.isAllowed(origin) {
			m.responder.Error(w, controller.ErrOriginForbidden, origin)
			return
		}

		if r.Method == http.MethodOptions {
			m.preflight(w, origin)
			return
		}

		if origin != "" {
			m.addOriginHeaders(w, origin)
		}
		next.ServeHTTP(w, r)
	})
}

// isAllowed checks origin against cfg.AllowedOrigins.
// An empty list means allow all ("*").
func (m *CORSMiddleware) isAllowed(origin string) bool {
	if len(m.cfg.AllowedOrigins) == 0 {
		return true // no list → allow all
	}
	lower := strings.ToLower(origin)
	for _, pattern := range m.cfg.AllowedOrigins {
		pattern = strings.ToLower(strings.TrimSpace(pattern))
		if pattern == "*" {
			return true
		}
		// Support wildcard subdomains: *.example.com
		re := "^" + strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, `.*`) + "$"
		if matched, _ := regexp.MatchString(re, lower); matched {
			return true
		}
	}
	return false
}

func (m *CORSMiddleware) addOriginHeaders(w http.ResponseWriter, origin string) {
	if m.cfg.GetProperty("cors.allowCredentials", "true") == "true" {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
}

func (m *CORSMiddleware) preflight(w http.ResponseWriter, origin string) {
	allowHeaders := m.cfg.GetProperty("cors.allowHeaders", "Content-Type, X-XSRF-TOKEN, X-Authorization, X-API-Key")
	if m.cfg.Debug {
		allowHeaders += ", X-Exception-Name, X-Exception-Message, X-Exception-File"
	}
	w.Header().Set("Access-Control-Allow-Headers", allowHeaders)
	w.Header().Set("Access-Control-Allow-Methods", m.cfg.GetProperty("cors.allowMethods", "OPTIONS, GET, PUT, POST, DELETE, PATCH"))
	w.Header().Set("Access-Control-Max-Age", m.cfg.GetProperty("cors.maxAge", "1728000"))

	if m.cfg.GetProperty("cors.allowCredentials", "true") == "true" {
		w.Header().Set("Access-Control-Allow-Credentials", "true")
	}

	exposeHeaders := m.cfg.GetProperty("cors.exposeHeaders", "")
	if m.cfg.Debug {
		extra := "X-Exception-Name, X-Exception-Message, X-Exception-File"
		if exposeHeaders != "" {
			exposeHeaders += ", " + extra
		} else {
			exposeHeaders = extra
		}
	}
	if exposeHeaders != "" {
		w.Header().Set("Access-Control-Expose-Headers", exposeHeaders)
	}

	if origin != "" {
		m.addOriginHeaders(w, origin)
	}
	w.WriteHeader(http.StatusOK)
}
