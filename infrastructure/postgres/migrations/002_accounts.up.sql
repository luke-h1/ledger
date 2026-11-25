CREATE SCHEMA IF NOT EXISTS accounts;

CREATE TABLE accounts.profiles (
    user_id UUID PRIMARY KEY,
    email TEXT NOT NULL,
    display_name TEXT NOT NULL,
    scope TEXT NOT NULL DEFAULT 'user',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE accounts.wallets (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES accounts.profiles (user_id),
    asset_id TEXT NOT NULL,
    address TEXT NOT NULL,
    ledger_account_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, asset_id)
);

CREATE INDEX wallets_user_idx ON accounts.wallets (user_id);
