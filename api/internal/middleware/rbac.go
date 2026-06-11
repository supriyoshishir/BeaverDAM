package middleware

import (
	"net/http"

	"github.com/beaverdam/beaverdam/internal/handler"
)

// RequirePermission returns a middleware that enforces a single permission code.
// Must run after Auth middleware (needs claims in context).
func RequirePermission(perm string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !HasPermission(r.Context(), perm) {
				handler.WriteError(w, http.StatusForbidden, "permission denied: "+perm)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Chain applies a list of middleware in order (outermost first).
func Chain(middlewares ...func(http.Handler) http.Handler) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		for i := len(middlewares) - 1; i >= 0; i-- {
			next = middlewares[i](next)
		}
		return next
	}
}
