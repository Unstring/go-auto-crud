// Package reqctx holds request-scoped context keys and accessors shared
// between the middleware and controller layers, breaking the import cycle.
package reqctx

import (
	"context"

	"github.com/go-crud-api/internal/auth"
)

type key string

const (
	keyClaims   key = "auth.claims"
	keyEnforcer key = "auth.enforcer"
)

// SetClaims stores JWT claims in the context.
func SetClaims(ctx context.Context, c *auth.Claims) context.Context {
	return context.WithValue(ctx, keyClaims, c)
}

// GetClaims retrieves JWT claims from the context (nil if unauthenticated).
func GetClaims(ctx context.Context) *auth.Claims {
	v, _ := ctx.Value(keyClaims).(*auth.Claims)
	return v
}

// SetEnforcer stores the permission enforcer in the context.
func SetEnforcer(ctx context.Context, e *auth.Enforcer) context.Context {
	return context.WithValue(ctx, keyEnforcer, e)
}

// GetEnforcer retrieves the permission enforcer from the context.
func GetEnforcer(ctx context.Context) *auth.Enforcer {
	v, _ := ctx.Value(keyEnforcer).(*auth.Enforcer)
	return v
}
