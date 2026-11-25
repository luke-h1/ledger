DROP INDEX IF EXISTS accounts.wallets_user_idx;

CREATE INDEX IF NOT EXISTS refresh_tokens_expires_idx ON auth.refresh_tokens (expires_at);

ALTER TABLE watcher.cursors
    ADD COLUMN IF NOT EXISTS lease_owner UUID,
    ADD COLUMN IF NOT EXISTS lease_until TIMESTAMPTZ;

CREATE INDEX IF NOT EXISTS watcher_deposits_settled_open_idx ON watcher.deposits (asset_id, confirmations) WHERE status = 'settled';

DROP TABLE IF EXISTS watcher.processed_events;

DROP INDEX IF EXISTS withdrawals.withdrawals_inflight_idx;
DROP TABLE IF EXISTS withdrawals.idempotency_keys;
DROP TABLE IF EXISTS withdrawals.processed_events;
DROP TABLE IF EXISTS withdrawals.nonces;

CREATE INDEX IF NOT EXISTS notifier_processed_events_at_brin ON notifier.processed_events USING BRIN (processed_at);

CREATE INDEX IF NOT EXISTS push_deliveries_sent_brin ON push.deliveries USING BRIN (sent_at);
DROP TABLE IF EXISTS push.processed_events;
