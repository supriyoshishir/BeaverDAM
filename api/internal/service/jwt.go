package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// TenantInfo is embedded in the JWT so the frontend can render a tenant switcher
// without an extra round-trip.
type TenantInfo struct {
	TenantID   uuid.UUID `json:"id"`
	TenantName string    `json:"name"`
	RoleID     uuid.UUID `json:"rid"`
	RoleName   string    `json:"rname"`
}

// Claims is the JWT payload.
type Claims struct {
	jwt.RegisteredClaims
	UserID      uuid.UUID    `json:"uid"`
	Email       string       `json:"email"`
	TenantID    uuid.UUID    `json:"tid"`
	RoleID      uuid.UUID    `json:"rid"`
	RoleName    string       `json:"rname"`
	Permissions []string     `json:"perms"`
	Tenants     []TenantInfo `json:"tenants,omitempty"`
}

// JWTService generates and validates access tokens.
type JWTService struct {
	secret []byte
	expiry time.Duration
}

func NewJWTService(secret string, expiry time.Duration) *JWTService {
	return &JWTService{secret: []byte(secret), expiry: expiry}
}

func (s *JWTService) Generate(c *Claims) (string, error) {
	now := time.Now()
	c.RegisteredClaims = jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(now.Add(s.expiry)),
		IssuedAt:  jwt.NewNumericDate(now),
		ID:        uuid.NewString(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(s.secret)
}

func (s *JWTService) Parse(raw string) (*Claims, error) {
	c := &Claims{}
	tok, err := jwt.ParseWithClaims(raw, c, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil {
		return nil, err
	}
	if !tok.Valid {
		return nil, errors.New("invalid token")
	}
	return c, nil
}
