BEGIN;

CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    email TEXT NOT NULL UNIQUE,

    username VARCHAR(50),

    password_hash TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT users_email_normalized
        CHECK (email = LOWER(BTRIM(email))),

    CONSTRAINT users_email_length
        CHECK (CHAR_LENGTH(email) BETWEEN 3 AND 254),

    CONSTRAINT users_username_length
        CHECK (
            username IS NULL
            OR CHAR_LENGTH(username) BETWEEN 2 AND 50
        )
);

COMMENT ON TABLE users IS 'Пользователи MarketDenDem';

COMMENT ON COLUMN users.password_hash IS
    'Хеш пароля';

COMMIT;
