-- name: GetUser :one
SELECT * FROM users
WHERE id = $1 AND deleted_at IS NULL;

-- name: GetUserByIdentity :one
SELECT users.* FROM users
JOIN identities ON identities.user_id = users.id
WHERE identities.issuer = @issuer AND identities.subject = @subject;

-- name: CreateUser :one
INSERT INTO users (
  email,
  display_name,
  created_at,
  updated_at
)
VALUES (
  @email,
  @display_name,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
)
RETURNING *;

-- name: CreateIdentity :exec
INSERT INTO identities (
  user_id,
  issuer,
  subject,
  created_at
)
VALUES (
  @user_id,
  @issuer,
  @subject,
  CURRENT_TIMESTAMP
);

-- name: UpdateUser :one
UPDATE users
SET
  email = @email,
  display_name = @display_name,
  updated_at = CURRENT_TIMESTAMP,
  deleted_at = NULL
WHERE id = @id
RETURNING *;
