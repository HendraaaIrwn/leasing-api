package middleware

import (
	"fmt"
	"net/http"

	"github.com/hendra/honda-api-v1/internal/platform/httpx"
)

// Recovery traps panics and returns a consistent internal error response.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				httpx.Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", fmt.Sprintf("panic: %v", rec), nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}
