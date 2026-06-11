package auth

import "context"

// MockOIDCService returns a fixed user for any code, for tests and local dev
// without a real IdP. The authorization URL is a deterministic stub.
type MockOIDCService struct {
	User OIDCUserInfo
}

func NewMockOIDCService(user OIDCUserInfo) *MockOIDCService {
	return &MockOIDCService{User: user}
}

func (m *MockOIDCService) GetAuthorizationURL(provider, state string) (string, error) {
	return "https://idp.example.test/authorize?provider=" + provider + "&state=" + state, nil
}

func (m *MockOIDCService) ExchangeCode(_ context.Context, _ string, _ string) (*OIDCUserInfo, error) {
	u := m.User
	return &u, nil
}
