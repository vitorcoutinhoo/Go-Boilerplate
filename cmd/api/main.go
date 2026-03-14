package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/go-rest-boilerplate/config"
	"github.com/yourusername/go-rest-boilerplate/internal/auth"
	"github.com/yourusername/go-rest-boilerplate/internal/database"
	"github.com/yourusername/go-rest-boilerplate/internal/middleware"
	"github.com/yourusername/go-rest-boilerplate/internal/user"
	"github.com/yourusername/go-rest-boilerplate/pkg/response"
)

func main() {
	// 1. Load config from .env
	cfg := config.Load()

	// 2. Setup structured JSON logger
	logLevel := slog.LevelInfo
	if cfg.Env == "development" {
		logLevel = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel})))

	// 3. Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// 4. Run migrations
	if err := database.Migrate(db); err != nil {
		slog.Error("failed to run migrations", "error", err)
		os.Exit(1)
	}

	// 5. Init repositories, services and handlers
	userRepo    := user.NewRepository(db)
	userService := user.NewService(userRepo)
	authService := auth.NewService(userService, cfg.JWTSecret)
	authHandler := auth.NewHandler(authService)
	userHandler := user.NewHandler(userService)

	// 6. Setup routes
	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{"status": "ok", "version": "1.0.0"})
	})

	// Public routes
	mux.HandleFunc("POST /api/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/auth/login",    authHandler.Login)
	mux.HandleFunc("POST /api/auth/refresh",  authHandler.RefreshToken)

	// Protected routes (wrapped with JWT middleware)
	protected := middleware.JWT(cfg.JWTSecret)
	mux.Handle("GET /api/users/me",    protected(http.HandlerFunc(userHandler.Me)))
	mux.Handle("PUT /api/users/me",    protected(http.HandlerFunc(userHandler.Update)))
	mux.Handle("DELETE /api/users/me", protected(http.HandlerFunc(userHandler.Delete)))

	// TODO: add your domain routes here

	// 7. Apply global middleware chain
	handler := middleware.RequestID(
		middleware.Logger(
			middleware.CORS(
				middleware.RateLimit(100, time.Minute)(mux),
			),
		),
	)

	// 8. Configure server with timeouts
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Port),
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 9. Start server in background, block on OS signal
	go func() {
		slog.Info("server started", "addr", srv.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("forced shutdown", "error", err)
	}
	slog.Info("server stopped")
}
