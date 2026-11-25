DROP SCHEMA IF EXISTS documents CASCADE;

UPDATE ledger.balances
SET allow_negative = FALSE
WHERE account_id IN (SELECT id FROM ledger.accounts WHERE kind = 'external');
