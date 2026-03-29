package middleware

import (
	"net/http"
	"strings"

	"github.com/go-crud-api/internal/auth"
	"github.com/go-crud-api/internal/controller"
	"github.com/go-crud-api/internal/reqctx"
)

// AuthMiddleware validates the JWT and loads permissions + enforcer into context.
// Routes under /auth/* are always public (login/register/refresh).
type AuthMiddleware struct {
	authDB   *auth.AuthDB
	jwt      *auth.JWTService
	resp     *controller.Responder
	required bool // if true, unauthenticated requests to /records/* are rejected
}

func NewAuthMiddleware(authDB *auth.AuthDB, jwt *auth.JWTService, resp *controller.Responder, required bool) *AuthMiddleware {
	return &AuthMiddleware{authDB: authDB, jwt: jwt, resp: resp, required: required}
}

func (m *AuthMiddleware) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// /auth/login, /auth/register, /auth/refresh are always public.
		// /auth/me and /auth/logout need the token parsed (but not required).
		isAuthRoute := strings.HasPrefix(r.URL.Path, "/auth/")
		isPublicAuthRoute := isAuthRoute &&
			(strings.HasSuffix(r.URL.Path, "/login") ||
				strings.HasSuffix(r.URL.Path, "/register") ||
				strings.HasSuffix(r.URL.Path, "/refresh"))

		// Extract Bearer token
		var claims *auth.Claims
		for _, h := range []string{"Authorization", "X-Authorization"} {
			if v := r.Header.Get(h); strings.HasPrefix(v, "Bearer ") {
				if c, err := m.jwt.Validate(strings.TrimPrefix(v, "Bearer ")); err == nil {
					claims = c
					break
				}
			}
		}

		// Public auth routes (login/register/refresh) — pass through without auth check
		if isPublicAuthRoute {
			next.ServeHTTP(w, r)
			return
		}

		// Metadata routes are always public regardless of authRequired
		isMetaRoute := r.URL.Path == "/status" || r.URL.Path == "/openapi"

		// Non-public routes: enforce authRequired
		if m.required && claims == nil && !isMetaRoute {
			m.resp.Error(w, controller.ErrAuthenticationRequired, "")
			return
		}

		ctx := r.Context()
		if claims != nil {
			perms, err := m.authDB.LoadUserPermissions(claims.UserID)
			if err != nil {
				m.resp.Error(w, controller.ErrUnknown, err.Error())
				return
			}
			public, _ := m.authDB.LoadPublicResources()
			enforcer := auth.NewEnforcer(perms, public)
			ctx = reqctx.SetClaims(ctx, claims)
			ctx = reqctx.SetEnforcer(ctx, enforcer)
		} else {
			public, _ := m.authDB.LoadPublicResources()
			ctx = reqctx.SetEnforcer(ctx, auth.NewEnforcer(nil, public))
		}

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
