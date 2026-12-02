SET search_path TO marketplace;

SELECT product_id, COUNT(*) AS review_count, ROUND(AVG(rating), 2) AS avg_rating
FROM reviews
GROUP BY product_id
ORDER BY AVG(rating) DESC, product_id ASC