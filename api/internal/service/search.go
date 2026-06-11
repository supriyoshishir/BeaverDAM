package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/search"
	"github.com/beaverdam/beaverdam/internal/storage"
)

// SearchService wraps a search backend and enriches hits with download URLs.
type SearchService struct {
	backend search.SearchService
	storage storage.Storage
}

func NewSearchService(backend search.SearchService, stor storage.Storage) *SearchService {
	return &SearchService{backend: backend, storage: stor}
}

// SearchResult is the enriched search response returned to handlers.
type SearchResult struct {
	Hits       []*SearchHit  `json:"hits"`
	Facets     search.Facets `json:"facets"`
	Total      int           `json:"total"`
	NextCursor string        `json:"next_cursor,omitempty"`
	HasMore    bool          `json:"has_more"`
}

type SearchHit struct {
	Asset       any               `json:"asset"`
	DownloadURL string            `json:"download_url,omitempty"`
	Highlights  map[string]string `json:"highlights,omitempty"`
}

func (s *SearchService) Search(ctx context.Context, tenantID uuid.UUID, q search.Query) (*SearchResult, error) {
	res, err := s.backend.SearchAssets(ctx, tenantID, q)
	if err != nil {
		return nil, err
	}

	out := &SearchResult{
		Facets:     res.Facets,
		Total:      res.Total,
		NextCursor: res.NextCursor,
		HasMore:    res.HasMore,
		Hits:       make([]*SearchHit, 0, len(res.Hits)),
	}
	for _, h := range res.Hits {
		url, _ := s.storage.GenerateDownloadURL(ctx, tenantID, h.Asset.BlobPath, downloadURLExpiry)
		out.Hits = append(out.Hits, &SearchHit{
			Asset:       h.Asset,
			DownloadURL: url,
			Highlights:  h.Highlights,
		})
	}
	return out, nil
}

// compile-time guard: the Postgres backend satisfies the interface.
var _ search.SearchService = (*search.PostgresSearch)(nil)

// repoBackedSearch is a convenience constructor used by main.go.
func NewPostgresSearchService(db *repository.DB, stor storage.Storage) *SearchService {
	return NewSearchService(search.NewPostgres(db), stor)
}
