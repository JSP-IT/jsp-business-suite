# Changelog

All notable changes to this project are documented in this file. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- The dashboard opens a server app, and the page behind each number, through the app's single sign-on, so a person signed in to the suite gets straight in without the app's own sign-in page.

### Fixed

- A sign-in page left open too long, or opened before the dashboard restarted, no longer ends on "Sign-in did not succeed": the dashboard starts the sign-in again, and with the Keycloak session still valid the person is signed in without a question.

## [0.1.0] - 2026-12-06

First release.

### Added

- Docker Compose setup that runs the JSP-IT business apps behind one Caddy reverse proxy, one host name per app,
  with automatic HTTPS from Let's Encrypt.
- Keycloak with a ready `jsp-suite` realm: a client and roles for every app, the groups Staff, Managers and
  Administrators, the first administrator from `.env`, Finnish and English sign-in pages, brute-force protection
  and a password policy.
- Dashboard (`suite-portal`): single sign-on, a tile for every app the person has a role in, numbers from each app's
  summary endpoint with the person's own access token, links to the browser apps and downloads of the desktop and
  mobile apps, Finnish and English.
- `suite-portal init` writes `.env` with the addresses and random secrets for a local or public installation.
- Integration contract for apps that join the suite ([docs/integration.md](docs/integration.md)).
- Container image for `linux/amd64` and `linux/arm64` on GitHub Container Registry
  (`ghcr.io/jsp-it/jsp-business-suite`) and an installation bundle in every release.

[Unreleased]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/JSP-IT/jsp-business-suite/releases/tag/v0.1.0
