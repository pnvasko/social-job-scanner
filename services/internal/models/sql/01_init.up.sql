-- Base schema bookkeeping. Connection pragmas (foreign_keys, WAL, ...) are set
-- in the DSN, see cmd/providers/sqlite.go.

CREATE TABLE IF NOT EXISTS schema_migrations
(
    version    TEXT PRIMARY KEY,
    applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);
