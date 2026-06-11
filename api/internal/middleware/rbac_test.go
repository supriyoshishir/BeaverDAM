package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/beaverdam/beaverdam/internal/middleware"
	"github.com/beaverdam/beaverdam/internal/service"
)

// buildJWT signs a real JWT so Auth middleware can parse it.
func buildJWT(t *testing.T, perms []string) string {
	t.Helper()
	jwt := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)
	raw, err := jwt.Generate(&service.Claims{
		UserID:      uuid.New(),
		Email:       "test@example.com",
		TenantID:    uuid.New(),
		RoleID:      uuid.New(),
		RoleName:    "editor",
		Permissions: perms,
	})
	if err != nil {
		t.Fatalf("generate JWT: %v", err)
	}
	return raw
}

// ── RequirePermission ─────────────────────────────────────────────────────────

func TestRequirePermission(t *testing.T) {
	tests := []struct {
		name       string
		userPerms  []string
		required   string
		wantStatus int
	}{
		{"allowed", []string{"asset:view", "asset:upload"}, "asset:view", http.StatusOK},
		{"denied — missing perm", []string{"asset:view"}, "asset:upload", http.StatusForbidden},
		{"denied — empty perms", []string{}, "asset:view", http.StatusForbidden},
	}

	jwtSvc := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			token := buildJWT(t, tc.userPerms)

			handler := middleware.Chain(
				middleware.Auth(jwtSvc),
				middleware.RequirePermission(tc.required),
			)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			}))

			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Errorf("status: got %d want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

// ── Auth middleware ───────────────────────────────────────────────────────────

func TestAuthMiddleware(t *testing.T) {
	jwtSvc := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, ok := middleware.UserFromContext(r.Context())
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	})

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
	}{
		{"valid bearer", "Bearer " + buildJWT(t, nil), http.StatusOK},
		{"missing header", "", http.StatusUnauthorized},
		{"bad scheme", "Basic dXNlcjpwYXNz", http.StatusUnauthorized},
		{"malformed token", "Bearer not.a.jwt", http.StatusUnauthorized},
	}

	handler := middleware.Auth(jwtSvc)(next)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Errorf("status: got %d want %d", rec.Code, tc.wantStatus)
			}
		})
	}
}

// ── TenantContext middleware ───────────────────────────────────────────────────

func TestTenantContextMiddleware(t *testing.T) {
	jwtSvc := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)
	tenantID := uuid.New()

	raw, _ := jwtSvc.Generate(&service.Claims{
		UserID:   uuid.New(),
		TenantID: tenantID,
		RoleID:   uuid.New(),
	})

	var gotTenantID uuid.UUID
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := middleware.TenantIDFromContext(r.Context())
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		gotTenantID = id
		w.WriteHeader(http.StatusOK)
	})

	handler := middleware.Chain(
		middleware.Auth(jwtSvc),
		middleware.TenantContext(),
	)(inner)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+raw)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d want 200", rec.Code)
	}
	if gotTenantID != tenantID {
		t.Errorf("tenant ID: got %v want %v", gotTenantID, tenantID)
	}
}

// ── HasPermission helper ──────────────────────────────────────────────────────

func TestHasPermission(t *testing.T) {
	// HasPermission reads from middleware's internal context key, so we exercise
	// it through a real middleware chain (Auth sets the key correctly).
	jwtSvc := service.NewJWTService("test-secret-at-least-32-bytes!!", 15*time.Minute)

	token := buildJWT(t, []string{"asset:view"})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	var ctxCapture context.Context
	handler := middleware.Auth(jwtSvc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctxCapture = r.Context()
		w.WriteHeader(http.StatusOK)
	}))
	handler.ServeHTTP(httptest.NewRecorder(), req)

	if !middleware.HasPermission(ctxCapture, "asset:view") {
		t.Error("expected HasPermission(asset:view) = true")
	}
	if middleware.HasPermission(ctxCapture, "asset:delete") {
		t.Error("expected HasPermission(asset:delete) = false")
	}
}
