ALTER TABLE users ADD COLUMN tg_id BIGINT NULL;

CREATE UNIQUE INDEX users_tg_id_confirmed_unique
ON users (tg_id)
WHERE tg_id IS NOT NULL AND deleted_at IS NULL;

CREATE TABLE tg_link_codes (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID NOT NULL,
    code VARCHAR NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE UNIQUE INDEX tg_link_code_code_available_unique
ON tg_link_codes (code)
WHERE deleted_at IS NOT NULL
