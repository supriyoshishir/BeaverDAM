package handler

import (
	"net/http"

	"github.com/beaverdam/beaverdam/internal/service"
)

type AnalyticsHandler struct {
	svc *service.AnalyticsService
}

func NewAnalyticsHandler(svc *service.AnalyticsService) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

// GET /api/v1/analytics/overview
func (h *AnalyticsHandler) Overview(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	out, err := h.svc.Overview(r.Context(), rc.TenantID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to load analytics")
		return
	}
	WriteData(w, http.StatusOK, out)
}

// GET /api/v1/analytics/uploads?period=30d|90d|1y
func (h *AnalyticsHandler) Uploads(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	days := service.ParsePeriod(r.URL.Query().Get("period"))
	points, err := h.svc.Uploads(r.Context(), rc.TenantID, days)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to load uploads")
		return
	}
	WriteData(w, http.StatusOK, map[string]any{"points": points})
}

// GET /api/v1/analytics/storage?period=
func (h *AnalyticsHandler) Storage(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	days := service.ParsePeriod(r.URL.Query().Get("period"))
	points, err := h.svc.Storage(r.Context(), rc.TenantID, days)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to load storage")
		return
	}
	WriteData(w, http.StatusOK, map[string]any{"points": points})
}

// GET /api/v1/analytics/asset-types
func (h *AnalyticsHandler) AssetTypes(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	types, err := h.svc.AssetTypes(r.Context(), rc.TenantID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to load asset types")
		return
	}
	WriteData(w, http.StatusOK, map[string]any{"types": types})
}

// GET /api/v1/analytics/top-assets?period=30d&limit=10
func (h *AnalyticsHandler) TopAssets(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	days := service.ParsePeriod(r.URL.Query().Get("period"))
	limit := parseIntQuery(r, "limit", 10)
	assets, err := h.svc.TopAssets(r.Context(), rc.TenantID, days, limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to load top assets")
		return
	}
	WriteData(w, http.StatusOK, map[string]any{"assets": assets})
}

// GET /api/v1/analytics/user-activity?period=30d
func (h *AnalyticsHandler) UserActivity(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	days := service.ParsePeriod(r.URL.Query().Get("period"))
	users, err := h.svc.UserActivity(r.Context(), rc.TenantID, days)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to load user activity")
		return
	}
	WriteData(w, http.StatusOK, map[string]any{"users": users})
}
