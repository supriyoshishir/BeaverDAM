package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"

	"github.com/beaverdam/beaverdam/internal/ai"
	"github.com/beaverdam/beaverdam/internal/config"
	"github.com/beaverdam/beaverdam/internal/imaging"
	"github.com/beaverdam/beaverdam/internal/queue"
	"github.com/beaverdam/beaverdam/internal/repository"
	"github.com/beaverdam/beaverdam/internal/scan"
	"github.com/beaverdam/beaverdam/internal/search"
	"github.com/beaverdam/beaverdam/internal/storage"
	"github.com/beaverdam/beaverdam/internal/worker"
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
	pool, err := pgxpool.New(ctx, cfg.Database.URL)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatal().Err(err).Msg("database ping failed")
	}
	db := repository.NewDB(pool)

	// ── Storage ───────────────────────────────────────────────────────────────
	stor, err := buildStorage(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init storage")
	}

	// ── Image processor (govips under -tags vips, else pure-Go) ────────────────
	processor, err := imaging.NewProcessor()
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init image processor")
	}

	// ── Vision (mock for local dev) ─────────────────────────────────────────────
	var vision ai.VisionService
	if cfg.AI.UseMock || cfg.AI.VisionEndpoint == "" {
		vision = ai.NewMock()
		log.Info().Msg("using mock vision service")
	} else {
		vision = ai.NewAzureVision(cfg.AI.VisionEndpoint, cfg.AI.VisionKey)
	}

	// ── Virus scanner ───────────────────────────────────────────────────────────
	// "defender": Defender for Storage scans asynchronously and reports verdicts
	// via the scan-result topic (the inline step returns pending). "allow_all":
	// local dev only — every file is trusted.
	var scanner scan.Scanner
	if cfg.Worker.ScanMode == "defender" {
		scanner = scan.NewDeferred()
		log.Info().Msg("scan mode: Defender for Storage (async)")
	} else {
		scanner = scan.NewAllowAll()
		log.Warn().Msg("scan mode: allow-all (NO malware scanning — dev only)")
	}

	// ── Queue ─────────────────────────────────────────────────────────────────
	health := worker.NewHealth()
	q, err := buildQueue(cfg)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to init queue")
	}
	health.SetQueueConnected(true)

	// ── Pipeline ──────────────────────────────────────────────────────────────
	pipeline := worker.NewPipeline(worker.Deps{
		DB:      db,
		Storage: stor,
		Imaging: processor,
		Vision:  vision,
		Scanner: scanner,
		Search:  search.NewPostgres(db),
		Health:  health,
	})

	// ── Subscriptions ───────────────────────────────────────────────────────────
	subscribe(ctx, q, queue.TopicAssetUploaded, pipeline.HandleAssetUploaded)
	subscribe(ctx, q, queue.TopicAssetTranscode, pipeline.HandleTranscode)
	subscribe(ctx, q, queue.TopicWorkflowStepCompleted, pipeline.HandleWorkflowStepCompleted)
	subscribe(ctx, q, queue.TopicAssetScanResult, pipeline.HandleScanResult)

	// ── Health server ───────────────────────────────────────────────────────────
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health.Handler())
	healthSrv := &http.Server{Addr: ":" + cfg.Worker.HealthPort, Handler: mux}
	go func() {
		log.Info().Str("addr", healthSrv.Addr).Msg("worker health server started")
		if err := healthSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error().Err(err).Msg("health server error")
		}
	}()

	log.Info().Msg("worker started; subscribed to topics")
	<-ctx.Done()

	// ── Graceful shutdown ───────────────────────────────────────────────────────
	log.Info().Msg("worker draining")
	health.SetStatus(worker.StatusDraining)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = healthSrv.Shutdown(shutdownCtx)
	log.Info().Msg("worker stopped")
}

func subscribe(ctx context.Context, q queue.Queue, topic string, h queue.Handler) {
	if err := q.Subscribe(ctx, topic, h); err != nil {
		log.Fatal().Err(err).Str("topic", topic).Msg("failed to subscribe")
	}
	log.Info().Str("topic", topic).Msg("subscribed")
}

func buildStorage(cfg *config.Config) (storage.Storage, error) {
	if cfg.Storage.UseEmulator {
		return storage.NewAzurite(
			cfg.Storage.AccountName, cfg.Storage.AccountKey,
			cfg.Storage.Container, cfg.Storage.Endpoint,
		)
	}
	return storage.NewAzure(
		cfg.Storage.AccountName, cfg.Storage.AccountKey, cfg.Storage.Container,
	)
}

func buildQueue(cfg *config.Config) (queue.Queue, error) {
	if cfg.Queue.ConnectionString != "" {
		return queue.NewServiceBus(cfg.Queue.ConnectionString, cfg.Worker.SubscriptionName)
	}
	log.Warn().Msg("no Service Bus connection string — using in-memory queue (single-process only)")
	return queue.NewMemoryQueue(), nil
}
