BEGIN;
CREATE TABLE IF NOT EXISTS products (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 sku VARCHAR(32) NOT NULL UNIQUE CHECK (sku ~ '^[A-Z0-9][A-Z0-9_-]{2,31}$'),
 name VARCHAR(120) NOT NULL CHECK (char_length(trim(name)) >= 2),
 description VARCHAR(500) NOT NULL DEFAULT '',
 category VARCHAR(60) NOT NULL CHECK (char_length(trim(category)) >= 2),
 price_minor BIGINT NOT NULL CHECK (price_minor BETWEEN 0 AND 100000000),
 stock INTEGER NOT NULL CHECK (stock BETWEEN 0 AND 1000000),
 active BOOLEAN NOT NULL DEFAULT true,
 version BIGINT NOT NULL DEFAULT 1 CHECK(version > 0),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS products_category_idx ON products(lower(category));
COMMIT;
