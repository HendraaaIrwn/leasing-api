package web

import "net/http"

// Middleware wraps HTTP handlers.
type Middleware func(http.Handler) http.Handler

// Chain applies middleware in declared order.
func Chain(handler http.Handler, middlewares ...Middleware) http.Handler {
	wrapped := handler
	for i := len(middlewares) - 1; i >= 0; i-- {
		wrapped = middlewares[i](wrapped)
	}
	return wrapped
}
