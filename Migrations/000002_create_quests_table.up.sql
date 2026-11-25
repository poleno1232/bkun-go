CREATE TABLE quests (
    id BIGSERIAL PRIMARY KEY NOT NULL ,
    user_id BIGINT NOT NULL ,
    title VARCHAR(255) NOT NULL ,
    description VARCHAR(255) ,
    is_live BOOLEAN DEFAULT FALSE,
    next_live_at TIMESTAMP,
    status VARCHAR(255),
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    deleted_at TIMESTAMP,

    FOREIGN KEY (user_id) REFERENCES users(id)
)