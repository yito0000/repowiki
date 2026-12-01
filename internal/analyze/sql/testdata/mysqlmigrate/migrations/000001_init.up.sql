CREATE TABLE `orders` (
  `id` INT NOT NULL,
  `note` TEXT,
  `Code` VARCHAR(40) UNIQUE,
  `customer_id` INT NOT NULL,
  PRIMARY KEY (`ID`),
  KEY idx_note (NOTE(20) DESC, id),
  KEY (customer_id), KEY (customer_id)
);
CREATE TABLE customers (id INT PRIMARY KEY);
CREATE TABLE lines (id INT PRIMARY KEY, order_ref INT, CONSTRAINT fk_o FOREIGN KEY (order_ref) REFERENCES orders (ID), KEY idx_note (order_ref));
