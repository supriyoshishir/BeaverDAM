package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/handler"
	"github.com/beaverdam/beaverdam/internal/service"
)

const claimsKey contextKey = "claims"

// Auth validates the Bearer JWT and stores the claims in context.
// Returns 401 if the token is missing, malformed, or expired.
func Auth(jwt *service.JWTService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			raw, ok := bearerToken(r)
			if !ok {
				handler.WriteError(w, http.StatusUnauthorized, "missing or malformed Authorization header")
				return
			}
			claims, err := jwt.Parse(raw)
			if err != nil {
				handler.WriteError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}
			ctx := context.WithValue(r.Context(), claimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// UserFromContext returns the authenticated user's JWT claims.
func UserFromContext(ctx context.Context) (*service.Claims, bool) {
	c, ok := ctx.Value(claimsKey).(*service.Claims)
	return c, ok
}

// TenantIDFromContext returns the active tenant ID from the JWT.
func TenantIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	c, ok := UserFromContext(ctx)
	if !ok {
		return uuid.Nil, false
	}
	return c.TenantID, true
}

// HasPermission reports whether the authenticated user holds the given permission.
func HasPermission(ctx context.Context, perm string) bool {
	c, ok := UserFromContext(ctx)
	if !ok {
		return false
	}
	for _, p := range c.Permissions {
		if p == perm {
			return true
		}
	}
	return false
}

func bearerToken(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	before, after, found := strings.Cut(h, " ")
	if !found || !strings.EqualFold(before, "bearer") {
		return "", false
	}
	return strings.TrimSpace(after), true
}
