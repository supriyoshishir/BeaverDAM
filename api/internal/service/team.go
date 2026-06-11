package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
)

var (
	ErrRoleNotFound   = errors.New("role not found")
	ErrRoleIsSystem   = errors.New("system roles cannot be modified or deleted")
	ErrRoleInUse      = errors.New("role is assigned to members and cannot be deleted")
	ErrRoleNameTaken  = errors.New("a role with that name already exists")
	ErrMemberNotFound = errors.New("member not found")
	ErrCannotSelf     = errors.New("you cannot perform this action on your own membership")
)

// TeamService manages tenant members and roles.
type TeamService struct {
	db         *repository.DB
	memberRepo *repository.MembershipRepo
	roleRepo   *repository.RoleRepo
	userRepo   *repository.UserRepo
	tenantRepo *repository.TenantRepo
	auth       *AuthService // for issuing + emailing invite links
}

func NewTeamService(db *repository.DB, auth *AuthService) *TeamService {
	return &TeamService{
		db:         db,
		memberRepo: repository.NewMembershipRepo(),
		roleRepo:   repository.NewRoleRepo(),
		userRepo:   repository.NewUserRepo(),
		tenantRepo: repository.NewTenantRepo(),
		auth:       auth,
	}
}

// ── Members ─────────────────────────────────────────────────────────────────

func (s *TeamService) ListMembers(ctx context.Context, tenantID uuid.UUID) ([]*repository.Member, error) {
	var out []*repository.Member
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.memberRepo.ListMembers(ctx, tx, tenantID)
		return err
	})
	return out, err
}

// InviteMember adds a member by email under the named role, creating the user if
// they don't exist yet, and emails an invitation link (set-password) to new users.
func (s *TeamService) InviteMember(ctx context.Context, tenantID, inviterID uuid.UUID, emailAddr, displayName, roleName string) (*repository.Member, error) {
	emailAddr = strings.TrimSpace(strings.ToLower(emailAddr))
	if emailAddr == "" {
		return nil, errors.New("email is required")
	}

	// 1. Find or create the user (global table — no tenant context).
	var userID uuid.UUID
	var isNewUser bool
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		existing, err := s.userRepo.GetByEmail(ctx, tx, emailAddr)
		if err == nil {
			userID = existing.ID
			return nil
		}
		isNewUser = true
		u := &domain.User{
			ID:            uuid.New(),
			Email:         emailAddr,
			DisplayName:   firstNonEmpty(displayName, emailAddr),
			AuthProvider:  domain.AuthProviderLocal,
			EmailVerified: false,
			IsActive:      true,
		}
		if err := s.userRepo.Create(ctx, tx, u); err != nil {
			return err
		}
		userID = u.ID
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 2. Resolve the role + create the membership (tenant-scoped).
	var member *repository.Member
	err = s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		roleID, err := s.roleRepo.GetIDByName(ctx, tx, tenantID, roleName)
		if err != nil {
			return ErrRoleNotFound
		}
		if err := s.memberRepo.Create(ctx, tx, &domain.TenantMembership{
			ID:       uuid.New(),
			TenantID: tenantID,
			UserID:   userID,
			RoleID:   roleID,
			IsActive: true,
		}); err != nil {
			return err
		}
		members, err := s.memberRepo.ListMembers(ctx, tx, tenantID)
		if err != nil {
			return err
		}
		for _, m := range members {
			if m.UserID == userID {
				member = m
				break
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	// 3. Email an invite link to brand-new users (best-effort).
	if isNewUser {
		inviterName, tenantName := s.inviterAndTenant(ctx, inviterID, tenantID)
		_ = s.auth.SendInvite(ctx, userID, emailAddr, inviterName, tenantName)
	}
	return member, nil
}

// ChangeMemberRole reassigns a member's role.
func (s *TeamService) ChangeMemberRole(ctx context.Context, tenantID, actorID, targetUserID, roleID uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.memberRepo.GetByUserAndTenant(ctx, tx, targetUserID, tenantID); err != nil {
			return ErrMemberNotFound
		}
		if _, err := s.roleRepo.GetByID(ctx, tx, roleID); err != nil {
			return ErrRoleNotFound
		}
		return s.memberRepo.UpdateRole(ctx, tx, tenantID, targetUserID, roleID)
	})
}

// RemoveMember deactivates a member. You cannot remove your own membership.
func (s *TeamService) RemoveMember(ctx context.Context, tenantID, actorID, targetUserID uuid.UUID) error {
	if actorID == targetUserID {
		return ErrCannotSelf
	}
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.memberRepo.GetByUserAndTenant(ctx, tx, targetUserID, tenantID); err != nil {
			return ErrMemberNotFound
		}
		return s.memberRepo.SetActive(ctx, tx, tenantID, targetUserID, false)
	})
}

// ── Roles ───────────────────────────────────────────────────────────────────

func (s *TeamService) ListRoles(ctx context.Context, tenantID uuid.UUID) ([]*repository.RoleWithMeta, error) {
	var out []*repository.RoleWithMeta
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.roleRepo.ListRolesWithMeta(ctx, tx, tenantID)
		return err
	})
	return out, err
}

func (s *TeamService) ListPermissions(ctx context.Context, tenantID uuid.UUID) ([]domain.Permission, error) {
	var out []domain.Permission
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.roleRepo.ListPermissions(ctx, tx)
		return err
	})
	return out, err
}

func (s *TeamService) CreateRole(ctx context.Context, tenantID uuid.UUID, name string, description *string, permCodes []string) (*repository.RoleWithMeta, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, errors.New("role name is required")
	}
	var created *repository.RoleWithMeta
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.roleRepo.GetIDByName(ctx, tx, tenantID, name); err == nil {
			return ErrRoleNameTaken
		}
		role := &domain.Role{ID: uuid.New(), TenantID: tenantID, Name: name, Description: description}
		if err := s.roleRepo.CreateRole(ctx, tx, role); err != nil {
			return err
		}
		if err := s.roleRepo.SetPermissions(ctx, tx, role.ID, permCodes); err != nil {
			return err
		}
		rm := repository.RoleWithMeta{Role: *role, Permissions: permCodes, MemberCount: 0}
		created = &rm
		return nil
	})
	return created, err
}

func (s *TeamService) UpdateRole(ctx context.Context, tenantID, roleID uuid.UUID, name string, description *string, permCodes []string) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		role, err := s.roleRepo.GetByID(ctx, tx, roleID)
		if err != nil {
			return ErrRoleNotFound
		}
		if role.IsSystem {
			return ErrRoleIsSystem
		}
		if err := s.roleRepo.UpdateRoleMeta(ctx, tx, roleID, strings.TrimSpace(name), description); err != nil {
			return err
		}
		return s.roleRepo.SetPermissions(ctx, tx, roleID, permCodes)
	})
}

func (s *TeamService) DeleteRole(ctx context.Context, tenantID, roleID uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		role, err := s.roleRepo.GetByID(ctx, tx, roleID)
		if err != nil {
			return ErrRoleNotFound
		}
		if role.IsSystem {
			return ErrRoleIsSystem
		}
		n, err := s.memberRepo.CountByRole(ctx, tx, roleID)
		if err != nil {
			return err
		}
		if n > 0 {
			return ErrRoleInUse
		}
		return s.roleRepo.DeleteRole(ctx, tx, roleID)
	})
}

// ── Helpers ─────────────────────────────────────────────────────────────────

func (s *TeamService) inviterAndTenant(ctx context.Context, inviterID, tenantID uuid.UUID) (inviterName, tenantName string) {
	inviterName, tenantName = "A teammate", "your workspace"
	_ = s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		if u, err := s.userRepo.GetByID(ctx, tx, inviterID); err == nil && u.DisplayName != "" {
			inviterName = u.DisplayName
		}
		if t, err := s.tenantRepo.GetByID(ctx, tx, tenantID); err == nil {
			tenantName = t.Name
		}
		return nil
	})
	return inviterName, tenantName
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
