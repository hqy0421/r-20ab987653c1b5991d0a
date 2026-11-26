-- 0006_dlq_failure_classification.postgres.down.sql

DROP INDEX IF EXISTS idx_shoebox_dlq_class;
ALTER TABLE shoebox_messages DROP COLUMN IF EXISTS failure_class;
