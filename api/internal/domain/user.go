package domain

import (
	"time"

	"github.com/google/uuid"
)

type AuthProvider string

const (
	AuthProviderLocal   AuthProvider = "local"
	AuthProviderEntraID AuthProvider = "entra_id"
	AuthProviderOkta    AuthProvider = "okta"
)

type User struct {
	ID            uuid.UUID
	Email         string
	PasswordHash  *string // nil for external auth providers
	DisplayName   string
	AvatarURL     *string
	AuthProvider  AuthProvider
	ExternalID    *string // ID from external IdP; nil for local accounts
	EmailVerified bool
	IsActive      bool
	LastLoginAt   *time.Time
	CreatedAt     time.Time
	UpdatedAt     time.Time
}
