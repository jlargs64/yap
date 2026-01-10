-- +goose up
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username TEXT NOT NULL UNIQUE,
    email TEXT NOT NULL UNIQUE,
    hashed_password TEXT NOT NULL,
    last_logged_in TIMESTAMP,
    favorite_color TEXT NOT NULL DEFAULT '149BFC',
    birthday DATE NOT NULL,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP DEFAULT now(),

    -- Constraints
    CONSTRAINT username_length CHECK (
        char_length(username) >= 3 AND char_length(username) <= 30
    ),
    CONSTRAINT username_format CHECK (username ~ '^[a-zA-Z0-9_]+$'),
    CONSTRAINT email_format CHECK (
        email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'
    ),
    CONSTRAINT password_length CHECK (char_length(hashed_password) >= 60),
    CONSTRAINT valid_birthday CHECK (
        birthday IS null OR birthday <= current_date
    ),
    CONSTRAINT color_format CHECK (favorite_color ~ '^[0-9A-Fa-f]{6}$'),
    CONSTRAINT minimum_age CHECK (
        birthday IS null OR birthday <= current_date - INTERVAL '13 years'
    )
);

-- Indexes for performance
CREATE INDEX idx_users_username ON users (username);
CREATE INDEX idx_users_email ON users (email);
CREATE INDEX idx_users_created_at ON users (created_at DESC);

-- +goose down
DROP TABLE users;
