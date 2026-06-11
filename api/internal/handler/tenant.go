package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/service"
)

// TenantHandler serves the current tenant's settings + usage stats.
type TenantHandler struct {
	tenant *service.TenantService
}

func NewTenantHandler(tenant *service.TenantService) *TenantHandler {
	return &TenantHandler{tenant: tenant}
}

type tenantDTO struct {
	ID                uuid.UUID       `json:"id"`
	Name              string          `json:"name"`
	Slug              string          `json:"slug"`
	Plan              string          `json:"plan"`
	StorageLimitBytes int64           `json:"storage_limit_bytes"`
	StorageUsedBytes  int64           `json:"storage_used_bytes"`
	Settings          json.RawMessage `json:"settings"`
	CreatedAt         time.Time       `json:"created_at"`
}

func toTenantDTO(t *domain.Tenant) tenantDTO {
	settings := t.Settings
	if len(settings) == 0 {
		settings = json.RawMessage(`{}`)
	}
	return tenantDTO{
		ID: t.ID, Name: t.Name, Slug: t.Slug, Plan: t.Plan,
		StorageLimitBytes: t.StorageLimitBytes, StorageUsedBytes: t.StorageUsedBytes,
		Settings: settings, CreatedAt: t.CreatedAt,
	}
}

// GET /api/v1/tenant
func (h *TenantHandler) Get(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	t, err := h.tenant.Get(r.Context(), rc.TenantID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, toTenantDTO(t))
}

// PUT /api/v1/tenant
func (h *TenantHandler) Update(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	var body struct {
		Name     *string         `json:"name"`
		Settings json.RawMessage `json:"settings"`
	}
	if !Decode(w, r, &body) {
		return
	}
	t, err := h.tenant.Update(r.Context(), rc.TenantID, body.Name, body.Settings)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, toTenantDTO(t))
}

// GET /api/v1/tenant/stats
func (h *TenantHandler) Stats(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	stats, err := h.tenant.Stats(r.Context(), rc.TenantID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, stats)
}

func (h *TenantHandler) handleErr(w http.ResponseWriter, err error) {
	if errors.Is(err, service.ErrTenantNotFound) {
		WriteError(w, http.StatusNotFound, err.Error())
		return
	}
	WriteError(w, http.StatusInternalServerError, "internal error")
}
