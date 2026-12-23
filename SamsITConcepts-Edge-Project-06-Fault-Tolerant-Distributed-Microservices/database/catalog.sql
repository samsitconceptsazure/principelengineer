BEGIN;
CREATE TABLE products(sku varchar(32) PRIMARY KEY,name text NOT NULL,category text NOT NULL,active boolean NOT NULL);
INSERT INTO products VALUES
('GRC-001','Premium basmati rice 5 kg','Grocery',true),('GRC-002','Toor dal 1 kg','Grocery',true),('GRC-003','Sesame oil 1 L','Grocery',true),('BEV-001','Tea 250 g','Beverages',true),('BEV-002','Filter coffee 200 g','Beverages',true),('HOM-001','Dishwashing liquid 500 ml','Household',true),('ELE-001','USB-C charging cable','Electronics',true),('PER-002','Shampoo (inactive)','Personal care',false),('QA-LOW','Scarce-stock test item','Lab',true),('QA-LOAD','High-volume test item','Lab',true),('QA-NOSTOCK','Catalog-only test item','Lab',true);
COMMIT;
