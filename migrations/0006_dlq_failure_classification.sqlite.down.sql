-- 0006_dlq_failure_classification.sqlite.down.sql

DROP INDEX IF EXISTS idx_shoebox_dlq_class;
-- SQLite cannot DROP COLUMN on every supported version; modernc bundles a
-- recent SQLite that supports it. Recreate-free rollback is best effort.
ALTER TABLE shoebox_messages DROP COLUMN failure_class;
