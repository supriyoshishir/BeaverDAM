package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
)

type CommentHandler struct {
	comment *service.CommentService
}

func NewCommentHandler(comment *service.CommentService) *CommentHandler {
	return &CommentHandler{comment: comment}
}

// GET /api/v1/assets/{id}/comments
func (h *CommentHandler) List(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	assetID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}

	nodes, err := h.comment.List(r.Context(), rc.TenantID, assetID, rc.IsExternal())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	WriteData(w, http.StatusOK, nodes)
}

// POST /api/v1/assets/{id}/comments
func (h *CommentHandler) Create(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	assetID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Body       string     `json:"body"`
		ParentID   *uuid.UUID `json:"parent_id"`
		IsInternal bool       `json:"is_internal"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if body.Body == "" {
		WriteAPIError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "body is required", nil)
		return
	}

	c, err := h.comment.Create(r.Context(), rc.TenantID, assetID, rc.UserID, service.CreateCommentInput{
		Body:       body.Body,
		ParentID:   body.ParentID,
		IsInternal: body.IsInternal,
	}, rc.IsExternal())
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}
	WriteData(w, http.StatusCreated, c)
}

// PUT /api/v1/comments/{id}
func (h *CommentHandler) Update(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		Body string `json:"body"`
	}
	if !Decode(w, r, &body) {
		return
	}
	c, err := h.comment.Update(r.Context(), rc.TenantID, id, rc.UserID, body.Body)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, c)
}

// DELETE /api/v1/comments/{id}
func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	id, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	// A user may delete their own comment, or any comment if they hold comment:delete.
	canDeleteAny := repository.HasPermission(r.Context(), "comment:delete")

	if err := h.comment.Delete(r.Context(), rc.TenantID, id, rc.UserID, canDeleteAny); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *CommentHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrCommentNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrCommentForbidden):
		WriteError(w, http.StatusForbidden, err.Error())
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
