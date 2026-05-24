ALTER TABLE orders
    ADD COLUMN product_id BIGINT REFERENCES products(id) ON DELETE RESTRICT,
    ADD COLUMN prescription_status VARCHAR(32) NOT NULL DEFAULT 'not_required' CHECK (prescription_status IN ('not_required', 'pending', 'approved', 'rejected')),
    ADD COLUMN prescription_comment TEXT NOT NULL DEFAULT '';

UPDATE orders o
SET
    product_id = oi.product_id,
    prescription_status = oi.prescription_status,
    prescription_comment = oi.prescription_comment
FROM (
    SELECT DISTINCT ON (order_id)
        order_id,
        product_id,
        prescription_status,
        prescription_comment
    FROM order_items
    ORDER BY order_id, id
) oi
WHERE oi.order_id = o.id;

ALTER TABLE orders
    ALTER COLUMN product_id SET NOT NULL;

DROP TABLE IF EXISTS order_items;
