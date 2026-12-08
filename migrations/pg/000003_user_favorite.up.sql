CREATE TABLE user_favorite (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    node_id INTEGER NOT NULL REFERENCES node(id) ON DELETE CASCADE,
    created_at timestamp with time zone not null default now(),
    CONSTRAINT uq_user_favorite_node UNIQUE (user_id, node_id)
);

CREATE INDEX idx_user_favorite_user ON user_favorite(user_id, created_at DESC, id DESC);
