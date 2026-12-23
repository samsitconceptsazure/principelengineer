BEGIN;
CREATE TABLE payments(order_key varchar(64) PRIMARY KEY,amount_minor bigint NOT NULL CHECK(amount_minor BETWEEN 1 AND 100000000000),requested_decline boolean NOT NULL,status text NOT NULL CHECK(status IN('charged','declined','refunded')),updated_at timestamptz NOT NULL DEFAULT now());
CREATE TABLE ledger(order_key varchar(64) NOT NULL REFERENCES payments(order_key),operation text NOT NULL CHECK(operation IN('charge','refund')),amount_minor bigint NOT NULL CHECK(amount_minor>0),created_at timestamptz NOT NULL DEFAULT now(),PRIMARY KEY(order_key,operation));
COMMIT;
