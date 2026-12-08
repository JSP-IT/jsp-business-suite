-- Each person's calendar subscription, by their Keycloak subject: one per person. The secret token of the address
-- is stored as its SHA-256 hash, for finding the subscription, and sealed, so that the page can show the address
-- again. The offline refresh token is sealed too (see package seal). lang is the language of the events.
CREATE TABLE calendar_subscriptions (
    subject        TEXT PRIMARY KEY,
    token_hash     BLOB NOT NULL UNIQUE,
    token_sealed   BLOB NOT NULL,
    refresh_sealed BLOB NOT NULL,
    lang           TEXT NOT NULL,
    created_at     TEXT NOT NULL,
    last_used_at   TEXT,
    broken_at      TEXT
);
