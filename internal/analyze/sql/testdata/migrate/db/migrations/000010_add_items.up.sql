CREATE TABLE order_items (
  id bigserial PRIMARY KEY,
  order_id bigint NOT NULL REFERENCES orders (id),
  quantity int NOT NULL CHECK (quantity > 0)
);
