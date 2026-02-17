package middleware

import "context"

// Principal represents authenticated user context.
type Principal struct {
	UserID      int64
	Roles       []string
	Permissions map[string]struct{}
	TokenType   string
}

type principalKey struct{}

// WithPrincipal stores principal in context.
func WithPrincipal(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFromContext extracts principal from context.
func PrincipalFromContext(ctx context.Context) (Principal, bool) {
	value, ok := ctx.Value(principalKey{}).(Principal)
	return value, ok
}
