-- Telegram users seen as message senders, mirrors telegram.TelegramUser.
-- id is a UUID; tg_id is the telegram user id.
CREATE TABLE IF NOT EXISTS users
(
    id          TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(4)) || '-' || hex(randomblob(2)) || '-4' ||
                                                substr(hex(randomblob(2)), 2) || '-' ||
                                                substr('89ab', abs(random()) % 4 + 1, 1) ||
                                                substr(hex(randomblob(2)), 2) || '-' || hex(randomblob(6)))),
    account_id  INTEGER   NOT NULL, -- telegram user id of the scanning account
    tg_id       INTEGER   NOT NULL,
    access_hash INTEGER   NOT NULL DEFAULT 0,

    first_name  TEXT      NOT NULL DEFAULT '',
    last_name   TEXT      NOT NULL DEFAULT '',
    username    TEXT      NOT NULL DEFAULT '',

    bot         INTEGER   NOT NULL DEFAULT 0,
    contact     INTEGER   NOT NULL DEFAULT 0,
    deleted     INTEGER   NOT NULL DEFAULT 0,
    verified    INTEGER   NOT NULL DEFAULT 0,

    updated_at  TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_tg_id ON users (account_id, tg_id);
CREATE INDEX IF NOT EXISTS idx_users_username ON users (username);
