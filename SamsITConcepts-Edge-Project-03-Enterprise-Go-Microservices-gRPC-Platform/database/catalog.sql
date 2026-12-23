BEGIN;
CREATE TABLE IF NOT EXISTS products (
 sku VARCHAR(32) PRIMARY KEY CHECK (sku ~ '^[A-Z0-9][A-Z0-9_-]{2,31}$'),
 name VARCHAR(120) NOT NULL,
 price_minor BIGINT NOT NULL CHECK(price_minor BETWEEN 0 AND 100000000),
 active BOOLEAN NOT NULL,
 category VARCHAR(60) NOT NULL,
 description VARCHAR(500) NOT NULL DEFAULT ''
);
INSERT INTO products(sku,name,price_minor,active,category,description) VALUES
('GRC-001','Premium basmati rice 5 kg',64900,true,'Grocery','Synthetic retail sample'),
('GRC-002','Toor dal 1 kg',15900,true,'Grocery','Synthetic retail sample'),
('GRC-003','Sesame oil 1 L',32500,true,'Grocery','Synthetic retail sample'),
('BEV-001','Tea 250 g',19500,true,'Beverages','Synthetic retail sample'),
('BEV-002','Filter coffee 200 g',23900,true,'Beverages','Synthetic retail sample'),
('HOM-001','Dishwashing liquid 500 ml',9900,true,'Household','Synthetic retail sample'),
('ELE-001','USB-C charging cable',29900,true,'Electronics','Synthetic retail sample'),
('PER-002','Shampoo (inactive)',17900,false,'Personal care','Synthetic inactive item'),
('QA-RACE','Scarce-stock test product',250,true,'Lab','Exactly five starting units'),
('QA-LOAD','Load test product',100,true,'Lab','Synthetic high-volume stock'),
('QA-NOSTOCK','Catalog-only test item',500,true,'Lab','No inventory row; demonstrate business rejection')
ON CONFLICT(sku) DO NOTHING;
COMMIT;
