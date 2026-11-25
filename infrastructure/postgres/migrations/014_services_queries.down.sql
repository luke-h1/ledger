CREATE TABLE IF NOT EXISTS push.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
DROP INDEX IF EXISTS push.push_deliveries_sent_brin;

DROP INDEX IF EXISTS notifier.notifier_processed_events_at_brin;

CREATE TABLE IF NOT EXISTS withdrawals.nonces (
    asset_id TEXT NOT NULL,
    address TEXT NOT NULL,
    next_nonce BIGINT NOT NULL,
    PRIMARY KEY (asset_id, address)
);
CREATE TABLE IF NOT EXISTS withdrawals.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS withdrawals.idempotency_keys (
    key TEXT PRIMARY KEY,
    user_id UUID NOT NULL,
    request_hash TEXT NOT NULL,
    response JSONB NOT NULL,
    status_code INT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS withdrawals_inflight_idx ON withdrawals.withdrawals (status) WHERE status IN ('hold', 'signing', 'broadcast', 'confirming');

CREATE TABLE IF NOT EXISTS watcher.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
DROP INDEX IF EXISTS watcher.watcher_deposits_settled_open_idx;
ALTER TABLE watcher.cursors DROP COLUMN IF EXISTS lease_owner, DROP COLUMN IF EXISTS lease_until;

DROP INDEX IF EXISTS auth.refresh_tokens_expires_idx;

CREATE INDEX IF NOT EXISTS wallets_user_idx ON accounts.wallets (user_id);
