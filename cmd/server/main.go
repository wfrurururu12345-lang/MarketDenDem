package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"marketplace/internal/auth"
	"marketplace/internal/config"
	"marketplace/internal/database"
	"marketplace/internal/middleware"
	"marketplace/internal/storage"

	httpapi "marketplace/internal/transport/http"
)

func main() {
	logger := slog.New(
		slog.NewJSONHandler(os.Stdout, nil),
	)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("Ошибка конфигурации", "error", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	cancel()

	if err != nil {
		logger.Error("Ошибка подключения к БД")
		os.Exit(1)
	}
	defer db.Close()

	// Подключение MinIO
	storageCtx, storageCancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)

	imageStorage, err := storage.Connect(storageCtx)
	storageCancel()

	if err != nil {
		logger.Error("Ошибка подключения к MinIO")
		os.Exit(1)
	}

	logger.Info("MinIO подключён")

	// Очистка очереди
	cleanupCtx, cleanupCancel := context.WithTimeout(
		context.Background(), 10*time.Second,
	)

	if err := storage.NewImageRepository(db).CleanupPending(
		cleanupCtx, imageStorage,
	); err != nil {
		logger.Error("Ошибка очистки MinIO")
	}

	cleanupCancel()

	users := auth.NewRepository(db)
	tokens := auth.NewTokenManager(cfg.JWTSecret)

	handler, err := httpapi.NewAuthHandler(users, tokens)
	if err != nil {
		logger.Error("Ошибка авторизации")
		return
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health/storage", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")

		ctx, cancel := context.WithTimeout(
			r.Context(), 3*time.Second,
		)
		defer cancel()

		if err := imageStorage.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"status": "unavailable",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"status":  "ok",
			"storage": "MinIO",
		})
	})

	httpapi.MountCatalog(mux, db, tokens, imageStorage)
	httpapi.MountImages(mux, db, tokens, imageStorage)

	mux.HandleFunc("POST /api/v1/auth/register", handler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", handler.Login)

	mux.Handle(
		"GET /api/v1/auth/me",
		middleware.RequireAuth(
			tokens,
			http.HandlerFunc(handler.Me),
		),
	)

	mux.HandleFunc("GET /health", func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		w.Header().Set("Content-Type", "application/json")

		ctx, cancel := context.WithTimeout(
			r.Context(), 2*time.Second,
		)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)

			json.NewEncoder(w).Encode(map[string]string{
				"status": "unavailable",
			})
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"application": config.AppName,
			"status":      "ok",
			"database":    "connected",
		})
	})

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	logger.Info(
		"Сервер запущен",
		"application", config.AppName,
		"address", cfg.Address,
	)

	if err := server.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {

		logger.Error("Сервер остановлен", "error", err)
	}
}
