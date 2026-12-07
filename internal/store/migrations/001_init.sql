-- Each person's dashboard layout, by their Keycloak subject. The layout is JSON (see package layout).
CREATE TABLE layouts (
    subject    TEXT PRIMARY KEY,
    email      TEXT NOT NULL DEFAULT '',
    layout     TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- Suite-wide settings, such as the default layout that an administrator saved.
CREATE TABLE settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
