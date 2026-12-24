package main

import (
	"log/slog"
	"net/http"
	"one-time-secret/internal/config"
	"one-time-secret/internal/handler"
	"os"
)

const (
	envLocal = "local"
	envProd = "prod"
)

func main() {
	cfg := config.MustLoad()

	log := setupLogger(cfg.Env)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func (w http.ResponseWriter, r *http.Request)  {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /secret/{id}", handler.GetSecret)
	mux.HandleFunc("POST /secret", handler.CreateSecret)

	srv := &http.Server{
		Addr: cfg.Address,
		Handler: mux,
		ReadTimeout: cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout: cfg.IdleTimeout,
	}

	log.Info("server started on:", slog.String("address", cfg.Address))
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Error("error:", slog.Any("error", err))
	}
}

func setupLogger(env string) *slog.Logger {
	var log *slog.Logger

	switch env {
	case envLocal:
		log = slog.New(
			slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}),
		)
	case envProd:
		log = slog.New(
			slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}),
		)
	}

	return log
}