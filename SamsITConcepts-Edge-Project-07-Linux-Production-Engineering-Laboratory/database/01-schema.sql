CREATE TABLE products (
 sku varchar(32) PRIMARY KEY, name text NOT NULL, category text NOT NULL,
 price_minor bigint NOT NULL CHECK(price_minor>0), stock int NOT NULL CHECK(stock>=0)
);
INSERT INTO products VALUES
('GRC-101','Toor Dal 1 kg','Grocery',14900,60),
('GRC-102','Basmati Rice 5 kg','Grocery',62500,22),
('GRC-103','Filter Coffee 250 g','Grocery',18900,45),
('GRC-104','Sunflower Oil 1 L','Grocery',14500,77),
('FRE-201','Fresh Milk 500 ml','Fresh',3000,18),
('FRE-202','Curd 500 g','Fresh',4500,32),
('HOM-301','Laundry Detergent 1 kg','Home',23500,25),
('HOM-302','Dishwash Liquid 500 ml','Home',9900,40),
('PER-401','Herbal Soap 100 g','Personal care',4500,90),
('PER-402','Toothpaste 150 g','Personal care',11500,31),
('QA-LOAD','Diagnostic Retail Item','Lab',100,1000000),
('QA-EMPTY','Out-of-stock test item','Lab',500,0);
