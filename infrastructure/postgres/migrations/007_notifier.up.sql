CREATE SCHEMA IF NOT EXISTS notifier;

CREATE TABLE notifier.sequences (
    user_id UUID PRIMARY KEY,
    last_sequence BIGINT NOT NULL
);

CREATE TABLE notifier.events (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    sequence BIGINT NOT NULL,
    type TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, sequence)
);

CREATE INDEX notifier_events_user_seq_idx ON notifier.events (user_id, sequence DESC);

CREATE TABLE notifier.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
