-- Safe on a live table: fail fast instead of queueing behind other locks.
SET lock_timeout = '2s';
SET statement_timeout = '5min';

-- Builds the index without blocking writes (and so outside a transaction).
CREATE INDEX CONCURRENTLY IF NOT EXISTS accounts_created_at_idx ON accounts (created_at);

-- Adds a nullable column with no default: a metadata-only change.
ALTER TABLE accounts ADD COLUMN IF NOT EXISTS display_name text;
