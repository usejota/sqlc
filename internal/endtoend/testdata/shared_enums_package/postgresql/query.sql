-- name: GetPet :one
SELECT * FROM pet WHERE id = $1;

-- name: ListPets :many
SELECT id FROM pet WHERE mood = ANY(@moods::mood[]);
