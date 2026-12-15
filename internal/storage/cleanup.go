package storage

import "context"

// Удаление записи владельцем
func (r *ImageRepository) DeleteForOwner(
	ctx context.Context,
	id, owner string,
) (bool, error) {

	result, err := r.db.Exec(ctx, `
		DELETE FROM product_images i
		USING products p
		WHERE i.product_id = p.id
		  AND i.id = $1::uuid
		  AND p.seller_id = $2::uuid
	`, id, owner)

	if err != nil {
		return false, err
	}

	return result.RowsAffected() > 0, nil
}

// Очистка хранилища
func (r *ImageRepository) CleanupPending(
	ctx context.Context,
	store *Storage,
) error {

	for {
		rows, err := r.db.Query(ctx, `
			SELECT object_key
			FROM image_cleanup_queue
			ORDER BY created_at, object_key
			LIMIT 100
		`)

		if err != nil {
			return err
		}

		keys := make([]string, 0, 100)

		for rows.Next() {
			var key string

			if err := rows.Scan(&key); err != nil {
				rows.Close()
				return err
			}

			keys = append(keys, key)
		}

		err = rows.Err()
		rows.Close()

		if err != nil {
			return err
		}

		if len(keys) == 0 {
			return nil
		}

		for _, key := range keys {
			if err := store.Delete(ctx, key); err != nil {
				return err
			}

			_, err := r.db.Exec(ctx, `
				DELETE FROM image_cleanup_queue
				WHERE object_key = $1
			`, key)

			if err != nil {
				return err
			}
		}
	}
}
