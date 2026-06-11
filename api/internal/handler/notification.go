package handler

import (
	"net/http"

	"github.com/beaverdam/beaverdam/internal/service"
)

type NotificationHandler struct {
	notif *service.NotificationService
}

func NewNotificationHandler(n *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{notif: n}
}

// GET /api/v1/notifications?unread=true&limit=&offset=
func (h *NotificationHandler) List(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	unreadOnly := r.URL.Query().Get("unread") == "true"
	limit := parseIntQuery(r, "limit", 25)
	offset := parseIntQuery(r, "offset", 0)

	page, err := h.notif.List(r.Context(), rc.TenantID, rc.UserID, unreadOnly, limit, offset)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	WriteJSON(w, http.StatusOK, Response{
		Data: page.Items,
		Meta: &ResponseMeta{
			Page:        &PageMeta{HasMore: page.HasMore},
			UnreadCount: &page.UnreadCount,
		},
	})
}

// PUT /api/v1/notifications/{id}/read
func (h *NotificationHandler) MarkRead(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.notif.MarkRead(r.Context(), rc.TenantID, rc.UserID, id); err != nil {
		WriteError(w, http.StatusNotFound, "notification not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// PUT /api/v1/notifications/read-all
func (h *NotificationHandler) MarkAllRead(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	if err := h.notif.MarkAllRead(r.Context(), rc.TenantID, rc.UserID); err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
