CREATE TABLE products (
 sku varchar(32) PRIMARY KEY,
 name text NOT NULL,
 category text NOT NULL,
 price_minor bigint NOT NULL CHECK(price_minor BETWEEN 1 AND 100000000),
 stock int NOT NULL CHECK(stock BETWEEN 0 AND 1000000),
 version bigint NOT NULL DEFAULT 1 CHECK(version>0),
 updated_at timestamptz NOT NULL DEFAULT now()
);
INSERT INTO products(sku,name,category,price_minor,stock) VALUES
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
('APP-501','Cotton T-shirt','Apparel',49900,30),
('APP-502','Reusable Shopping Bag','Apparel',9900,55),
('ELE-601','USB-C Charging Cable','Electronics',29900,40),
('ELE-602','LED Desk Lamp','Electronics',109900,12),
('QA-PERSIST','Persistence test product','Lab',100,100);
