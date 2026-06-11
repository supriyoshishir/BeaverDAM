package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/beaverdam/beaverdam/internal/domain"
	"github.com/beaverdam/beaverdam/internal/repository"
)

var (
	ErrCommentNotFound  = errors.New("comment not found")
	ErrCommentForbidden = errors.New("not allowed to modify this comment")
)

// CommentNode is a comment with its nested replies (one level of threading).
type CommentNode struct {
	*domain.Comment
	Replies []*CommentNode `json:"replies,omitempty"`
}

type CommentService struct {
	db          *repository.DB
	commentRepo *repository.CommentRepo
}

func NewCommentService(db *repository.DB) *CommentService {
	return &CommentService{db: db, commentRepo: repository.NewCommentRepo()}
}

// List returns threaded comments for an asset. When isExternal is true,
// internal comments are excluded entirely (including as parents).
func (s *CommentService) List(ctx context.Context, tenantID, assetID uuid.UUID, isExternal bool) ([]*CommentNode, error) {
	var roots []*CommentNode
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		comments, err := s.commentRepo.ListForAsset(ctx, tx, assetID, !isExternal)
		if err != nil {
			return err
		}
		roots = buildThreads(comments)
		return nil
	})
	return roots, err
}

// buildThreads assembles a flat, time-ordered comment list into a two-level tree.
func buildThreads(comments []*domain.Comment) []*CommentNode {
	byID := make(map[uuid.UUID]*CommentNode, len(comments))
	for _, c := range comments {
		byID[c.ID] = &CommentNode{Comment: c}
	}
	var roots []*CommentNode
	for _, c := range comments {
		node := byID[c.ID]
		if c.ParentID != nil {
			if parent, ok := byID[*c.ParentID]; ok {
				parent.Replies = append(parent.Replies, node)
				continue
			}
		}
		roots = append(roots, node)
	}
	return roots
}

// CreateCommentInput carries the request data for posting a comment.
type CreateCommentInput struct {
	Body       string
	ParentID   *uuid.UUID
	IsInternal bool
}

// Create posts a new comment. If isExternal is true, the comment is forced
// to is_internal=false regardless of what the client requested.
func (s *CommentService) Create(ctx context.Context, tenantID, assetID, userID uuid.UUID, in CreateCommentInput, isExternal bool) (*domain.Comment, error) {
	isInternal := in.IsInternal
	if isExternal {
		isInternal = false // external users can never create internal comments
	}

	c := &domain.Comment{
		ID:         uuid.New(),
		TenantID:   tenantID,
		AssetID:    assetID,
		UserID:     userID,
		ParentID:   in.ParentID,
		Body:       in.Body,
		IsInternal: isInternal,
	}
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		return s.commentRepo.Create(ctx, tx, c)
	})
	return c, err
}

// Update edits a comment body. Only the author may edit their own comment.
func (s *CommentService) Update(ctx context.Context, tenantID, commentID, userID uuid.UUID, body string) (*domain.Comment, error) {
	var updated *domain.Comment
	err := s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		c, err := s.commentRepo.GetByID(ctx, tx, commentID)
		if err != nil {
			return ErrCommentNotFound
		}
		if c.UserID != userID {
			return ErrCommentForbidden
		}
		if err := s.commentRepo.Update(ctx, tx, commentID, body); err != nil {
			return err
		}
		c.Body = body
		updated = c
		return nil
	})
	return updated, err
}

// Delete removes a comment. Allowed if the user is the author OR has the
// comment:delete permission (passed as canDeleteAny).
func (s *CommentService) Delete(ctx context.Context, tenantID, commentID, userID uuid.UUID, canDeleteAny bool) error {
	return s.db.WithTenant(ctx, tenantID, func(tx pgx.Tx) error {
		c, err := s.commentRepo.GetByID(ctx, tx, commentID)
		if err != nil {
			return ErrCommentNotFound
		}
		if c.UserID != userID && !canDeleteAny {
			return ErrCommentForbidden
		}
		return s.commentRepo.Delete(ctx, tx, commentID)
	})
}
