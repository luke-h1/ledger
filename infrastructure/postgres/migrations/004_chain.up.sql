CREATE SCHEMA IF NOT EXISTS chain;

CREATE TABLE chain.chain_meta (
    asset_id TEXT PRIMARY KEY,
    tip_height BIGINT NOT NULL,
    tip_hash TEXT NOT NULL,
    model TEXT NOT NULL
);

CREATE TABLE chain.blocks (
    asset_id TEXT NOT NULL,
    height BIGINT NOT NULL,
    hash TEXT NOT NULL,
    prev_hash TEXT NOT NULL,
    merkle_root TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (asset_id, height)
);

CREATE UNIQUE INDEX chain_blocks_hash_idx ON chain.blocks (asset_id, hash);

CREATE TABLE chain.transactions (
    asset_id TEXT NOT NULL,
    tx_id TEXT NOT NULL,
    block_height BIGINT,
    nonce BIGINT,
    raw JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (asset_id, tx_id)
);

CREATE INDEX chain_tx_block_idx ON chain.transactions (asset_id, block_height);

CREATE TABLE chain.utxos (
    asset_id TEXT NOT NULL,
    tx_id TEXT NOT NULL,
    output_index INT NOT NULL,
    address TEXT NOT NULL,
    amount NUMERIC NOT NULL CHECK (amount >= 0),
    spent_by TEXT,
    block_height BIGINT,
    PRIMARY KEY (asset_id, tx_id, output_index)
);

CREATE INDEX chain_utxo_address_idx ON chain.utxos (asset_id, address) WHERE spent_by IS NULL;

CREATE TABLE chain.account_state (
    asset_id TEXT NOT NULL,
    address TEXT NOT NULL,
    balance NUMERIC NOT NULL CHECK (balance >= 0),
    nonce BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (asset_id, address)
);
