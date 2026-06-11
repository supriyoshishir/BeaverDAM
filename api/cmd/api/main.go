package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	authpkg "github.com/beaverdam/beaverdam/internal/auth"
	"github.com/beaverdam/beaverdam/internal/config"
	"github.com/beaverdam/beaverdam/internal/email"
	"github.com/beaverdam/beaverdam/internal/handler"
	"github.com/beaverdam/beaverdam/internal/middleware"
	"github.com/beaverdam/beaverdam/internal/queue"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/service"
	"github.com/beaverdam/beaverdam/internal/storage"
)

func main() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})

	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// ── Database ──────────────────────────────────────────────────────────────
	poolCfg, err := pgxpool.ParseConfig(cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to parse database URL")
	}
	poolCfg.MaxConns = cfg.Database.MaxConnections
	poolCfg.MinConns = cfg.Database.MinConnections

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to create connection pool")
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("database ping failed")
	}
	log.Info().Msg("connected to database")

	// ── Storage ───────────────────────────────────────────────────────────────
	var stor storage.Storage
	if cfg.Storage.UseEmulator {
		stor, err = storage.NewAzurite(
			cfg.Storage.AccountName, cfg.Storage.AccountKey,
			cfg.Storage.Container, cfg.Storage.Endpoint,
		)
	} else {
		stor, err = storage.NewAzure(
			cfg.Storage.AccountName, cfg.Storage.AccountKey, cfg.Storage.Container,
		)
	}
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init storage")
	}

	// ── Queue ─────────────────────────────────────────────────────────────────
	// Use Azure Service Bus when configured so a separate worker process receives
	// events; otherwise fall back to an in-process memory queue (dev only).
	var q queue.Queue
	if cfg.Queue.ConnectionString != "" {
		sb, sbErr := queue.NewServiceBus(cfg.Queue.ConnectionString, cfg.Worker.SubscriptionName)
		if sbErr != nil {
			log.Fatal().Err(sbErr).Msg("failed to init Service Bus")
		}
		q = sb
	} else {
		log.Warn().Msg("no Service Bus connection string — using in-memory queue (publishes won't reach a separate worker)")
		q = queue.NewMemoryQueue()
	}

	// ── Services ──────────────────────────────────────────────────────────────
	db := repository.NewDB(pool)
	mailer, mailErr := email.New(email.Config{
		ConnectionString: cfg.Email.ConnectionString,
		FromAddress:      cfg.Email.FromAddress,
		UseLog:           cfg.Email.UseLog,
	})
	if mailErr != nil {
		log.Fatal().Err(mailErr).Msg("failed to init email sender")
	}
	jwtSvc := service.NewJWTService(cfg.Auth.JWTSecret, cfg.Auth.TokenExpiry)
	authSvc := service.NewAuthService(db, jwtSvc, mailer, cfg.Server.AppBaseURL)
	assetSvc := service.NewAssetService(db, stor, q)
	collSvc := service.NewCollectionService(db, stor)
	tagSvc := service.NewTagService(db)
	commentSvc := service.NewCommentService(db)
	searchSvc := service.NewPostgresSearchService(db, stor)
	workflowSvc := service.NewWorkflowService(db)
	notifSvc := service.NewNotificationService(db)
	shareSvc := service.NewShareLinkService(db, stor, cfg.Server.AppBaseURL)
	analyticsSvc := service.NewAnalyticsService(db)
	auditSvc := service.NewAuditService(db)
	teamSvc := service.NewTeamService(db, authSvc)
	tenantSvc := service.NewTenantService(db)
	portalSvc := service.NewPublicPortalService(db, stor)

	// ── OIDC / SSO (inert until providers are configured via env/Key Vault) ─────
	oidcSvc := authpkg.NewStdOIDCService(buildOIDCProviders())

	// ── Handlers ──────────────────────────────────────────────────────────────
	authH := handler.NewAuthHandler(authSvc)
	ssoH := handler.NewSSOHandler(oidcSvc, authSvc, cfg.Server.AppBaseURL)
	assetH := handler.NewAssetHandler(assetSvc)
	collH := handler.NewCollectionHandler(collSvc)
	tagH := handler.NewTagHandler(tagSvc)
	commentH := handler.NewCommentHandler(commentSvc)
	searchH := handler.NewSearchHandler(searchSvc)
	workflowH := handler.NewWorkflowHandler(workflowSvc)
	notifH := handler.NewNotificationHandler(notifSvc)
	shareH := handler.NewShareLinkHandler(shareSvc)
	analyticsH := handler.NewAnalyticsHandler(analyticsSvc)
	auditH := handler.NewAuditHandler(auditSvc)
	teamH := handler.NewTeamHandler(teamSvc)
	tenantH := handler.NewTenantHandler(tenantSvc)
	portalH := handler.NewPublicPortalHandler(portalSvc)

	// ── Router ────────────────────────────────────────────────────────────────
	mux := http.NewServeMux()

	globalMW := middleware.Chain(middleware.RequestID, middleware.Logger)

	protectedMW := middleware.Chain(
		middleware.Auth(jwtSvc),
		middleware.TenantContext(),
	)

	withPerm := func(perm string) func(http.Handler) http.Handler {
		return middleware.Chain(
			middleware.Auth(jwtSvc),
			middleware.TenantContext(),
			middleware.RequirePermission(perm),
		)
	}

	// ── Public auth routes ────────────────────────────────────────────────────
	mux.HandleFunc("POST /api/v1/auth/register", authH.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authH.Refresh)
	mux.HandleFunc("POST /api/v1/auth/logout", authH.Logout)
	mux.HandleFunc("POST /api/v1/auth/forgot-password", authH.ForgotPassword)
	mux.HandleFunc("POST /api/v1/auth/reset-password", authH.ResetPassword)

	// ── Public SSO / OIDC routes (no auth) ──────────────────────────────────────
	mux.HandleFunc("GET /api/v1/auth/sso/{provider}", ssoH.Authorize)
	mux.HandleFunc("GET /api/v1/auth/sso/{provider}/callback", ssoH.Callback)

	// ── Protected auth routes ─────────────────────────────────────────────────
	mux.Handle("POST /api/v1/auth/switch-tenant",
		protectedMW(http.HandlerFunc(authH.SwitchTenant)))

	// ── Health check ──────────────────────────────────────────────────────────
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintln(w, `{"status":"ok"}`)
	})

	// ── Asset routes (specific before wildcard) ───────────────────────────────
	mux.Handle("POST /api/v1/assets/upload-url",
		withPerm("asset:upload")(http.HandlerFunc(assetH.RequestUploadURL)))

	mux.Handle("POST /api/v1/assets/bulk/download",
		withPerm("asset:download")(http.HandlerFunc(assetH.BulkDownload)))

	mux.Handle("POST /api/v1/assets/bulk/delete",
		withPerm("asset:delete")(http.HandlerFunc(assetH.BulkDelete)))

	mux.Handle("GET /api/v1/assets",
		withPerm("asset:view")(http.HandlerFunc(assetH.List)))

	mux.Handle("GET /api/v1/assets/{id}",
		withPerm("asset:view")(http.HandlerFunc(assetH.Get)))

	mux.Handle("POST /api/v1/assets/{id}/confirm-upload",
		withPerm("asset:upload")(http.HandlerFunc(assetH.ConfirmUpload)))

	mux.Handle("DELETE /api/v1/assets/{id}",
		withPerm("asset:delete")(http.HandlerFunc(assetH.Delete)))

	mux.Handle("GET /api/v1/assets/{id}/versions",
		withPerm("asset:view")(http.HandlerFunc(assetH.ListVersions)))

	mux.Handle("POST /api/v1/assets/{id}/versions",
		withPerm("asset:edit")(http.HandlerFunc(assetH.RequestVersionUploadURL)))

	mux.Handle("POST /api/v1/assets/{id}/versions/{version}/restore",
		withPerm("asset:edit")(http.HandlerFunc(assetH.RestoreVersion)))

	// Asset ↔ tag links.
	mux.Handle("POST /api/v1/assets/{id}/tags",
		withPerm("asset:edit")(http.HandlerFunc(tagH.AttachToAsset)))
	mux.Handle("DELETE /api/v1/assets/{id}/tags",
		withPerm("asset:edit")(http.HandlerFunc(tagH.DetachFromAsset)))

	// Asset comments.
	mux.Handle("GET /api/v1/assets/{id}/comments",
		withPerm("comment:view")(http.HandlerFunc(commentH.List)))
	mux.Handle("POST /api/v1/assets/{id}/comments",
		withPerm("comment:create")(http.HandlerFunc(commentH.Create)))

	// ── Collection routes ─────────────────────────────────────────────────────
	mux.Handle("POST /api/v1/collections",
		withPerm("collection:create")(http.HandlerFunc(collH.Create)))
	mux.Handle("GET /api/v1/collections",
		withPerm("collection:view")(http.HandlerFunc(collH.List)))
	mux.Handle("GET /api/v1/collections/{id}",
		withPerm("collection:view")(http.HandlerFunc(collH.Get)))
	mux.Handle("PUT /api/v1/collections/{id}",
		withPerm("collection:edit")(http.HandlerFunc(collH.Update)))
	mux.Handle("DELETE /api/v1/collections/{id}",
		withPerm("collection:delete")(http.HandlerFunc(collH.Delete)))
	mux.Handle("POST /api/v1/collections/{id}/assets",
		withPerm("collection:edit")(http.HandlerFunc(collH.AddAssets)))
	mux.Handle("DELETE /api/v1/collections/{id}/assets",
		withPerm("collection:edit")(http.HandlerFunc(collH.RemoveAssets)))
	mux.Handle("PUT /api/v1/collections/{id}/assets/reorder",
		withPerm("collection:edit")(http.HandlerFunc(collH.Reorder)))

	// ── Tag routes ────────────────────────────────────────────────────────────
	mux.Handle("GET /api/v1/tags",
		withPerm("tag:view")(http.HandlerFunc(tagH.List)))
	mux.Handle("POST /api/v1/tags",
		withPerm("tag:create")(http.HandlerFunc(tagH.Create)))
	mux.Handle("PUT /api/v1/tags/{id}",
		withPerm("tag:edit")(http.HandlerFunc(tagH.Update)))
	mux.Handle("DELETE /api/v1/tags/{id}",
		withPerm("tag:delete")(http.HandlerFunc(tagH.Delete)))

	// ── Comment routes (own-or-permission enforced in handler) ────────────────
	mux.Handle("PUT /api/v1/comments/{id}",
		withPerm("comment:create")(http.HandlerFunc(commentH.Update)))
	mux.Handle("DELETE /api/v1/comments/{id}",
		protectedMW(http.HandlerFunc(commentH.Delete)))

	// ── Search ────────────────────────────────────────────────────────────────
	mux.Handle("GET /api/v1/search",
		withPerm("asset:view")(http.HandlerFunc(searchH.Search)))

	// ── Analytics (requires analytics:view) ─────────────────────────────────────
	mux.Handle("GET /api/v1/analytics/overview",
		withPerm("analytics:view")(http.HandlerFunc(analyticsH.Overview)))
	mux.Handle("GET /api/v1/analytics/uploads",
		withPerm("analytics:view")(http.HandlerFunc(analyticsH.Uploads)))
	mux.Handle("GET /api/v1/analytics/storage",
		withPerm("analytics:view")(http.HandlerFunc(analyticsH.Storage)))
	mux.Handle("GET /api/v1/analytics/asset-types",
		withPerm("analytics:view")(http.HandlerFunc(analyticsH.AssetTypes)))
	mux.Handle("GET /api/v1/analytics/top-assets",
		withPerm("analytics:view")(http.HandlerFunc(analyticsH.TopAssets)))
	mux.Handle("GET /api/v1/analytics/user-activity",
		withPerm("analytics:view")(http.HandlerFunc(analyticsH.UserActivity)))

	// ── Audit log (requires tenant:settings) ────────────────────────────────────
	mux.Handle("GET /api/v1/audit-log",
		withPerm("tenant:settings")(http.HandlerFunc(auditH.List)))
	mux.Handle("GET /api/v1/audit-log/export.csv",
		withPerm("tenant:settings")(http.HandlerFunc(auditH.ExportCSV)))

	// ── Workflow routes ─────────────────────────────────────────────────────────
	mux.Handle("POST /api/v1/workflows/definitions",
		withPerm("workflow:manage")(http.HandlerFunc(workflowH.CreateDefinition)))
	mux.Handle("GET /api/v1/workflows/definitions",
		withPerm("workflow:view")(http.HandlerFunc(workflowH.ListDefinitions)))
	mux.Handle("POST /api/v1/assets/{id}/workflows",
		withPerm("workflow:create")(http.HandlerFunc(workflowH.Start)))
	mux.Handle("POST /api/v1/workflows/{instance_id}/action",
		withPerm("workflow:approve")(http.HandlerFunc(workflowH.Action)))
	mux.Handle("GET /api/v1/workflows/inbox",
		withPerm("workflow:view")(http.HandlerFunc(workflowH.Inbox)))
	mux.Handle("GET /api/v1/workflows",
		withPerm("workflow:view")(http.HandlerFunc(workflowH.List)))
	mux.Handle("GET /api/v1/workflows/{instance_id}",
		withPerm("workflow:view")(http.HandlerFunc(workflowH.GetInstance)))

	// ── Notification routes (any authenticated user) ────────────────────────────
	mux.Handle("GET /api/v1/notifications",
		protectedMW(http.HandlerFunc(notifH.List)))
	mux.Handle("PUT /api/v1/notifications/read-all",
		protectedMW(http.HandlerFunc(notifH.MarkAllRead)))
	mux.Handle("PUT /api/v1/notifications/{id}/read",
		protectedMW(http.HandlerFunc(notifH.MarkRead)))

	// ── Tenant settings ─────────────────────────────────────────────────────────
	mux.Handle("GET /api/v1/tenant",
		protectedMW(http.HandlerFunc(tenantH.Get)))
	mux.Handle("PUT /api/v1/tenant",
		withPerm("tenant:settings")(http.HandlerFunc(tenantH.Update)))
	mux.Handle("GET /api/v1/tenant/stats",
		withPerm("tenant:settings")(http.HandlerFunc(tenantH.Stats)))

	// ── Team: members + roles ───────────────────────────────────────────────────
	mux.Handle("GET /api/v1/users",
		withPerm("user:view")(http.HandlerFunc(teamH.ListMembers)))
	mux.Handle("POST /api/v1/users/invite",
		withPerm("user:invite")(http.HandlerFunc(teamH.Invite)))
	mux.Handle("PUT /api/v1/users/{id}/role",
		withPerm("user:manage")(http.HandlerFunc(teamH.ChangeRole)))
	mux.Handle("DELETE /api/v1/users/{id}",
		withPerm("user:remove")(http.HandlerFunc(teamH.Remove)))
	mux.Handle("GET /api/v1/roles",
		withPerm("user:view")(http.HandlerFunc(teamH.ListRoles)))
	mux.Handle("GET /api/v1/permissions",
		withPerm("user:view")(http.HandlerFunc(teamH.ListPermissions)))
	mux.Handle("POST /api/v1/roles",
		withPerm("user:manage")(http.HandlerFunc(teamH.CreateRole)))
	mux.Handle("PUT /api/v1/roles/{id}",
		withPerm("user:manage")(http.HandlerFunc(teamH.UpdateRole)))
	mux.Handle("DELETE /api/v1/roles/{id}",
		withPerm("user:manage")(http.HandlerFunc(teamH.DeleteRole)))

	// ── Share link management (authenticated) ───────────────────────────────────
	mux.Handle("POST /api/v1/share-links",
		withPerm("share_link:create")(http.HandlerFunc(shareH.Create)))
	mux.Handle("GET /api/v1/share-links",
		withPerm("share_link:manage")(http.HandlerFunc(shareH.List)))
	mux.Handle("DELETE /api/v1/share-links/{id}",
		withPerm("share_link:manage")(http.HandlerFunc(shareH.Delete)))

	// ── Public portal (NO auth) ─────────────────────────────────────────────────
	mux.HandleFunc("GET /api/v1/public/collections", portalH.ListCollections)
	mux.HandleFunc("GET /api/v1/public/collections/{slug}", portalH.GetCollection)

	// ── Public share access (NO auth) ───────────────────────────────────────────
	mux.HandleFunc("GET /s/{token}", shareH.PublicMeta)
	mux.HandleFunc("POST /s/{token}/verify", shareH.PublicVerify)
	mux.HandleFunc("GET /s/{token}/assets", shareH.PublicAssets)

	// ── Server ────────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      globalMW(mux),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("API server started")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	<-ctx.Done()
	log.Info().Msg("shutting down")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error().Err(err).Msg("graceful shutdown failed")
	}
}

// buildOIDCProviders reads OIDC provider config from the environment. Each
// provider lights up only when its CLIENT_ID + ISSUER_URL are set, e.g.:
//
//	OIDC_ENTRA_ID_CLIENT_ID, OIDC_ENTRA_ID_CLIENT_SECRET, OIDC_ENTRA_ID_ISSUER_URL
//
// The callback URL is derived from API_BASE_URL. Secrets come from Key Vault in
// production (injected as env). No code change is needed to connect a real IdP.
func buildOIDCProviders() []authpkg.OIDCProvider {
	apiBase := os.Getenv("API_BASE_URL")
	if apiBase == "" {
		apiBase = "http://localhost:8080"
	}
	var providers []authpkg.OIDCProvider
	for _, name := range []string{"entra_id", "okta", "public_secure"} {
		env := strings.ToUpper(name)
		clientID := os.Getenv("OIDC_" + env + "_CLIENT_ID")
		issuer := os.Getenv("OIDC_" + env + "_ISSUER_URL")
		if clientID == "" || issuer == "" {
			continue
		}
		providers = append(providers, authpkg.OIDCProvider{
			Name:         name,
			ClientID:     clientID,
			ClientSecret: os.Getenv("OIDC_" + env + "_CLIENT_SECRET"),
			IssuerURL:    issuer,
			RedirectURL:  apiBase + "/api/v1/auth/sso/" + name + "/callback",
		})
	}
	return providers
}
