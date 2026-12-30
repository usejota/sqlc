-- name: GetPerson :one
SELECT * FROM person WHERE id = $1;

-- name: EmbedPerson :one
SELECT sqlc.embed(person), 1::int AS one FROM person WHERE id = $1;

-- name: ListByMood :many
SELECT id FROM person WHERE mood = $1;

-- name: ListByLastMood :many
SELECT last_mood FROM person WHERE last_mood = sqlc.narg('last_mood');

-- name: ListByMoods :many
SELECT id FROM person WHERE mood = ANY(@moods::mood[]);

-- name: ListByMoodAndSize :many
SELECT mood, size FROM person WHERE mood = $1 AND size = $2;

-- name: ListByOtherMood :many
SELECT id FROM person WHERE other_mood = @enums;

-- name: BatchByMood :batchmany
SELECT other_mood FROM person WHERE mood = $1;

-- name: CopyPeople :copyfrom
INSERT INTO person (id, mood, other_mood, private, custom_mood, ptr_mood, all_moods) VALUES ($1, $2, $3, $4, $5, $6, $7);
