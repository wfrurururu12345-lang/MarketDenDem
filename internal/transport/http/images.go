package httpapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"marketplace/internal/auth"
	"marketplace/internal/catalog"
	"marketplace/internal/middleware"
	"marketplace/internal/storage"
)

type ImageHandler struct {
	repo  *storage.ImageRepository
	store *storage.Storage
}

// Подключение маршрутов
func MountImages(
	mux *http.ServeMux,
	db *pgxpool.Pool,
	tokens *auth.TokenManager,
	store *storage.Storage,
) {
	h := &ImageHandler{
		repo:  storage.NewImageRepository(db),
		store: store,
	}

	mux.HandleFunc(
		"GET /api/v1/item/{id}/images", h.List,
	)

	mux.HandleFunc(
		"GET /api/v1/images/{id}", h.Get,
	)

	mux.Handle(
		"POST /api/v1/item/{id}/images",
		middleware.RequireAuth(
			tokens,
			http.HandlerFunc(h.Upload),
		),
	)
	mux.Handle(
		"DELETE /api/v1/images/{id}",
		middleware.RequireAuth(
			tokens,
			http.HandlerFunc(h.Delete),
		),
	)
}

// Загрузка изображения
func (h *ImageHandler) Upload(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	owner, err := h.repo.Owner(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "PRODUCT_NOT_FOUND", "Товар не найден")
		return
	}

	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка БД")
		return
	}

	if owner != middleware.UserID(r.Context()) {
		writeError(w, 403, "NOT_PRODUCT_OWNER", "Нет прав на загрузку")
		return
	}

	r.Body = http.MaxBytesReader(
		w, r.Body, storage.MaxImageSize+1024*1024,
	)

	if err := r.ParseMultipartForm(1024 * 1024); err != nil {
		writeError(w, 400, "INVALID_FILE", "Ошибка загрузки")
		return
	}

	defer r.MultipartForm.RemoveAll()

	file, header, err := r.FormFile("image")
	if err != nil {
		writeError(w, 400, "FILE_REQUIRED", "Файл не выбран")
		return
	}
	defer file.Close()

	data, err := io.ReadAll(
		io.LimitReader(file, storage.MaxImageSize+1),
	)

	if err != nil {
		writeError(w, 400, "INVALID_FILE", "Ошибка чтения файла")
		return
	}

	contentType, extension, err := storage.ValidateImage(data)
	if err != nil {
		writeError(w, 400, "INVALID_IMAGE", err.Error())
		return
	}

	var randomBytes [16]byte

	if _, err := rand.Read(randomBytes[:]); err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка создания ключа")
		return
	}

	key := id + "/" +
		hex.EncodeToString(randomBytes[:]) + extension

	err = h.store.Upload(
		r.Context(),
		key,
		bytes.NewReader(data),
		int64(len(data)),
		contentType,
	)

	if err != nil {
		writeError(w, 500, "STORAGE_ERROR", "Ошибка MinIO")
		return
	}

	img, err := h.repo.Create(
		r.Context(),
		storage.Image{
			ProductID:    id,
			ObjectKey:    key,
			OriginalName: filepath.Base(header.Filename),
			ContentType:  contentType,
			SizeBytes:    int64(len(data)),
		},
		owner,
	)

	if err != nil {
		// Очистка после отклонения записи
		var pgErr *pgconn.PgError

		if errors.Is(err, pgx.ErrNoRows) || errors.As(err, &pgErr) {
			ctx, cancel := context.WithTimeout(
				context.Background(), 5*time.Second,
			)
			defer cancel()

			if e := h.store.Delete(ctx, key); e != nil {
				slog.Error("Ошибка очистки MinIO", "key", key)
			}
		} else {
			slog.Error("Требуется проверка файла", "key", key)
		}

		writeError(w, 500, "DATABASE_ERROR", "Ошибка сохранения")
		return
	}

	w.Header().Set("Location", img.URL)
	writeJSON(w, 201, img)
}

// Список изображений
func (h *ImageHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	_, err := h.repo.Owner(r.Context(), id)
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, 404, "PRODUCT_NOT_FOUND", "Товар не найден")
		return
	}

	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка БД")
		return
	}

	images, err := h.repo.List(r.Context(), id)
	if err != nil {
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка получения списка")
		return
	}

	writeJSON(w, 200, images)
}

// Просмотр изображения
func (h *ImageHandler) Get(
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
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка БД")
		return
	}

	object, err := h.store.Open(r.Context(), img.ObjectKey)
	if err != nil {
		writeError(w, 500, "STORAGE_ERROR", "Ошибка MinIO")
		return
	}
	defer object.Close()

	info, err := object.Stat()
	if err != nil {
		writeError(w, 500, "STORAGE_ERROR", "Файл недоступен")
		return
	}

	w.Header().Set("Content-Type", img.ContentType)
	w.Header().Set("Content-Length", strconv.FormatInt(info.Size, 10))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")

	if _, err := io.Copy(w, object); err != nil {
		slog.Error("Ошибка передачи изображения", "id", img.ID)
	}
}
