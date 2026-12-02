SET search_path TO marketplace;

SELECT id, name, price_kopecks
FROM products
WHERE price_kopecks >= 50000 AND price_kopecks <= 100000
ORDER BY price_kopecks, id ASC;