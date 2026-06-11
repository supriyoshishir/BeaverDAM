package handler

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
)

type AuditHandler struct {
	svc *service.AuditService
}

func NewAuditHandler(svc *service.AuditService) *AuditHandler {
	return &AuditHandler{svc: svc}
}

func parseAuditFilter(r *http.Request) repository.AuditFilter {
	q := r.URL.Query()
	f := repository.AuditFilter{
		Action:       q.Get("action"),
		ResourceType: q.Get("resource_type"),
	}
	if v := q.Get("user_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			f.UserID = &id
		}
	}
	if v := q.Get("date_from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.From = &t
		}
	}
	if v := q.Get("date_to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			f.To = &t
		}
	}
	return f
}

// GET /api/v1/audit-log
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	filter := parseAuditFilter(r)
	limit := parseIntQuery(r, "limit", 50)
	page, err := h.svc.List(r.Context(), rc.TenantID, filter, r.URL.Query().Get("cursor"), limit)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to load audit log")
		return
	}
	WritePage(w, page.Entries, page.NextCursor, page.HasMore)
}

// GET /api/v1/audit-log/export.csv
func (h *AuditHandler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	filter := parseAuditFilter(r)
	entries, err := h.svc.All(r.Context(), rc.TenantID, filter)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to export audit log")
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf(`attachment; filename="audit-log-%s.csv"`, time.Now().Format("2006-01-02")),
	)

	cw := csv.NewWriter(w)
	defer cw.Flush()
	_ = cw.Write([]string{"timestamp", "user_id", "action", "resource_type", "resource_id", "ip_address", "details"})
	for _, e := range entries {
		_ = cw.Write([]string{
			e.CreatedAt.Format(time.RFC3339),
			ptrUUID(e.UserID),
			e.Action,
			e.ResourceType,
			ptrUUID(e.ResourceID),
			ptrStr(e.IPAddress),
			string(e.Details),
		})
	}
}

func ptrUUID(p *uuid.UUID) string {
	if p == nil {
		return ""
	}
	return p.String()
}

func ptrStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
