SET search_path TO marketplace;

SELECT id, created_at, status
FROM orders
WHERE created_at >= '2024-01-01'
ORDER BY created_at, id ASC