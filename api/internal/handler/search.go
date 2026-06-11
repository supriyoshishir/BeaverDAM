package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/search"
	"github.com/beaverdam/beaverdam/internal/service"
)

type SearchHandler struct {
	search *service.SearchService
}

func NewSearchHandler(s *service.SearchService) *SearchHandler {
	return &SearchHandler{search: s}
}

// GET /api/v1/search
func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()

	query := search.Query{
		Q:           q.Get("q"),
		Type:        q.Get("type"),
		Orientation: q.Get("orientation"),
		SortBy:      q.Get("sort_by"),
		SortOrder:   q.Get("sort_order"),
		Cursor:      q.Get("cursor"),
		Limit:       parseIntQuery(r, "limit", 50),
	}

	if tags := q.Get("tags"); tags != "" {
		for _, t := range strings.Split(tags, ",") {
			if t = strings.TrimSpace(t); t != "" {
				query.Tags = append(query.Tags, t)
			}
		}
	}
	if v := q.Get("collection_id"); v != "" {
		if id, err := uuid.Parse(v); err == nil {
			query.CollectionID = &id
		}
	}
	if v := q.Get("date_from"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			query.DateFrom = &t
		}
	}
	if v := q.Get("date_to"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			query.DateTo = &t
		}
	}
	if v := q.Get("min_width"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			query.MinWidth = &n
		}
	}
	if v := q.Get("max_file_size"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			query.MaxFileSize = &n
		}
	}

	result, err := h.search.Search(r.Context(), rc.TenantID, query)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "search failed")
		return
	}
	WriteJSON(w, http.StatusOK, Response{
		Data: result,
		Meta: &ResponseMeta{Page: &PageMeta{NextCursor: result.NextCursor, HasMore: result.HasMore}},
	})
}
