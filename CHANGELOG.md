# Changelog

All notable changes to this project are documented in this file. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.5.0] - 2026-12-09

### Added

- **Export and import (no lock-in)**: a page for the suite's administrators (Export and import on the dashboard) that moves everything to another installation with one encrypted file: every app's data, the people of Keycloak with their groups and roles, and the dashboard layouts. Passwords, sessions, example data and calendar subscription addresses are not exported.
  - Export asks every app's new export endpoint (`GET /api/suite/export`) at the same time and reads the people through Keycloak's admin API, both with the administrator's own tokens: the admin API gets a separate token with the scope `kc-admin-api`, which the dashboard asks for with one more pass through Keycloak when the page opens, keeps only in the server-side session and never sends to the apps. If any app fails, there is no file. The file, `jsp-it-business-suite-YYYY-MM-DD.json.gz.age`, is one JSON document compressed with gzip and encrypted with age to a passphrase of at least 12 characters, so it can also be opened without the suite (`age -d … | gunzip`). The dashboard never writes it or the passphrase to disk.
  - Import opens the file in memory and first shows what it contains and the state of each app (import status endpoint `GET /api/suite/import`). It is offered only when every app in the file is in use and empty; example data is replaced. People who are not in Keycloak yet are created with a temporary password, shown once, which they change at their first sign-in; people whose email address is there already are reused. Each app then imports its data (`POST /api/suite/import`), with the links between the apps moved to the new addresses, and the layouts follow. At an error the import stops and says where; importing the same file again continues.
  - The integration contract describes the export and import endpoints and the file format, and the README has a section on moving to another server.
- The first administrator gets Keycloak's `view-clients` role, which the import needs to give people their app roles, and the dashboard's client `suite-portal` gets the optional client scope `kc-admin-api`, which the export and import need for Keycloak's admin API. New installations get them from the realm; in an existing installation, run `keycloak/upgrade.sh` (see the README's upgrade section). It changes nothing that is already in place.

### Changed

- The images of Business Checklists, Meeting Minutes, Employee Onboarding and Quotation Calculator move to `:0.6`, and Document Expiry Tracker, Office Booking, Contract Reminder, Business Calendar and Price List Builder to `:0.5`, whose releases add the export and import endpoints.

### Fixed

- In a new installation, the first administrator is now asked to change the password from `.env` at the first sign-in, as the README says: Keycloak's realm import ignored the password's `temporary` flag, so the realm now gives the user the required action `UPDATE_PASSWORD`. Existing installations are not changed.

## [0.4.0] - 2026-12-08

### Added

- **Apps that work together**, through new suite endpoints of the apps (described in the integration contract), always with the person's own access token, so each app still decides what the person may see and do:
  - Business Calendar shows the deadlines, meetings, bookings and tasks of the other apps as a layer on the business year (`SUITE_AGENDA_URLS`).
  - Quotation Calculator adds products and prices from Price List Builder to a quotation (`SUITE_CATALOG_URL`, catalog endpoint `GET /api/suite/catalog`).
  - Meeting Minutes sends an action item as a task to Business Checklists or to an onboarding in Employee Onboarding (`SUITE_TASK_URLS`, task endpoints `GET /api/suite/tasks/targets` and `POST /api/suite/tasks`). Sending the same item again does not create a second task.
  - `compose.yaml` sets these addresses inside the Compose network, so an existing `.env` needs no new settings.
- **Calendar subscription**: everyone can see their deadlines, meetings, bookings and tasks from every app in Outlook, Google Calendar or Apple Calendar. The new Calendar subscription page on the dashboard creates a private, read-only iCalendar address (`/calendar/<secret>.ics`) with instructions for each calendar app, shows it again later, replaces it with a new one and stops the subscription. The dashboard keeps a Keycloak offline token for the person, sealed with AES-256-GCM in its database, and builds the calendar from each app's agenda endpoint with the person's own access token, at most every 15 minutes. The address's secret is stored only as a hash and a sealed copy; a new address or stopping the subscription revokes the offline token at Keycloak, and a subscription that Keycloak no longer accepts stops working until the person creates a new address.
- The dashboard's Keycloak client gets the optional client scope `offline_access`, and the first administrator the realm's default roles (which include the `offline_access` role). New installations get them from the realm; in an existing installation, run `keycloak/upgrade.sh` (see the README's upgrade section). It changes nothing that is already in place.

### Changed

- The images of Business Checklists, Meeting Minutes, Employee Onboarding and Quotation Calculator move to `:0.5`, and Business Calendar and Price List Builder to `:0.4`, whose releases add the endpoints and the features above. Document Expiry Tracker, Contract Reminder and Office Booking stay at `:0.4`.

## [0.3.0] - 2026-12-08

### Added

- **Example data**: a page for the suite's administrators (Example data on the dashboard) that adds realistic example data to every app with one button, and removes it with another. Example data is marked in every app, so removing it never touches the organization's own data, and no app sends email about it. The page asks each app's new example data endpoint (`/api/suite/demo`); the integration contract also describes the new agenda endpoint (`/api/suite/agenda`).
- `suite-portal env-update` reads an existing `.env` and prints only the settings a newer suite needs, with fresh client secrets, and `keycloak/upgrade.sh` adds the missing clients and roles to an existing Keycloak. The README's upgrade section shows the steps.

### Changed

- The suite is now called **JSP-IT Business Suite**: on the dashboard, the sign-in pages and in the documentation. The names of the repository, the container image and the Keycloak realm (`jsp-suite`) stay as they were. `keycloak/upgrade.sh` renames the sign-in pages of an existing installation.
- Business Calendar and Price List Builder become server apps with single sign-on, their data on the server and the roles viewer, editor and admin (groups: Administrators, Managers, Staff). They appear on the dashboard with numbers and in Today like the other server apps. Before upgrading, export a backup in each of them (Settings → Export backup): their earlier data is in the browsers, and an administrator imports the backup after the upgrade.
- The app images move to `:0.4` (Business Calendar and Price List Builder to `:0.3`), whose releases add the example data and agenda endpoints.
- Every app gets the suite's time zone (`SUITE_TIME_ZONE`).

## [0.2.0] - 2026-12-07

### Added

- **Today** on the dashboard: the person's day from every app above the tiles: deadlines, meetings, bookings and tasks due today, and what has happened today. The dashboard asks each app's new feed endpoint (`GET /api/suite/feed`, described in the integration contract) with the person's own access token; an app without it is left out.
- **Your own dashboard**: a Customize page to put the tiles in any order, hide tiles and choose which apps appear under Today. The layout is saved per person and follows them to every device; an administrator can make their layout the default for everyone.
- The dashboard's own SQLite database (`portal-data` volume, `PORTAL_DATABASE_PATH`) for the layouts.
- `SUITE_TIME_ZONE` (default `Europe/Helsinki`), also written by `init` (`--time-zone`), defines "today".

### Changed

- The server apps' images move to `:0.3` (their 0.3.0 releases), which answer the feed endpoint.
- Clearer Finnish texts on the dashboard, for example "ruutu" instead of "tiili" for a tile.

## [0.1.1] - 2026-12-07

### Changed

- The server apps go straight to single sign-on when they are opened directly, for example from a bookmark: a person signed in to the suite gets to the page they wanted without a click. After signing out the app's sign-in page stays, with a notice. This comes with the app versions that the suite's images `:0.2` now point to (document-expiry-tracker 0.2.2, the other server apps 0.2.1); `docker compose pull` and `docker compose up -d` take them into use.
- The integration contract describes going straight to single sign-on, the sign-out notice and the loop guard, and the suite's sign-in check opens a deep page of every app directly.
- The dashboard opens a server app, and the page behind each number, through the app's single sign-on, so a person signed in to the suite gets straight in without the app's own sign-in page.

### Fixed

- `init` no longer writes a secret that starts with `-`, which command-line tools could take for an option. About one secret in 64 did.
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

[Unreleased]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.5.0...HEAD
[0.5.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/JSP-IT/jsp-business-suite/releases/tag/v0.1.0
