package main

import (
	"context"
	"fmt"
	"go-boilerplate/internal/config"
	httpHandler "go-boilerplate/internal/handlers/http"
	md "go-boilerplate/internal/middleware"
	"go-boilerplate/internal/repository/postgres"
	"go-boilerplate/internal/router"
	"go-boilerplate/internal/service"
	"go-boilerplate/pkg/errorsx"
	obs "go-boilerplate/pkg/observability"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	cm "github.com/go-chi/chi/v5/middleware"
	"golang.org/x/sync/errgroup"
)

const (
	shutdownTimeout = 5 * time.Second
)

func run(ctx context.Context, w io.Writer, args []string) error {
	sigCtx, cancel := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.LoadConfig()
	if err != nil {
		return errorsx.Wrap(err, "failed to load config")
	}

	obsCfg := getObservabilityConfig(cfg, version)
	shutdownObs, err := obs.Init(ctx, obsCfg)
	if err != nil {
		return errorsx.Wrap(err, "failed to start observability")
	}
	defer func() {
		if shutdownErr := shutdownObs(context.Background()); shutdownErr != nil {
			obs.Log(ctx).Error().Err(shutdownErr).Msg("observability shutdown failed")
		}
	}()

	db, err := postgres.NewDB(cfg.Database)
	if err != nil {
		return errorsx.Wrap(err, "failed to connect to database")
	}
	defer func() {
		if sqlDB, dbErr := db.DB(); dbErr == nil {
			if closeErr := sqlDB.Close(); closeErr != nil {
				obs.Log(ctx).Error().Err(closeErr).Msg("database close failed")
			}
		}
	}()

	userSvc := service.NewUserService(postgres.NewUserRepo(db))

	handler := newHandler(userSvc)
	server := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      handler,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	g, sigCtx := errgroup.WithContext(sigCtx)
	g.Go(func() error {
		obs.Log(sigCtx).Info().Msgf("HTTP server starting on :%s", cfg.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			return errorsx.Wrap(err, "http server failed")
		}
		return nil
	})
	g.Go(func() error {
		<-sigCtx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		return server.Shutdown(shutdownCtx)
	})

	if err := g.Wait(); err != nil {
		return errorsx.Wrap(err, "run exited with error")
	}

	obs.Log(ctx).Info().Msg("Application exited gracefully")
	return nil
}

func newHandler(userSvc *service.UserService) http.Handler {
	r := chi.NewRouter()
	r.Use(md.Recover)
	r.Use(cm.RequestID)
	r.Use(cm.RealIP)
	r.Use(md.WithTracing)

	healthRouter := router.NewHealthRouter()
	userRouter := router.NewUserRouter(httpHandler.NewUserHandler(userSvc))
	router.AddRouters(
		r,
		userRouter,
		healthRouter,
	)

	return r
}

func getObservabilityConfig(cfg *config.Config, version string) obs.Config {
	obsCfg := obs.Config{
		OTLP: obs.OTLPConfig{
			ServiceName:    cfg.Base.ServiceName,
			ServiceVersion: version,
			Environment:    cfg.Base.Environment,
		},
		Logging: obs.LoggingConfig{
			Level: cfg.Base.LogLevel,
		},
	}

	if cfg.Observability.OTLP != nil {
		obsCfg.OTLP.Endpoint = cfg.Observability.OTLP.Endpoint
	}

	if t := cfg.Observability.Tracing; t != nil {
		obsCfg.Tracing = obs.TracingConfig{
			Enabled:     t.Enabled,
			SampleRatio: t.SampleRatio,
		}
	}

	if m := cfg.Observability.Metrics; m != nil {
		obsCfg.Metrics = obs.MetricsConfig{
			Enabled: m.Enabled,
		}
	}

	if p := cfg.Observability.Profiling; p != nil {
		obsCfg.Profiling = obs.ProfilingConfig{
			Enabled:       p.Enabled,
			BasicAuthUser: p.BasicAuthUser,
			BasicAuthPass: p.BasicAuthPass,
		}
	}

	return obsCfg
}
