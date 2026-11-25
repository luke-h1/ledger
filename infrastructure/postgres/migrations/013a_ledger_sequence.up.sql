CREATE SEQUENCE ledger.transfer_sequence;

SELECT setval('ledger.transfer_sequence', GREATEST(value, 1), value > 0)
FROM ledger.sequence_counter
WHERE id = 1;

DROP TABLE ledger.sequence_counter;

ALTER TABLE ledger.balances SET (fillfactor = 80, autovacuum_vacuum_scale_factor = 0.02, autovacuum_analyze_scale_factor = 0.02);
ALTER TABLE ledger.outbox SET (autovacuum_vacuum_scale_factor = 0.01, autovacuum_vacuum_threshold = 1000);
ALTER TABLE ledger.idempotency_keys SET (autovacuum_vacuum_scale_factor = 0.05);
