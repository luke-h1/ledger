CREATE SCHEMA IF NOT EXISTS ledger;

CREATE TABLE ledger.sequence_counter (
    id INT PRIMARY KEY,
    value BIGINT NOT NULL
);

INSERT INTO ledger.sequence_counter (id, value) VALUES (1, 0);

CREATE TABLE ledger.assets (
    id TEXT PRIMARY KEY,
    symbol TEXT NOT NULL,
    name TEXT NOT NULL,
    decimals INT NOT NULL,
    model TEXT NOT NULL CHECK (model IN ('utxo', 'account')),
    supply_cap NUMERIC,
    confirmations INT NOT NULL,
    minted_total NUMERIC NOT NULL DEFAULT 0 CHECK (minted_total >= 0)
);

CREATE TABLE ledger.accounts (
    id UUID PRIMARY KEY,
    user_id UUID,
    asset_id TEXT NOT NULL REFERENCES ledger.assets (id),
    kind TEXT NOT NULL CHECK (kind IN ('user', 'issuer', 'hold', 'external')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, asset_id, kind)
);

CREATE TABLE ledger.balances (
    account_id UUID NOT NULL REFERENCES ledger.accounts (id),
    asset_id TEXT NOT NULL,
    amount NUMERIC NOT NULL,
    sequence BIGINT NOT NULL DEFAULT 0,
    allow_negative BOOLEAN NOT NULL DEFAULT FALSE,
    PRIMARY KEY (account_id, asset_id),
    CHECK (amount >= 0 OR allow_negative)
);

CREATE TABLE ledger.transfers (
    id UUID PRIMARY KEY,
    user_id UUID,
    from_account UUID NOT NULL,
    to_account UUID NOT NULL,
    asset_id TEXT NOT NULL,
    amount NUMERIC NOT NULL CHECK (amount > 0),
    kind TEXT NOT NULL,
    sequence BIGINT NOT NULL,
    idempotency_key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX transfers_user_created_idx ON ledger.transfers (user_id, created_at DESC, id DESC);

CREATE TABLE ledger.journal_entries (
    id UUID PRIMARY KEY,
    sequence BIGINT NOT NULL,
    transfer_id UUID NOT NULL REFERENCES ledger.transfers (id),
    account_id UUID NOT NULL,
    asset_id TEXT NOT NULL,
    amount NUMERIC NOT NULL,
    counterparty_user_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX journal_account_seq_idx ON ledger.journal_entries (account_id, sequence DESC);
CREATE INDEX journal_transfer_idx ON ledger.journal_entries (transfer_id);
CREATE INDEX journal_created_brin ON ledger.journal_entries USING BRIN (created_at);

CREATE TABLE ledger.idempotency_keys (
    key TEXT PRIMARY KEY,
    user_id UUID,
    method TEXT NOT NULL DEFAULT '',
    path TEXT NOT NULL DEFAULT '',
    request_hash TEXT NOT NULL,
    response JSONB NOT NULL,
    status_code INT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ledger_idempotency_expires_idx ON ledger.idempotency_keys (expires_at);

CREATE TABLE ledger.outbox (
    id UUID PRIMARY KEY,
    topic TEXT NOT NULL,
    message_key TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    published_at TIMESTAMPTZ
);

CREATE INDEX ledger_outbox_unpublished_idx ON ledger.outbox (created_at) WHERE published_at IS NULL;

CREATE TABLE ledger.balance_snapshots (
    account_id UUID NOT NULL,
    asset_id TEXT NOT NULL,
    sequence BIGINT NOT NULL,
    amount NUMERIC NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (account_id, asset_id, sequence)
);

CREATE TABLE ledger.holds (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    account_id UUID NOT NULL,
    hold_account_id UUID NOT NULL,
    asset_id TEXT NOT NULL,
    amount NUMERIC NOT NULL CHECK (amount > 0),
    status TEXT NOT NULL,
    transfer_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ledger_holds_pending_idx ON ledger.holds (user_id) WHERE status = 'held';

CREATE TABLE ledger.processed_events (
    event_id UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO ledger.assets (id, symbol, name, decimals, model, supply_cap, confirmations) VALUES
    ('FAKEBTC', 'FAKEBTC', 'Fake Bitcoin', 8, 'utxo', 21000000, 3),
    ('FAKEETH', 'FAKEETH', 'Fake Ether', 18, 'account', 1000000000, 12),
    ('FAKEUSD', 'FAKEUSD', 'Fake USD', 2, 'account', NULL, 1);

INSERT INTO ledger.accounts (id, user_id, asset_id, kind) VALUES
    ('00000000-0000-4000-8000-0000000000b1', NULL, 'FAKEBTC', 'issuer'),
    ('00000000-0000-4000-8000-0000000000e1', NULL, 'FAKEETH', 'issuer'),
    ('00000000-0000-4000-8000-0000000000d1', NULL, 'FAKEUSD', 'issuer'),
    ('00000000-0000-4000-8000-0000000000b2', NULL, 'FAKEBTC', 'external'),
    ('00000000-0000-4000-8000-0000000000e2', NULL, 'FAKEETH', 'external'),
    ('00000000-0000-4000-8000-0000000000d2', NULL, 'FAKEUSD', 'external');

INSERT INTO ledger.balances (account_id, asset_id, amount, sequence, allow_negative) VALUES
    ('00000000-0000-4000-8000-0000000000b1', 'FAKEBTC', 0, 0, TRUE),
    ('00000000-0000-4000-8000-0000000000e1', 'FAKEETH', 0, 0, TRUE),
    ('00000000-0000-4000-8000-0000000000d1', 'FAKEUSD', 0, 0, TRUE),
    ('00000000-0000-4000-8000-0000000000b2', 'FAKEBTC', 0, 0, FALSE),
    ('00000000-0000-4000-8000-0000000000e2', 'FAKEETH', 0, 0, FALSE),
    ('00000000-0000-4000-8000-0000000000d2', 'FAKEUSD', 0, 0, FALSE);
