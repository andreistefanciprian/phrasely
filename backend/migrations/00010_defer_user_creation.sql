-- +goose Up
-- +goose StatementBegin

ALTER TABLE magic_link_tokens ADD COLUMN email TEXT;

UPDATE magic_link_tokens AS tokens
SET email = users.email
FROM users
WHERE tokens.user_id = users.id;

ALTER TABLE magic_link_tokens ALTER COLUMN email SET NOT NULL;
ALTER TABLE magic_link_tokens DROP COLUMN user_id;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- The old schema cannot represent pending challenges without a user. Discard
-- unverified challenges on rollback rather than turning them into accounts.
DELETE FROM magic_link_tokens WHERE used_at IS NULL;

INSERT INTO users (email)
SELECT DISTINCT email FROM magic_link_tokens WHERE used_at IS NOT NULL
ON CONFLICT (email) DO NOTHING;

ALTER TABLE magic_link_tokens ADD COLUMN user_id UUID;

UPDATE magic_link_tokens AS tokens
SET user_id = users.id
FROM users
WHERE tokens.email = users.email;

ALTER TABLE magic_link_tokens ALTER COLUMN user_id SET NOT NULL;
ALTER TABLE magic_link_tokens
    ADD CONSTRAINT magic_link_tokens_user_id_fkey
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE magic_link_tokens DROP COLUMN email;

-- +goose StatementEnd
