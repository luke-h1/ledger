ALTER TABLE ledger.idempotency_keys RESET (autovacuum_vacuum_scale_factor);
ALTER TABLE ledger.outbox RESET (autovacuum_vacuum_scale_factor, autovacuum_vacuum_threshold);
ALTER TABLE ledger.balances RESET (fillfactor, autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor);

CREATE TABLE ledger.sequence_counter (
    id INT PRIMARY KEY,
    value BIGINT NOT NULL
);

INSERT INTO ledger.sequence_counter (id, value)
SELECT 1, COALESCE(MAX(sequence), 0) FROM ledger.transfers;

DROP SEQUENCE ledger.transfer_sequence;
