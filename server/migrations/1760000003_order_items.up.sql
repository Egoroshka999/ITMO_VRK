CREATE TABLE order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id BIGINT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    quantity INTEGER NOT NULL DEFAULT 1 CHECK (quantity > 0),
    unit_amount BIGINT NOT NULL DEFAULT 6900,
    prescription_status VARCHAR(32) NOT NULL CHECK (prescription_status IN ('not_required', 'pending', 'approved', 'rejected')),
    prescription_comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO order_items (
    order_id,
    product_id,
    quantity,
    unit_amount,
    prescription_status,
    prescription_comment
)
SELECT
    id,
    product_id,
    1,
    total_amount,
    prescription_status,
    prescription_comment
FROM orders;

ALTER TABLE orders
    DROP COLUMN product_id,
    DROP COLUMN prescription_status,
    DROP COLUMN prescription_comment;

CREATE INDEX order_items_order_id_idx ON order_items (order_id, id);
CREATE INDEX order_items_product_id_idx ON order_items (product_id);
