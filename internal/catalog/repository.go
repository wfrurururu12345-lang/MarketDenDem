package catalog

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound  = errors.New("Товар не найден")
	ErrForbidden = errors.New("Нет прав на изменение")
)

const productColumns = `
	id::text,
	seller_id::text,
	title,
	description,
	price::text,
	category,
	created_at,
	updated_at,
    ARRAY(
        SELECT '/api/v1/images/' || i.id::text
        FROM product_images i
        WHERE i.product_id = products.id
        ORDER BY i.created_at, i.id
    )
`

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{db: db}
}

type scanner interface {
	Scan(dest ...interface{}) error
}

// Чтение записи
func scanProduct(row scanner) (Product, error) {
	var product Product
	var price string

	err := row.Scan(
		&product.ID,
		&product.SellerID,
		&product.Title,
		&product.Description,
		&price,
		&product.Category,
		&product.CreatedAt,
		&product.UpdatedAt,
		&product.Images,
	)

	if err == nil {
		product.Price = json.Number(price)
	}

	return product, err
}

// Создание товара
func (r *Repository) Create(
	ctx context.Context,
	sellerID string,
	input ProductInput,
) (Product, error) {

	query := `
		INSERT INTO products
		    (seller_id, title, description, price, category)
		VALUES ($1::uuid, $2, $3, $4::text::numeric, $5)
		RETURNING ` + productColumns

	return scanProduct(r.db.QueryRow(
		ctx, query,
		sellerID,
		input.Title,
		input.Description,
		input.Price.String(),
		input.Category,
	))
}

// Просмотр товара
func (r *Repository) FindByID(
	ctx context.Context,
	id string,
) (Product, error) {

	query := `SELECT ` + productColumns + `
		FROM products
		WHERE id = $1::uuid
	`

	product, err := scanProduct(
		r.db.QueryRow(ctx, query, id),
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, ErrNotFound
	}

	return product, err
}

// Список товаров
func (r *Repository) List(
	ctx context.Context,
	category string,
	page, limit int,
) ([]Product, bool, error) {

	offset := (page - 1) * limit

	query := `SELECT ` + productColumns + `
		FROM products
		WHERE ($1::text = '' OR category = $1)
		ORDER BY created_at DESC, id DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.Query(
		ctx, query, category, limit+1, offset,
	)

	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	products := make([]Product, 0, limit+1)

	for rows.Next() {
		product, err := scanProduct(rows)
		if err != nil {
			return nil, false, err
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, false, err
	}

	hasMore := len(products) > limit

	if hasMore {
		products = products[:limit]
	}

	return products, hasMore, nil
}

// Изменение товара
func (r *Repository) Update(
	ctx context.Context,
	id, sellerID string,
	input ProductInput,
) (Product, error) {

	query := `
		UPDATE products
		SET title = $3,
		    description = $4,
		    price = $5::text::numeric,
		    category = $6,
		    updated_at = NOW()
		WHERE id = $1::uuid
		  AND seller_id = $2::uuid
		RETURNING ` + productColumns

	product, err := scanProduct(r.db.QueryRow(
		ctx, query,
		id,
		sellerID,
		input.Title,
		input.Description,
		input.Price.String(),
		input.Category,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return Product{}, r.accessError(ctx, id)
	}

	return product, err
}

// Удаление товара
func (r *Repository) Delete(
	ctx context.Context,
	id, sellerID string,
) error {

	result, err := r.db.Exec(ctx, `
		DELETE FROM products
		WHERE id = $1::uuid
		  AND seller_id = $2::uuid
	`, id, sellerID)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return r.accessError(ctx, id)
	}

	return nil
}

// Проверка доступа
func (r *Repository) accessError(
	ctx context.Context,
	id string,
) error {

	var exists bool

	err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM products
			WHERE id = $1::uuid
		)
	`, id).Scan(&exists)

	if err != nil {
		return err
	}

	if !exists {
		return ErrNotFound
	}

	return ErrForbidden
}
