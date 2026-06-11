package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/repository"
)

type AnalyticsService struct {
	db   *repository.DB
	repo *repository.AnalyticsRepo
}

func NewAnalyticsService(db *repository.DB) *AnalyticsService {
	return &AnalyticsService{db: db, repo: repository.NewAnalyticsRepo()}
}

// ParsePeriod maps "30d" | "90d" | "1y" to a number of days (default 30).
func ParsePeriod(p string) int {
	switch p {
	case "90d":
		return 90
	case "1y":
		return 365
	default:
		return 30
	}
}

func (s *AnalyticsService) Overview(ctx context.Context, tenantID uuid.UUID) (*repository.Overview, error) {
	var out *repository.Overview
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.repo.Overview(ctx, tx)
		return err
	})
	return out, err
}

func (s *AnalyticsService) Uploads(ctx context.Context, tenantID uuid.UUID, days int) ([]repository.DailyCount, error) {
	var out []repository.DailyCount
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.repo.UploadsSeries(ctx, tx, days)
		return err
	})
	return out, err
}

func (s *AnalyticsService) Storage(ctx context.Context, tenantID uuid.UUID, days int) ([]repository.DailyBytes, error) {
	var out []repository.DailyBytes
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.repo.StorageSeries(ctx, tx, days)
		return err
	})
	return out, err
}

func (s *AnalyticsService) AssetTypes(ctx context.Context, tenantID uuid.UUID) ([]repository.TypeCount, error) {
	var out []repository.TypeCount
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.repo.AssetTypes(ctx, tx)
		return err
	})
	return out, err
}

func (s *AnalyticsService) TopAssets(ctx context.Context, tenantID uuid.UUID, days, limit int) ([]repository.TopAsset, error) {
	var out []repository.TopAsset
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.repo.TopAssets(ctx, tx, days, limit)
		return err
	})
	return out, err
}

func (s *AnalyticsService) UserActivity(ctx context.Context, tenantID uuid.UUID, days int) ([]repository.UserActivity, error) {
	var out []repository.UserActivity
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		var err error
		out, err = s.repo.UserActivity(ctx, tx, days)
		return err
	})
	return out, err
}
