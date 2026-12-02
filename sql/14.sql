SET search_path TO marketplace;

SELECT o.id AS order_id, COUNT(oi.id) AS line_count, COALESCE(sum(oi.quantity), 0) AS unit_count
FROM orders o LEFT JOIN order_items oi ON o.id = oi.order_id
GROUP BY o.id
ORDER BY o.id ASc