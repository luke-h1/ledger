CREATE SCHEMA IF NOT EXISTS watcher;

CREATE TABLE watcher.cursors (
    asset_id TEXT PRIMARY KEY,
    height BIGINT NOT NULL,
    block_hash TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE watcher.deposits (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    asset_id TEXT NOT NULL,
    tx_id TEXT NOT NULL,
    output_index INT NOT NULL DEFAULT 0,
    address TEXT NOT NULL,
    amount NUMERIC NOT NULL,
    status TEXT NOT NULL,
    confirmations INT NOT NULL DEFAULT 0,
    required_confirmations INT NOT NULL,
    ledger_sequence BIGINT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (asset_id, tx_id, output_index)
);

CREATE INDEX watcher_deposits_user_idx ON watcher.deposits (user_id, created_at DESC, id DESC);
CREATE INDEX watcher_deposits_pending_idx ON watcher.deposits (asset_id, status) WHERE status IN ('pending', 'confirming');

CREATE TABLE watcher.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
