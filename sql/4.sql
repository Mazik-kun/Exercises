SET search_path TO marketplace;

SELECT id, email, city
FROM USERS
WHERE name = 'Анна'
ORDER BY id ASC;