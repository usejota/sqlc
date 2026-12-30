-- name: GetPet :one
SELECT id FROM pet WHERE id = $1;
