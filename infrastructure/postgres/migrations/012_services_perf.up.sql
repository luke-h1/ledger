CREATE INDEX IF NOT EXISTS wallets_asset_address_idx ON accounts.wallets (asset_id, address);

CREATE INDEX IF NOT EXISTS chain_utxo_height_idx ON chain.utxos (asset_id, block_height);

DROP INDEX IF EXISTS notifier.notifier_events_user_seq_idx;
