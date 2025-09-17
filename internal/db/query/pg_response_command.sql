-- name: CreateResponse :one
INSERT INTO responses (form_id)
VALUES ($1)
RETURNING *;

-- name: CreateAnswer :one
INSERT INTO answers (response_id, field_id, answer)
VALUES ($1, $2, $3)
ON CONFLICT (response_id, field_id) DO UPDATE SET answer = EXCLUDED.answer
RETURNING *;

-- name: DeleteResponse :exec
DELETE FROM responses
WHERE id = $1;

-- name: DeleteAnswer :exec
DELETE FROM answers
WHERE id = $1;
