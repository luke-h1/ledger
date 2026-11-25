UPDATE ledger.balances
SET allow_negative = TRUE
WHERE account_id IN (SELECT id FROM ledger.accounts WHERE kind = 'external');

CREATE SCHEMA IF NOT EXISTS documents;

CREATE TABLE documents.documents (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    type TEXT NOT NULL,
    period TEXT NOT NULL,
    status TEXT NOT NULL,
    sha256 TEXT NOT NULL,
    sequence BIGINT NOT NULL,
    object_key TEXT NOT NULL,
    idempotency_key TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX documents_user_idem_idx ON documents.documents (user_id, idempotency_key) WHERE idempotency_key IS NOT NULL;
CREATE INDEX documents_user_created_idx ON documents.documents (user_id, created_at DESC, id DESC);
