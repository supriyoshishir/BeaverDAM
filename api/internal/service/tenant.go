package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
)

var ErrTenantNotFound = errors.New("tenant not found")

// TenantService reads and updates the current tenant + its usage stats.
type TenantService struct {
	db         *repository.DB
	tenantRepo *repository.TenantRepo
}

func NewTenantService(db *repository.DB) *TenantService {
	return &TenantService{db: db, tenantRepo: repository.NewTenantRepo()}
}

// TenantStats bundles usage counters for the settings dashboard.
type TenantStats struct {
	StorageUsedBytes  int64 `json:"storage_used_bytes"`
	StorageLimitBytes int64 `json:"storage_limit_bytes"`
	AssetCount        int   `json:"asset_count"`
	MemberCount       int   `json:"member_count"`
}

// Get returns the tenant record (global table — no tenant RLS context).
func (s *TenantService) Get(ctx context.Context, tenantID uuid.UUID) (*domain.Tenant, error) {
	var t *domain.Tenant
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		var err error
		t, err = s.tenantRepo.GetByID(ctx, tx, tenantID)
		if err != nil {
			return ErrTenantNotFound
		}
		return nil
	})
	return t, err
}

// Update changes the tenant name and/or settings. A nil field is left unchanged.
func (s *TenantService) Update(ctx context.Context, tenantID uuid.UUID, name *string, settings json.RawMessage) (*domain.Tenant, error) {
	var out *domain.Tenant
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		current, err := s.tenantRepo.GetByID(ctx, tx, tenantID)
		if err != nil {
			return ErrTenantNotFound
		}
		newName := current.Name
		if name != nil && strings.TrimSpace(*name) != "" {
			newName = strings.TrimSpace(*name)
		}
		newSettings := current.Settings
		if settings != nil {
			newSettings = settings
		}
		if err := s.tenantRepo.Update(ctx, tx, tenantID, newName, newSettings); err != nil {
			return err
		}
		out, err = s.tenantRepo.GetByID(ctx, tx, tenantID)
		return err
	})
	return out, err
}

// Stats returns storage + counts for the tenant.
func (s *TenantService) Stats(ctx context.Context, tenantID uuid.UUID) (*TenantStats, error) {
	stats := &TenantStats{}
	err := s.db.WithNoTenant(ctx, func(tx pgx.Tx) error {
		t, err := s.tenantRepo.GetByID(ctx, tx, tenantID)
		if err != nil {
			return ErrTenantNotFound
		}
		stats.StorageUsedBytes = t.StorageUsedBytes
		stats.StorageLimitBytes = t.StorageLimitBytes
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		ac, mc, err := s.tenantRepo.Counts(ctx, tx)
		if err != nil {
			return err
		}
		stats.AssetCount = ac
		stats.MemberCount = mc
		return nil
	})
	return stats, err
}
