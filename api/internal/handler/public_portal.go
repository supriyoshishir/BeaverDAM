package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/service"
)

// PublicPortalHandler serves the unauthenticated public collection browser.
// Routes are registered WITHOUT auth middleware (like the /s/{token} share routes).
type PublicPortalHandler struct {
	portal *service.PublicPortalService
}

func NewPublicPortalHandler(portal *service.PublicPortalService) *PublicPortalHandler {
	return &PublicPortalHandler{portal: portal}
}

type publicCollectionDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description *string   `json:"description"`
	AssetCount  int       `json:"asset_count"`
}

// GET /api/v1/public/collections?tenant=<slug>
func (h *PublicPortalHandler) ListCollections(w http.ResponseWriter, r *http.Request) {
	tenantSlug := r.URL.Query().Get("tenant")
	if tenantSlug == "" {
		WriteError(w, http.StatusBadRequest, "tenant query parameter is required")
		return
	}
	name, cols, err := h.portal.ListCollections(r.Context(), tenantSlug)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	out := make([]publicCollectionDTO, 0, len(cols))
	for _, c := range cols {
		out = append(out, publicCollectionDTO{
			ID: c.ID, Name: c.Name, Slug: c.Slug, Description: c.Description, AssetCount: c.AssetCount,
		})
	}
	WriteData(w, http.StatusOK, map[string]any{"tenant_name": name, "collections": out})
}

// GET /api/v1/public/collections/{slug}?tenant=<slug>
func (h *PublicPortalHandler) GetCollection(w http.ResponseWriter, r *http.Request) {
	tenantSlug := r.URL.Query().Get("tenant")
	if tenantSlug == "" {
		WriteError(w, http.StatusBadRequest, "tenant query parameter is required")
		return
	}
	coll, assets, err := h.portal.GetCollection(r.Context(), tenantSlug, r.PathValue("slug"))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, map[string]any{
		"id":          coll.ID,
		"name":        coll.Name,
		"slug":        coll.Slug,
		"description": coll.Description,
		"assets":      assets,
	})
}

func (h *PublicPortalHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrPublicTenantNotFound),
		errors.Is(err, service.ErrPublicCollectionNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
