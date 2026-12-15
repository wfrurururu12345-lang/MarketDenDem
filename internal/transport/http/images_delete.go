package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"marketplace/internal/catalog"
	"marketplace/internal/middleware"
	"marketplace/internal/storage"
)

// Очистка файлов
func cleanupImages(
	repo *storage.ImageRepository,
	store *storage.Storage,
) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := repo.CleanupPending(ctx, store); err != nil {
		slog.Error("Ошибка очистки MinIO", "error", err)
	}
}

// Удаление изображения
func (h *ImageHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	if !catalog.ValidID(id) {
		writeError(w, 400, "INVALID_ID", "Некорректный ID")
		return
	}

	img, err := h.repo.Find(r.Context(), id)

	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "IMAGE_NOT_FOUND", "Изображение не найдено")
		return
	}

	if err != nil {
		writeError(w, 500, "DATABASE_ERROR", "Ошибка БД")
		return
	}

	owner, err := h.repo.Owner(r.Context(), img.ProductID)

	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "PRODUCT_NOT_FOUND", "Товар не найден")
		return
	}

	if err != nil {
		writeError(w, 500, "DATABASE_ERROR", "Ошибка БД")
		return
	}

	if owner != middleware.UserID(r.Context()) {
		writeError(w, 403, "NOT_PRODUCT_OWNER", "Нет прав на удаление")
		return
	}

	deleted, err := h.repo.DeleteForOwner(
		r.Context(),
		id,
		owner,
	)

	if err != nil {
		writeError(w, 500, "DATABASE_ERROR", "Ошибка удаления")
		return
	}

	if !deleted {
		writeError(w, 404, "IMAGE_NOT_FOUND", "Изображение не найдено")
		return
	}

	cleanupImages(h.repo, h.store)

	w.WriteHeader(http.StatusNoContent)
}
