package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
)

// AssetHandler handles all /api/v1/assets/* endpoints.
type AssetHandler struct {
	asset *service.AssetService
}

func NewAssetHandler(asset *service.AssetService) *AssetHandler {
	return &AssetHandler{asset: asset}
}

// ── Upload flow ───────────────────────────────────────────────────────────────

// POST /api/v1/assets/upload-url
func (h *AssetHandler) RequestUploadURL(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}

	var req service.UploadURLRequest
	if !Decode(w, r, &req) {
		return
	}
	if req.Filename == "" || req.ContentType == "" || req.FileSizeBytes <= 0 {
		WriteAPIError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR",
			"filename, content_type, and file_size_bytes are required", nil)
		return
	}

	resp, err := h.asset.RequestUploadURL(r.Context(), tenantID, userID, req)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}
	WriteData(w, http.StatusCreated, resp)
}

// POST /api/v1/assets/{id}/confirm-upload
func (h *AssetHandler) ConfirmUpload(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	assetID, ok := h.parseID(w, r, "id")
	if !ok {
		return
	}

	result, err := h.asset.ConfirmUpload(r.Context(), tenantID, userID, assetID)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}

	resp := map[string]any{"asset": result.Asset}
	if result.DuplicateOf != nil {
		resp["warning"] = "duplicate detected"
		resp["duplicate_of"] = result.DuplicateOf
	}
	WriteData(w, http.StatusOK, resp)
}

// ── List & Detail ─────────────────────────────────────────────────────────────

// GET /api/v1/assets
func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}

	q := r.URL.Query()
	filter := repository.AssetFilter{
		MIMEPrefix: q.Get("mime"),
		Status:     q.Get("status"),
		TagName:    q.Get("tag"),
		SortBy:     q.Get("sort_by"),
		SortOrder:  q.Get("sort_order"),
	}
	if v := q.Get("uploaded_by"); v != "" {
		id, err := uuid.Parse(v)
		if err == nil {
			filter.UploadedBy = &id
		}
	}
	if v := q.Get("collection_id"); v != "" {
		id, err := uuid.Parse(v)
		if err == nil {
			filter.CollectionID = &id
		}
	}

	limit := 50
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}

	page, err := h.asset.ListAssets(r.Context(), tenantID, filter, q.Get("cursor"), limit)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}
	WritePage(w, page.Assets, page.NextCursor, page.HasMore)
}

// GET /api/v1/assets/{id}
func (h *AssetHandler) Get(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	assetID, ok := h.parseID(w, r, "id")
	if !ok {
		return
	}

	detail, err := h.asset.GetAssetDetail(r.Context(), tenantID, assetID)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}
	WriteData(w, http.StatusOK, detail)
}

// ── Delete ────────────────────────────────────────────────────────────────────

// DELETE /api/v1/assets/{id}
func (h *AssetHandler) Delete(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	assetID, ok := h.parseID(w, r, "id")
	if !ok {
		return
	}
	permanent := r.URL.Query().Get("permanent") == "true"

	if err := h.asset.DeleteAsset(r.Context(), tenantID, userID, assetID, permanent); err != nil {
		h.handleAssetError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Versioning ────────────────────────────────────────────────────────────────

// POST /api/v1/assets/{id}/versions
func (h *AssetHandler) RequestVersionUploadURL(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	assetID, ok := h.parseID(w, r, "id")
	if !ok {
		return
	}

	var req service.UploadURLRequest
	if !Decode(w, r, &req) {
		return
	}

	resp, err := h.asset.RequestVersionUploadURL(r.Context(), tenantID, userID, assetID, req)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}
	WriteData(w, http.StatusCreated, resp)
}

// GET /api/v1/assets/{id}/versions
func (h *AssetHandler) ListVersions(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	assetID, ok := h.parseID(w, r, "id")
	if !ok {
		return
	}

	versions, err := h.asset.ListVersions(r.Context(), tenantID, assetID)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}
	WriteData(w, http.StatusOK, versions)
}

// POST /api/v1/assets/{id}/versions/{version}/restore
func (h *AssetHandler) RestoreVersion(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	assetID, ok := h.parseID(w, r, "id")
	if !ok {
		return
	}

	versionStr := r.PathValue("version")
	versionNum, err := strconv.Atoi(versionStr)
	if err != nil || versionNum < 1 {
		WriteError(w, http.StatusBadRequest, "invalid version number")
		return
	}

	newVer, err := h.asset.RestoreVersion(r.Context(), tenantID, userID, assetID, versionNum)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}
	WriteData(w, http.StatusCreated, newVer)
}

// ── Bulk ──────────────────────────────────────────────────────────────────────

// POST /api/v1/assets/bulk/download
func (h *AssetHandler) BulkDownload(w http.ResponseWriter, r *http.Request) {
	tenantID, _, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	var body struct {
		AssetIDs []uuid.UUID `json:"asset_ids"`
	}
	if !Decode(w, r, &body) {
		return
	}

	result, err := h.asset.BulkDownload(r.Context(), tenantID, body.AssetIDs)
	if err != nil {
		h.handleAssetError(w, err)
		return
	}
	WriteData(w, http.StatusOK, result)
}

// POST /api/v1/assets/bulk/delete
func (h *AssetHandler) BulkDelete(w http.ResponseWriter, r *http.Request) {
	tenantID, userID, ok := h.tenantAndUser(w, r)
	if !ok {
		return
	}
	var body struct {
		AssetIDs  []uuid.UUID `json:"asset_ids"`
		Permanent bool        `json:"permanent"`
	}
	if !Decode(w, r, &body) {
		return
	}

	if err := h.asset.BulkDelete(r.Context(), tenantID, userID, body.AssetIDs, body.Permanent); err != nil {
		h.handleAssetError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func (h *AssetHandler) tenantAndUser(w http.ResponseWriter, r *http.Request) (tenantID, userID uuid.UUID, ok bool) {
	tenantID, okT := repository.TenantIDFrom(r.Context())
	userID, okU := repository.UserIDFrom(r.Context())
	if !okT || !okU {
		WriteError(w, http.StatusUnauthorized, "no auth context")
		return uuid.Nil, uuid.Nil, false
	}
	return tenantID, userID, true
}

func (h *AssetHandler) parseID(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	raw := r.PathValue(key)
	id, err := uuid.Parse(raw)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid "+key)
		return uuid.Nil, false
	}
	return id, true
}

func (h *AssetHandler) handleAssetError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrAssetNotFound),
		errors.Is(err, service.ErrVersionNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrUnsupportedMIME):
		WriteAPIError(w, http.StatusUnprocessableEntity, "UNSUPPORTED_MIME", err.Error(), nil)
	case errors.Is(err, service.ErrQuotaExceeded):
		WriteAPIError(w, http.StatusUnprocessableEntity, "QUOTA_EXCEEDED", err.Error(), nil)
	case errors.Is(err, service.ErrBlobNotFound):
		WriteAPIError(w, http.StatusUnprocessableEntity, "BLOB_NOT_FOUND", err.Error(), nil)
	case errors.Is(err, service.ErrBulkLimitExceeded),
		errors.Is(err, service.ErrBulkSizeExceeded):
		WriteAPIError(w, http.StatusUnprocessableEntity, "BULK_LIMIT", err.Error(), nil)
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
