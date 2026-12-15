BEGIN;

CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    seller_id UUID NOT NULL,
    title VARCHAR(150) NOT NULL,
    description TEXT NOT NULL,
    price NUMERIC(12, 2) NOT NULL,
    category VARCHAR(80) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT products_seller_fk
        FOREIGN KEY (seller_id)
        REFERENCES users(id)
        ON DELETE RESTRICT,

    CONSTRAINT products_title_length
        CHECK (CHAR_LENGTH(BTRIM(title)) BETWEEN 2 AND 150),

    CONSTRAINT products_description_length
        CHECK (CHAR_LENGTH(BTRIM(description)) BETWEEN 1 AND 5000),

    CONSTRAINT products_price_range
        CHECK (price BETWEEN 0 AND 9999999999.99),

    CONSTRAINT products_category_length
        CHECK (CHAR_LENGTH(BTRIM(category)) BETWEEN 2 AND 80)
);

CREATE INDEX IF NOT EXISTS idx_products_seller
    ON products (seller_id);

CREATE INDEX IF NOT EXISTS idx_products_catalog
    ON products (created_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS idx_products_category
    ON products (category, created_at DESC, id DESC);

COMMENT ON TABLE products IS
    'Каталог MarketDenDem';

COMMENT ON COLUMN products.seller_id IS
    'Владелец товара';

COMMENT ON COLUMN products.price IS
    'Цена товара';

COMMIT;
