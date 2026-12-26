-- The language each person has chosen, on the dashboard or in an app, by their Keycloak subject. The apps ask for it, so
-- that the whole suite is in one language.
CREATE TABLE person_language (
    subject   TEXT PRIMARY KEY,
    lang      TEXT NOT NULL CHECK (lang IN ('fi', 'en')),
    chosen_at TEXT NOT NULL
);
