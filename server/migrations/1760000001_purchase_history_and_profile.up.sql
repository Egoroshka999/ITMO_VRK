CREATE TABLE purchase_history (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pharmacy_id BIGINT REFERENCES pharmacies(id) ON DELETE SET NULL,
    pharmacy_name VARCHAR(255) NOT NULL,
    pharmacy_address TEXT NOT NULL,
    summary VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL DEFAULT 'completed',
    item_count INTEGER NOT NULL DEFAULT 1,
    total_amount BIGINT NOT NULL,
    purchased_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX purchase_history_user_id_purchased_at_idx
    ON purchase_history (user_id, purchased_at DESC, id DESC);
