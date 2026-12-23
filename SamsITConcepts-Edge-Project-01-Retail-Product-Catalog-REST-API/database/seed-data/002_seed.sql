BEGIN;
INSERT INTO products(sku,name,description,category,price_minor,stock,active) VALUES
('GRC-001','Premium basmati rice 5 kg','Synthetic sample; long grain rice','Grocery',64900,120,true),
('GRC-002','Toor dal 1 kg','Synthetic sample; split pigeon peas','Grocery',15900,48,true),
('GRC-003','Cold pressed sesame oil 1 L','Synthetic sample; cooking oil','Grocery',32500,8,true),
('GRC-004','Whole wheat atta 5 kg','Synthetic sample; milling flour','Grocery',28900,74,true),
('BEV-001','Darjeeling tea 250 g','Synthetic sample; loose leaf tea','Beverages',19500,32,true),
('BEV-002','Filter coffee 200 g','Synthetic sample; ground roast','Beverages',23900,26,true),
('BEV-003','Coconut water 200 ml','Synthetic sample; boxed beverage','Beverages',4500,0,true),
('HOM-001','Dishwashing liquid 500 ml','Synthetic sample; lemon scent','Household',9900,55,true),
('HOM-002','Laundry detergent 1 kg','Synthetic sample; washing powder','Household',19900,7,true),
('HOM-003','Microfiber cleaning cloth','Synthetic sample; reusable cloth','Household',7900,90,true),
('PER-001','Herbal soap 100 g','Synthetic sample; bath soap','Personal care',5500,43,true),
('PER-002','Shampoo 200 ml','Synthetic sample; daily care','Personal care',17900,0,false),
('ELE-001','USB-C charging cable','Synthetic sample; 1 metre','Electronics',29900,19,true),
('ELE-002','Wireless mouse','Synthetic sample; USB receiver','Electronics',79900,12,true),
('STN-001','A5 ruled notebook','Synthetic sample; 160 pages','Stationery',8500,100,true)
ON CONFLICT(sku) DO NOTHING;
COMMIT;
