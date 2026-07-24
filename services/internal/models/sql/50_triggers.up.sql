-- Derived objects that must exist after all tables: full-text search over
-- message texts and the triggers that keep it in sync.

CREATE VIRTUAL TABLE IF NOT EXISTS messages_fts USING fts5
(
    text,
    content='messages',
    content_rowid='rowid'
);

CREATE TRIGGER IF NOT EXISTS messages_fts_insert
    AFTER INSERT
    ON messages
BEGIN
    INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;

CREATE TRIGGER IF NOT EXISTS messages_fts_delete
    AFTER DELETE
    ON messages
BEGIN
    INSERT INTO messages_fts(messages_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
END;

CREATE TRIGGER IF NOT EXISTS messages_fts_update
    AFTER UPDATE OF text
    ON messages
BEGIN
    INSERT INTO messages_fts(messages_fts, rowid, text) VALUES ('delete', old.rowid, old.text);
    INSERT INTO messages_fts(rowid, text) VALUES (new.rowid, new.text);
END;

-- Keep updated_at current on row changes.
CREATE TRIGGER IF NOT EXISTS messages_touch_updated_at
    AFTER UPDATE
    ON messages
    WHEN new.updated_at = old.updated_at
BEGIN
    UPDATE messages SET updated_at = CURRENT_TIMESTAMP WHERE id = new.id;
END;

CREATE TRIGGER IF NOT EXISTS sources_touch_updated_at
    AFTER UPDATE
    ON sources
    WHEN new.updated_at = old.updated_at
BEGIN
    UPDATE sources SET updated_at = CURRENT_TIMESTAMP WHERE id = new.id;
END;
