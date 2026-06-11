package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/beaverdam/beaverdam/internal/email"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
	"github.com/beaverdam/beaverdam/internal/testutil"
)

func newAuthService(t *testing.T) *service.AuthService {
	t.Helper()
	pool := testutil.SetupDB(t)
	db := repository.NewDB(pool)
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)
	return service.NewAuthService(db, jwt, email.NewLogSender(), "http://localhost:3000")
}

// ── Register ──────────────────────────────────────────────────────────────────

func TestRegister(t *testing.T) {
	svc := newAuthService(t)
	ctx := context.Background()

	tests := []struct {
		name        string
		email       string
		password    string
		displayName string
		tenantName  string
		wantErr     error
	}{
		{
			name:        "happy path",
			email:       "alice@example.com",
			password:    "Password1!",
			displayName: "Alice",
			tenantName:  "Acme Corp",
			wantErr:     nil,
		},
		{
			name:        "duplicate email",
			email:       "alice@example.com", // same as above
			password:    "Password2!",
			displayName: "Alice2",
			tenantName:  "Other Corp",
			wantErr:     service.ErrEmailTaken,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := svc.Register(ctx, tc.email, tc.password, tc.displayName, tc.tenantName)
			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantErr)
				}
				if !isError(err, tc.wantErr) {
					t.Fatalf("expected %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tokens.AccessToken == "" {
				t.Error("access token is empty")
			}
			if tokens.RefreshToken == "" {
				t.Error("refresh token is empty")
			}
		})
	}
}

// ── Login ─────────────────────────────────────────────────────────────────────

func TestLogin(t *testing.T) {
	svc := newAuthService(t)
	ctx := context.Background()

	// Pre-register a user.
	_, err := svc.Register(ctx, "bob@example.com", "password123", "Bob", "Bob's Org")
	if err != nil {
		t.Fatalf("setup register: %v", err)
	}

	tests := []struct {
		name    string
		email   string
		pass    string
		wantErr error
	}{
		{"happy path", "bob@example.com", "password123", nil},
		{"wrong password", "bob@example.com", "wrongpass", service.ErrInvalidCreds},
		{"unknown email", "nobody@example.com", "password123", service.ErrInvalidCreds},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens, err := svc.Login(ctx, tc.email, tc.pass)
			if tc.wantErr != nil {
				if !isError(err, tc.wantErr) {
					t.Fatalf("expected %v, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tokens.AccessToken == "" {
				t.Error("access token is empty")
			}
		})
	}
}

// ── JWT round-trip ────────────────────────────────────────────────────────────

func TestJWTRoundTrip(t *testing.T) {
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)
	claims := &service.Claims{
		Email:       "test@example.com",
		RoleName:    "editor",
		Permissions: []string{"asset:view", "asset:upload"},
	}

	raw, err := jwt.Generate(claims)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}

	parsed, err := jwt.Parse(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.Email != claims.Email {
		t.Errorf("email: got %q want %q", parsed.Email, claims.Email)
	}
	if parsed.RoleName != claims.RoleName {
		t.Errorf("role: got %q want %q", parsed.RoleName, claims.RoleName)
	}
	if len(parsed.Permissions) != 2 {
		t.Errorf("permissions: got %d want 2", len(parsed.Permissions))
	}
}

func TestJWTExpiry(t *testing.T) {
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", -1*time.Second) // already expired
	raw, _ := jwt.Generate(&service.Claims{Email: "x@x.com"})
	_, err := jwt.Parse(raw)
	if err == nil {
		t.Error("expected error for expired token, got nil")
	}
}

// ── Refresh token rotation ────────────────────────────────────────────────────

func TestRefreshRotation(t *testing.T) {
	svc := newAuthService(t)
	ctx := context.Background()

	_, err := svc.Register(ctx, "carol@example.com", "password123", "Carol", "Carol's Org")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	tokens, err := svc.Login(ctx, "carol@example.com", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	t.Run("valid rotation", func(t *testing.T) {
		newTokens, err := svc.Refresh(ctx, tokens.RefreshToken)
		if err != nil {
			t.Fatalf("refresh: %v", err)
		}
		if newTokens.AccessToken == "" {
			t.Error("new access token is empty")
		}
		if newTokens.RefreshToken == tokens.RefreshToken {
			t.Error("refresh token was not rotated")
		}
		// Old token should now be revoked.
		_, err = svc.Refresh(ctx, tokens.RefreshToken)
		if !isError(err, service.ErrTokenRevoked) {
			t.Errorf("expected ErrTokenRevoked on reuse, got %v", err)
		}
	})
}

func TestRefreshReuseRevokesAll(t *testing.T) {
	svc := newAuthService(t)
	ctx := context.Background()

	_, err := svc.Register(ctx, "dave@example.com", "password123", "Dave", "Dave's Org")
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	tokens, err := svc.Login(ctx, "dave@example.com", "password123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	// Use it once so rotation happens.
	newTokens, err := svc.Refresh(ctx, tokens.RefreshToken)
	if err != nil {
		t.Fatalf("first refresh: %v", err)
	}

	// Simulate token theft: reuse the original (revoked) token.
	_, err = svc.Refresh(ctx, tokens.RefreshToken)
	if !isError(err, service.ErrTokenRevoked) {
		t.Fatalf("expected ErrTokenRevoked, got %v", err)
	}

	// The new token should also be invalidated (all tokens revoked).
	_, err = svc.Refresh(ctx, newTokens.RefreshToken)
	if err == nil {
		t.Error("expected error after all-revoke, got nil")
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func isError(err, target error) bool {
	return errors.Is(err, target)
}
