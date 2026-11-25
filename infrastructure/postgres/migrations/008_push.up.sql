CREATE SCHEMA IF NOT EXISTS push;

CREATE TABLE push.devices (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    platform TEXT NOT NULL,
    token TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, token)
);

CREATE INDEX push_devices_user_idx ON push.devices (user_id, created_at DESC);

CREATE TABLE push.deliveries (
    event_id UUID NOT NULL,
    device_id UUID NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, device_id)
);

CREATE TABLE push.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE push.preferences (
    user_id UUID PRIMARY KEY,
    deposits BOOLEAN NOT NULL DEFAULT TRUE,
    withdrawals BOOLEAN NOT NULL DEFAULT TRUE,
    transfers BOOLEAN NOT NULL DEFAULT TRUE
);
