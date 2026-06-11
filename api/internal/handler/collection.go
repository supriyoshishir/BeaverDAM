package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/service"
)

type CollectionHandler struct {
	coll *service.CollectionService
}

func NewCollectionHandler(coll *service.CollectionService) *CollectionHandler {
	return &CollectionHandler{coll: coll}
}

// POST /api/v1/collections
func (h *CollectionHandler) Create(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	var body struct {
		Name        string     `json:"name"`
		Description string     `json:"description"`
		ParentID    *uuid.UUID `json:"parent_id"`
		IsPublic    bool       `json:"is_public"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if body.Name == "" {
		WriteAPIError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "name is required", nil)
		return
	}

	coll, err := h.coll.Create(r.Context(), rc.TenantID, rc.UserID, service.CreateCollectionInput{
		Name:        body.Name,
		Description: body.Description,
		ParentID:    body.ParentID,
		IsPublic:    body.IsPublic,
	})
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusCreated, coll)
}

// GET /api/v1/collections?flat=true
func (h *CollectionHandler) List(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	nested := r.URL.Query().Get("flat") != "true"

	nodes, err := h.coll.List(r.Context(), rc.TenantID, nested)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, nodes)
}

// GET /api/v1/collections/{id}
func (h *CollectionHandler) Get(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}

	node, err := h.coll.Get(r.Context(), rc.TenantID, id)
	if err != nil {
		h.handleErr(w, err)
		return
	}

	// Paginated assets within the collection.
	limit := parseIntQuery(r, "limit", 50)
	offset := parseIntQuery(r, "offset", 0)
	assets, err := h.coll.GetAssets(r.Context(), rc.TenantID, id, limit, offset)
	if err != nil {
		h.handleErr(w, err)
		return
	}

	WriteData(w, http.StatusOK, map[string]any{
		"collection": node,
		"assets":     assets,
	})
}

// PUT /api/v1/collections/{id}
func (h *CollectionHandler) Update(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Name        *string    `json:"name"`
		Description *string    `json:"description"`
		IsPublic    *bool      `json:"is_public"`
		ParentID    *uuid.UUID `json:"parent_id"`
	}
	if !Decode(w, r, &body) {
		return
	}

	coll, err := h.coll.Update(r.Context(), rc.TenantID, id, service.UpdateCollectionInput{
		Name:        body.Name,
		Description: body.Description,
		IsPublic:    body.IsPublic,
		ParentID:    body.ParentID,
	})
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, coll)
}

// DELETE /api/v1/collections/{id}
func (h *CollectionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.coll.Delete(r.Context(), rc.TenantID, id); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/v1/collections/{id}/assets
func (h *CollectionHandler) AddAssets(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		AssetIDs       []uuid.UUID `json:"asset_ids"`
		SortOrderStart int         `json:"sort_order_start"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if err := h.coll.AddAssets(r.Context(), rc.TenantID, id, body.AssetIDs, body.SortOrderStart); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/v1/collections/{id}/assets
func (h *CollectionHandler) RemoveAssets(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		AssetIDs []uuid.UUID `json:"asset_ids"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if err := h.coll.RemoveAssets(r.Context(), rc.TenantID, id, body.AssetIDs); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PUT /api/v1/collections/{id}/assets/reorder
func (h *CollectionHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		AssetIDs []uuid.UUID `json:"asset_ids"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if err := h.coll.Reorder(r.Context(), rc.TenantID, id, body.AssetIDs); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CollectionHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrCollectionNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	if v := r.URL.Query().Get(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
