-- name: GetUsed :one
SELECT * FROM used_table WHERE id = $1;
