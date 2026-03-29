package middleware

import (
	"net"
	"net/http"
	"strings"

	"github.com/go-crud-api/internal/config"
	"github.com/go-crud-api/internal/controller"
)

// FirewallMiddleware restricts access by IP address.
// Allowed IPs/CIDRs are loaded from firewall.txt (one per line).
// If firewall.txt is absent or empty, all IPs are allowed.
type FirewallMiddleware struct {
	cfg       *config.Config
	responder *controller.Responder
}

func NewFirewallMiddleware(cfg *config.Config, responder *controller.Responder) *FirewallMiddleware {
	return &FirewallMiddleware{cfg: cfg, responder: responder}
}

func (m *FirewallMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(m.cfg.AllowedIPs) == 0 {
			next.ServeHTTP(w, r) // no list → allow all
			return
		}

		reverseProxy := m.cfg.GetProperty("firewall.reverseProxy", "false") == "true"
		clientIP := clientIPFrom(r, reverseProxy)

		if m.isAllowed(clientIP) {
			next.ServeHTTP(w, r)
			return
		}
		m.responder.Error(w, controller.ErrTemporarilyBlocked, clientIP)
	})
}

func (m *FirewallMiddleware) isAllowed(clientIP string) bool {
	parsed := net.ParseIP(clientIP)
	for _, entry := range m.cfg.AllowedIPs {
		entry = strings.TrimSpace(entry)
		if entry == clientIP {
			return true
		}
		if strings.Contains(entry, "/") {
			_, ipNet, err := net.ParseCIDR(entry)
			if err == nil && parsed != nil && ipNet.Contains(parsed) {
				return true
			}
		}
	}
	return false
}

func clientIPFrom(r *http.Request, reverseProxy bool) string {
	if reverseProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			return strings.TrimSpace(strings.SplitN(xff, ",", 2)[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
