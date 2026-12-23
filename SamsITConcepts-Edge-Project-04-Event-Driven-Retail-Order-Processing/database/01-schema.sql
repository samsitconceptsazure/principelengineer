BEGIN;
CREATE TABLE products (
 sku varchar(32) PRIMARY KEY, name text NOT NULL, category text NOT NULL,
 price_minor bigint NOT NULL CHECK(price_minor BETWEEN 0 AND 100000000),
 available integer NOT NULL CHECK(available>=0), active boolean NOT NULL
);
CREATE TABLE orders(
 order_key varchar(64) PRIMARY KEY, sku varchar(32) NOT NULL, quantity integer NOT NULL CHECK(quantity BETWEEN 1 AND 1000),
 status text NOT NULL DEFAULT 'queued' CHECK(status IN('queued','completed','rejected','failed')),
 reason text NOT NULL DEFAULT '', unit_price_minor bigint NOT NULL DEFAULT 0 CHECK(unit_price_minor BETWEEN 0 AND 100000000),
 total_minor bigint NOT NULL DEFAULT 0 CHECK(total_minor>=0), current_event_id text NOT NULL UNIQUE,
 generation int NOT NULL DEFAULT 1 CHECK(generation>0), request_id text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CHECK ((status='queued' AND reason='' AND total_minor=0) OR (status='completed' AND reason='' AND total_minor=unit_price_minor*quantity)
 OR (status IN('rejected','failed') AND reason<>'' AND total_minor=0))
);
CREATE TABLE outbox(
 event_id text PRIMARY KEY, event_type text NOT NULL CHECK(event_type IN('retail.order.created','retail.order.completed','retail.order.rejected','retail.order.failed','retail.order.dlq')),
 order_key text NOT NULL DEFAULT '', payload jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), published_at timestamptz
);
CREATE INDEX outbox_pending ON outbox(created_at,event_id) WHERE published_at IS NULL;
CREATE TABLE inbox(event_id text PRIMARY KEY, order_key text NOT NULL REFERENCES orders(order_key), processed_at timestamptz NOT NULL DEFAULT now(), outcome text NOT NULL CHECK(outcome IN('completed','rejected','failed','stale')));
CREATE TABLE dead_letters(
 dead_id text PRIMARY KEY, event_id text NOT NULL DEFAULT '', order_key text NOT NULL DEFAULT '',
 reason text NOT NULL, deliveries bigint NOT NULL CHECK(deliveries>=1), created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX orders_status_idx ON orders(status,created_at DESC);
INSERT INTO products VALUES
('GRC-001','Premium basmati rice 5 kg','Grocery',64900,250,true),
('GRC-002','Toor dal 1 kg','Grocery',15900,150,true),
('GRC-003','Sesame oil 1 L','Grocery',32500,90,true),
('BEV-001','Tea 250 g','Beverages',19500,130,true),
('BEV-002','Filter coffee 200 g','Beverages',23900,100,true),
('HOM-001','Dishwashing liquid 500 ml','Household',9900,140,true),
('ELE-001','USB-C charging cable','Electronics',29900,70,true),
('PER-002','Shampoo (inactive)','Personal care',17900,20,false),
('QA-RACE','Scarce-stock test product','Lab',250,5,true),
('QA-LOAD','High-volume test product','Lab',100,1000000,true),
('QA-RETRY','Transient-failure demonstration','Lab',350,100,true),
('QA-DLQ','Dead-letter and replay demonstration','Lab',450,100,true);
COMMIT;
