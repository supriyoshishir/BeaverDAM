package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/email"
	"github.com/beaverdam/beaverdam/internal/repository"
)

const (
	bcryptCost          = 12
	refreshTokenExpiry  = 7 * 24 * time.Hour
	refreshRawBytes     = 32
	refreshCookieName   = "refresh_token"
	passwordResetExpiry = 1 * time.Hour
	inviteExpiry        = 7 * 24 * time.Hour
	resetTokenRawBytes  = 32
)

var (
	ErrEmailTaken        = errors.New("email already registered")
	ErrInvalidCreds      = errors.New("invalid email or password")
	ErrUserInactive      = errors.New("user account is inactive")
	ErrNoMemberships     = errors.New("user has no active tenant memberships")
	ErrTenantAccess      = errors.New("user is not a member of that tenant")
	ErrTokenRevoked      = errors.New("refresh token has been revoked")
	ErrTokenExpired      = errors.New("refresh token has expired")
	ErrTokenNotFound     = errors.New("refresh token not found")
	ErrResetTokenInvalid = errors.New("reset token is invalid or already used")
	ErrResetTokenExpired = errors.New("reset token has expired")
)

// Tokens groups the access token and raw refresh token returned after auth.
type Tokens struct {
	AccessToken  string
	RefreshToken string
}

// AuthService implements all authentication and token operations.
type AuthService struct {
	db         *repository.DB
	jwt        *JWTService
	userRepo   *repository.UserRepo
	tenantRepo *repository.TenantRepo
	roleRepo   *repository.RoleRepo
	memberRepo *repository.MembershipRepo
	tokenRepo  *repository.TokenRepo
	resetRepo  *repository.PasswordResetRepo
	mailer     email.Sender
	appBaseURL string // public web app base URL, for building reset/invite links
}

func NewAuthService(db *repository.DB, jwt *JWTService, mailer email.Sender, appBaseURL string) *AuthService {
	if mailer == nil {
		mailer = email.NewLogSender()
	}
	return &AuthService{
		db:         db,
		jwt:        jwt,
		userRepo:   repository.NewUserRepo(),
		tenantRepo: repository.NewTenantRepo(),
		roleRepo:   repository.NewRoleRepo(),
		memberRepo: repository.NewMembershipRepo(),
		tokenRepo:  repository.NewTokenRepo(),
		resetRepo:  repository.NewPasswordResetRepo(),
		mailer:     mailer,
		appBaseURL: strings.TrimRight(appBaseURL, "/"),
	}
}

// Register creates a tenant + user, seeds system roles, returns tokens.
func (s *AuthService) Register(ctx context.Context, email, password, displayName, tenantName string) (*Tokens, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	var tokens *Tokens
	err = s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		// ── Guard: duplicate email ────────────────────────────────────────
		exists, err := s.userRepo.EmailExists(ctx, tx, email)
		if err != nil {
			return err
		}
		if exists {
			return ErrEmailTaken
		}

		// ── Create user ───────────────────────────────────────────────────
		user := &domain.User{
			ID:            uuid.New(),
			Email:         email,
			PasswordHash:  ptr(string(hash)),
			DisplayName:   displayName,
			AuthProvider:  domain.AuthProviderLocal,
			EmailVerified: false,
			IsActive:      true,
		}
		if err := s.userRepo.Create(ctx, tx, user); err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		// ── Create tenant ─────────────────────────────────────────────────
		slug, err := s.uniqueSlug(ctx, tx, tenantName)
		if err != nil {
			return err
		}
		tenant := &domain.Tenant{
			ID:                uuid.New(),
			Name:              tenantName,
			Slug:              slug,
			Plan:              "free",
			StorageLimitBytes: 5_368_709_120, // 5 GB
		}
		if err := s.tenantRepo.Create(ctx, tx, tenant); err != nil {
			return fmt.Errorf("create tenant: %w", err)
		}

		// ── Switch to tenant RLS context for tenant-scoped tables ─────────
		if err := repository.SetTenantContext(ctx, tx, tenant.ID); err != nil {
			return err
		}

		// ── Seed system roles ─────────────────────────────────────────────
		roleIDs, err := s.roleRepo.SeedSystemRoles(ctx, tx, tenant.ID)
		if err != nil {
			return fmt.Errorf("seed roles: %w", err)
		}
		ownerID := roleIDs["owner"]

		// ── Create membership ─────────────────────────────────────────────
		if err := s.memberRepo.Create(ctx, tx, &domain.TenantMembership{
			ID:       uuid.New(),
			TenantID: tenant.ID,
			UserID:   user.ID,
			RoleID:   ownerID,
			IsActive: true,
		}); err != nil {
			return fmt.Errorf("create membership: %w", err)
		}

		// ── Build claims & issue tokens ───────────────────────────────────
		perms, err := s.roleRepo.GetPermissions(ctx, tx, ownerID)
		if err != nil {
			return err
		}
		tenantInfos := []TenantInfo{{
			TenantID:   tenant.ID,
			TenantName: tenant.Name,
			RoleID:     ownerID,
			RoleName:   "owner",
		}}
		tokens, err = s.issueTokens(ctx, tx, user, tenant.ID, ownerID, "owner", perms, tenantInfos)
		return err
	})
	return tokens, err
}

// Login authenticates a user and returns tokens.
func (s *AuthService) Login(ctx context.Context, email, password string) (*Tokens, error) {
	var tokens *Tokens
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		// ── Authenticate ──────────────────────────────────────────────────
		user, err := s.userRepo.GetByEmail(ctx, tx, email)
		if err != nil {
			return ErrInvalidCreds // don't leak "no such user"
		}
		if !user.IsActive {
			return ErrUserInactive
		}
		if user.PasswordHash == nil {
			return ErrInvalidCreds
		}
		if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(password)); err != nil {
			return ErrInvalidCreds
		}

		// ── Load memberships ──────────────────────────────────────────────
		memberships, err := s.memberRepo.ListByUser(ctx, tx, user.ID)
		if err != nil {
			return err
		}
		active := activeMemberships(memberships)
		if len(active) == 0 {
			return ErrNoMemberships
		}
		primary := active[0]

		// ── Build tenant info list ────────────────────────────────────────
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

		// ── Load permissions for primary role ─────────────────────────────
		perms, err := s.roleRepo.GetPermissions(ctx, tx, primary.RoleID)
		if err != nil {
			return err
		}

		// ── Issue tokens ──────────────────────────────────────────────────
		tokens, err = s.issueTokens(ctx, tx, user, primary.TenantID, primary.RoleID, primaryRoleName, perms, tenantInfos)
		if err != nil {
			return err
		}

		return s.userRepo.UpdateLastLogin(ctx, tx, user.ID)
	})
	return tokens, err
}

// Refresh validates the raw refresh token, rotates it, and returns new tokens.
// Reuse of a revoked token revokes ALL tokens for that user (theft detection).
func (s *AuthService) Refresh(ctx context.Context, rawToken string) (*Tokens, error) {
	hash := hashToken(rawToken)

	var tokens *Tokens
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		rt, err := s.tokenRepo.GetByHash(ctx, tx, hash)
		if err != nil {
			return ErrTokenNotFound
		}

		if rt.RevokedAt != nil {
			// Token reuse detected → revoke all tokens for this user.
			_ = s.tokenRepo.RevokeAllForUser(ctx, tx, rt.UserID)
			return ErrTokenRevoked
		}
		if time.Now().After(rt.ExpiresAt) {
			return ErrTokenExpired
		}

		user, err := s.userRepo.GetByID(ctx, tx, rt.UserID)
		if err != nil {
			return err
		}

		roleName, err := s.roleRepo.GetName(ctx, tx, rt.RoleID)
		if err != nil {
			return err
		}

		perms, err := s.roleRepo.GetPermissions(ctx, tx, rt.RoleID)
		if err != nil {
			return err
		}

		// Revoke consumed token, issue fresh pair.
		if err := s.tokenRepo.Revoke(ctx, tx, rt.ID); err != nil {
			return err
		}

		tokens, err = s.issueTokens(ctx, tx, user, rt.TenantID, rt.RoleID, roleName, perms, nil)
		return err
	})
	return tokens, err
}

// Logout revokes the provided refresh token.
func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	hash := hashToken(rawToken)
	return s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		rt, err := s.tokenRepo.GetByHash(ctx, tx, hash)
		if err != nil {
			return nil // already gone — treat as success
		}
		return s.tokenRepo.Revoke(ctx, tx, rt.ID)
	})
}

// SwitchTenant issues a new access token for a different tenant the user belongs to.
func (s *AuthService) SwitchTenant(ctx context.Context, userID, targetTenantID uuid.UUID) (*Tokens, error) {
	var tokens *Tokens
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		m, err := s.memberRepo.GetByUserAndTenant(ctx, tx, userID, targetTenantID)
		if err != nil {
			return ErrTenantAccess
		}
		if !m.IsActive {
			return ErrTenantAccess
		}

		user, err := s.userRepo.GetByID(ctx, tx, userID)
		if err != nil {
			return err
		}

		roleName, err := s.roleRepo.GetName(ctx, tx, m.RoleID)
		if err != nil {
			return err
		}

		perms, err := s.roleRepo.GetPermissions(ctx, tx, m.RoleID)
		if err != nil {
			return err
		}

		tokens, err = s.issueTokens(ctx, tx, user, targetTenantID, m.RoleID, roleName, perms, nil)
		return err
	})
	return tokens, err
}

// RequestPasswordReset issues a reset token and emails it. To avoid leaking
// which addresses are registered, it always returns nil — callers respond with a
// generic "if the address exists, a link was sent" message. Only local-auth
// accounts get a link (SSO users reset upstream).
func (s *AuthService) RequestPasswordReset(ctx context.Context, addr string) error {
	return s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		user, err := s.userRepo.GetByEmail(ctx, tx, addr)
		if err != nil {
			return nil // unknown address — succeed silently
		}
		if !user.IsActive || user.AuthProvider != domain.AuthProviderLocal {
			return nil
		}
		raw, err := s.createResetToken(ctx, tx, user.ID, "reset", passwordResetExpiry)
		if err != nil {
			return err
		}
		link := fmt.Sprintf("%s/reset-password?token=%s", s.appBaseURL, raw)
		return s.mailer.Send(ctx, email.PasswordReset(user.Email, user.DisplayName, link))
	})
}

// ResetPassword consumes a reset/invite token, sets the new password, and revokes
// all existing refresh tokens for the user (forces re-login everywhere).
func (s *AuthService) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	hash := hashToken(rawToken)
	return s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		t, err := s.resetRepo.GetByHash(ctx, tx, hash)
		if err != nil {
			return ErrResetTokenInvalid
		}
		if t.UsedAt != nil {
			return ErrResetTokenInvalid
		}
		if time.Now().After(t.ExpiresAt) {
			return ErrResetTokenExpired
		}
		pwHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcryptCost)
		if err != nil {
			return fmt.Errorf("hash password: %w", err)
		}
		if err := s.userRepo.SetPasswordHash(ctx, tx, t.UserID, string(pwHash)); err != nil {
			return err
		}
		if err := s.resetRepo.MarkUsed(ctx, tx, t.ID); err != nil {
			return err
		}
		return s.tokenRepo.RevokeAllForUser(ctx, tx, t.UserID)
	})
}

// SendInvite issues a 7-day "set your password" token for a newly invited user
// and emails an invitation link.
func (s *AuthService) SendInvite(ctx context.Context, userID uuid.UUID, toEmail, inviterName, tenantName string) error {
	return s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		raw, err := s.createResetToken(ctx, tx, userID, "invite", inviteExpiry)
		if err != nil {
			return err
		}
		link := fmt.Sprintf("%s/reset-password?token=%s&invite=1", s.appBaseURL, raw)
		return s.mailer.Send(ctx, email.Invite(toEmail, inviterName, tenantName, link))
	})
}

// createResetToken generates a random token, stores its hash, and returns the raw
// value. Any outstanding tokens of the same purpose for the user are cleared.
func (s *AuthService) createResetToken(ctx context.Context, tx pgx.Tx, userID uuid.UUID, purpose string, ttl time.Duration) (string, error) {
	if err := s.resetRepo.DeleteActiveForUser(ctx, tx, userID, purpose); err != nil {
		return "", err
	}
	b := make([]byte, resetTokenRawBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	raw := hex.EncodeToString(b)
	rt := &repository.PasswordResetToken{
		ID:        uuid.New(),
		UserID:    userID,
		TokenHash: hashToken(raw),
		Purpose:   purpose,
		ExpiresAt: time.Now().Add(ttl),
	}
	if err := s.resetRepo.Create(ctx, tx, rt); err != nil {
		return "", err
	}
	return raw, nil
}

// ── Internal helpers ──────────────────────────────────────────────────────────

func (s *AuthService) issueTokens(
	ctx context.Context, tx pgx.Tx,
	user *domain.User,
	tenantID, roleID uuid.UUID,
	roleName string,
	perms []string,
	tenantInfos []TenantInfo,
) (*Tokens, error) {
	claims := &Claims{
		UserID:      user.ID,
		Email:       user.Email,
		TenantID:    tenantID,
		RoleID:      roleID,
		RoleName:    roleName,
		Permissions: perms,
		Tenants:     tenantInfos,
	}
	accessToken, err := s.jwt.Generate(claims)
	if err != nil {
		return nil, fmt.Errorf("generate access token: %w", err)
	}

	raw, err := generateRefreshToken()
	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	rt := &domain.RefreshToken{
		ID:        uuid.New(),
		UserID:    user.ID,
		TenantID:  tenantID,
		RoleID:    roleID,
		TokenHash: hashToken(raw),
		ExpiresAt: time.Now().Add(refreshTokenExpiry),
	}
	if err := s.tokenRepo.Create(ctx, tx, rt); err != nil {
		return nil, fmt.Errorf("store refresh token: %w", err)
	}

	return &Tokens{AccessToken: accessToken, RefreshToken: raw}, nil
}

// buildTenantInfos fetches names for a list of memberships.
func (s *AuthService) buildTenantInfos(ctx context.Context, tx pgx.Tx, ms []*domain.TenantMembership) ([]TenantInfo, error) {
	infos := make([]TenantInfo, 0, len(ms))
	for _, m := range ms {
		tenant, err := s.tenantRepo.GetByID(ctx, tx, m.TenantID)
		if err != nil {
			return nil, err
		}
		roleName, err := s.roleRepo.GetName(ctx, tx, m.RoleID)
		if err != nil {
			return nil, err
		}
		infos = append(infos, TenantInfo{
			TenantID:   m.TenantID,
			TenantName: tenant.Name,
			RoleID:     m.RoleID,
			RoleName:   roleName,
		})
	}
	return infos, nil
}

// uniqueSlug generates a slug from name, appending -N if a collision exists.
var nonAlphanumeric = regexp.MustCompile(`[^a-z0-9]+`)

func slugify(s string) string {
	s = strings.ToLower(s)
	s = nonAlphanumeric.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func (s *AuthService) uniqueSlug(ctx context.Context, tx pgx.Tx, name string) (string, error) {
	base := slugify(name)
	for i := range 100 {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		exists, err := s.tenantRepo.SlugExists(ctx, tx, candidate)
		if err != nil {
			return "", err
		}
		if !exists {
			return candidate, nil
		}
	}
	return "", errors.New("could not generate unique tenant slug")
}

// generateRefreshToken returns 32 random bytes as a hex string.
func generateRefreshToken() (string, error) {
	b := make([]byte, refreshRawBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// hashToken returns the SHA-256 hex digest of a raw token.
func hashToken(raw string) string {
	h := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(h[:])
}

func activeMemberships(ms []*domain.TenantMembership) []*domain.TenantMembership {
	var out []*domain.TenantMembership
	for _, m := range ms {
		if m.IsActive {
			out = append(out, m)
		}
	}
	return out
}

func ptr[T any](v T) *T { return &v }
