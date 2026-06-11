package service_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"

	authpkg "github.com/beaverdam/beaverdam/internal/auth"
)

func TestLoginViaOIDC_NewUserNoMembership(t *testing.T) {
	suite := newSuite(t)
	ctx := context.Background()

	email := fmt.Sprintf("sso-new-%s@gov.test", uuid.NewString()[:8])
	res, err := suite.authSvc.LoginViaOIDC(ctx, "entra_id", authpkg.OIDCUserInfo{
		Subject: "ext-" + uuid.NewString(),
		Email:   email,
		Name:    "New Person",
	})
	if err != nil {
		t.Fatalf("LoginViaOIDC: %v", err)
	}
	// Authenticated at the IdP but no tenant membership yet.
	if !res.NeedsAccess {
		t.Errorf("expected NeedsAccess=true for a brand-new user, got %+v", res)
	}
	if res.Tokens != nil {
		t.Error("expected no tokens when access is pending")
	}
}

func TestLoginViaOIDC_LinksExistingEmail(t *testing.T) {
	suite := newSuite(t)
	ctx := context.Background()

	// A user who already registered (and thus owns a tenant + membership).
	email := fmt.Sprintf("sso-link-%s@gov.test", uuid.NewString()[:8])
	if _, err := suite.authSvc.Register(ctx, email, "password123", "Existing", "Gov Org"); err != nil {
		t.Fatalf("register: %v", err)
	}

	// First SSO sign-in matches by email → links the external identity and,
	// because a membership exists, issues tokens.
	subject := "ext-" + uuid.NewString()
	res, err := suite.authSvc.LoginViaOIDC(ctx, "entra_id", authpkg.OIDCUserInfo{
		Subject: subject,
		Email:   email,
		Name:    "Existing",
	})
	if err != nil {
		t.Fatalf("LoginViaOIDC (link): %v", err)
	}
	if res.NeedsAccess || res.Tokens == nil {
		t.Fatalf("expected tokens for a linked user with membership, got %+v", res)
	}

	// Second sign-in now resolves by (provider, external_id) and still works.
	res2, err := suite.authSvc.LoginViaOIDC(ctx, "entra_id", authpkg.OIDCUserInfo{
		Subject: subject,
		Email:   email,
	})
	if err != nil {
		t.Fatalf("LoginViaOIDC (relink): %v", err)
	}
	if res2.Tokens == nil {
		t.Error("expected tokens on subsequent SSO sign-in")
	}
}

func TestLoginViaOIDC_RequiresEmail(t *testing.T) {
	suite := newSuite(t)
	_, err := suite.authSvc.LoginViaOIDC(context.Background(), "okta", authpkg.OIDCUserInfo{
		Subject: "no-email",
	})
	if err == nil {
		t.Error("expected an error when the IdP returns no email")
	}
}

// Mock service smoke test (no DB): the authorization URL is deterministic.
func TestMockOIDCService(t *testing.T) {
	m := authpkg.NewMockOIDCService(authpkg.OIDCUserInfo{Subject: "s", Email: "a@b.c"})
	url, err := m.GetAuthorizationURL("entra_id", "state123")
	if err != nil {
		t.Fatal(err)
	}
	if url == "" {
		t.Error("expected a non-empty authorization URL")
	}
	info, err := m.ExchangeCode(context.Background(), "entra_id", "code")
	if err != nil || info.Email != "a@b.c" {
		t.Errorf("unexpected exchange result: %+v err=%v", info, err)
	}
}
