package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/service"
)

type ShareLinkHandler struct {
	share *service.ShareLinkService
}

func NewShareLinkHandler(s *service.ShareLinkService) *ShareLinkHandler {
	return &ShareLinkHandler{share: s}
}

// ── Authenticated management ──────────────────────────────────────────────────

// POST /api/v1/share-links
func (h *ShareLinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	var body struct {
		AssetID      *uuid.UUID `json:"asset_id"`
		CollectionID *uuid.UUID `json:"collection_id"`
		Permissions  []string   `json:"permissions"`
		Password     string     `json:"password"`
		ExpiresAt    *time.Time `json:"expires_at"`
		MaxDownloads *int       `json:"max_downloads"`
	}
	if !Decode(w, r, &body) {
		return
	}

	result, err := h.share.Create(r.Context(), rc.TenantID, rc.UserID, service.CreateShareLinkInput{
		AssetID:      body.AssetID,
		CollectionID: body.CollectionID,
		Permissions:  body.Permissions,
		Password:     body.Password,
		ExpiresAt:    body.ExpiresAt,
		MaxDownloads: body.MaxDownloads,
	})
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusCreated, map[string]any{
		"share_link": result.Link,
		"url":        result.URL,
	})
}

// GET /api/v1/share-links
func (h *ShareLinkHandler) List(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	links, err := h.share.List(r.Context(), rc.TenantID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	WriteData(w, http.StatusOK, links)
}

// DELETE /api/v1/share-links/{id}
func (h *ShareLinkHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.share.Deactivate(r.Context(), rc.TenantID, id); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Public access (no auth) ───────────────────────────────────────────────────

// GET /s/{token}
func (h *ShareLinkHandler) PublicMeta(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	meta, err := h.share.ResolveMeta(r.Context(), token)
	if err != nil {
		h.handlePublicErr(w, err)
		return
	}
	if meta.NeedsPassword {
		// 401 with a flag so the client knows to prompt for a password.
		WriteJSON(w, http.StatusUnauthorized, Response{
			Data:  map[string]any{"password_required": true, "permissions": meta.Permissions},
			Error: &APIError{Code: "PASSWORD_REQUIRED", Message: "password required"},
		})
		return
	}
	WriteData(w, http.StatusOK, meta)
}

// POST /s/{token}/verify
func (h *ShareLinkHandler) PublicVerify(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	var body struct {
		Password string `json:"password"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if err := h.share.VerifyPassword(r.Context(), token, body.Password); err != nil {
		h.handlePublicErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, map[string]any{"valid": true})
}

// GET /s/{token}/assets
// Password (for protected links) is provided via the X-Share-Password header.
func (h *ShareLinkHandler) PublicAssets(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	password := r.Header.Get("X-Share-Password")

	assets, err := h.share.GetSharedAssets(r.Context(), token, password, clientIP(r), r.UserAgent())
	if err != nil {
		h.handlePublicErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, assets)
}

// ── Error mapping ─────────────────────────────────────────────────────────────

func (h *ShareLinkHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrShareNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrShareNoTarget), errors.Is(err, service.ErrShareBothTargets):
		WriteAPIError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", err.Error(), nil)
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}

func (h *ShareLinkHandler) handlePublicErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrShareNotFound):
		WriteError(w, http.StatusNotFound, "share link not found")
	case errors.Is(err, service.ErrShareExpired):
		WriteAPIError(w, http.StatusGone, "EXPIRED", "share link has expired", nil)
	case errors.Is(err, service.ErrShareExhausted):
		WriteAPIError(w, http.StatusGone, "DOWNLOAD_LIMIT", "download limit reached", nil)
	case errors.Is(err, service.ErrSharePasswordReq):
		WriteJSON(w, http.StatusUnauthorized, Response{
			Data:  map[string]any{"password_required": true},
			Error: &APIError{Code: "PASSWORD_REQUIRED", Message: "password required"},
		})
	case errors.Is(err, service.ErrSharePasswordBad):
		WriteError(w, http.StatusUnauthorized, "incorrect password")
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}

// clientIP extracts the best-effort client IP, honoring X-Forwarded-For.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if i := strings.IndexByte(xff, ','); i >= 0 {
			return strings.TrimSpace(xff[:i])
		}
		return strings.TrimSpace(xff)
	}
	host := r.RemoteAddr
	if i := strings.LastIndexByte(host, ':'); i >= 0 {
		return host[:i]
	}
	return host
}
