package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	appDocs "aipath/backend/cmd/app/docs"
	"aipath/backend/config"
	authFirebase "aipath/backend/internal/auth/firebase"
	authHandler "aipath/backend/internal/auth/handler"
	authMail "aipath/backend/internal/auth/mail"
	authService "aipath/backend/internal/auth/service"
	learningHandler "aipath/backend/internal/learning/handler"
	learningRepo "aipath/backend/internal/learning/repo"
	learningService "aipath/backend/internal/learning/service"
	"aipath/backend/pkg/db"
	"aipath/backend/pkg/redis"
	"aipath/backend/routers"
)

//	@title			AIPath HTTP API
//	@version		1.0
//	@description	Public learning catalog and authenticated learner-state API.
//	@description	Successful JSON responses use {message, data, status_code}; errors use a stable code and request ID.

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	app, err := config.LoadApp()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	connectCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	orm, database, err := db.Open(connectCtx, app.Database)
	if err != nil {
		return err
	}
	defer database.Close()

	cache, err := redis.Open(app.RedisURL)
	if err != nil {
		return err
	}
	defer cache.Close()

	gin.SetMode(gin.ReleaseMode)
	options := []routers.Option{routers.WithPublicCatalog(orm)}
	if app.Auth.Enabled {
		mailer, err := authMail.FromEnvironment(app.Auth.Origin, app.Auth.SecureCookies)
		if err != nil {
			return err
		}
		provider, err := authFirebase.NewProvider(os.Getenv("FIREBASE_PROJECT_ID"))
		if err != nil {
			return err
		}
		auth := authService.New(orm, app.Auth.SigningKey, app.Auth.Origin, mailer)
		handler := authHandler.New(auth, cache, app.Auth.Origin, app.Auth.SecureCookies, provider)
		learning := learningHandler.NewState(learningService.NewState(learningRepo.NewState(orm)))
		options = append(options, routers.WithAuthentication(handler), routers.WithLearnerState(handler, learning))
	}

	router, err := routers.New(app.Environment == "production", database.PingContext, func(ctx context.Context) error {
		return cache.Ping(ctx).Err()
	}, options...)
	if err != nil {
		return err
	}
	appDocs.Register(router, app.Environment != "production")

	server := &http.Server{
		Addr:              app.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}

	serveErr := make(chan error, 1)
	swagger := "/docs/index.html"
	if app.Environment == "production" {
		swagger = "disabled"
	}
	slog.Info("http server starting",
		"address", app.HTTPAddr,
		"environment", app.Environment,
		"authentication_enabled", app.Auth.Enabled,
		"swagger", swagger,
	)
	go func() {
		serveErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-ctx.Done():
		slog.Info("http server shutting down", "reason", ctx.Err())
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}

	slog.Info("http server stopped")
	return nil
}
