SET search_path TO marketplace;

SELECT p.id AS product_id, p.name AS product_name, c.name AS caregory_name
FROM products p JOIN categories c ON p.category_id = c.id
ORDER BY p.id ASC