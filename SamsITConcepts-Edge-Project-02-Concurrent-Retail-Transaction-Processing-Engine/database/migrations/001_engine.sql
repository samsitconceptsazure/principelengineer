BEGIN;
CREATE TABLE IF NOT EXISTS inventory (
 sku VARCHAR(32) PRIMARY KEY CHECK(sku ~ '^[A-Z0-9][A-Z0-9_-]{2,31}$'),
 name VARCHAR(120) NOT NULL,
 price_minor BIGINT NOT NULL CHECK(price_minor BETWEEN 0 AND 100000000),
 stock INTEGER NOT NULL CHECK(stock >= 0),
 active BOOLEAN NOT NULL DEFAULT true
);
CREATE TABLE IF NOT EXISTS retail_transactions (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 request_key VARCHAR(64) NOT NULL UNIQUE CHECK(request_key ~ '^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$'),
 sku VARCHAR(32) NOT NULL CHECK(sku ~ '^[A-Z0-9][A-Z0-9_-]{2,31}$'),
 quantity INTEGER NOT NULL CHECK(quantity BETWEEN 1 AND 1000),
 store VARCHAR(32) NOT NULL CHECK(store ~ '^[A-Z0-9][A-Z0-9_-]{1,31}$'),
 status VARCHAR(12) NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','completed','rejected')),
 reason VARCHAR(64) NOT NULL DEFAULT '',
 total_minor BIGINT NOT NULL DEFAULT 0 CHECK(total_minor >= 0),
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 finished_at TIMESTAMPTZ,
 CHECK ((status='pending' AND finished_at IS NULL AND reason='' AND total_minor=0)
 OR (status='completed' AND finished_at IS NOT NULL AND reason='')
 OR (status='rejected' AND finished_at IS NOT NULL AND reason<>'' AND total_minor=0))
);
CREATE INDEX IF NOT EXISTS tx_pending_idx ON retail_transactions(id) WHERE status='pending';
CREATE INDEX IF NOT EXISTS tx_status_idx ON retail_transactions(status,id DESC);
CREATE TABLE IF NOT EXISTS sales_ledger (
 transaction_id BIGINT PRIMARY KEY REFERENCES retail_transactions(id),
 sku VARCHAR(32) NOT NULL REFERENCES inventory(sku),
 quantity INTEGER NOT NULL CHECK(quantity > 0),
 unit_price_minor BIGINT NOT NULL CHECK(unit_price_minor >= 0),
 total_minor BIGINT NOT NULL CHECK(total_minor=quantity*unit_price_minor),
 booked_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
COMMIT;
