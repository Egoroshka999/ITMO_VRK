CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    is_admin BOOLEAN NOT NULL DEFAULT FALSE,

    name VARCHAR(255) NOT NULL,
    phone VARCHAR(255) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    balance BIGINT NOT NULL DEFAULT 0,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE products (
    id BIGSERIAL PRIMARY KEY,

    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(255) NOT NULL,
    image_url VARCHAR(255) NOT NULL,
    requires_prescription BOOLEAN NOT NULL
);

CREATE TABLE pharmacies (
    id BIGSERIAL PRIMARY KEY,

    name VARCHAR(255) NOT NULL,
    city VARCHAR(255) NOT NULL,
    address TEXT NOT NULL
);

CREATE TABLE lists (
    id BIGSERIAL PRIMARY KEY,

    list VARCHAR(255) NOT NULL CHECK (list IN ('favorites', 'cart')),
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE product_xrefs (
    id BIGSERIAL PRIMARY KEY,

    ref_key VARCHAR(255) NOT NULL,
    ref_value VARCHAR(255) NOT NULL,
    product_id BIGINT NOT NULL REFERENCES products(id) ON DELETE CASCADE
);