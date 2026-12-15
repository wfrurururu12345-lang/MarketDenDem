package storage

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Image struct {
	ID           string    `json:"id"`
	ProductID    string    `json:"product_id"`
	ObjectKey    string    `json:"-"`
	OriginalName string    `json:"original_name"`
	ContentType  string    `json:"content_type"`
	SizeBytes    int64     `json:"size_bytes"`
	CreatedAt    time.Time `json:"created_at"`
	URL          string    `json:"url"`
}

type ImageRepository struct {
	db *pgxpool.Pool
}

func NewImageRepository(db *pgxpool.Pool) *ImageRepository {
	return &ImageRepository{db: db}
}

const imageColumns = `
	id::text, product_id::text, object_key,
	original_name, content_type, size_bytes, created_at
`

type imageScanner interface {
	Scan(dest ...interface{}) error
}

// Чтение изображения
func scanImage(row imageScanner) (Image, error) {
	var img Image

	err := row.Scan(
		&img.ID,
		&img.ProductID,
		&img.ObjectKey,
		&img.OriginalName,
		&img.ContentType,
		&img.SizeBytes,
		&img.CreatedAt,
	)

	if err == nil {
		img.URL = "/api/v1/images/" + img.ID
	}

	return img, err
}

// Получение владельца
func (r *ImageRepository) Owner(
	ctx context.Context,
	productID string,
) (string, error) {

	var owner string

	err := r.db.QueryRow(ctx, `
		SELECT seller_id::text
		FROM products
		WHERE id = $1::uuid
	`, productID).Scan(&owner)

	return owner, err
}

// Сохранение записи
func (r *ImageRepository) Create(
	ctx context.Context,
	img Image,
	owner string,
) (Image, error) {

	query := `
		INSERT INTO product_images
		(product_id, object_key, original_name,
		 content_type, size_bytes)
		SELECT id, $3, $4, $5, $6
		FROM products
		WHERE id = $1::uuid
		  AND seller_id = $2::uuid
		RETURNING ` + imageColumns

	return scanImage(r.db.QueryRow(
		ctx, query,
		img.ProductID,
		owner,
		img.ObjectKey,
		img.OriginalName,
		img.ContentType,
		img.SizeBytes,
	))
}

// Список изображений
func (r *ImageRepository) List(
	ctx context.Context,
	productID string,
) ([]Image, error) {

	rows, err := r.db.Query(ctx,
		`SELECT `+imageColumns+`
		FROM product_images
		WHERE product_id = $1::uuid
		ORDER BY created_at, id
	`, productID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	images := make([]Image, 0)

	for rows.Next() {
		img, err := scanImage(rows)
		if err != nil {
			return nil, err
		}

		images = append(images, img)
	}

	return images, rows.Err()
}

// Поиск изображения
func (r *ImageRepository) Find(
	ctx context.Context,
	id string,
) (Image, error) {

	return scanImage(r.db.QueryRow(ctx,
		`SELECT `+imageColumns+`
		FROM product_images
		WHERE id = $1::uuid
	`, id))
}
