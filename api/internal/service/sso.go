package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authpkg "github.com/beaverdam/beaverdam/internal/auth"
	"github.com/beaverdam/beaverdam/internal/domain"
)

// SSOResult is the outcome of an OIDC sign-in.
type SSOResult struct {
	Tokens      *Tokens
	NeedsAccess bool // authenticated at the IdP but has no tenant membership
}

var ErrSSONoEmail = errors.New("identity provider returned no email")

// LoginViaOIDC performs the user-linking + session-issuance half of the OIDC
// flow (the handler does the code exchange). Linking rules:
//  1. existing (auth_provider, external_id) → log in
//  2. existing email → link the external identity → log in
//  3. otherwise → create a new user (no password) → log in
//
// After authentication, if the user has no active tenant membership we return
// NeedsAccess so the handler can route to a "request access" page.
func (s *AuthService) LoginViaOIDC(ctx context.Context, provider string, info authpkg.OIDCUserInfo) (*SSOResult, error) {
	if info.Email == "" {
		return nil, ErrSSONoEmail
	}

	var result *SSOResult
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		// 1 / 2 / 3 — resolve the user.
		user, err := s.userRepo.GetByProviderExternalID(ctx, tx, provider, info.Subject)
		if err != nil {
			// Not linked yet — try by email.
			existing, emailErr := s.userRepo.GetByEmail(ctx, tx, info.Email)
			if emailErr == nil {
				if err := s.userRepo.LinkExternalIdentity(ctx, tx, existing.ID, provider, info.Subject); err != nil {
					return err
				}
				user = existing
			} else {
				// Create a fresh external user (no password hash).
				name := info.Name
				if name == "" {
					name = info.Email
				}
				sub := info.Subject
				user = &domain.User{
					ID:            uuid.New(),
					Email:         info.Email,
					DisplayName:   name,
					AuthProvider:  domain.AuthProvider(provider),
					ExternalID:    &sub,
					EmailVerified: true,
					IsActive:      true,
				}
				if err := s.userRepo.Create(ctx, tx, user); err != nil {
					return err
				}
			}
		}

		if !user.IsActive {
			return ErrUserInactive
		}

		// Membership check.
		memberships, err := s.memberRepo.ListByUser(ctx, tx, user.ID)
		if err != nil {
			return err
		}
		active := activeMemberships(memberships)
		if len(active) == 0 {
			result = &SSOResult{NeedsAccess: true}
			return nil
		}

		primary := active[0]
		tenantInfos, err := s.buildTenantInfos(ctx, tx, active)
		if err != nil {
			return err
		}
		var primaryRoleName string
		for _, ti := range tenantInfos {
			if ti.TenantID == primary.TenantID {
				primaryRoleName = ti.RoleName
				break
			}
		}
		perms, err := s.roleRepo.GetPermissions(ctx, tx, primary.RoleID)
		if err != nil {
			return err
		}

		tokens, err := s.issueTokens(ctx, tx, user, primary.TenantID, primary.RoleID, primaryRoleName, perms, tenantInfos)
		if err != nil {
			return err
		}
		if err := s.userRepo.UpdateLastLogin(ctx, tx, user.ID); err != nil {
			return err
		}
		result = &SSOResult{Tokens: tokens}
		return nil
	})
	return result, err
}
