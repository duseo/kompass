// Command kompass runs the service catalog: it discovers services from
// configuration, polls their health, persists everything in Cloud Spanner and
// serves the REST API and dashboard.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/uutingram/kompass/internal/api"
	"github.com/uutingram/kompass/internal/catalog"
	"github.com/uutingram/kompass/internal/config"
	"github.com/uutingram/kompass/internal/health"
	"github.com/uutingram/kompass/internal/registry"
	"github.com/uutingram/kompass/internal/storage"
)

func main() {
	if err := run(); err != nil {
		slog.Error("kompass exited with error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		configPath = flag.String("config", "config.yaml", "path to config file")
		initOnly   = flag.Bool("init", false, "create the Spanner instance/database/schema, then exit")
	)
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(log)

	cfg, err := config.Load(*configPath)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Against the emulator we create the instance, database and schema on
	// startup. Against real Spanner these are provisioned by Terraform.
	if cfg.Spanner.EmulatorHost != "" || *initOnly {
		log.Info("ensuring spanner schema",
			"database", cfg.Spanner.DatabaseName(), "emulator", cfg.Spanner.EmulatorHost)
		if err := storage.Setup(ctx, cfg.Spanner.Project, cfg.Spanner.Instance, cfg.Spanner.Database); err != nil {
			return err
		}
	}
	if *initOnly {
		log.Info("initialization complete")
		return nil
	}

	store, err := storage.Open(ctx, cfg.Spanner.DatabaseName())
	if err != nil {
		return err
	}
	defer store.Close()

	reg := registry.New(cfg.Poll.Timeout, log)
	cat := catalog.New(store, reg, cfg.Services, log)

	if err := cat.Refresh(ctx); err != nil {
		log.Warn("initial catalog refresh failed", "error", err)
	}

	poller := health.New(health.Options{
		Interval: cfg.Poll.Interval,
		Timeout:  cfg.Poll.Timeout,
		Services: cat.Services,
		Record:   cat.RecordHealth,
		Logger:   log,
	})

	go poller.Run(ctx)
	go refreshLoop(ctx, cat, cfg.Poll.Interval, log)

	srv := &http.Server{
		Addr:              cfg.Server.Addr,
		Handler:           api.NewServer(cat, log).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("kompass listening", "addr", cfg.Server.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		log.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

// refreshLoop periodically re-discovers services so the catalog reflects newly
// added or changed services without a restart.
func refreshLoop(ctx context.Context, cat *catalog.Catalog, interval time.Duration, log *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := cat.Refresh(ctx); err != nil {
				log.Warn("catalog refresh failed", "error", err)
			}
		}
	}
}
