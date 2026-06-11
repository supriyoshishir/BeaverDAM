package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
)

// TeamHandler serves member + role management endpoints.
type TeamHandler struct {
	team *service.TeamService
}

func NewTeamHandler(team *service.TeamService) *TeamHandler {
	return &TeamHandler{team: team}
}

// ── DTOs (explicit snake_case, since domain/repo structs have no json tags) ───

type memberDTO struct {
	UserID      uuid.UUID `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	RoleID      uuid.UUID `json:"role_id"`
	RoleName    string    `json:"role_name"`
	IsActive    bool      `json:"is_active"`
	JoinedAt    time.Time `json:"joined_at"`
}

func toMemberDTO(m *repository.Member) memberDTO {
	return memberDTO{
		UserID: m.UserID, Email: m.Email, DisplayName: m.DisplayName,
		RoleID: m.RoleID, RoleName: m.RoleName, IsActive: m.IsActive, JoinedAt: m.JoinedAt,
	}
}

type roleDTO struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsSystem    bool      `json:"is_system"`
	Permissions []string  `json:"permissions"`
	MemberCount int       `json:"member_count"`
}

func toRoleDTO(rm *repository.RoleWithMeta) roleDTO {
	perms := rm.Permissions
	if perms == nil {
		perms = []string{}
	}
	return roleDTO{
		ID: rm.Role.ID, Name: rm.Role.Name, Description: rm.Role.Description,
		IsSystem: rm.Role.IsSystem, Permissions: perms, MemberCount: rm.MemberCount,
	}
}

// ── Members ─────────────────────────────────────────────────────────────────

// GET /api/v1/users
func (h *TeamHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	members, err := h.team.ListMembers(r.Context(), rc.TenantID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	out := make([]memberDTO, 0, len(members))
	for _, m := range members {
		out = append(out, toMemberDTO(m))
	}
	WriteData(w, http.StatusOK, out)
}

// POST /api/v1/users/invite
func (h *TeamHandler) Invite(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	var body struct {
		Email       string `json:"email"`
		DisplayName string `json:"display_name"`
		RoleName    string `json:"role_name"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if body.Email == "" || body.RoleName == "" {
		WriteError(w, http.StatusBadRequest, "email and role_name are required")
		return
	}
	member, err := h.team.InviteMember(r.Context(), rc.TenantID, rc.UserID, body.Email, body.DisplayName, body.RoleName)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusCreated, toMemberDTO(member))
}

// PUT /api/v1/users/{id}/role
func (h *TeamHandler) ChangeRole(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	targetID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body struct {
		RoleID uuid.UUID `json:"role_id"`
	}
	if !Decode(w, r, &body) {
		return
	}
	if err := h.team.ChangeMemberRole(r.Context(), rc.TenantID, rc.UserID, targetID, body.RoleID); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/v1/users/{id}
func (h *TeamHandler) Remove(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	targetID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.team.RemoveMember(r.Context(), rc.TenantID, rc.UserID, targetID); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── Roles ───────────────────────────────────────────────────────────────────

// GET /api/v1/roles
func (h *TeamHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	roles, err := h.team.ListRoles(r.Context(), rc.TenantID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	out := make([]roleDTO, 0, len(roles))
	for _, rm := range roles {
		out = append(out, toRoleDTO(rm))
	}
	WriteData(w, http.StatusOK, out)
}

// GET /api/v1/permissions — the assignable permission catalog.
func (h *TeamHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	perms, err := h.team.ListPermissions(r.Context(), rc.TenantID)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	type permDTO struct {
		Code        string  `json:"code"`
		Description *string `json:"description"`
		Category    string  `json:"category"`
	}
	out := make([]permDTO, 0, len(perms))
	for _, p := range perms {
		out = append(out, permDTO{Code: p.Code, Description: p.Description, Category: string(p.Category)})
	}
	WriteData(w, http.StatusOK, out)
}

type roleWriteBody struct {
	Name        string   `json:"name"`
	Description *string  `json:"description"`
	Permissions []string `json:"permissions"`
}

// POST /api/v1/roles
func (h *TeamHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	var body roleWriteBody
	if !Decode(w, r, &body) {
		return
	}
	role, err := h.team.CreateRole(r.Context(), rc.TenantID, body.Name, body.Description, body.Permissions)
	if err != nil {
		h.handleErr(w, err)
		return
	}
	WriteData(w, http.StatusCreated, toRoleDTO(role))
}

// PUT /api/v1/roles/{id}
func (h *TeamHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	roleID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	var body roleWriteBody
	if !Decode(w, r, &body) {
		return
	}
	if err := h.team.UpdateRole(r.Context(), rc.TenantID, roleID, body.Name, body.Description, body.Permissions); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// DELETE /api/v1/roles/{id}
func (h *TeamHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	rc, ok := requireAuth(w, r)
	if !ok {
		return
	}
	roleID, ok := parsePathID(w, r, "id")
	if !ok {
		return
	}
	if err := h.team.DeleteRole(r.Context(), rc.TenantID, roleID); err != nil {
		h.handleErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *TeamHandler) handleErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrRoleNotFound), errors.Is(err, service.ErrMemberNotFound):
		WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrRoleIsSystem), errors.Is(err, service.ErrCannotSelf):
		WriteError(w, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrRoleNameTaken):
		WriteError(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrRoleInUse):
		WriteAPIError(w, http.StatusUnprocessableEntity, "ROLE_IN_USE", err.Error(), nil)
	default:
		WriteError(w, http.StatusInternalServerError, "internal error")
	}
}
