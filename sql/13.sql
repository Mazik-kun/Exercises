SET search_path TO marketplace;

SELECT c.id AS category_id, c.name
FROM categories c LEFT JOIN products p ON c.id = p.category_id
WHERE p.id IS NULL 
ORDER BY c.id ASC 