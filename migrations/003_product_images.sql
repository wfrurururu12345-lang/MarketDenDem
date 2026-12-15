BEGIN;

CREATE TABLE IF NOT EXISTS product_images (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    product_id UUID NOT NULL
        REFERENCES products(id) ON DELETE RESTRICT,

    object_key TEXT NOT NULL UNIQUE,

    original_name TEXT NOT NULL,

    content_type VARCHAR(50) NOT NULL,

    size_bytes BIGINT NOT NULL
        CHECK (size_bytes BETWEEN 1 AND 10485760),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_product_images_product
    ON product_images (product_id);

COMMENT ON TABLE product_images IS 'Изображения товаров';
COMMENT ON COLUMN product_images.object_key IS 'Ключ файла в MinIO';
COMMENT ON COLUMN product_images.size_bytes IS 'Размер файла';

COMMIT;
