-- name: GetPerson :one
SELECT * FROM person WHERE id = $1;
