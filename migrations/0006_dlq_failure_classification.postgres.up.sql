-- 0006_dlq_failure_classification.postgres.up.sql
-- Adds the terminal-failure classification used by filtered DLQ recovery:
--   unknown              - legacy/unclassified dead letters
--   transient_dependency - local dependency temporarily unavailable
--   invalid_input        - non-replayable invalid business data
-- The NOT NULL DEFAULT backfills every pre-existing row as 'unknown', which
-- makes old unclassified items explicitly unknown on read.

ALTER TABLE shoebox_messages
    ADD COLUMN IF NOT EXISTS failure_class TEXT NOT NULL DEFAULT 'unknown';

-- Serves class-filtered recovery rounds
-- (queue = $1 AND status = 'dead' AND failure_class = $2).
CREATE INDEX IF NOT EXISTS idx_shoebox_dlq_class
    ON shoebox_messages(queue, status, failure_class);
