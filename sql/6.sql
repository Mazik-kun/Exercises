SET search_path TO marketplace;

SELECT id, name, price_kopecks
FROM products
ORDER BY price_kopecks DESC, id ASC
LIMIT 3