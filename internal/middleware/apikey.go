package middleware

import (
	"net/http"
	"strings"

	"github.com/go-crud-api/internal/config"
	"github.com/go-crud-api/internal/controller"
)

// APIKeyMiddleware validates API key authentication
type APIKeyMiddleware struct {
	config    *config.Config
	responder *controller.Responder
}

func NewAPIKeyMiddleware(cfg *config.Config, responder *controller.Responder) *APIKeyMiddleware {
	return &APIKeyMiddleware{config: cfg, responder: responder}
}

func (m *APIKeyMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mode := m.config.GetProperty("apiKeyAuth.mode", "required")
		headerName := m.config.GetProperty("apiKeyAuth.header", "X-API-Key")
		validKeys := m.config.GetProperty("apiKeyAuth.keys", "")

		apiKey := r.Header.Get(headerName)

		if apiKey == "" && mode == "optional" {
			next.ServeHTTP(w, r)
			return
		}

		if apiKey == "" {
			m.responder.Error(w, controller.ErrAuthenticationRequired, "")
			return
		}

		keys := strings.Split(validKeys, ",")
		for _, key := range keys {
			if strings.TrimSpace(key) == apiKey {
				next.ServeHTTP(w, r)
				return
			}
		}

		m.responder.Error(w, controller.ErrAuthenticationFailed, apiKey)
	})
}
