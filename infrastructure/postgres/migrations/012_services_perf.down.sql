CREATE INDEX IF NOT EXISTS notifier_events_user_seq_idx ON notifier.events (user_id, sequence DESC);

DROP INDEX IF EXISTS chain.chain_utxo_height_idx;

DROP INDEX IF EXISTS accounts.wallets_asset_address_idx;
