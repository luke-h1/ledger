CREATE SCHEMA IF NOT EXISTS withdrawals;

CREATE TABLE withdrawals.withdrawals (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    asset_id TEXT NOT NULL,
    amount NUMERIC NOT NULL CHECK (amount > 0),
    fee NUMERIC NOT NULL DEFAULT 0,
    dest_address TEXT NOT NULL,
    status TEXT NOT NULL,
    tx_id TEXT,
    nonce BIGINT,
    hold_id UUID,
    idempotency_key TEXT,
    request_hash TEXT,
    error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX withdrawals_user_idem_idx ON withdrawals.withdrawals (user_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE INDEX withdrawals_user_updated_idx ON withdrawals.withdrawals (user_id, updated_at DESC, id DESC);
CREATE INDEX withdrawals_inflight_idx ON withdrawals.withdrawals (status) WHERE status IN ('hold', 'signing', 'broadcast', 'confirming');

CREATE TABLE withdrawals.idempotency_keys (
    key TEXT PRIMARY KEY,
    user_id UUID NOT NULL,
    request_hash TEXT NOT NULL,
    response JSONB NOT NULL,
    status_code INT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE withdrawals.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE withdrawals.nonces (
    asset_id TEXT NOT NULL,
    address TEXT NOT NULL,
    next_nonce BIGINT NOT NULL,
    PRIMARY KEY (asset_id, address)
);
