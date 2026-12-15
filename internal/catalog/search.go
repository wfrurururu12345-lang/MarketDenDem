package catalog

import (
	"context"

	"marketplace/internal/search"
)

// Поиск товаров
func (r *Repository) Search(
	ctx context.Context,
	p search.Params,
) ([]Product, bool, error) {

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, false, err
	}
	defer tx.Rollback(ctx)

	// Порог похожести
	_, err = tx.Exec(ctx, `
		SET LOCAL pg_trgm.word_similarity_threshold = 0.23
	`)

	if err != nil {
		return nil, false, err
	}

	order := `
		CASE
			WHEN title ILIKE $2 THEN 3
			WHEN description ILIKE $2 THEN 2
			ELSE GREATEST(
				word_similarity($1, title),
				word_similarity($1, description) * 0.8
			)
		END DESC,
		created_at DESC, id DESC
	`

	switch p.Sort {
	case "price_asc":
		order = "products.price ASC, id ASC"

	case "price_desc":
		order = "products.price DESC, id DESC"

	case "newest":
		order = "created_at DESC, id DESC"
	}

	query := `SELECT ` + productColumns + `
		FROM products
		WHERE (
			$1::text = ''
			OR title ILIKE $2
			OR description ILIKE $2
			OR (
				char_length($1) >= 3
				AND (
					title %> $1
					OR (
						description %> $1
						AND word_similarity($1, description) >= 0.35
					)
				)
			)
		)
		AND ($3::text = '' OR category = $3)
		AND (
			$4::text = ''
			OR price >= NULLIF($4::text, '')::numeric
		)
		AND (
			$5::text = ''
			OR price <= NULLIF($5::text, '')::numeric
		)
		ORDER BY ` + order + `
		LIMIT $6 OFFSET $7
	`

	rows, err := tx.Query(
		ctx,
		query,
		p.Query,
		search.Pattern(p.Query),
		p.Category,
		p.MinPrice,
		p.MaxPrice,
		p.Limit+1,
		(p.Page-1)*p.Limit,
	)

	if err != nil {
		return nil, false, err
	}
	defer rows.Close()

	products := make([]Product, 0, p.Limit+1)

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

	rows.Close()

	if err := tx.Commit(ctx); err != nil {
		return nil, false, err
	}

	hasMore := len(products) > p.Limit

	if hasMore {
		products = products[:p.Limit]
	}

	return products, hasMore, nil
}
