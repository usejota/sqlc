-- name: GetPet :one
SELECT * FROM pet WHERE id = $1;
