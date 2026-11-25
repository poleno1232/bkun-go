CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY NOT NULL ,
    username VARCHAR(255) NOT NULL ,
    password VARCHAR(255) NOT NULL ,
    email VARCHAR(255) NOT NULL ,
    created_at timestamp,
    updated_at timestamp,
    deleted_at timestamp,
    blocked_at timestamp
);

CREATE UNIQUE INDEX idx_email ON users(email);