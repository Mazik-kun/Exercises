SET search_path TO marketplace;

SELECT product_id, unit_price_kopecks, (quantity * unit_price_kopecks) AS line_total_kopecks
FROM order_items
WHERE order_id = 1
ORDER BY product_id ASC