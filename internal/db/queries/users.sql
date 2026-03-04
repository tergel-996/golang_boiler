-- name: CreateUser :one
INSERT INTO
  users (email, password_hash, full_name)
VALUES
  (
    sqlc.arg ('email'),
    sqlc.arg ('password_hash'),
    sqlc.narg ('full_name')
  )
RETURNING
  *;

-- name: GetUserByID :one
SELECT
  *
FROM
  users
WHERE
  user_id = sqlc.arg ('user_id')
  AND is_active = TRUE;

-- name: GetUserByEmail :one
SELECT
  *
FROM
  users
WHERE
  email = sqlc.arg ('email')
  AND is_active = TRUE;
