BEGIN;
CREATE TABLE IF NOT EXISTS stock (
 sku VARCHAR(32) PRIMARY KEY CHECK (sku ~ '^[A-Z0-9][A-Z0-9_-]{2,31}$'),
 available INTEGER NOT NULL CHECK(available >= 0)
);
CREATE TABLE IF NOT EXISTS reservations (
 order_key VARCHAR(64) PRIMARY KEY CHECK(order_key ~ '^[A-Za-z0-9][A-Za-z0-9_-]{7,63}$'),
 sku VARCHAR(32) NOT NULL,
 quantity INTEGER NOT NULL CHECK(quantity BETWEEN 1 AND 1000),
 status VARCHAR(16) NOT NULL CHECK(status IN ('pending','reserved','rejected')),
 reason VARCHAR(64) NOT NULL DEFAULT '',
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK ((status IN ('pending','reserved') AND reason='') OR (status='rejected' AND reason<>''))
);
INSERT INTO stock(sku,available) VALUES
('GRC-001',250),('GRC-002',150),('GRC-003',90),('BEV-001',130),('BEV-002',100),
('HOM-001',140),('ELE-001',70),('PER-002',20),('QA-RACE',5),('QA-LOAD',1000000)
ON CONFLICT(sku) DO NOTHING;
COMMIT;
