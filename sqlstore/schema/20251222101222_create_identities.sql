-- +goose Up
-- +goose StatementBegin
CREATE TABLE identities (
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  issuer VARCHAR(256) NOT NULL,
  subject VARCHAR(256) NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY (issuer, subject)
);

CREATE INDEX idx_identities_user_id ON identities (user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS identities CASCADE;
-- +goose StatementEnd
