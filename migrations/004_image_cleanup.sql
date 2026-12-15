BEGIN;

CREATE TABLE IF NOT EXISTS image_cleanup_queue (
    object_key TEXT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION queue_image_cleanup()
RETURNS TRIGGER AS $$
BEGIN
    INSERT INTO image_cleanup_queue (object_key)
    VALUES (OLD.object_key)
    ON CONFLICT DO NOTHING;

    RETURN OLD;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_image_cleanup ON product_images;

CREATE TRIGGER trg_image_cleanup
AFTER DELETE ON product_images
FOR EACH ROW
EXECUTE FUNCTION queue_image_cleanup();

ALTER TABLE product_images
    DROP CONSTRAINT product_images_product_id_fkey;

ALTER TABLE product_images
    ADD CONSTRAINT product_images_product_id_fkey
    FOREIGN KEY (product_id)
    REFERENCES products(id)
    ON DELETE CASCADE;

COMMENT ON TABLE image_cleanup_queue IS 'Очередь удаления файлов';

COMMIT;
