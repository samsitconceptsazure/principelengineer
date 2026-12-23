BEGIN;
CREATE TABLE IF NOT EXISTS orders (
 order_key VARCHAR(64) PRIMARY KEY CHECK(order_key ~ '^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$'),
 sku VARCHAR(32) NOT NULL CHECK(sku ~ '^[A-Z0-9][A-Z0-9_-]{2,31}$'),
 quantity INTEGER NOT NULL CHECK(quantity BETWEEN 1 AND 1000),
 status VARCHAR(16) NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','completed','rejected')),
 reason VARCHAR(64) NOT NULL DEFAULT '',
 unit_price_minor BIGINT NOT NULL DEFAULT 0 CHECK(unit_price_minor BETWEEN 0 AND 100000000),
 has_quote BOOLEAN NOT NULL DEFAULT false,
 total_minor BIGINT NOT NULL DEFAULT 0 CHECK(total_minor >= 0),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK ((status='pending' AND reason='' AND total_minor=0) OR
 (status='completed' AND reason='' AND has_quote AND total_minor=unit_price_minor*quantity) OR
 (status='rejected' AND reason<>'' AND total_minor=0)),
 CHECK (has_quote OR unit_price_minor=0)
);
CREATE INDEX IF NOT EXISTS orders_status_time ON orders(status,created_at DESC);
COMMIT;
