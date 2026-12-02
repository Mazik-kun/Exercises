SET search_path TO marketplace;

SELECT id, created_at, canceled_at
FROM orders
WHERE canceled_at IS NOT NULL
ORDER BY canceled_at, id ASC