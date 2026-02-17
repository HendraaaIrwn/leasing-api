package middleware

import (
	"net/http"
	"strings"

	"github.com/hendra/honda-api-v1/internal/platform/auth"
	"github.com/hendra/honda-api-v1/internal/platform/httpx"
	"github.com/hendra/honda-api-v1/internal/platform/web"
)

// Authz validates access token and enforces route permission policy.
func Authz(tokens *auth.Service, router *web.Router) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			public, required, found := router.MatchInfo(r.Method, r.URL.Path)
			if !found {
				next.ServeHTTP(w, r)
				return
			}
			if public {
				next.ServeHTTP(w, r)
				return
			}

			bearer := r.Header.Get("Authorization")
			if !strings.HasPrefix(strings.ToLower(bearer), "bearer ") {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing bearer token", nil)
				return
			}

			rawToken := strings.TrimSpace(bearer[len("Bearer "):])
			claims, err := tokens.Parse(rawToken)
			if err != nil {
				httpx.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired token", nil)
				return
			}

			principal := Principal{
				UserID:      claims.Sub,
				Roles:       claims.Roles,
				TokenType:   claims.Typ,
				Permissions: make(map[string]struct{}, len(claims.Permissions)),
			}
			for _, permission := range claims.Permissions {
				principal.Permissions[permission] = struct{}{}
			}

			if required != "" {
				if _, ok := principal.Permissions[required]; !ok {
					httpx.Error(w, http.StatusForbidden, "FORBIDDEN", "insufficient permission", nil)
					return
				}
			}

			next.ServeHTTP(w, r.WithContext(WithPrincipal(r.Context(), principal)))
		})
	}
}
