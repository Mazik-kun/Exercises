SET search_path TO marketplace;

SELECT id, name, city
FROM users
WHERE city <> 'Москва' OR city IS NULL
ORDER BY id ASC