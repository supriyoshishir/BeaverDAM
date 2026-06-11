package handler

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/repository"
)

// reqContext bundles the per-request identity extracted from the JWT (via the
// TenantContext middleware) for convenient use inside handlers.
type reqContext struct {
	TenantID uuid.UUID
	UserID   uuid.UUID
	RoleName string
}

// IsExternal reports whether the caller holds the external_viewer role.
func (rc reqContext) IsExternal() bool {
	return rc.RoleName == "external_viewer"
}

// requireAuth pulls tenant/user/role out of context, writing 401 if absent.
func requireAuth(w http.ResponseWriter, r *http.Request) (reqContext, bool) {
	tenantID, okT := repository.TenantIDFrom(r.Context())
	userID, okU := repository.UserIDFrom(r.Context())
	if !okT || !okU {
		WriteError(w, http.StatusUnauthorized, "no auth context")
		return reqContext{}, false
	}
	return reqContext{
		TenantID: tenantID,
		UserID:   userID,
		RoleName: repository.RoleNameFrom(r.Context()),
	}, true
}

// parsePathID parses a UUID path value, writing 400 on failure.
func parsePathID(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(key))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid "+key)
		return uuid.Nil, false
	}
	return id, true
}
