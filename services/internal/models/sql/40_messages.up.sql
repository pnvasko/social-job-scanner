-- Collected messages, mirrors telegram.TelegramMessage.
-- id is a UUID; the telegram identity (account, peer kind, peer id,
-- message id) is unique only as a whole, hence the composite unique index.
CREATE TABLE IF NOT EXISTS messages
(
    id                  TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-4' ||
                                                        substr(hex(randomblob(2)), 2) || '-' ||
                                                        substr('89ab', abs(random()) % 4 + 1, 1) ||
                                                        substr(hex(randomblob(2)), 2) || '-' || hex(randomblob(6)))),
    account_id          INTEGER   NOT NULL, -- telegram user id of the scanning account
    peer_kind           TEXT      NOT NULL CHECK (peer_kind IN ('user', 'group', 'supergroup', 'channel')),
    peer_id             INTEGER   NOT NULL,
    message_id          INTEGER   NOT NULL,

    sender_kind         TEXT      NOT NULL DEFAULT '',
    sender_id           INTEGER   NOT NULL DEFAULT 0,

    date                TIMESTAMP NOT NULL,
    edit_date           TIMESTAMP,

    text                TEXT      NOT NULL DEFAULT '',

    reply_to_message_id INTEGER   NOT NULL DEFAULT 0,
    topic_id            INTEGER   NOT NULL DEFAULT 0,
    grouped_id          INTEGER   NOT NULL DEFAULT 0,

    views               INTEGER   NOT NULL DEFAULT 0,
    forwards            INTEGER   NOT NULL DEFAULT 0,
    replies             INTEGER   NOT NULL DEFAULT 0,

    media_type          TEXT      NOT NULL DEFAULT '',
    media_id            TEXT      NOT NULL DEFAULT '',

    service_action      TEXT      NOT NULL DEFAULT '',
    deleted             INTEGER   NOT NULL DEFAULT 0,

    raw_json            BLOB,

    -- workflow state, see models.Status
    status              TEXT      NOT NULL DEFAULT 'incoming',

    -- deduplication. NULL means "not computed yet"; the NOT NULL columns need
    -- defaults so inserts that predate the dedup pass still succeed.
    normalized_text     TEXT      NOT NULL DEFAULT '',
    text_hash_lo        INTEGER,
    text_hash_hi        INTEGER,
    simhash             INTEGER,
    embedding           BLOB,
    duplicate           INTEGER   NOT NULL DEFAULT 0,
    duplicate_of        TEXT,
    duplicate_type      TEXT      NOT NULL DEFAULT '',

    created_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_tg_identity ON messages (account_id, peer_kind, peer_id, message_id);
CREATE INDEX IF NOT EXISTS idx_messages_date ON messages (date);
CREATE INDEX IF NOT EXISTS idx_messages_peer_date ON messages (account_id, peer_kind, peer_id, date);
CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages (sender_kind, sender_id);
CREATE INDEX IF NOT EXISTS idx_messages_status ON messages (status);

-- deduplication
-- ALTER TABLE messages ADD COLUMN normalized_text TEXT NOT NULL DEFAULT '';
--
-- ALTER TABLE messages ADD COLUMN text_hash_lo INTEGER NOT NULL DEFAULT 0 CHECK (text_hash_lo BETWEEN 0 AND 4294967295);
-- ALTER TABLE messages ADD COLUMN text_hash_hi INTEGER NOT NULL DEFAULT 0 CHECK (text_hash_hi BETWEEN 0 AND 4294967295);
--
-- ALTER TABLE messages ADD COLUMN simhash INTEGER;
-- ALTER TABLE messages ADD COLUMN embedding BLOB;
-- ALTER TABLE messages ADD COLUMN duplicate INTEGER NOT NULL DEFAULT 0 CHECK (duplicate IN (0, 1));
-- ALTER TABLE messages ADD COLUMN duplicate_of TEXT;
-- ALTER TABLE messages ADD COLUMN duplicate_type TEXT NOT NULL DEFAULT '' CHECK (duplicate_type IN ('', 'exact', 'near', 'semantic'));
--
-- CREATE INDEX IF NOT EXISTS idx_messages_text_hash ON messages (text_hash_hi, text_hash_lo);
-- CREATE INDEX IF NOT EXISTS idx_messages_duplicate_of ON messages (duplicate_of) WHERE duplicate_of IS NOT NULL;
-- CREATE INDEX IF NOT EXISTS idx_messages_simhash ON messages (simhash) WHERE simhash IS NOT NULL;