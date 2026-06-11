package handler

import (
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/service"
)

type WorkflowHandler struct {
	wf *service.WorkflowService
}

func NewWorkflowHandler(wf *service.WorkflowService) *WorkflowHandler {
	return &WorkflowHandler{wf: wf}
}

// POST /api/v1/workflows/definitions
func (h *WorkflowHandler) CreateDefinition(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	var body struct {
		Name        string                   `json:"name"`
		Description *string                  `json:"description"`
		Steps       []domain.WorkflowStepDef `json:"steps"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if body.Name == "" || len(body.Steps) == 0 {
		WriteAPIError(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "name and at least one step are required", nil)
		return
	}

	def, err := h.wf.CreateDefinition(r.Context(), rc.TenantID, rc.UserID, body.Name, body.Description, body.Steps)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusCreated, def)
}

// GET /api/v1/workflows/definitions
func (h *WorkflowHandler) ListDefinitions(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	defs, err := h.wf.ListDefinitions(r.Context(), rc.TenantID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, defs)
}

// GET /api/v1/workflows?status=in_progress|approved|rejected
func (h *WorkflowHandler) List(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	items, err := h.wf.ListAll(r.Context(), rc.TenantID, r.URL.Query().Get("status"))
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, items)
}

// POST /api/v1/assets/{id}/workflows
func (h *WorkflowHandler) Start(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	assetID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		DefinitionID uuid.UUID `json:"definition_id"`
	}
	if !Decode(w, r, &body) {
		return
	}

	inst, err := h.wf.Start(r.Context(), rc.TenantID, rc.UserID, assetID, body.DefinitionID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusCreated, inst)
}

// POST /api/v1/workflows/{instance_id}/action
func (h *WorkflowHandler) Action(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	instanceID, ok := parsePathID(w, r, "instance_id")
	if !ok {
		return
	}
	var body struct {
		Action  string  `json:"action"`
		Comment *string `json:"comment"`
	}
	if !Decode(w, r, &body) {
		return
	}

	inst, err := h.wf.Action(r.Context(), rc.TenantID, rc.UserID, instanceID,
		domain.WorkflowActionType(body.Action), body.Comment)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, inst)
}

// GET /api/v1/workflows/inbox
func (h *WorkflowHandler) Inbox(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	items, err := h.wf.Inbox(r.Context(), rc.TenantID, rc.UserID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, items)
}

// GET /api/v1/workflows/{instance_id}
func (h *WorkflowHandler) GetInstance(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	instanceID, ok := parsePathID(w, r, "instance_id")
	if !ok {
		return
	}
	detail, err := h.wf.GetInstance(r.Context(), rc.TenantID, instanceID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusOK, detail)
}

func (h *WorkflowHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrWorkflowNotFound),
		errors.Is(err, service.ErrWorkflowDefNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrNotAssignee):
		WriteError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrWorkflowNotActive),
		errors.Is(err, service.ErrAlreadyActed),
		errors.Is(err, service.ErrInvalidWorkflowAction),
		errors.Is(err, service.ErrWorkflowNoSteps):
		WriteAPIError(w, http.StatusUnprocessableEntity, "WORKFLOW_ERROR", err.Error(), nil)
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
