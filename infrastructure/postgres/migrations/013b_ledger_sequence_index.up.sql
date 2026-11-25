-- migrate:no-transaction
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS transfers_sequence_idx ON ledger.transfers (sequence);
