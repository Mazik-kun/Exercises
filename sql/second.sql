SET search_path TO marketplace;

SELECT id, name, stock 
FROM products
WHERE is_active = true AND stock > 0
ORDER BY id ASC;