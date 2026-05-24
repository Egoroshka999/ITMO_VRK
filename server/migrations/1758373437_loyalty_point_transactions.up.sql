CREATE TABLE loyalty_point_transactions (
    id BIGSERIAL PRIMARY KEY,

    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    changed_by_user_id BIGINT REFERENCES users(id) ON DELETE SET NULL,

    delta BIGINT NOT NULL,
    balance_before BIGINT NOT NULL,
    balance_after BIGINT NOT NULL CHECK (balance_after >= 0),
    reason VARCHAR(255) NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_loyalty_point_transactions_user_id_created_at
    ON loyalty_point_transactions (user_id, created_at DESC, id DESC);
