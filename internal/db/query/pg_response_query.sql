-- name: GetResponseByID :one
SELECT *
FROM responses
WHERE id = $1;

-- name: GetResponsesByFormID :many
SELECT *
FROM responses
WHERE form_id = $1
ORDER BY submitted_at DESC;

-- name: GetAnswersByResponseID :many
SELECT *
FROM answers
WHERE response_id = $1;

-- name: GetFullResponseWithAnswers :many
SELECT r.id          AS response_id,
       r.form_id     AS form_id,
       r.submitted_at,
       a.id          AS answer_id,
       a.field_id,
       a.answer,
       f.label,
       f.field_type,
       f.required,
       f.options
FROM responses r
LEFT JOIN answers a ON r.id = a.response_id
LEFT JOIN form_fields f ON a.field_id = f.id
WHERE r.id = $1
ORDER BY f.position ASC;
