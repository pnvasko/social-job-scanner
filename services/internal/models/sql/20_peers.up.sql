-- Known chats/channels/users, mirrors telegram.TelegramPeer.
-- id is a UUID; tg_id is the telegram peer id, unique only within
-- (account, kind), hence the composite unique index.
CREATE TABLE IF NOT EXISTS peers
(
    id                TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-4' ||
                                                      substr(hex(randomblob(2)), 2) || '-' ||
                                                      substr('89ab', abs(random()) % 4 + 1, 1) ||
                                                      substr(hex(randomblob(2)), 2) || '-' || hex(randomblob(6)))),
    account_id        INTEGER   NOT NULL, -- telegram user id of the scanning account
    kind              TEXT      NOT NULL CHECK (kind IN ('user', 'group', 'supergroup', 'channel')),
    tg_id             INTEGER   NOT NULL,

    -- required for users, channels and supergroups
    access_hash       INTEGER   NOT NULL DEFAULT 0,

    title             TEXT      NOT NULL DEFAULT '',
    username          TEXT      NOT NULL DEFAULT '',

    broadcast         INTEGER   NOT NULL DEFAULT 0,
    megagroup         INTEGER   NOT NULL DEFAULT 0,
    forum             INTEGER   NOT NULL DEFAULT 0,
    verified          INTEGER   NOT NULL DEFAULT 0,
    forbidden         INTEGER   NOT NULL DEFAULT 0,

    -- 0 = main, 1 = archived
    peer_folder_id    INTEGER   NOT NULL DEFAULT 0,

    last_message_id   INTEGER   NOT NULL DEFAULT 0,
    last_message_date TIMESTAMP,

    -- update sequence for channels and supergroups
    channel_pts       INTEGER   NOT NULL DEFAULT 0,

    -- workflow state, see models.Status
    status            TEXT      NOT NULL DEFAULT 'incoming',

    enabled           INTEGER   NOT NULL DEFAULT 1,
    estimate          BLOB,
    last_synced_at    TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_peers_tg_id ON peers (account_id, kind, tg_id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_peers_username ON peers (username);
CREATE INDEX IF NOT EXISTS idx_peers_enabled ON peers (account_id, enabled);
CREATE INDEX IF NOT EXISTS idx_peers_status ON peers (status, enabled);
