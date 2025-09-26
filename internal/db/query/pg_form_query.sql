-- name: GetListFormByCursor :many
SELECT id, user_id, title, description, created_at
FROM forms
WHERE user_id = $1
  AND (
    created_at < $2
    OR (created_at = $2 AND id < $3)
  )
ORDER BY created_at DESC, id DESC
LIMIT $4;
