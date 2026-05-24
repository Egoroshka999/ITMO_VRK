CREATE TABLE user_identity_verifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    document_series_hash VARCHAR(128) NOT NULL,
    document_number_hash VARCHAR(128) NOT NULL,
    encrypted_payload TEXT NOT NULL,
    passport_photo_ref VARCHAR(255) NOT NULL,
    face_photo_ref VARCHAR(255) NOT NULL,
    status VARCHAR(32) NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    review_comment TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX user_identity_verifications_user_status_idx
    ON user_identity_verifications (user_id, status, created_at DESC, id DESC);

CREATE TABLE orders (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    pharmacy_id BIGINT REFERENCES pharmacies(id) ON DELETE SET NULL,
    pharmacy_name VARCHAR(255) NOT NULL,
    pharmacy_address TEXT NOT NULL,
    status VARCHAR(32) NOT NULL CHECK (status IN ('created', 'reserved', 'ready_for_pickup', 'identity_check', 'completed', 'cancelled', 'rejected')),
    prescription_status VARCHAR(32) NOT NULL CHECK (prescription_status IN ('not_required', 'pending', 'approved', 'rejected')),
    prescription_comment TEXT NOT NULL DEFAULT '',
    total_amount BIGINT NOT NULL DEFAULT 6900,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX orders_user_created_at_idx
    ON orders (user_id, created_at DESC, id DESC);
