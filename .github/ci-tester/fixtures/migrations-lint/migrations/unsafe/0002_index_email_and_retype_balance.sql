-- Unsafe on a live table. The timeouts and the transaction keep every other squawk rule
-- quiet, so the lint reports exactly these two problems.
SET lock_timeout = '2s';
SET statement_timeout = '5min';

BEGIN;

-- require-concurrent-index-creation: blocks writes to accounts until the index is built.
CREATE INDEX IF NOT EXISTS accounts_email_idx ON accounts (email);

-- changing-column-type: rewrites the whole table under an ACCESS EXCLUSIVE lock.
ALTER TABLE accounts ALTER COLUMN balance TYPE numeric(20, 2);

COMMIT;
