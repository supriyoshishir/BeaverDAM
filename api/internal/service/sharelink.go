package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/storage"
)

var (
	ErrShareNotFound    = errors.New("share link not found")
	ErrShareExpired     = errors.New("share link has expired")
	ErrShareExhausted   = errors.New("share link download limit reached")
	ErrSharePasswordReq = errors.New("password required")
	ErrSharePasswordBad = errors.New("incorrect password")
	ErrShareNoTarget    = errors.New("share link must reference an asset or a collection")
	ErrShareBothTargets = errors.New("share link cannot reference both an asset and a collection")
)

const (
	shareTokenBytes  = 32
	shareViewTTL     = 15 * time.Minute
	shareDownloadTTL = time.Hour
)

type ShareLinkService struct {
	db        *repository.DB
	storage   storage.Storage
	baseURL   string
	shareRepo *repository.ShareLinkRepo
	assetRepo *repository.AssetRepo
	collRepo  *repository.CollectionRepo
	notifRepo *repository.NotificationRepo
}

func NewShareLinkService(db *repository.DB, stor storage.Storage, baseURL string) *ShareLinkService {
	return &ShareLinkService{
		db:        db,
		storage:   stor,
		baseURL:   strings.TrimRight(baseURL, "/"),
		shareRepo: repository.NewShareLinkRepo(),
		assetRepo: repository.NewAssetRepo(),
		collRepo:  repository.NewCollectionRepo(),
		notifRepo: repository.NewNotificationRepo(),
	}
}

// ── Management (authenticated) ────────────────────────────────────────────────

type CreateShareLinkInput struct {
	AssetID      *uuid.UUID
	CollectionID *uuid.UUID
	Permissions  []string
	Password     string
	ExpiresAt    *time.Time
	MaxDownloads *int
}

// ShareLinkResult is a created link with its public URL.
type ShareLinkResult struct {
	Link *domain.ShareLink
	URL  string
}

func (s *ShareLinkService) Create(ctx context.Context, tenantID, userID uuid.UUID, in CreateShareLinkInput) (*ShareLinkResult, error) {
	if in.AssetID == nil && in.CollectionID == nil {
		return nil, ErrShareNoTarget
	}
	if in.AssetID != nil && in.CollectionID != nil {
		return nil, ErrShareBothTargets
	}

	perms := in.Permissions
	if len(perms) == 0 {
		perms = []string{"view"}
	}

	token, err := randomToken()
	if err != nil {
		return nil, err
	}

	link := &domain.ShareLink{
		ID:           uuid.New(),
		TenantID:     tenantID,
		Token:        token,
		AssetID:      in.AssetID,
		CollectionID: in.CollectionID,
		CreatedBy:    userID,
		Permissions:  perms,
		ExpiresAt:    in.ExpiresAt,
		MaxDownloads: in.MaxDownloads,
		IsActive:     true,
	}
	if in.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcryptCost)
		if err != nil {
			return nil, err
		}
		h := string(hash)
		link.PasswordHash = &h
	}

	err = s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.shareRepo.Create(ctx, tx, link)
	})
	if err != nil {
		return nil, err
	}
	return &ShareLinkResult{Link: link, URL: s.baseURL + "/s/" + token}, nil
}

func (s *ShareLinkService) List(ctx context.Context, tenantID uuid.UUID) ([]*domain.ShareLink, error) {
	var out []*domain.ShareLink
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.shareRepo.ListActive(ctx, tx)
		return err
	})
	return out, err
}

func (s *ShareLinkService) Deactivate(ctx context.Context, tenantID, id uuid.UUID) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		if _, err := s.shareRepo.GetByID(ctx, tx, id); err != nil {
			return ErrShareNotFound
		}
		return s.shareRepo.Deactivate(ctx, tx, id)
	})
}

// ── Public access (unauthenticated) ───────────────────────────────────────────

// ShareMeta is the safe, public-facing description of a link.
type ShareMeta struct {
	Permissions   []string   `json:"permissions"`
	NeedsPassword bool       `json:"needs_password"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	IsCollection  bool       `json:"is_collection"`
}

// ResolveMeta validates a token and returns its public metadata.
func (s *ShareLinkService) ResolveMeta(ctx context.Context, token string) (*ShareMeta, error) {
	var meta *ShareMeta
	err := s.db.WithShareToken(ctx, token, func(tx pgx.Tx) error {
		link, err := s.validLink(ctx, tx, token)
		if err != nil {
			return err
		}
		meta = &ShareMeta{
			Permissions:   link.Permissions,
			NeedsPassword: link.PasswordHash != nil,
			ExpiresAt:     link.ExpiresAt,
			IsCollection:  link.CollectionID != nil,
		}
		return nil
	})
	return meta, err
}

// VerifyPassword checks a password against a protected link.
func (s *ShareLinkService) VerifyPassword(ctx context.Context, token, password string) error {
	return s.db.WithShareToken(ctx, token, func(tx pgx.Tx) error {
		link, err := s.validLink(ctx, tx, token)
		if err != nil {
			return err
		}
		return checkSharePassword(link, password)
	})
}

// SharedAsset is a single asset exposed through a share link.
type SharedAsset struct {
	Asset       *domain.Asset `json:"asset"`
	ViewURL     string        `json:"view_url"`
	DownloadURL string        `json:"download_url,omitempty"`
}

// GetSharedAssets returns the shared asset(s) with URLs honoring link permissions.
// clientIP and userAgent are recorded in the audit log on download-capable access.
func (s *ShareLinkService) GetSharedAssets(ctx context.Context, token, password, clientIP, userAgent string) ([]*SharedAsset, error) {
	var out []*SharedAsset

	err := s.db.WithShareToken(ctx, token, func(tx pgx.Tx) error {
		link, err := s.validLink(ctx, tx, token)
		if err != nil {
			return err
		}

		// Switch to the link's tenant so asset reads + writes pass RLS.
		if err := repository.SetTenantContext(ctx, tx, link.TenantID); err != nil {
			return err
		}

		if err := checkSharePassword(link, password); err != nil {
			return err
		}

		canDownload := contains(link.Permissions, "download")
		if canDownload && link.MaxDownloads != nil && link.DownloadCount >= *link.MaxDownloads {
			return ErrShareExhausted
		}

		assets, err := s.resolveAssets(ctx, tx, link)
		if err != nil {
			return err
		}

		for _, a := range assets {
			sa := &SharedAsset{Asset: a}
			sa.ViewURL = s.viewURL(ctx, tx, link.TenantID, a)
			if canDownload {
				sa.DownloadURL, _ = s.storage.GenerateDownloadURL(ctx, link.TenantID, a.BlobPath, shareDownloadTTL)
			}
			out = append(out, sa)
		}

		if canDownload {
			if err := s.shareRepo.IncrementDownloadCount(ctx, tx, link.ID); err != nil {
				return err
			}
			s.recordAccess(ctx, tx, link, clientIP, userAgent)
		}
		return nil
	})
	return out, err
}

// ── Internal helpers ──────────────────────────────────────────────────────────

// validLink loads a link by token and checks active + expiry. Caller must be
// inside a WithShareToken transaction.
func (s *ShareLinkService) validLink(ctx context.Context, tx pgx.Tx, token string) (*domain.ShareLink, error) {
	link, err := s.shareRepo.GetByToken(ctx, tx, token)
	if err != nil {
		return nil, ErrShareNotFound
	}
	if !link.IsActive {
		return nil, ErrShareNotFound // deactivated → 404
	}
	if link.ExpiresAt != nil && time.Now().After(*link.ExpiresAt) {
		return nil, ErrShareExpired
	}
	return link, nil
}

func (s *ShareLinkService) resolveAssets(ctx context.Context, tx pgx.Tx, link *domain.ShareLink) ([]*domain.Asset, error) {
	if link.AssetID != nil {
		a, err := s.assetRepo.GetByID(ctx, tx, *link.AssetID)
		if err != nil {
			return nil, ErrShareNotFound
		}
		return []*domain.Asset{a}, nil
	}
	// Collection share: return its assets (first page).
	ids, err := s.collRepo.ListAssetIDs(ctx, tx, *link.CollectionID, 200, 0)
	if err != nil {
		return nil, err
	}
	var out []*domain.Asset
	for _, id := range ids {
		if a, err := s.assetRepo.GetByID(ctx, tx, id); err == nil {
			out = append(out, a)
		}
	}
	return out, nil
}

// viewURL returns a preview URL: the medium thumbnail if present, else a
// short-lived SAS to the original.
func (s *ShareLinkService) viewURL(ctx context.Context, tx pgx.Tx, tenantID uuid.UUID, a *domain.Asset) string {
	thumbs, _ := s.assetRepo.GetThumbnails(ctx, tx, a.ID)
	for _, th := range thumbs {
		if th.Preset == domain.ThumbnailPresetMedium {
			if u, err := s.storage.GenerateDownloadURL(ctx, tenantID, th.BlobPath, shareViewTTL); err == nil {
				return u
			}
		}
	}
	u, _ := s.storage.GenerateDownloadURL(ctx, tenantID, a.BlobPath, shareViewTTL)
	return u
}

func (s *ShareLinkService) recordAccess(ctx context.Context, tx pgx.Tx, link *domain.ShareLink, clientIP, userAgent string) {
	resourceType := "asset"
	resourceID := link.AssetID
	if link.CollectionID != nil {
		resourceType = "collection"
		resourceID = link.CollectionID
	}
	_ = s.assetRepo.InsertAuditLog(ctx, tx, &domain.AuditLog{
		ID:           uuid.New(),
		TenantID:     link.TenantID,
		UserID:       nil, // anonymous public access
		Action:       "share.accessed",
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IPAddress:    nilIfEmpty(clientIP),
		UserAgent:    nilIfEmpty(userAgent),
	})
	// Notify the link creator that their share was accessed.
	_ = emitNotifications(ctx, tx, s.notifRepo, link.TenantID, []uuid.UUID{link.CreatedBy},
		domain.NotificationShareAccessed, "Share link accessed",
		"A shared item was downloaded", resourceType, resourceID)
}

func checkSharePassword(link *domain.ShareLink, password string) error {
	if link.PasswordHash == nil {
		return nil
	}
	if password == "" {
		return ErrSharePasswordReq
	}
	if bcrypt.CompareHashAndPassword([]byte(*link.PasswordHash), []byte(password)) != nil {
		return ErrSharePasswordBad
	}
	return nil
}

func randomToken() (string, error) {
	b := make([]byte, shareTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func contains(list []string, v string) bool {
	for _, s := range list {
		if s == v {
			return true
		}
	}
	return false
}

func nilIfEmpty(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
