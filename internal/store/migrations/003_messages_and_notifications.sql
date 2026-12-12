-- Messages from the suite's administrators to everyone, shown as a banner under the top bar from starts_at until
-- ends_at (RFC 3339 times in UTC). severity is info or warning; a text may be empty in one language. created_by is the
-- administrator's email address. Ids are never reused, so that a dismissal sent for a deleted message cannot hit a
-- new one.
CREATE TABLE messages (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    severity   TEXT NOT NULL CHECK (severity IN ('info', 'warning')),
    text_fi    TEXT NOT NULL DEFAULT '',
    text_en    TEXT NOT NULL DEFAULT '',
    link       TEXT NOT NULL DEFAULT '',
    starts_at  TEXT NOT NULL,
    ends_at    TEXT NOT NULL,
    created_by TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- Each person's dismissals of messages, by their Keycloak subject. The email is kept so that an export can name the
-- person. Removed with the message, and when the message is changed.
CREATE TABLE message_dismissals (
    message_id   INTEGER NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    subject      TEXT NOT NULL,
    email        TEXT NOT NULL DEFAULT '',
    dismissed_at TEXT NOT NULL,
    PRIMARY KEY (message_id, subject)
);

-- Each person's read and dismissed marks of the apps' notifications, by subject, app (module id) and the app's id of
-- the notification. item_time is the notification's time when it was marked: a later time makes it new again. Marks
-- are removed 90 days after item_time.
CREATE TABLE notification_marks (
    subject      TEXT NOT NULL,
    email        TEXT NOT NULL DEFAULT '',
    module       TEXT NOT NULL,
    item_id      TEXT NOT NULL,
    item_time    TEXT NOT NULL,
    read_at      TEXT,
    dismissed_at TEXT,
    PRIMARY KEY (subject, module, item_id)
);

-- Each person's choice of the apps and kinds that notify them, as JSON (see package notify).
CREATE TABLE notification_prefs (
    subject    TEXT PRIMARY KEY,
    email      TEXT NOT NULL DEFAULT '',
    prefs      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
