INSERT INTO inventory(sku,name,price_minor,stock,active) VALUES
('GRC-001','Premium basmati rice 5 kg',64900,250,true),
('GRC-002','Toor dal 1 kg',15900,150,true),
('GRC-003','Cold pressed sesame oil 1 L',32500,90,true),
('BEV-001','Darjeeling tea 250 g',19500,130,true),
('BEV-002','Filter coffee 200 g',23900,100,true),
('BEV-003','Coconut water 200 ml',4500,80,true),
('HOM-001','Dishwashing liquid 500 ml',9900,140,true),
('HOM-002','Laundry detergent 1 kg',19900,60,true),
('ELE-001','USB-C charging cable',29900,70,true),
('PER-002','Shampoo (inactive)',17900,20,false),
('QA-LOAD','Synthetic load-test SKU',100,1000000,true),
('QA-RACE','Synthetic scarce-stock SKU',250,5,true)
ON CONFLICT(sku) DO NOTHING;
