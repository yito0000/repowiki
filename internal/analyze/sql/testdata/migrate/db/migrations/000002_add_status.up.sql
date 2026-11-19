ALTER TABLE orders ADD COLUMN status text NOT NULL DEFAULT 'new';
ALTER TABLE orders DROP COLUMN legacy;
CREATE INDEX orders_status_idx ON orders (status);
COMMENT ON COLUMN orders.status IS '注文の状態';
DO $$ BEGIN RAISE NOTICE 'hello'; END $$;
