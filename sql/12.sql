SET search_path TO marketplace;

SELECT o.id AS order_id, o.user_id, u.name AS user_name, o.created_at
FROM orders o JOIN users u ON o.user_id = u.id
WHERE o.status = 'completed'
ORDER BY created_at, o.id ASC