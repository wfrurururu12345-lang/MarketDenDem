package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"marketplace/internal/auth"
	"marketplace/internal/catalog"
	"marketplace/internal/middleware"
	"marketplace/internal/search"
	"marketplace/internal/storage"
)

type CatalogHandler struct {
	products *catalog.Repository
	cleanup  func()
}

// Подключение маршрутов
func MountCatalog(
	mux *http.ServeMux,
	db *pgxpool.Pool,
	tokens *auth.TokenManager,
	store *storage.Storage,
) {
	handler := &CatalogHandler{
		products: catalog.NewRepository(db),
		cleanup: func() {
			cleanupImages(storage.NewImageRepository(db), store)
		},
	}

	mux.HandleFunc("GET /api/v1/item", handler.List)
	mux.HandleFunc("GET /api/v1/search", handler.List)
	mux.HandleFunc("GET /api/v1/item/{id}", handler.Get)

	mux.Handle(
		"POST /api/v1/item",
		middleware.RequireAuth(
			tokens,
			http.HandlerFunc(handler.Create),
		),
	)

	mux.Handle(
		"PUT /api/v1/item/{id}",
		middleware.RequireAuth(
			tokens,
			http.HandlerFunc(handler.Update),
		),
	)

	mux.Handle(
		"DELETE /api/v1/item/{id}",
		middleware.RequireAuth(
			tokens,
			http.HandlerFunc(handler.Delete),
		),
	)
}

// Проверка данных
func decodeProduct(
	w http.ResponseWriter,
	r *http.Request,
) (catalog.ProductInput, bool) {

	var input catalog.ProductInput

	r.Body = http.MaxBytesReader(w, r.Body, 65536)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		writeError(w, 400, "INVALID_JSON", "Некорректные данные")
		return input, false
	}

	if err := decoder.Decode(new(interface{})); err != io.EOF {
		writeError(w, 400, "INVALID_JSON", "Ошибка JSON")
		return input, false
	}

	if err := input.Validate(); err != nil {
		writeError(w, 400, "INVALID_PRODUCT", err.Error())
		return input, false
	}

	return input, true
}

// Обработка ошибок
func productError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, catalog.ErrNotFound):
		writeError(w, 404, "PRODUCT_NOT_FOUND", "Товар не найден")

	case errors.Is(err, catalog.ErrForbidden):
		writeError(w, 403, "NOT_PRODUCT_OWNER", "Нет прав на изменение")

	default:
		writeError(w, 500, "INTERNAL_ERROR", "Ошибка операции")
	}
}

// Проверка ID
func productID(
	w http.ResponseWriter,
	r *http.Request,
) (string, bool) {

	id := r.PathValue("id")

	if !catalog.ValidID(id) {
		writeError(w, 400, "INVALID_ID", "Некорректный ID товара")
		return "", false
	}

	return id, true
}

// Создание товара
func (h *CatalogHandler) Create(
	w http.ResponseWriter,
	r *http.Request,
) {
	input, ok := decodeProduct(w, r)
	if !ok {
		return
	}

	product, err := h.products.Create(
		r.Context(),
		middleware.UserID(r.Context()),
		input,
	)

	if err != nil {
		productError(w, err)
		return
	}

	w.Header().Set("Location", "/api/v1/item/"+product.ID)

	writeJSON(w, 201, product)
}

// Просмотр товара
func (h *CatalogHandler) Get(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	product, err := h.products.FindByID(r.Context(), id)
	if err != nil {
		productError(w, err)
		return
	}

	writeJSON(w, 200, product)
}

// Список товаров
func (h *CatalogHandler) List(
	w http.ResponseWriter,
	r *http.Request,
) {
	params, err := search.Parse(r.URL.Query())

	if err != nil {
		writeError(w, 400, "INVALID_SEARCH", err.Error())
		return
	}

	products, hasMore, err := h.products.Search(
		r.Context(), params,
	)

	if err != nil {
		productError(w, err)
		return
	}

	writeJSON(w, 200, map[string]interface{}{
		"items": products,
		"pagination": map[string]interface{}{
			"page":     params.Page,
			"limit":    params.Limit,
			"has_more": hasMore,
		},
	})
}

// Изменение товара
func (h *CatalogHandler) Update(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	input, ok := decodeProduct(w, r)
	if !ok {
		return
	}

	product, err := h.products.Update(
		r.Context(),
		id,
		middleware.UserID(r.Context()),
		input,
	)

	if err != nil {
		productError(w, err)
		return
	}

	writeJSON(w, 200, product)
}

// Удаление товара
func (h *CatalogHandler) Delete(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, ok := productID(w, r)
	if !ok {
		return
	}

	err := h.products.Delete(
		r.Context(),
		id,
		middleware.UserID(r.Context()),
	)

	if err != nil {
		productError(w, err)
		return
	}

	h.cleanup()
	w.WriteHeader(http.StatusNoContent)
}
