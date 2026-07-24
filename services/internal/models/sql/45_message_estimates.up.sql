-- LLM verdicts for collected messages, mirrors models.MessageEstimate.
-- One estimate per message: message_id is the primary key, re-estimating
-- upserts on it.
-- DROP TABLE IF EXISTS message_estimates;

CREATE TABLE IF NOT EXISTS message_estimates
(
    message_id     TEXT PRIMARY KEY REFERENCES messages (id) ON DELETE CASCADE,

    priority       TEXT      NOT NULL DEFAULT '',
    reason         TEXT      NOT NULL DEFAULT '',

    -- json array of matched technologies, e.g. ["go","python"]
    matched_stack  TEXT      NOT NULL DEFAULT '[]',

    detected_role  TEXT      NOT NULL DEFAULT '',
    detected_level TEXT      NOT NULL DEFAULT '',
    is_spam        INTEGER   NOT NULL DEFAULT 0,
    status  TEXT   NOT NULL DEFAULT '',
    result BLOB,
    estimated_at   TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_message_estimates_priority ON message_estimates (priority, is_spam);
CREATE INDEX IF NOT EXISTS idx_message_estimates_status ON message_estimates (status);
