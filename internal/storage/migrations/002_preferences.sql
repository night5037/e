CREATE TABLE consents (
    user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    feature text NOT NULL CHECK (feature ~ '^[a-z][a-z0-9]{0,63}$' AND feature <> 'all'),
    enabled boolean NOT NULL,
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (user_id, feature)
);

CREATE TABLE blocks (
    recipient_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    sender_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    feature text NOT NULL CHECK (feature ~ '^[a-z][a-z0-9]{0,63}$'),
    CHECK (recipient_id <> sender_id),
    PRIMARY KEY (recipient_id, sender_id, feature)
);
CREATE INDEX blocks_by_sender ON blocks (sender_id);
