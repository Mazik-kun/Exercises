SET search_path TO marketplace;

SELECT id, name
FROM users
WHERE city IS NULL
ORDER BY id ASC;