-- name: CreateSession :one
INSERT INTO sessions (
  id,
  user_id,
  token_hash,
  user_agent,
  expires_at,
  last_seen_at,
  created_at
)
VALUES (
  @id,
  @user_id,
  @token_hash,
  @user_agent,
  @expires_at,
  CURRENT_TIMESTAMP,
  CURRENT_TIMESTAMP
)
RETURNING *;

-- name: GetSessionByTokenHash :one
SELECT sessions.* FROM sessions
JOIN users ON users.id = sessions.user_id
WHERE sessions.token_hash = $1 AND users.deleted_at IS NULL;

-- name: ListSessions :many
SELECT * FROM sessions
WHERE user_id = $1 AND revoked_at IS NULL
ORDER BY last_seen_at DESC;

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = CURRENT_TIMESTAMP
WHERE id = $1;

-- name: RevokeSession :execrows
UPDATE sessions
SET revoked_at = CURRENT_TIMESTAMP
WHERE id = @id AND user_id = @user_id AND revoked_at IS NULL;
