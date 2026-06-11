package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/service"
)

type TagHandler struct {
	tag *service.TagService
}

func NewTagHandler(tag *service.TagService) *TagHandler {
	return &TagHandler{tag: tag}
}

// tagView is the JSON shape for a tag including its usage count.
type tagView struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Category   *string   `json:"category"`
	UsageCount int       `json:"usage_count"`
}

// GET /api/v1/tags?category=&q=
func (h *TagHandler) List(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	q := r.URL.Query()
	tags, err := h.tag.List(r.Context(), rc.TenantID, q.Get("category"), q.Get("q"))
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	views := make([]tagView, 0, len(tags))
	for _, t := range tags {
		views = append(views, tagView{
			ID: t.ID, Name: t.Name, Category: t.Category, UsageCount: t.UsageCount,
		})
	}
	WriteData(w, http.StatusOK, views)
}

// POST /api/v1/tags
func (h *TagHandler) Create(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	var body struct {
		Name     string `json:"name"`
		Category string `json:"category"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if body.Name == "" {
		WriteAPIError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "name is required", nil)
		return
	}
	tag, err := h.tag.Create(r.Context(), rc.TenantID, body.Name, body.Category)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	WriteData(w, http.StatusCreated, tag)
}

// PUT /api/v1/tags/{id}
func (h *TagHandler) Update(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Name     *string `json:"name"`
		Category *string `json:"category"`
	}
	if !Decode(w, r, &body) {
		return
	}
	tag, err := h.tag.Update(r.Context(), rc.TenantID, id, body.Name, body.Category)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, tag)
}

// DELETE /api/v1/tags/{id}
func (h *TagHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.tag.Delete(r.Context(), rc.TenantID, id); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// POST /api/v1/assets/{id}/tags
func (h *TagHandler) AttachToAsset(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	assetID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		TagIDs  []uuid.UUID `json:"tag_ids"`
		NewTags []string    `json:"new_tags"`
	}
	if !Decode(w, r, &body) {
		return
	}
	tags, err := h.tag.AttachToAsset(r.Context(), rc.TenantID, assetID, body.TagIDs, body.NewTags)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	WriteData(w, http.StatusOK, tags)
}

// DELETE /api/v1/assets/{id}/tags
func (h *TagHandler) DetachFromAsset(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	assetID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		TagIDs []uuid.UUID `json:"tag_ids"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if err := h.tag.DetachFromAsset(r.Context(), rc.TenantID, assetID, body.TagIDs); err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TagHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrTagNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
