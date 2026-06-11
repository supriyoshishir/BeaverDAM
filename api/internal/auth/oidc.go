// Package auth provides the OIDC sign-in code path for future government /
// enterprise identity integration (Microsoft Entra ID, Okta, GC "public_secure").
//
// This is fully wired but inert until providers are configured: set the
// client id/secret/issuer per provider via env/Key Vault and the path lights up
// with no code changes. Local password auth always remains available.
package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// OIDCProvider is the static configuration for one identity provider.
type OIDCProvider struct {
	Name         string // "entra_id", "okta", "public_secure"
	ClientID     string
	ClientSecret string
	IssuerURL    string // e.g. https://login.microsoftonline.com/{tenant}/v2.0
	RedirectURL  string
	Scopes       []string // defaults to [openid, profile, email] when empty
}

// OIDCUserInfo is the normalized identity returned after a successful exchange.
type OIDCUserInfo struct {
	Subject string // stable external_id ("sub")
	Email   string
	Name    string
	Groups  []string
}

// OIDCService abstracts the authorization-code flow so it can be mocked in tests.
type OIDCService interface {
	GetAuthorizationURL(provider string, state string) (string, error)
	ExchangeCode(ctx context.Context, provider string, code string) (*OIDCUserInfo, error)
}

var (
	ErrProviderNotConfigured = errors.New("oidc provider not configured")
	ErrInvalidIDToken        = errors.New("invalid id token")
)

// StdOIDCService is the production implementation backed by go-oidc + oauth2.
// Providers are discovered lazily (the first request per provider performs OIDC
// discovery against the issuer) and then cached.
type StdOIDCService struct {
	providers map[string]OIDCProvider

	mu       sync.Mutex
	verified map[string]*verifiedProvider
}

type verifiedProvider struct {
	oauth    *oauth2.Config
	verifier *oidc.IDTokenVerifier
}

func NewStdOIDCService(providers []OIDCProvider) *StdOIDCService {
	m := make(map[string]OIDCProvider, len(providers))
	for _, p := range providers {
		m[p.Name] = p
	}
	return &StdOIDCService{providers: m, verified: map[string]*verifiedProvider{}}
}

func defaultScopes(s []string) []string {
	if len(s) > 0 {
		return s
	}
	return []string{oidc.ScopeOpenID, "profile", "email"}
}

// resolve performs (cached) OIDC discovery for a provider.
func (s *StdOIDCService) resolve(ctx context.Context, name string) (*verifiedProvider, error) {
	cfg, ok := s.providers[name]
	if !ok || cfg.ClientID == "" || cfg.IssuerURL == "" {
		return nil, ErrProviderNotConfigured
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if vp, ok := s.verified[name]; ok {
		return vp, nil
	}

	provider, err := oidc.NewProvider(ctx, cfg.IssuerURL)
	if err != nil {
		return nil, fmt.Errorf("oidc discovery for %q: %w", name, err)
	}
	vp := &verifiedProvider{
		oauth: &oauth2.Config{
			ClientID:     cfg.ClientID,
			ClientSecret: cfg.ClientSecret,
			RedirectURL:  cfg.RedirectURL,
			Endpoint:     provider.Endpoint(),
			Scopes:       defaultScopes(cfg.Scopes),
		},
		verifier: provider.Verifier(&oidc.Config{ClientID: cfg.ClientID}),
	}
	s.verified[name] = vp
	return vp, nil
}

func (s *StdOIDCService) GetAuthorizationURL(provider, state string) (string, error) {
	vp, err := s.resolve(context.Background(), provider)
	if err != nil {
		return "", err
	}
	return vp.oauth.AuthCodeURL(state), nil
}

func (s *StdOIDCService) ExchangeCode(ctx context.Context, provider, code string) (*OIDCUserInfo, error) {
	vp, err := s.resolve(ctx, provider)
	if err != nil {
		return nil, err
	}

	token, err := vp.oauth.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("code exchange: %w", err)
	}
	rawID, ok := token.Extra("id_token").(string)
	if !ok {
		return nil, ErrInvalidIDToken
	}
	idToken, err := vp.verifier.Verify(ctx, rawID)
	if err != nil {
		return nil, fmt.Errorf("verify id token: %w", err)
	}

	var claims struct {
		Sub    string   `json:"sub"`
		Email  string   `json:"email"`
		Name   string   `json:"name"`
		Groups []string `json:"groups"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return nil, fmt.Errorf("parse claims: %w", err)
	}
	return &OIDCUserInfo{
		Subject: claims.Sub,
		Email:   claims.Email,
		Name:    claims.Name,
		Groups:  claims.Groups,
	}, nil
}

// Configured reports whether any usable provider is registered.
func (s *StdOIDCService) Configured() bool {
	for _, p := range s.providers {
		if p.ClientID != "" && p.IssuerURL != "" {
			return true
		}
	}
	return false
}
