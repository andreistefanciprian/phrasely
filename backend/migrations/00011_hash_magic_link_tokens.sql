-- +goose Up
-- +goose StatementBegin

-- Existing rows contain usable plaintext credentials. Invalidate them rather
-- than carrying plaintext tokens into the new digest-only schema.
DELETE FROM magic_link_tokens;

ALTER TABLE magic_link_tokens DROP COLUMN token;
ALTER TABLE magic_link_tokens ADD COLUMN token_digest BYTEA NOT NULL;
ALTER TABLE magic_link_tokens ADD CONSTRAINT magic_link_tokens_token_digest_key UNIQUE (token_digest);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Digest-only rows cannot be converted back into their raw tokens.
DELETE FROM magic_link_tokens;

ALTER TABLE magic_link_tokens DROP CONSTRAINT magic_link_tokens_token_digest_key;
ALTER TABLE magic_link_tokens DROP COLUMN token_digest;
ALTER TABLE magic_link_tokens ADD COLUMN token UUID NOT NULL UNIQUE DEFAULT gen_random_uuid();

-- +goose StatementEnd
