package middleware

import (
	"net/http"

	"github.com/beaverdam/beaverdam/internal/handler"
	"github.com/beaverdam/beaverdam/internal/repository"
)

// TenantContext reads the tenant_id from JWT claims and stores it via the
// repository context helper so downstream repo calls can use it for RLS.
// Must run after Auth middleware.
func TenantContext() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := UserFromContext(r.Context())
			if !ok {
				handler.WriteError(w, http.StatusUnauthorized, "no auth context")
				return
			}
			ctx := repository.WithTenantID(r.Context(), claims.TenantID)
			ctx = repository.WithUserID(ctx, claims.UserID)
			ctx = repository.WithRoleName(ctx, claims.RoleName)
			ctx = repository.WithPermissions(ctx, claims.Permissions)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
