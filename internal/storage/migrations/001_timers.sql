CREATE TABLE users (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    twitch_id text NOT NULL UNIQUE CHECK (twitch_id ~ '^[1-9][0-9]{0,24}$')
);

-- Store only the upstream event key, never the incoming chat body.
CREATE TABLE inbox (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    provider text NOT NULL,
    message_id text NOT NULL CHECK (length(message_id) BETWEEN 1 AND 256),
    received_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (provider, message_id)
);

-- The first release only supports personal, one-shot timers.
CREATE TABLE reminders (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    event_id bigint NOT NULL UNIQUE REFERENCES inbox(id),
    owner_id bigint NOT NULL REFERENCES users(id),
    channel_id text NOT NULL CHECK (channel_id ~ '^[1-9][0-9]{0,24}$'),
    note text NOT NULL CHECK (length(note) BETWEEN 1 AND 400),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX reminders_owner ON reminders (owner_id, channel_id, id);

CREATE TABLE deliveries (
    reminder_id bigint NOT NULL REFERENCES reminders(id),
    generation integer NOT NULL DEFAULT 1 CHECK (generation > 0),
    occurrence integer NOT NULL DEFAULT 1 CHECK (occurrence > 0),
    due_at timestamptz NOT NULL,
    state text NOT NULL DEFAULT 'pending'
        CHECK (state IN ('pending','leased','sending','sent','cancelled','uncertain')),
    attempt bigint NOT NULL DEFAULT 0 CHECK (attempt >= 0),
    lease_until timestamptz,
    provider_message_id text UNIQUE,
    PRIMARY KEY (reminder_id, generation, occurrence),
    CHECK ((state IN ('leased','sending')) = (lease_until IS NOT NULL)),
    CHECK ((state = 'sent') = (provider_message_id IS NOT NULL))
);
CREATE INDEX deliveries_due ON deliveries (due_at, reminder_id)
    WHERE state IN ('pending','leased');
CREATE INDEX deliveries_stalled ON deliveries (lease_until) WHERE state = 'sending';
