# Operating modes and deployment options

How each app of Business Suite can be installed and used, where its data is, and what it needs from the network.
The [README](../README.md#operating-modes-and-deployment-options) has the short version. How the apps exchange
information is a different matter: see [how the apps work together](app-connections.md). Who owns which records is in
[data ownership](data-ownership.md), and the exact rules for the code in the
[integration contract](integration.md#operating-modes).

- [The principles](#the-principles)
- [The modes](#the-modes)
- [What goes together](#what-goes-together)
- [Compatibility](#compatibility)
- [Computers and phones](#computers-and-phones)
- [Closed network](#closed-network)
- [Turning on isolated mode](#turning-on-isolated-mode)
- [Joining and leaving the suite](#joining-and-leaving-the-suite)
- [The apps](#the-apps)

## The principles

1. **Every app works alone.** It is installed by itself and does its main work without the dashboard, Keycloak and the
   other apps. Working alone is not the same as working offline: an app may need its own server and database.
2. **No outside service is needed for the main work:** no cloud service, no activation, no telemetry.
3. **An app has the modes that its work gives a reason for.** Nothing is added only to make the apps alike.
4. **Every record has one owner,** and data is not synchronized both ways. See [data ownership](data-ownership.md).
5. **What is promised is tested.** The tables below tell what the released versions do, not what is planned.

## The modes

### Standalone

The app is used without Business Suite. This is true of every app. A server app then has its own server, database
and accounts; a browser app needs only a web server that gives the page; a desktop or phone app is installed as such.

### Server

The records are in the app's database on a server, and everyone uses them over the network with a browser or a client. The
server checks the input and the permissions, and one backup covers everybody's work. Two people who change the same record
do not overwrite each other unnoticed. The server can be inside the organisation; the internet is not needed.

There is no copy of the records on people's devices. When the server is away, the app cannot be used.

### Local

For browser apps: what a person enters stays in the storage of their own browser. There is no account and no server for
the data, and nothing of it is sent anywhere. The Content Security Policy lets the page connect only to its own address,
and a test in a real browser checks that no data leaves it.

- The data is in one browser on one computer. Clearing the browser's data, or private browsing, removes it. **Take
  backups** with the app's own export.
- Opening the page needs the network, unless the app says otherwise. Local does not promise offline.

### Offline

The app starts and does its main work without any network after it has been installed, and the data is on the person's own
device. This suits work done by one person, or in places without a connection: a mileage log, a stock count, costs worked
out at home. There is no automatic synchronization, so each device has its own data and its own backup.

Shared records, such as reservations or approvals, are not edited offline: two people would decide the same thing in two
ways. A phone or desktop app that only shows a server's records is in server mode, not offline.

### Isolated

For apps with a server. `ISOLATED_MODE=true` closes every connection that the app would open to the outside: the shared
sign-in, the dashboard, other apps, email, webhooks and update checks. It wins over the other settings. People sign in
with the app's own accounts, and administrators see that the app is isolated. The app's own database stays connected.

It is a promise of the app, not a firewall. Where the rules require it, block the server's outgoing traffic too. The
browser apps' shared server mode needs an outside sign-in and so cannot be isolated; their local mode connects nowhere.

### Headless

A command-line tool that does the app's work on files without a user interface, for work that is repeated on new files or
run by a schedule. It uses the same code as the app, takes files in and gives files out, and uses no network. Most apps have
no such work, and the table of each app says why.

### Suite

The app has a place in Business Suite. How much varies: some are only installed from its download page, others have
the shared sign-in, figures on the dashboard and connections to other apps. Being in the suite does not mean a common
database or a constant connection, and the app still works alone.

### Closed network

The whole suite inside the organisation's own network without the internet. This is a way to install the suite, not a mode
of an app. See [below](#closed-network).

## What goes together

- **Standalone goes with every other mode**, and the same app can be moved [into the suite or out of it](#joining-and-leaving-the-suite).
- **Server and Suite** are the usual pair. **Isolated and Suite are opposites**: an isolated app neither calls the suite nor
  is called by it. In the suite, use the [closed network](#closed-network) instead.
- **Local and Server** are two ways to use a browser app. The installation decides which; the data does not move between
  them by itself.
- **Offline** apps can have a connection to one app when the person sets it up, as Stock Counter has.
- **Headless** is an addition to an app that has another mode.

## Compatibility

What the released versions do.

<!-- appdocs:matrix -->
| Application | Standalone | Server | Local | Offline | Isolated | Headless | Suite |
| --- | :-: | :-: | :-: | :-: | :-: | :-: | :-: |
| [Business Checklists](https://github.com/JSP-IT/business-checklists) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Meeting Minutes](https://github.com/JSP-IT/meeting-minutes) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Office Booking](https://github.com/JSP-IT/office-booking) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Contract Reminder](https://github.com/JSP-IT/contract-reminder) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Document Expiry Tracker](https://github.com/JSP-IT/document-expiry-tracker) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Employee Onboarding](https://github.com/JSP-IT/employee-onboarding) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Quotation Calculator](https://github.com/JSP-IT/quotation-calculator) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Business Calendar](https://github.com/JSP-IT/business-calendar) | ✅ | ✅ | ✅ | 🟡 | 🟡 | – | ✅ |
| [Price List Builder](https://github.com/JSP-IT/price-list-builder) | ✅ | ✅ | ✅ | 🟡 | 🟡 | ✅ | ✅ |
| [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Handover Log](https://github.com/JSP-IT/handover-log) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Cashflow Planner](https://github.com/JSP-IT/cashflow-planner) | ✅ | ✅ | ✅ | ✅ | 🟡 | – | ✅ |
| [Staff Manager](https://github.com/JSP-IT/staff-manager) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Timesheet](https://github.com/JSP-IT/timesheet) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Expense Calculator](https://github.com/JSP-IT/expense-calculator) | ✅ | – | n/a | ✅ | n/a | – | 🟡 |
| [CSV and Excel Toolbox](https://github.com/JSP-IT/csv-excel-toolbox) | ✅ | – | n/a | ✅ | n/a | ✅ | 🟡 |
| [Stock Counter](https://github.com/JSP-IT/stock-counter) | ✅ | – | n/a | ✅ | n/a | – | ✅ |
| [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | ✅ | – | n/a | ✅ | n/a | – | 🟡 |

✅ supported · 🟡 partially supported · – not supported · n/a not applicable
<!-- /appdocs:matrix -->

"Not supported" is mostly a decision; the reason is in the app's own section below. A mode that is made
but not yet released is marked 🔜, and the last column tells the version it comes with. These versions were checked:

<!-- appdocs:versions -->
| Application | Checked version | Checked on | Comes with the next version |
| --- | --- | --- | --- |
| Business Checklists | [0.9.0](https://github.com/JSP-IT/business-checklists/releases/tag/v0.9.0) | 2026-12-26 |  |
| Meeting Minutes | [0.11.0](https://github.com/JSP-IT/meeting-minutes/releases/tag/v0.11.0) | 2026-12-26 |  |
| Office Booking | [0.8.0](https://github.com/JSP-IT/office-booking/releases/tag/v0.8.0) | 2026-12-26 |  |
| Contract Reminder | [0.12.0](https://github.com/JSP-IT/contract-reminder/releases/tag/v0.12.0) | 2026-12-26 |  |
| Document Expiry Tracker | [0.9.0](https://github.com/JSP-IT/document-expiry-tracker/releases/tag/v0.9.0) | 2026-12-26 |  |
| Employee Onboarding | [0.10.0](https://github.com/JSP-IT/employee-onboarding/releases/tag/v0.10.0) | 2026-12-26 |  |
| Quotation Calculator | [0.12.0](https://github.com/JSP-IT/quotation-calculator/releases/tag/v0.12.0) | 2026-12-26 |  |
| Business Calendar | [0.8.0](https://github.com/JSP-IT/business-calendar/releases/tag/v0.8.0) | 2026-12-26 |  |
| Price List Builder | [0.8.0](https://github.com/JSP-IT/price-list-builder/releases/tag/v0.8.0) | 2026-12-26 |  |
| Equipment Checkout | [0.6.0](https://github.com/JSP-IT/equipment-checkout/releases/tag/v0.6.0) | 2026-12-26 |  |
| Handover Log | [0.5.0](https://github.com/JSP-IT/handover-log/releases/tag/v0.5.0) | 2026-12-26 |  |
| Cashflow Planner | [0.6.0](https://github.com/JSP-IT/cashflow-planner/releases/tag/v0.6.0) | 2026-12-26 |  |
| Staff Manager | [0.2.0](https://github.com/JSP-IT/staff-manager/releases/tag/v0.2.0) | 2026-12-26 |  |
| Timesheet | [0.2.0](https://github.com/JSP-IT/timesheet/releases/tag/v0.2.0) | 2026-12-26 |  |
| Expense Calculator | [0.1.1](https://github.com/JSP-IT/expense-calculator/releases/tag/v0.1.1) | 2026-12-26 |  |
| CSV and Excel Toolbox | [0.2.0](https://github.com/JSP-IT/csv-excel-toolbox/releases/tag/v0.2.0) | 2026-12-26 |  |
| Stock Counter | [0.2.1](https://github.com/JSP-IT/stock-counter/releases/tag/v0.2.1) | 2026-12-26 |  |
| Mileage Tracker | [0.1.1](https://github.com/JSP-IT/mileage-tracker/releases/tag/v0.1.1) | 2026-12-26 |  |
<!-- /appdocs:versions -->

The dashboard, Keycloak, the proxy and the databases are the suite itself and not apps, so they are not in the table.

## Computers and phones

A desktop or phone app is made for one of two models, and says which one it uses:

| | On the device | With a server |
| --- | --- | --- |
| The original data | On the device | On the server |
| Without a network | Works | Does not work |
| Several devices | Each has its own data | The same data everywhere |
| Backup | The person takes it | The server's backup |
| Used by | Expense Calculator, CSV and Excel Toolbox, Stock Counter, Mileage Tracker | None yet |

There is no third model where both would have an original that is joined together later. A server for one of these apps
would be a separate choice that leaves the use on the device as it is, and moving the data would be a deliberate step. Mileage Tracker
may get one some day; that has not been decided. An app does not need a server of its own to use another app's
interface: Stock Counter reads the equipment list from Equipment Checkout, counts offline and sends the result.

## Closed network

The suite runs without the internet when these are taken care of:

| What | In a closed network |
| --- | --- |
| Names | Your own DNS gives every host name of the suite (`SUITE_DOMAIN` and its [subdomains](integration.md#host-names)) the address of the server. |
| Certificates | Caddy gets certificates from Let's Encrypt, which needs the internet. Give the proxy your own instead with a [`tls` line](https://caddyserver.com/docs/caddyfile/directives/tls) in `Caddyfile`. A certificate of your own authority must also be trusted by the browsers **and by the app containers**, because the dashboard and the apps call Keycloak at its `https` address. [How to do it](#certificates-of-your-own). |
| Sign-in | The suite's own Keycloak. Do not connect it to an outside provider. |
| The dashboard's release check | `SUITE_RELEASE_CHECK=false` in `.env`. It is the only request that the dashboard makes to the internet. |
| Desktop and phone apps | The download page then links to GitHub. Bring the packages in with their `SHA256SUMS`, and share them from a folder or a web server of your own. |
| Email | An SMTP server in the network, or none: the reminders are in the apps too. |
| Images | On a computer with the internet: `docker compose pull` and `docker save -o suite.tar $(docker compose config --images)`. On the server: `docker load -i suite.tar` and `docker compose up -d --pull never`. |
| Updates | The same way with the new bundle and images. Take the [backup](../README.md#backup-restore-and-upgrades) first. |
| Fonts, scripts, analytics | Nothing to do: the apps load none from other sites. |

Do **not** turn on `ISOLATED_MODE` in the apps of such a suite: it would cut the shared sign-in and the connections
between the apps. It is for an app that must not talk even to the rest of the suite. The two can be combined by isolating
one app and leaving it out of the dashboard.

### Certificates of your own

Make a folder `certs` next to `compose.yaml` with three files in PEM format: `suite.crt` (the certificate, with the names
`SUITE_DOMAIN` and `*.SUITE_DOMAIN`, and any intermediate certificates after it), its key `suite.key`, and `ca.crt` (the
certificate of your authority). Then:

1. Create `.env` as the [README](../README.md) tells, with the options `-https -domain suite.factory.example` of `init`,
   and add the line `SUITE_RELEASE_CHECK=false`.
2. In `Caddyfile`, add this as the first line inside `(common) { … }`, which every address uses:

   ```
   tls /certs/suite.crt /certs/suite.key
   ```

3. Save this as `compose.override.yaml`. Docker Compose reads it by itself.

   ```yaml
   x-trust: &trust
     volumes: ["./certs/ca.crt:/etc/ssl/certs/ca-certificates.crt:ro"]
   x-trust-node: &trust-node
     volumes: ["./certs/ca.crt:/etc/ssl/certs/ca-certificates.crt:ro"]
     environment: { NODE_EXTRA_CA_CERTS: /etc/ssl/certs/ca-certificates.crt }

   services:
     proxy:
       volumes:
         - ./certs/suite.crt:/certs/suite.crt:ro
         - ./certs/suite.key:/certs/suite.key:ro
     portal: *trust
     documents: *trust
     booking: *trust
     contracts: *trust
     contracts-scheduler: *trust
     onboarding: *trust
     onboarding-scheduler: *trust
     quotes: *trust
     equipment: *trust
     handovers: *trust
     timesheet: *trust
     checklists: *trust-node
     meetings: *trust-node
     calendar: *trust-node
     pricelists: *trust-node
     cashflow: *trust-node
     staff: *trust-node
   ```

The file takes the place of the public authorities in the containers, which such a suite does not need. If an app must
also trust others, for example a mail server's certificate, put them in the same file. `ca.crt` must be readable by
everyone. If an app answers that the sign-in service cannot be reached, its container does not trust the authority: the
Node.js apps need the setting `NODE_EXTRA_CA_CERTS` too, not only the file.

### What has been tried

On 26 December 2026 the released suite 0.19.0 was installed this way and used without the internet: on one Linux computer
with Docker, the images loaded from a file, the containers in a network with no way out, and the names and the
certificates of our own. The start, the sign-in to all 14 apps, the example data and all 36 journeys of
`scripts/journeys.sh` from app to app worked in Chrome. One of them stopped once at a page that did not load in time, and
passed when it was repeated. No page asked for anything outside the suite, and no app logged a failed connection to the
outside.

Not tried: a DNS server of your own (the names were given to the browser directly), the certificate in the computers' own
lists of trusted authorities, a mail server, an upgrade from one version to the next, and moving the file to another
computer. The automatic tests also check that the dashboard's own request stops with the setting.

## Turning on isolated mode

When people have so far signed in with the shared sign-in, most of them have no password in the app. So that somebody gets in:

1. Take a backup, and choose a time when others are not using the app.
2. **Before the change**, sign in as an administrator and give yourself a password in the app, if the app offers it beside the shared
   sign-in. Try it.
3. Set `ISOLATED_MODE=true` and restart. The log tells which settings are now ignored.
4. If no administrator has a password, the app opens its first-run page again, and it asks for a code that is written in the
   server's log, or uses the administrator settings of the app. The app's README tells which. Nobody gets in without access
   to the server.
5. Give the others passwords in the user management, and see that the notice about the isolated mode is on the settings page.

To go back, set `ISOLATED_MODE=false` and restart: the earlier connections work again. Turn off the passwords that are no
longer needed. An email or webhook that would have been sent meanwhile is not sent afterwards.

## Joining and leaving the suite

Moving an app's data is a deliberate step made by an administrator, not a synchronization. Nothing is merged: the data goes
into an app that is empty.

**A server app that has been used alone, into the suite.** Its database moves as it is:

1. Take a [backup](#the-apps) as the app's README tells, and update the app to the version that the suite uses.
2. See that everyone has the same email address in the app and in Keycloak. The first shared sign-in joins the person to
   their earlier account by the verified address, and the role comes from Keycloak from then on. People with another address would
   get a new, empty account.
3. Stop the app in the suite, restore the backup into its volume, and start it.
4. Check the counts, a few records and that an ordinary person sees only what they should. Then turn off the old installation,
   and keep it with its backup until you are sure.

**A whole suite to another server** goes with [Export and import](../README.md#no-lock-in-moving-to-another-server). It checks the
file and shows what is in it before anything changes, imports only into empty apps, keeps the identifiers of the records, moves the
links between the apps to the new addresses, and imports each app completely or not at all.

**A browser app** moves with its backup file: export it in the browser and import it in server mode, or the other way round.

**Out of the suite.** Back up the app's database and restore it into an installation of its own without the `OIDC_*` and `SUITE_*`
settings. Somebody must get in with a password: see [the steps above](#turning-on-isolated-mode). Then take the app out of the
suite's [installation](../README.md#leaving-apps-out-of-the-installation) and remove its client in Keycloak, so that the old
address lets nobody in. Links from the other apps to its records no longer open.

**To undo**, stop the new app and start the old one, or restore the backup. What was done in between is not carried over.

## The apps

This part is written from the [registry](../internal/modules/registry) of the suite. Correct the registry, not this page.

<!-- appdocs:modes-by-app -->
### Business Checklists

[JSP-IT/business-checklists](https://github.com/JSP-IT/business-checklists), checked in version 0.9.0. Made with: Node.js 24 (TypeScript, Fastify), React web client, SQLite (node:sqlite).

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. Routines are ticked off by people in the app. |
| Suite | ✅ Supported | Single sign-on, summary, feed, agenda, notifications, suite bar, tasks from other apps, example data, export and import. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Any server with Docker (linux/amd64, linux/arm64) or Node.js 24; used with a browser on a computer or phone |
| **Installed alone** | One container (docker compose or ghcr.io/jsp-it/business-checklists), from source, or from the release archive. No database server. |
| **Internet** | Nothing. Only the identity provider and the dashboard are called, if they are set, and they can be in the local network. |
| **Local network** | Browsers reach the server over HTTP(S), normally through a reverse proxy with TLS. |
| **Sign-in** | Own accounts with email and password (scrypt), or OpenID Connect single sign-on, or both. Roles: employee, manager, admin. |
| **Where the data is** | One SQLite file on the server: DATABASE_PATH, /data/business-checklists.db in the container (volume business-checklists-data) |
| **Owns** | Checklist templates and their schedules; Checklists, their items and completion history |
| **Refers to** | Tasks from other apps: the sender's app id, the title of the source record and its link; the source record stays in the sending app; People: name, email and role come from the identity provider when single sign-on is used |
| **Connections out** | Identity provider: discovery, keys, token, refresh (OIDC_ISSUER); Business Suite dashboard: bell and messages (SUITE_URL, SUITE_INTERNAL_URL) |
| **Synchronization** | None between installations or devices. All browsers use the same server. |
| **Backup and restore** | Copy of the SQLite file (sqlite3 .backup or VACUUM INTO). In the suite also a JSON export and import into an empty app. |
| **Optional connections** | [Follow-ups as tasks](app-connections.md#follow-ups-as-tasks), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar) |
| **Settings** | `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_CLIENT_SECRET_FILE`, `OIDC_PROVIDER_NAME`, `PUBLIC_URL`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `DATABASE_PATH`, `TZ` |
| **Limitations** | No email, reminders or webhooks; Designed for one server process; After downtime the missed scheduled checklists of the last 7 days are created; A task from another app becomes a checklist with one item; tasks cannot be added to an existing checklist |
| **Tests** | Standalone: [api.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/api.test.ts). Server: [api.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/api.test.ts). Isolated: [isolated.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/isolated.test.ts). Suite: [sso.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/sso.test.ts), [suite-bar.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/suite-bar.test.ts), [suite-notifications.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/suite-notifications.test.ts), [suite-export.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/suite-export.test.ts) |

| When | What happens |
| --- | --- |
| The internet is away | No effect when the server, and the identity provider if one is used, are in the reachable network. |
| The app's own server is away | The pages do not work. Scheduled checklists of up to 7 days are created when the server is back. |
| The dashboard is away | The page shows only the link back to the dashboard; everything else works. |
| The shared sign-in (Keycloak) is away | New single sign-on sign-ins fail with a page that says so; signed-in people go on. Password sign-in works if it is on. Suite endpoints answer 503 when the provider's keys cannot be fetched. |
| Another app is away | The app calls no other business app. Tasks that were sent here stay as checklists; the link to the source does not open. |
| Isolated mode is turned on | The app works with its own accounts. Other apps cannot send tasks or show its days, and the bell and the dashboard messages are off. |
| A connection is turned off or lost | A browser that cannot reach the server shows an error; nothing is saved in the browser for later. |

### Meeting Minutes

[JSP-IT/meeting-minutes](https://github.com/JSP-IT/meeting-minutes), checked in version 0.11.0. Made with: Node.js 24 (TypeScript, Fastify), React web client, SQLite (node:sqlite).

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. Minutes are written by people in the app. |
| Suite | ✅ Supported | Single sign-on, summary, feed, agenda, notifications, suite bar, tasks to other apps, room bookings, agenda topics from other apps, example data, export and import. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Any server with Docker (linux/amd64, linux/arm64) or Node.js 24; used with a browser on a computer or phone |
| **Installed alone** | One container (docker compose or ghcr.io/jsp-it/meeting-minutes), from source, or from the release archive. No database server. |
| **Internet** | Nothing. Only the identity provider, the dashboard and the other suite apps are called, if they are set, and they can be in the local network. |
| **Local network** | Browsers reach the server over HTTP(S), normally through a reverse proxy with TLS. |
| **Sign-in** | Own accounts with email and password (scrypt), or OpenID Connect single sign-on, or both. Roles: viewer, editor, admin. |
| **Where the data is** | One SQLite file on the server: DATABASE_PATH, /data/meeting-minutes.db in the container (volume meeting-minutes-data) |
| **Owns** | Meetings, their agendas and minutes; Decisions; Action items |
| **Refers to** | Tasks sent to Business Checklists or Employee Onboarding: id, link and status; the task belongs to that app; Room bookings of Office Booking: id, room, time and link; the booking belongs to Office Booking; Agenda topics from other apps: the item's id, title at that time and link; the item belongs to its app; People: name, email and role come from the identity provider when single sign-on is used |
| **Connections out** | Identity provider: discovery, keys, token, refresh (OIDC_ISSUER); Dashboard: bell and messages (SUITE_URL, SUITE_INTERNAL_URL); Tasks: Business Checklists and Employee Onboarding (SUITE_TASK_URLS); Room bookings: Office Booking (SUITE_BOOKING_URL); Agenda topics: other apps' coming items (SUITE_AGENDA_URLS) |
| **Synchronization** | None between installations or devices. A room booking follows its meeting one way; a done task marks its action item done once. |
| **Backup and restore** | Copy of the SQLite file (sqlite3 .backup or VACUUM INTO). In the suite also a JSON export and import into an empty app. |
| **Optional connections** | [Follow-ups as tasks](app-connections.md#follow-ups-as-tasks), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [A room for a meeting](app-connections.md#a-room-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar) |
| **Settings** | `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_CLIENT_SECRET_FILE`, `OIDC_PROVIDER_NAME`, `PUBLIC_URL`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `SUITE_TASK_URLS`, `SUITE_BOOKING_URL`, `SUITE_AGENDA_URLS`, `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `DATABASE_PATH`, `TZ` |
| **Limitations** | No email, invitations, reminders or webhooks; Every signed-in user can read every meeting; Designed for one server process; The calls to other apps need a single sign-on session |
| **Tests** | Standalone: [api.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/api.test.ts). Server: [api.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/api.test.ts). Isolated: [isolated.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/isolated.test.ts). Suite: [sso.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/sso.test.ts), [suite-tasks.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-tasks.test.ts), [suite-bookings.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-bookings.test.ts), [suite-agenda-topics.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-agenda-topics.test.ts), [suite-bar.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-bar.test.ts), [suite-notifications.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-notifications.test.ts), [suite-demo.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-demo.test.ts), [suite-export.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-export.test.ts) |

| When | What happens |
| --- | --- |
| The internet is away | No effect when the server, and the services it is set to use, are in the reachable network. |
| The app's own server is away | The pages do not work; nothing is saved in the browser for later. |
| The dashboard is away | The page shows only the link back to the dashboard; everything else works. |
| The shared sign-in (Keycloak) is away | New single sign-on sign-ins fail with a page that says so; signed-in people go on until their token for the other apps expires, and are then asked to sign in again for those features. Password sign-in works if it is on. |
| Another app is away | The dialog names the app that is not reachable and lists the others. A meeting is saved even if its room booking cannot be changed; the booking is shown as out of step with a Try again button. A task's status stays as last known. |
| Isolated mode is turned on | The app works with its own accounts. Tasks, rooms and topics of other apps are hidden; the links that are there stay. |
| A connection is turned off or lost | A browser that cannot reach the server shows an error; unsaved text stays on the open page only. |

### Office Booking

[JSP-IT/office-booking](https://github.com/JSP-IT/office-booking), checked in version 0.8.0. Made with: C#, .NET 10, ASP.NET Core Blazor with interactive server rendering, Entity Framework Core.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. Rooms are booked by people; the calendar comes out as an iCalendar feed. |
| Suite | ✅ Supported | Single sign-on, dashboard endpoints and bookings from other apps. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | A server on Linux, Windows or macOS (self-contained packages) or a container for linux/amd64 and linux/arm64; used with a browser |
| **Installed alone** | docker compose up -d with SQLite, or with compose.postgres.yaml for PostgreSQL; or a self-contained package from the release |
| **Internet** | Not needed to run. Only the installation (image or package) and settings that point to the internet use it. |
| **Local network** | Browsers must reach the server. The server must reach the provider, the dashboard and the mail server only when they are set. |
| **Sign-in** | Own accounts with a password (first administrator on the setup page), single sign-on with OpenID Connect, or both |
| **Where the data is** | SQLite file /data/office-booking.db with the keys in /data/keys (Docker volume data), or PostgreSQL |
| **Owns** | Rooms, desks and other bookable resources; Reservations and availability |
| **Refers to** | the source of a booking made from another app: app name, title and link (owned by that app) |
| **Connections out** | Single sign-on provider (OIDC_ISSUER): discovery, keys, tokens, refresh; Dashboard for the suite bar (SUITE_URL, SUITE_INTERNAL_URL); SMTP server for booking confirmations (Email__Host, Email__Port, Email__From) |
| **Synchronization** | None. Calendar programs read a personal iCalendar feed address; changes made there do not come back. |
| **Backup and restore** | Copy the data volume with the application stopped, or pg_dump. Keep the keys folder with it. |
| **Optional connections** | [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar), [A room for a meeting](app-connections.md#a-room-for-a-meeting), [A desk for a newcomer](app-connections.md#a-desk-for-a-newcomer) |
| **Settings** | `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_CLIENT_SECRET_FILE`, `OIDC_PROVIDER_NAME`, `AUTH_LOCAL_LOGIN`, `PUBLIC_URL`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `Email__Host`, `Email__Port`, `Email__Security`, `Email__Username`, `Email__Password`, `Email__From`, `Email__AppUrl` |
| **Limitations** | Reads and writes no calendar on another server; Emails waiting in memory are lost at a restart; One organisation per installation |
| **Tests** | Standalone: [HttpTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/HttpTests.cs), [SingleSignOnTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/SingleSignOnTests.cs). Server: [HttpTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/HttpTests.cs), [ConcurrencyTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/ConcurrencyTests.cs). Isolated: [IsolatedModeTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/IsolatedModeTests.cs). Suite: [SingleSignOnTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/SingleSignOnTests.cs), [SuiteBookingsTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/SuiteBookingsTests.cs), [SuiteBarTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/SuiteBarTests.cs) |

| When | What happens |
| --- | --- |
| The internet is away | Nothing changes when the app and what it is connected to are in the same network. |
| The app's own server is away | Nobody can use the app: the pages are drawn by the server and need a live connection to it. |
| The dashboard is away | No bell and no administrators' messages; the link to the dashboard does not open. Everything else works. |
| The shared sign-in (Keycloak) is away | Nobody can start a new single sign-on session. Password sign-in still works unless AUTH_LOCAL_LOGIN=false. Existing sessions go on. |
| Another app is away | The app calls no other app. A booking made from Meeting Minutes or Employee Onboarding stays here when that app is away. |
| Isolated mode is turned on | The app works with its own accounts and sends no email. Other apps cannot book, and the calendar feed works inside the network. |
| A connection is turned off or lost | A browser that loses the server shows a reconnecting notice; what was not saved can be lost. |

### Contract Reminder

[JSP-IT/contract-reminder](https://github.com/JSP-IT/contract-reminder), checked in version 0.12.0. Made with: Laravel 13, PHP 8.4+, Blade, Tailwind CSS 4, a little plain JavaScript.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. Contracts are kept up by people. The reminders are sent by the running server. |
| Suite | ✅ Supported | Optional, turned on with OIDC_ISSUER, SUITE_URL and the SUITE_*_URL settings. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Any current browser; server on Linux (Docker image for amd64 and arm64) or any server with PHP 8.4 or 8.5 |
| **Installed alone** | Docker Compose (services app and scheduler), or a release archive on a PHP web server with a cron entry |
| **Internet** | Nothing in the app. Email reminders need a reachable mail server, and single sign-on a reachable provider; both can be in the own network. |
| **Local network** | Browser to the app's server over HTTP or HTTPS. |
| **Sign-in** | Own accounts with email and password; optionally OpenID Connect single sign-on, also as the only way (AUTH_LOCAL_LOGIN=false). |
| **Where the data is** | SQLite in /data/database.sqlite (Docker volume data) by default, or PostgreSQL. Signed contracts are only linked, never uploaded. |
| **Owns** | Contracts and their drafts; Contract deadlines and reminders; Suppliers and other partners on contracts |
| **Refers to** | Customers copied once from Quotation Calculator's directory, with a link back; Quotations of Quotation Calculator that drafts were made from (title and link); Tasks in Business Checklists or Employee Onboarding (title, link, last known status); Documents in Document Expiry Tracker (title, link, last known expiry and status) |
| **Connections out** | OpenID Connect provider (OIDC_ISSUER); Suite dashboard, for the suite bar (SUITE_URL, SUITE_INTERNAL_URL); Directory of another app (SUITE_DIRECTORY_URL); Task apps (SUITE_TASK_URLS); Document Expiry Tracker (SUITE_DOCUMENTS_URL); Mail server (MAIL_MAILER, MAIL_HOST and the other MAIL_* settings; the default writes to the log); Remote log channels only if chosen (LOG_CHANNEL or LOG_STACK with slack or papertrail) |
| **Synchronization** | None. Records are sent once or looked up; status of sent tasks and documents is read when a contract's page is opened. |
| **Backup and restore** | Copy of the SQLite database with VACUUM INTO, or pg_dump, and the application key. The suite's export moves all data to an empty installation. |
| **Optional connections** | [Follow-ups as tasks](app-connections.md#follow-ups-as-tasks), [Customer and partner details](app-connections.md#customer-and-partner-details), [Documents that expire](app-connections.md#documents-that-expire), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar), [A contract from a quotation](app-connections.md#a-contract-from-a-quotation), [Expected payments in the forecast](app-connections.md#expected-payments-in-the-forecast) |
| **Settings** | `APP_URL`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_PROVIDER_NAME`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `SUITE_DIRECTORY_URL`, `SUITE_TASK_URLS`, `SUITE_DOCUMENTS_URL`, `MAIL_*`, `REMINDER_TIME`, `APP_CURRENCY`, `TRUSTED_PROXIES`, `ISOLATED_MODE (from version 0.12.0)` |
| **Limitations** | No offline use; No file uploads: documents are links or paths; The dates are calculated from entered terms and are not legal advice; Calls to other apps need a single sign-on session, not a password sign-in; Cash flow gives only contracts in the app's own currency |
| **Tests** | Standalone: [AuthTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/AuthTest.php), [PagesTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/PagesTest.php). Server: [ci.yml](https://github.com/JSP-IT/contract-reminder/blob/main/.github/workflows/ci.yml). Isolated: [IsolatedModeTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/IsolatedModeTest.php). Suite: [SingleSignOnTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SingleSignOnTest.php), [SuiteBarTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteBarTest.php) |

| When | What happens |
| --- | --- |
| The internet is away | Everything works. The app needs the internet only if its provider or mail server is there. |
| The app's own server is away | Nothing works: the pages come from the server and nothing is kept in the browser. |
| The dashboard is away | The app works as usual. The bell and the administrators' messages are missing; the server waits at most 3 seconds and asks again after a minute. |
| The shared sign-in (Keycloak) is away | New single sign-ons fail with a message. People who are signed in go on working in the app, but calls to other apps stop when their access token expires. Password sign-in works when AUTH_LOCAL_LOGIN is true. The suite endpoints answer 503 when the provider's keys are not in the cache (5 minutes). |
| Another app is away | The form that needs the other app says so after at most 5 seconds and keeps what was typed; everything else works. The last known status stays. |
| Isolated mode is turned on | The app works with its own accounts and shows its deadlines, but sends no email. Tasks, documents and the customer search are off; links stay. |
| A connection is turned off or lost | The browser needs its server; an unsaved form is lost if the page is closed. |

### Document Expiry Tracker

[JSP-IT/document-expiry-tracker](https://github.com/JSP-IT/document-expiry-tracker), checked in version 0.9.0. Made with: Go 1.27, server-rendered HTML with htmx, embedded SQLite.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. The commands backup, demo and healthcheck are for maintenance only; reminders are sent by the running server. |
| Suite | ✅ Supported | Single sign-on, dashboard figures, Today, calendar, notifications, renewals as tasks, documents from other apps, export and import. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Docker image for linux/amd64 and linux/arm64; binaries for Linux x64 and Arm64, Windows x64 and macOS Apple silicon; used with a browser |
| **Installed alone** | One Docker container (compose.yaml) or one binary, with no other service. The first start creates the administrator from ADMIN_EMAIL and ADMIN_PASSWORD. |
| **Internet** | Not needed. Only an SMTP server or single sign-on provider on the internet needs it. |
| **Local network** | People's browsers must reach the server. By default it listens on 127.0.0.1 port 8080 (0.0.0.0 in the Docker image). |
| **Sign-in** | The app's own accounts (email address and password). OpenID Connect single sign-on is optional, beside the passwords or instead of them (AUTH_LOCAL_LOGIN=false). |
| **Where the data is** | One SQLite database file: /data/tracker.db in the Docker volume tracker-data, or data/tracker.db next to where the binary is started (DATABASE_PATH). |
| **Owns** | Certificates, permits and other expiring documents; Document renewals and their reminders |
| **Refers to** | The contract or onboarding a document was made from (Contract Reminder, Employee Onboarding): app, title and link; Tasks of renewals (Business Checklists, Employee Onboarding): title, link and last known status; People from single sign-on (the provider): name, email address and role |
| **Connections out** | Email to the mail server: SMTP_HOST, SMTP_PORT, SMTP_SECURITY, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM; Single sign-on provider: OIDC_ISSUER; Dashboard (bell and messages): SUITE_URL, SUITE_INTERNAL_URL; Renewals as tasks in other apps: SUITE_TASK_URLS |
| **Synchronization** | None. A document and its source or task are separate records in each app; only the status of an unfinished task is asked again. |
| **Backup and restore** | The command 'backup FILE' writes a consistent copy of the database while the app runs. Restore: stop the app, put the copy in place of the database file and start. The suite export moves the data to an empty installation. |
| **Optional connections** | [Follow-ups as tasks](app-connections.md#follow-ups-as-tasks), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar), [Documents that expire](app-connections.md#documents-that-expire) |
| **Settings** | `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `BASE_URL`, `DATABASE_PATH`, `SMTP_HOST`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `SUITE_TASK_URLS`, `ISOLATED_MODE (from version 0.9.0)` |
| **Limitations** | The document files themselves are not stored, only details and a link or description of where the original is.; One server process per database: SQLite does not allow several servers on one file over a network.; A task that is done in another app does not renew the document.; There is no API with API tokens; the suite endpoints accept only people's single sign-on tokens. |
| **Tests** | Standalone: [web_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/web_test.go), [main_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/cmd/document-expiry-tracker/main_test.go). Server: [web_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/web_test.go), [store_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/store/store_test.go). Isolated: [isolated_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/cmd/document-expiry-tracker/isolated_test.go), [isolated_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/isolated_test.go). Suite: [sso_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/sso_test.go), [feed_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/feed_test.go), [agenda_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/agenda_test.go), [notifications_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/notifications_test.go), [suitebar_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/suitebar_test.go), [tasks_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/tasks_test.go), [suite_documents_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/suite_documents_test.go), [suite_export_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/suite_export_test.go), [demo_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/demo_test.go) |

| When | What happens |
| --- | --- |
| The internet is away | The app works as usual. Emails fail if the mail server is on the internet; each is tried again after an hour, at most 5 times. |
| The app's own server is away | Nobody can use the app. A reminder whose day passed meanwhile is sent when the server is back. |
| The dashboard is away | The app works as usual. The bell and the messages are not shown; the link to the dashboard stays. |
| The shared sign-in (Keycloak) is away | Signed-in people go on working. New single sign-ons fail with a message; password sign-in works if it is on. The suite endpoints do not answer when the provider's keys cannot be read. |
| Another app is away | The page for sending a task shows the app as not reachable right now and nothing is sent. Sent tasks keep the last known status and link. |
| Isolated mode is turned on | The app works with its own accounts and shows what expires, but sends no email. Tasks are off, and other apps cannot add documents. |

### Employee Onboarding

[JSP-IT/employee-onboarding](https://github.com/JSP-IT/employee-onboarding), checked in version 0.10.0. Made with: Laravel 13, PHP 8.4+, Blade, Tailwind CSS 4, a little plain JavaScript.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. An onboarding is a series of tasks done by people. |
| Suite | ✅ Supported | Optional, turned on with OIDC_ISSUER, SUITE_URL and the SUITE_*_URL settings. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Any current browser; server on Linux (Docker image for amd64 and arm64) or any server with PHP 8.4 or 8.5 |
| **Installed alone** | Docker Compose (services app and scheduler), or a release archive on a PHP web server with a cron entry |
| **Internet** | Nothing in the app. Single sign-on needs a reachable provider, which can be in the own network. The app sends no email. |
| **Local network** | Browser to the app's server over HTTP or HTTPS. |
| **Sign-in** | Own accounts with email and password; optionally OpenID Connect single sign-on, also as the only way (AUTH_LOCAL_LOGIN=false). |
| **Where the data is** | SQLite in /data/database.sqlite (Docker volume data) by default, or PostgreSQL |
| **Owns** | Onboarding plans and their tasks; Onboarding confirmations and completion reports; Onboarding templates |
| **Refers to** | Bookings in Office Booking (resource, times, link, last known status); Documents in Document Expiry Tracker (title, link, last known expiry and status); The record another app sent a task from (title and link) |
| **Connections out** | OpenID Connect provider (OIDC_ISSUER); Suite dashboard, for the suite bar (SUITE_URL, SUITE_INTERNAL_URL); Office Booking (SUITE_BOOKING_URL); Document Expiry Tracker (SUITE_DOCUMENTS_URL); Remote log channels only if chosen (LOG_CHANNEL or LOG_STACK with slack or papertrail) |
| **Synchronization** | None. Bookings and documents are sent once; their status is read when a plan's page is opened. |
| **Backup and restore** | Copy of the SQLite database with VACUUM INTO, or pg_dump, and the application key. The suite's export moves all data to an empty installation. |
| **Optional connections** | [A desk for a newcomer](app-connections.md#a-desk-for-a-newcomer), [Documents that expire](app-connections.md#documents-that-expire), [Follow-ups as tasks](app-connections.md#follow-ups-as-tasks), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar) |
| **Settings** | `APP_URL`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_PROVIDER_NAME`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `SUITE_BOOKING_URL`, `SUITE_DOCUMENTS_URL`, `TRUSTED_PROXIES`, `ISOLATED_MODE (from version 0.10.0)` |
| **Limitations** | No offline use; No email or other notifications outside the suite's bell; Working days are Monday to Friday; public holidays are not taken into account (see the README's deadline rules); Calls to other apps need a single sign-on session, not a password sign-in |
| **Tests** | Standalone: [AuthTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/AuthTest.php), [PagesTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/PagesTest.php). Server: [ci.yml](https://github.com/JSP-IT/employee-onboarding/blob/main/.github/workflows/ci.yml). Isolated: [IsolatedModeTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/IsolatedModeTest.php). Suite: [SingleSignOnTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/SingleSignOnTest.php), [SuiteBarTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/SuiteBarTest.php) |

| When | What happens |
| --- | --- |
| The internet is away | Everything works. The app needs the internet only if its single sign-on provider is there. |
| The app's own server is away | Nothing works: the pages come from the server and nothing is kept in the browser. |
| The dashboard is away | The app works as usual. The bell and the administrators' messages are missing; the server waits at most 3 seconds and asks again after a minute. |
| The shared sign-in (Keycloak) is away | New single sign-ons fail with a message. People who are signed in go on working in the app, but calls to other apps stop when their access token expires. Password sign-in works when AUTH_LOCAL_LOGIN is true. The suite endpoints answer 503 when the provider's keys are not in the cache (5 minutes). |
| Another app is away | Booking and adding documents say so after at most 5 seconds; booked days and typed details are kept. The plan, its tasks and the PDF report work. |
| Isolated mode is turned on | The app works with its own accounts. Desk bookings and the follow-up of documents are off; links stay. |
| A connection is turned off or lost | The browser needs its server; an unsaved form is lost if the page is closed. |

### Quotation Calculator

[JSP-IT/quotation-calculator](https://github.com/JSP-IT/quotation-calculator), checked in version 0.12.0. Made with: C#, .NET 10, ASP.NET Core Blazor with interactive server rendering, Entity Framework Core, SQLite, PDFsharp/MigraDoc.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. A quotation is made together with the customer in the app, and there is no input elsewhere that a tool could turn into one. |
| Suite | ✅ Supported | Single sign-on, dashboard endpoints, price lists, contract drafts, customers and expected income. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | A server with the ASP.NET Core Runtime 10, or a container for linux/amd64 and linux/arm64; used with a browser |
| **Installed alone** | docker compose up -d --build, or the release archive with the ASP.NET Core Runtime 10 |
| **Internet** | Not needed to run. |
| **Local network** | Browsers must reach the server. The server must reach the provider, the dashboard and the other apps only when they are set. |
| **Sign-in** | Own accounts with a password (first administrator on the setup page), single sign-on with OpenID Connect, or both |
| **Where the data is** | SQLite file quotations.db and the keys folder in the data directory (/data in Docker, volume quotation-data). No other database is supported. |
| **Owns** | Quotations and their revisions; Customers on quotations |
| **Refers to** | price list product of a row (Price List Builder): id and the price taken; contract made from a quotation (Contract Reminder): id and link; the partner a customer was copied from (Contract Reminder): title and link |
| **Connections out** | Single sign-on provider (OIDC_ISSUER); Dashboard for the suite bar (SUITE_URL, SUITE_INTERNAL_URL); Price List Builder (SUITE_CATALOG_URL); Contract Reminder for drafts (SUITE_CONTRACT_URL); An app with a directory, normally Contract Reminder (SUITE_DIRECTORY_URL) |
| **Synchronization** | None. Products and customers are copied once; a draft quotation can check whether a price has changed since. |
| **Backup and restore** | Archive the data directory with the application stopped, or sqlite3 .backup of the database. |
| **Optional connections** | [Products from the price lists](app-connections.md#products-from-the-price-lists), [A contract from a quotation](app-connections.md#a-contract-from-a-quotation), [Customer and partner details](app-connections.md#customer-and-partner-details), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar), [Expected payments in the forecast](app-connections.md#expected-payments-in-the-forecast), [Quotations into the forecast from a file](app-connections.md#quotations-into-the-forecast-from-a-file) |
| **Settings** | `QuotationCalculator__DataDirectory`, `PUBLIC_URL`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_CLIENT_SECRET_FILE`, `OIDC_PROVIDER_NAME`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `SUITE_CATALOG_URL`, `SUITE_CONTRACT_URL`, `SUITE_DIRECTORY_URL` |
| **Limitations** | Sends no email: the PDF is downloaded and sent by the person; SQLite only; Every signed-in user sees every quotation with its costs and margins |
| **Tests** | Standalone: [IntegrationTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/IntegrationTests.cs). Server: [IntegrationTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/IntegrationTests.cs). Isolated: [IsolatedModeTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/IsolatedModeTests.cs). Suite: [SingleSignOnTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SingleSignOnTests.cs), [SuiteCatalogTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteCatalogTests.cs), [ContractDraftTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/ContractDraftTests.cs), [SuiteDirectoryTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteDirectoryTests.cs), [SuiteCashflowTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteCashflowTests.cs) |

| When | What happens |
| --- | --- |
| The internet is away | Nothing changes when the app and what it is connected to are in the same network. |
| The app's own server is away | Nobody can use the app: the pages are drawn by the server and need a live connection to it. |
| The dashboard is away | No bell and no administrators' messages; the link to the dashboard does not open. Everything else works. |
| The shared sign-in (Keycloak) is away | Nobody can start a new single sign-on session. Password sign-in still works unless AUTH_LOCAL_LOGIN=false. Existing sessions go on. |
| Another app is away | Price List Builder away: no products can be added from it and prices are not checked; rows are typed by hand. Contract Reminder away: no draft is made and trying again is safe; customers are typed by hand. Existing links stay. |
| Isolated mode is turned on | The app works with its own accounts. Price lists, contract drafts and the customer search are off; rows and customers are typed by hand. |
| A connection is turned off or lost | A browser that loses the server shows a reconnecting notice; what was not saved can be lost. |

### Business Calendar

[JSP-IT/business-calendar](https://github.com/JSP-IT/business-calendar), checked in version 0.8.0. Made with: Vue 3 in the browser; optional Node.js server (TypeScript, Fastify, SQLite through node:sqlite).

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Opened in the browser from any web server. Needs no other app and no account. |
| Server | ✅ Supported | Optional: with OIDC_ISSUER the app's server keeps one shared set of data and signs people in with OpenID Connect, in the suite or without it. |
| Local | ✅ Supported | The default: everything stays in the person's own browser, in its IndexedDB storage. |
| Offline | 🟡 Partially supported | A page that is open goes on working and saving without a network in local mode, but it cannot be opened without one. |
| Isolated | 🟡 Partially supported | Local mode is isolated as it is. The shared server mode needs an outside sign-in, so ISOLATED_MODE=true stops its start with advice to use local mode. |
| Headless | – Not supported | No command-line tool is needed. The plan is made by hand, and it already comes out as PDF, iCalendar and JSON. |
| Suite | ✅ Supported | Server mode with the suite's Keycloak; the suite's compose file sets everything. |

|  |  |
| --- | --- |
| **Default mode** | Local: in the browser, without an account |
| **Runs on** | A modern browser on desktop or phone. Server: linux/amd64 and linux/arm64 image, or Node.js 24 or later. |
| **Installed alone** | Container ghcr.io/jsp-it/business-calendar (docker run or compose), or the release archive on any static web server. |
| **Internet** | Nothing. No fonts, scripts, analytics or update checks from other sites. |
| **Local network** | The browser must reach the web server that serves the page. Local mode sends no data. Server mode: the server must reach the sign-in provider and, when set, the suite's apps. |
| **Sign-in** | Local mode: none, there are no accounts. Server mode: single sign-on (OpenID Connect) only, with the client roles viewer, editor and admin; the app has no passwords. |
| **Where the data is** | Local mode: IndexedDB in each browser. Server mode: SQLite at DATABASE_PATH, /data/business-calendar.db in the /data volume; language, theme and the number of upcoming days stay in the browser. |
| **Owns** | Annual activities and their completions |
| **Refers to** | tasks sent to Business Checklists and Employee Onboarding (those apps own the tasks; the calendar keeps the link and the last known status); agenda items of the other suite apps (shown, never saved) |
| **Connections out** | Local mode: none; Single sign-on provider: OIDC_ISSUER; Dashboard, suite bar: SUITE_URL, SUITE_INTERNAL_URL; Other apps' agendas: SUITE_AGENDA_URLS; Other apps' task endpoints: SUITE_TASK_URLS |
| **Synchronization** | None. Local mode: each browser has its own plan. Server mode: one shared plan; every record has a version, and a save based on an old version is refused. Unsaved changes are kept in the open page and sent again. |
| **Backup and restore** | One JSON backup file from Settings, the same format in both modes. Restoring checks the whole file first and replaces everything. In server mode also a copy of the SQLite database in /data. |
| **Optional connections** | [Follow-ups as tasks](app-connections.md#follow-ups-as-tasks), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar), [Topics for a meeting](app-connections.md#topics-for-a-meeting) |
| **Settings** | `OIDC_ISSUER (turns server mode on)`, `PUBLIC_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET or OIDC_CLIENT_SECRET_FILE`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `DATABASE_PATH`, `TZ`, `SUITE_AGENDA_URLS`, `SUITE_TASK_URLS` |
| **Limitations** | Local mode: one plan per browser and device; clearing the site's data deletes it.; One shared plan per server.; Server mode has no password sign-in.; People in the plan are names, not users, so the calendar sends no notifications.; The layer of other apps' deadlines is read-only and not in the PDF, iCalendar or backup files. |
| **Tests** | Standalone: [app.test.js](https://github.com/JSP-IT/business-calendar/blob/main/test/app.test.js). Server: [data.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/data.test.ts), [sso.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/sso.test.ts). Local: [app.test.js](https://github.com/JSP-IT/business-calendar/blob/main/test/app.test.js), [remote.test.js](https://github.com/JSP-IT/business-calendar/blob/main/test/remote.test.js), [config.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/config.test.ts), [local-mode.spec.js](https://github.com/JSP-IT/business-calendar/blob/main/e2e/local-mode.spec.js), [policy.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/policy.test.ts). Isolated: [isolated.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/isolated.test.ts). Suite: [suite.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/suite.test.ts), [suite-bar.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/suite-bar.test.ts), [demo.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/demo.test.ts), [suite-export.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/suite-export.test.ts) |

| When | What happens |
| --- | --- |
| The internet is away | Nothing changes when the page's own web server and, in server mode, the sign-in provider are reachable. |
| The app's own server is away | Local mode: an open page works on, reloading fails until the web server is back; the plan is safe in the browser. Server mode: unsaved changes stay in the open page and are sent again; the page cannot be opened. |
| The dashboard is away | No bell and no administrators' messages; everything else works. |
| The shared sign-in (Keycloak) is away | Local mode: not used. Server mode: nobody new can sign in; signed-in people go on until the session ends, but other apps' deadlines and tasks stop when the access token has expired. |
| Another app is away | Its deadlines are missing and a note names the app; the others are shown. A task cannot be sent to it, nothing is recorded, and the person can try again. The last known status of sent tasks stays. |
| Isolated mode is turned on | Local mode works as before, because it connects nowhere. Server mode does not start, because it needs the shared sign-in. |
| A connection is turned off or lost | An open page in local mode keeps saving; reloading needs the web server. |

### Price List Builder

[JSP-IT/price-list-builder](https://github.com/JSP-IT/price-list-builder), checked in version 0.8.0. Made with: React 19 in the browser; optional Node.js server (TypeScript, Fastify, SQLite through node:sqlite); PDF with pdf-lib.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Opened in the browser from any web server. Needs no other app and no account. |
| Server | ✅ Supported | Optional: with OIDC_ISSUER the app's server keeps one shared set of data and signs people in with OpenID Connect, in the suite or without it. |
| Local | ✅ Supported | The default: everything stays in the person's own browser, in its IndexedDB storage. |
| Offline | 🟡 Partially supported | A page that is open goes on working and saving without a network in local mode, but it cannot be opened without one. |
| Isolated | 🟡 Partially supported | Local mode is isolated as it is. The shared server mode needs an outside sign-in, so ISOLATED_MODE=true stops its start with advice to use local mode. |
| Headless | ✅ Supported | A command-line tool makes the PDF price list from a backup file and, if wanted, new prices from a CSV file, for organisations whose prices come from another system. |
| Suite | ✅ Supported | Server mode with the suite's Keycloak; the suite's compose file sets everything. |

|  |  |
| --- | --- |
| **Default mode** | Local: in the browser, without an account |
| **Runs on** | A modern browser on desktop or phone. Server: linux/amd64 and linux/arm64 image, or Node.js 24 or later. |
| **Installed alone** | Container ghcr.io/jsp-it/price-list-builder (docker run or compose), or the release archive on any static web server. |
| **Internet** | Nothing. No fonts, scripts, analytics or update checks from other sites; the PDF uses the standard PDF fonts. |
| **Local network** | The browser must reach the web server that serves the page. Local mode sends no data. Server mode: the server must reach the sign-in provider and, when set, the dashboard. |
| **Sign-in** | Local mode: none, there are no accounts. Server mode: single sign-on (OpenID Connect) only, with the client roles viewer, editor and admin; the app has no passwords. |
| **Where the data is** | Local mode: IndexedDB in each browser. Server mode: SQLite at DATABASE_PATH, /data/price-list-builder.db in the /data volume; the interface language stays in the browser. |
| **Owns** | Price lists, products and list prices |
| **Refers to** | none |
| **Connections out** | Local mode: none; Single sign-on provider: OIDC_ISSUER; Dashboard, suite bar: SUITE_URL, SUITE_INTERNAL_URL |
| **Synchronization** | None. Local mode: each browser has its own data. Server mode: shared data; every record has a version, and a save based on an old version is refused. |
| **Backup and restore** | One JSON backup file from Settings, the same format in both modes. Restoring checks the whole file first and replaces everything. In server mode also a copy of the SQLite database in /data. |
| **Optional connections** | [Products from the price lists](app-connections.md#products-from-the-price-lists) |
| **Settings** | `OIDC_ISSUER (turns server mode on)`, `PUBLIC_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET or OIDC_CLIENT_SECRET_FILE`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `DATABASE_PATH`, `TZ` |
| **Limitations** | Local mode: one set of data per browser and device; clearing the site's data deletes it.; Server mode has no password sign-in.; At most 5,000 rows and 200 categories in a price list; CSV files at most 2 MB.; The PDF shows Western European letters only; other characters become a question mark.; Prices are not updated in quotations already made; Quotation Calculator tells when a price has changed. |
| **Tests** | Standalone: [app.test.tsx](https://github.com/JSP-IT/price-list-builder/blob/main/test/app.test.tsx). Server: [data.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/data.test.ts), [sso.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/sso.test.ts). Local: [app.test.tsx](https://github.com/JSP-IT/price-list-builder/blob/main/test/app.test.tsx), [remote.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/test/remote.test.ts), [sso.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/sso.test.ts), [local-mode.spec.ts](https://github.com/JSP-IT/price-list-builder/blob/main/e2e/local-mode.spec.ts), [policy.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/policy.test.ts). Isolated: [isolated.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/isolated.test.ts). Headless: [cli.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/test/cli.test.ts). Suite: [suite.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/suite.test.ts), [suite-bar.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/suite-bar.test.ts), [demo.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/demo.test.ts), [suite-export.test.ts](https://github.com/JSP-IT/price-list-builder/blob/main/server/test/suite-export.test.ts) |

| When | What happens |
| --- | --- |
| The internet is away | Nothing changes when the page's own web server and, in server mode, the sign-in provider are reachable. |
| The app's own server is away | Local mode: an open page works on, reloading fails until the web server is back; the data is safe in the browser. Server mode: an unsaved change stays visible in the open page and is sent again; the page cannot be opened. |
| The dashboard is away | No bell and no administrators' messages; everything else works. |
| The shared sign-in (Keycloak) is away | Local mode: not used. Server mode: nobody new can sign in; signed-in people go on until the session ends. |
| Another app is away | Price List Builder calls no other app, so nothing changes in it. |
| Isolated mode is turned on | Local mode works as before, because it connects nowhere. Server mode does not start, because it needs the shared sign-in. |
| A connection is turned off or lost | An open page in local mode keeps saving; reloading needs the web server. |

### Equipment Checkout

[JSP-IT/equipment-checkout](https://github.com/JSP-IT/equipment-checkout), checked in version 0.6.0. Made with: Go 1.27, server-rendered HTML with htmx, embedded SQLite, versioned JSON API.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. Loans are made by people. Other programs use the API of the running server. |
| Suite | ✅ Supported | Single sign-on, dashboard figures, Today, calendar, notifications, problem reports from Handover Log, export and import. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Docker image for linux/amd64 and linux/arm64; binaries for Linux x64 and Arm64, Windows x64 and macOS Apple silicon; used with a browser |
| **Installed alone** | One Docker container (compose.yaml) or one binary, with no other service. The first start creates the administrator from ADMIN_EMAIL and ADMIN_PASSWORD. |
| **Internet** | Not needed. Only an SMTP server, webhook receiver or single sign-on provider on the internet needs it. |
| **Local network** | People's browsers, and the phones that count with Stock Counter, must reach the server. By default it listens on 127.0.0.1 port 8080 (0.0.0.0 in the Docker image). Stock Counter connects only to an https address. |
| **Sign-in** | The app's own accounts (email address and password). OpenID Connect single sign-on is optional, beside the passwords or instead of them (AUTH_LOCAL_LOGIN=false). Other systems use API tokens with read or write access. |
| **Where the data is** | One SQLite database file: /data/checkout.db in the Docker volume checkout-data, or data/checkout.db next to where the binary is started (DATABASE_PATH). The key file webhook-secrets.key is next to it. |
| **Owns** | Equipment and its condition; Loans and returns; Borrowers; Problem reports of equipment; Inventory counts of equipment |
| **Refers to** | The handover a problem was reported from (Handover Log): app, title and link; IDs of another system for items and loans (externalRef); People from single sign-on (the provider): name, email address and role |
| **Connections out** | Email to the mail server: SMTP_HOST, SMTP_PORT, SMTP_SECURITY, SMTP_USERNAME, SMTP_PASSWORD, SMTP_FROM; Webhook events to the https addresses an administrator adds in the app (WEBHOOK_INTERVAL_SECONDS, WEBHOOKS_ALLOW_PRIVATE_NETWORKS); Single sign-on provider: OIDC_ISSUER; Dashboard (bell and messages): SUITE_URL, SUITE_INTERNAL_URL |
| **Synchronization** | None. Other systems read the API and hear about changes from webhook events; the register does not fetch data from them. |
| **Backup and restore** | The command 'backup FILE' writes a consistent copy of the database while the app runs. The webhook key file is copied separately. Restore: stop the app, put the copy in place of the database file and start. The suite export moves the data to an empty installation. |
| **Optional connections** | [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar), [Broken or missing equipment](app-connections.md#broken-or-missing-equipment), [Counting equipment with a phone](app-connections.md#counting-equipment-with-a-phone) |
| **Settings** | `ADMIN_EMAIL`, `ADMIN_PASSWORD`, `BASE_URL`, `DATABASE_PATH`, `SMTP_HOST`, `WEBHOOK_INTERVAL_SECONDS`, `WEBHOOKS_ALLOW_PRIVATE_NETWORKS`, `WEBHOOK_SECRETS_KEY_FILE`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `ISOLATED_MODE (from version 0.6.0)` |
| **Limitations** | Free lending only: no rental fees, payments or asset accounting.; Items cannot be reserved ahead; a booking system can use the API.; One server process per database: SQLite does not allow several servers on one file over a network.; Webhook endpoints, API tokens and passwords are not in the suite export. |
| **Tests** | Standalone: [web_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/web_test.go), [main_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/cmd/equipment-checkout/main_test.go). Server: [web_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/web_test.go), [api_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/api_test.go), [store_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/store/store_test.go). Isolated: [isolated_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/cmd/equipment-checkout/isolated_test.go), [isolated_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/isolated_test.go). Suite: [sso_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/sso_test.go), [suite_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/suite_test.go), [suite_equipment_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/suite_equipment_test.go), [notifications_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/notifications_test.go), [suitebar_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/suitebar_test.go), [suite_demo_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/suite_demo_test.go) |

| When | What happens |
| --- | --- |
| The internet is away | The app works as usual. Emails and webhook events to the internet fail for now: an email is tried again after an hour, at most 5 times, and an event for about a day. |
| The app's own server is away | Nobody can use the app. A reminder whose day passed meanwhile is sent when the server is back. Stock Counter keeps the count on the phone and sends it later. |
| The dashboard is away | The app works as usual. The bell and the messages are not shown; the link to the dashboard stays. |
| The shared sign-in (Keycloak) is away | Signed-in people go on working. New single sign-ons fail with a message; password sign-in works if it is on. API tokens keep working. |
| Another app is away | The app needs no other app. A problem reported from a handover stays with its link even when Handover Log is away. |
| Isolated mode is turned on | The app works with its own accounts and sends no email or webhooks. Stock Counter can still send counts with an API token, but not with the shared sign-in. |
| A connection is turned off or lost | Stock Counter counts on the phone without a connection. The result is sent when the phone reaches the server again. |

### Handover Log

[JSP-IT/handover-log](https://github.com/JSP-IT/handover-log), checked in version 0.5.0. Made with: C#, .NET 10, ASP.NET Core Blazor with interactive server rendering, Entity Framework Core.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. Handovers are written by people. Other programs use the API of the running server. |
| Suite | ✅ Supported | Single sign-on, dashboard endpoints, equipment problems and follow-ups as tasks. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | A server on Linux, Windows or macOS (self-contained packages) or a container for linux/amd64 and linux/arm64; used with a browser |
| **Installed alone** | docker compose up -d with SQLite, or with compose.postgres.yaml for PostgreSQL; or a self-contained package from the release |
| **Internet** | Not needed to run. Webhooks to an address on the internet need it. |
| **Local network** | Browsers must reach the server. The server must reach the provider, the other apps, the mail server and the webhook receivers only when they are set. |
| **Sign-in** | Own accounts with a password (first administrator on the setup page), single sign-on with OpenID Connect, or both. API keys for the integration API. |
| **Where the data is** | SQLite file /data/handover-log.db with the keys in /data/keys (Docker volume data), or PostgreSQL |
| **Owns** | Shift handovers, acknowledgements and amendments; Follow-ups of handovers |
| **Refers to** | equipment and its problem report (Equipment Checkout): id, name, link; task made from a follow-up (Business Checklists, Employee Onboarding): id, link, status |
| **Connections out** | Single sign-on provider (OIDC_ISSUER); Dashboard for the suite bar (SUITE_URL, SUITE_INTERNAL_URL); Equipment Checkout (SUITE_EQUIPMENT_URL); Business Checklists and Employee Onboarding (SUITE_TASK_URLS); SMTP server (Email__Host, Email__Port, Email__From); Webhooks to https addresses that an administrator adds (Webhooks__AllowPrivateNetworks for private networks) |
| **Synchronization** | None. The status of a sent task is asked when the follow-up is looked at, at most once a minute. |
| **Backup and restore** | Copy the data volume with the application stopped, or pg_dump and the data volume (keys). |
| **Optional connections** | [Follow-ups as tasks](app-connections.md#follow-ups-as-tasks), [Broken or missing equipment](app-connections.md#broken-or-missing-equipment), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar) |
| **Settings** | `PUBLIC_URL`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_CLIENT_SECRET_FILE`, `OIDC_PROVIDER_NAME`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `SUITE_EQUIPMENT_URL`, `SUITE_TASK_URLS`, `Email__Host`, `Email__From`, `Email__Password_FILE`, `Email__AppUrl`, `Webhooks__AllowPrivateNetworks` |
| **Limitations** | Not for patient handovers, process safety or other critical use; Emails waiting in memory are lost at a restart; webhook deliveries are stored and tried again for about a day |
| **Tests** | Standalone: [HttpTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/HttpTests.cs), [WorkflowTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/WorkflowTests.cs). Server: [HttpTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/HttpTests.cs), [ConcurrencyTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/ConcurrencyTests.cs). Isolated: [IsolatedModeTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/IsolatedModeTests.cs). Suite: [SingleSignOnTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/SingleSignOnTests.cs), [SuiteTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/SuiteTests.cs), [EquipmentProblemTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/EquipmentProblemTests.cs), [FollowUpTaskTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/FollowUpTaskTests.cs), [NotificationTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/NotificationTests.cs) |

| When | What happens |
| --- | --- |
| The internet is away | Nothing changes when the app and what it is connected to are in the same network. |
| The app's own server is away | Nobody can use the app: the pages are drawn by the server and need a live connection to it. |
| The dashboard is away | No bell and no administrators' messages; the link to the dashboard does not open. Everything else works. |
| The shared sign-in (Keycloak) is away | Nobody can start a new single sign-on session. Password sign-in still works unless AUTH_LOCAL_LOGIN=false. Existing sessions go on. |
| Another app is away | Equipment Checkout away: the problem is stored with the reason and can be sent again with one button. A task app away: the follow-up says why and can be sent again. Links stay. |
| Isolated mode is turned on | The app works with its own accounts and sends no email or webhooks. Equipment problems and tasks are off; the API with its own keys works. |
| A connection is turned off or lost | A browser that loses the server shows a reconnecting notice; what was not saved can be lost. |

### Cashflow Planner

[JSP-IT/cashflow-planner](https://github.com/JSP-IT/cashflow-planner), checked in version 0.6.0. Made with: React 19 in the browser; optional Node.js server (TypeScript, Fastify, SQLite through node:sqlite).

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Opened in the browser from any web server. Needs no other app and no account. |
| Server | ✅ Supported | Optional: with OIDC_ISSUER the app's server keeps one shared set of data and signs people in with OpenID Connect, in the suite or without it. |
| Local | ✅ Supported | The default: everything stays in the person's own browser, in its IndexedDB storage. |
| Offline | ✅ Supported | Local mode also starts without a network after the first visit, on an https address. Server mode needs the server. |
| Isolated | 🟡 Partially supported | Local mode is isolated as it is. The shared server mode needs an outside sign-in, so ISOLATED_MODE=true stops its start with advice to use local mode. |
| Headless | – Not supported | No command-line tool is needed. The plan is made by hand, and it already comes out as CSV, JSON and a printed report. |
| Suite | ✅ Supported | Server mode with the suite's Keycloak; the suite's compose file sets everything. |

|  |  |
| --- | --- |
| **Default mode** | Local: in the browser, without an account |
| **Runs on** | A modern browser on desktop or phone. Server: linux/amd64 and linux/arm64 image, or Node.js 24 or later. |
| **Installed alone** | Container ghcr.io/jsp-it/cashflow-planner (docker run or compose), or the release archive on any static web server. |
| **Internet** | Nothing. No fonts, scripts, analytics or update checks from other sites. |
| **Local network** | The browser must reach the web server that serves the page at the first visit and for new versions. Local mode sends no data. Server mode: the server must reach the sign-in provider and, when set, the suite's apps. |
| **Sign-in** | Local mode: none, there are no accounts. Server mode: single sign-on (OpenID Connect) only, with the client roles viewer, editor and admin; the app has no passwords. |
| **Where the data is** | Local mode: IndexedDB in each browser. Server mode: SQLite at DATABASE_PATH, /data/cashflow-planner.db in the /data volume; language, scenario in use and periods stay in the browser. |
| **Owns** | Planned and actual payments; Cash flow scenarios and forecasts |
| **Refers to** | expected payments of quotations (Quotation Calculator owns them); recurring payments of contracts (Contract Reminder owns them) |
| **Connections out** | Local mode: none; Single sign-on provider: OIDC_ISSUER; Dashboard, suite bar: SUITE_URL, SUITE_INTERNAL_URL; Other apps' expected payments: SUITE_CASHFLOW_URLS |
| **Synchronization** | None. Local mode: each browser has its own plan. Server mode: one shared plan; every record has a version, and a change based on an old version is refused as a whole. |
| **Backup and restore** | One JSON backup file from Settings, the same format in both modes. Restoring checks the whole file first and replaces everything. In server mode also a copy of the SQLite database in /data. |
| **Optional connections** | [Expected payments in the forecast](app-connections.md#expected-payments-in-the-forecast), [Running costs into the forecast](app-connections.md#running-costs-into-the-forecast), [Quotations into the forecast from a file](app-connections.md#quotations-into-the-forecast-from-a-file), [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar) |
| **Settings** | `OIDC_ISSUER (turns server mode on)`, `PUBLIC_URL`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET or OIDC_CLIENT_SECRET_FILE`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `DATABASE_PATH`, `TZ`, `SUITE_CASHFLOW_URLS` |
| **Limitations** | Local mode: one plan per browser and device; clearing the site's data deletes it.; One shared plan per server.; Server mode has no password sign-in and does not work offline.; No bank connection and no payments.; Other apps' payments are asked for at most 731 days.; The same money can be counted twice when a quotation is both imported from a file and shown from Quotation Calculator; leave one out. |
| **Tests** | Standalone: [app.test.tsx](https://github.com/JSP-IT/cashflow-planner/blob/main/test/app.test.tsx). Server: [data.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/data.test.ts), [sso.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/sso.test.ts). Local: [app.test.tsx](https://github.com/JSP-IT/cashflow-planner/blob/main/test/app.test.tsx), [app.spec.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/e2e/app.spec.ts), [sso.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/sso.test.ts), [local-mode.spec.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/e2e/local-mode.spec.ts), [policy.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/policy.test.ts). Offline: [app.spec.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/e2e/app.spec.ts). Isolated: [isolated.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/isolated.test.ts). Suite: [suite.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/suite.test.ts), [suite-bar.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/suite-bar.test.ts), [demo.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/demo.test.ts), [suite-export.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/suite-export.test.ts) |

| When | What happens |
| --- | --- |
| The internet is away | Nothing changes when the page's own web server and, in server mode, the sign-in provider are reachable. |
| The app's own server is away | Local mode: the page still opens and works after the first visit. Server mode: a change stays in the open page and is sent again every few seconds; a page opened then says that the server cannot be reached. |
| The dashboard is away | No bell and no administrators' messages; everything else works. |
| The shared sign-in (Keycloak) is away | Local mode: not used. Server mode: nobody new can sign in; signed-in people go on until the session ends, but other apps' payments are not refreshed when the access token has expired. |
| Another app is away | The payments it gave last stay in the forecast, marked last known with their time. |
| Isolated mode is turned on | Local mode works as before, because it connects nowhere. Server mode does not start, because it needs the shared sign-in. |
| A connection is turned off or lost | Local mode works fully, also after a reload. |

### Staff Manager

[JSP-IT/staff-manager](https://github.com/JSP-IT/staff-manager), checked in version 0.2.0. Made with: Node.js 24, TypeScript, Fastify, React 19, PostgreSQL 18.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. A tool would save no step. |
| Suite | ✅ Supported | Single sign-on, figures, the day, agenda, notifications, example data, export and import, and the suite bar. Business Suite 0.16.0 or later. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Any browser; the server on Linux with Docker (amd64, arm64) or Node.js 24 |
| **Installed alone** | Docker Compose with its own PostgreSQL, the image ghcr.io/jsp-it/staff-manager, or the release package with Node.js and your own PostgreSQL. |
| **Internet** | Nothing, when the provider of single sign-on is inside the organisation or not used. |
| **Local network** | The people's browsers reach the server; the server reaches its PostgreSQL. |
| **Sign-in** | Own accounts with passwords by default. OpenID Connect next to them or alone. In isolated mode passwords only. |
| **Where the data is** | PostgreSQL, the Compose volume data. |
| **Owns** | Employees and the staff directory; Teams and supervisors; Employments; Absences and leave balances |
| **Refers to** | none |
| **Connections out** | Single sign-on provider: OIDC_ISSUER; The dashboard, for the bell and messages: SUITE_URL, SUITE_INTERNAL_URL |
| **Synchronization** | None. Others read the absences when they need them, and nothing is copied back. |
| **Backup and restore** | pg_dump and pg_restore, described in the README. In the suite also the suite's export and import. |
| **Optional connections** | [Topics for a meeting](app-connections.md#topics-for-a-meeting), [Other apps' days on the calendar](app-connections.md#other-apps-days-on-the-calendar) |
| **Settings** | `ISOLATED_MODE`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_PROVIDER_NAME`, `PUBLIC_URL`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `DATABASE_URL` |
| **Limitations** | No pay, no legal calculation of leave, no health information; The type of an absence is never given to other apps; Employee Onboarding does not read or write its people; Sends no email |
| **Tests** | Standalone: [accounts.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/accounts.test.ts), [employees.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/employees.test.ts), [absences.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/absences.test.ts). Server: [system.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/system.test.ts). Isolated: [isolated.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/isolated.test.ts), [sso.test.tsx](https://github.com/JSP-IT/staff-manager/blob/main/client/test/sso.test.tsx). Suite: [suite.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/suite.test.ts), [suite-bar.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/suite-bar.test.ts), [sso.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/sso.test.ts), [transfer.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/transfer.test.ts) |

| When | What happens |
| --- | --- |
| The internet is away | No effect on the app itself. |
| The app's own server is away | The pages do not work until the server answers. |
| The dashboard is away | The bell and the messages are not shown; everything else works. |
| The shared sign-in (Keycloak) is away | New sign-ins through single sign-on say that the service does not answer. Passwords work, if they are on. Open sessions go on. |
| Another app is away | Uses no other app. |
| Isolated mode is turned on | The app works with its own accounts. The bell, the dashboard and the shared sign-in are off. |

### Timesheet

[JSP-IT/timesheet](https://github.com/JSP-IT/timesheet), checked in version 0.2.0. Made with: C#, ASP.NET Core and Blazor Server on .NET 10, SQLite or PostgreSQL.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own server with its own accounts. Needs no other app. |
| Server | ✅ Supported | The only way to run it: one server and its database, used with a browser by everyone. |
| Local | – Not supported | The data is shared and stays on the server, never in the browser. |
| Offline | – Not supported | By design: the records are shared, so the browser needs the app's server. The internet is not needed. |
| Isolated | ✅ Supported | ISOLATED_MODE=true stops every outbound connection; people sign in with the app's own accounts. |
| Headless | – Not supported | No command-line tool is needed. A tool would save no step: weeks already come out as CSV and PDF. |
| Suite | ✅ Supported | Shared sign-in, figures, the day, notifications, example data, export and import, and customers from Quotation Calculator. |

|  |  |
| --- | --- |
| **Default mode** | Server, with the app's own accounts |
| **Runs on** | Any browser; the server on Linux with Docker (amd64, arm64), or packages for Linux, Windows and macOS on Apple silicon |
| **Installed alone** | Docker Compose (SQLite by default, PostgreSQL with a second file), the image ghcr.io/jsp-it/timesheet, or a release package that includes the .NET runtime. |
| **Internet** | Nothing, when the provider of single sign-on is inside the organisation or not used. |
| **Local network** | The people's browsers reach the server; with PostgreSQL the server reaches the database. |
| **Sign-in** | Own accounts with passwords by default. OpenID Connect next to them or alone. In isolated mode passwords only. |
| **Where the data is** | SQLite in the Compose volume data (/data), or PostgreSQL. |
| **Owns** | Working time entries; Weekly approvals; Projects for working time; Customers of working time projects |
| **Refers to** | Customers of Quotation Calculator or Contract Reminder: name, business ID and link are copied once |
| **Connections out** | Single sign-on provider: OIDC_ISSUER; The dashboard, for the bell and messages: SUITE_URL, SUITE_INTERNAL_URL; Quotation Calculator or Contract Reminder, for searching customers: SUITE_DIRECTORY_URL |
| **Synchronization** | None. A customer is copied once, and later changes in either app stay there. |
| **Backup and restore** | Copy the volume data (SQLite) or pg_dump (PostgreSQL), described in the README. In the suite also the suite's export and import. |
| **Optional connections** | [Customer and partner details](app-connections.md#customer-and-partner-details) |
| **Settings** | `ISOLATED_MODE`, `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET`, `OIDC_CLIENT_SECRET_FILE`, `OIDC_PROVIDER_NAME`, `PUBLIC_URL`, `AUTH_LOCAL_LOGIN`, `SUITE_URL`, `SUITE_INTERNAL_URL`, `SUITE_DIRECTORY_URL` |
| **Limitations** | No pay, overtime or flexitime calculation; No link to Staff Manager: people, teams and absences are kept separately in both; No automatic deletion of old records; Sends no email |
| **Tests** | Standalone: [HttpTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/HttpTests.cs), [BrowserTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/BrowserTests.cs). Server: [HttpTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/HttpTests.cs). Isolated: [IsolatedModeTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/IsolatedModeTests.cs). Suite: [SuiteReadTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/SuiteReadTests.cs), [SuiteDataTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/SuiteDataTests.cs), [SuiteBarTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/SuiteBarTests.cs), [SingleSignOnTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/SingleSignOnTests.cs) |

| When | What happens |
| --- | --- |
| The internet is away | No effect on the app itself. |
| The app's own server is away | The pages do not work until the server answers; a running timer goes on by its start time. |
| The dashboard is away | The bell and the messages are not shown; everything else works. |
| The shared sign-in (Keycloak) is away | New sign-ins through single sign-on say that the service does not answer. Passwords work, if they are on. Open sessions go on. |
| Another app is away | The customer search says that the other app does not answer, and the customer can be typed. |
| Isolated mode is turned on | The app works with its own accounts. The customer search, the bell and the shared sign-in are off. |

### Expense Calculator

[JSP-IT/expense-calculator](https://github.com/JSP-IT/expense-calculator), checked in version 0.1.1. Made with: Kotlin, Compose Multiplatform for desktop, SQLite.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own. Needs no account and no other app. |
| Server | – Not supported | A desktop app for one person, without shared data. |
| Local | n/a Not applicable | Local mode is for browser apps. This app keeps its data on the device; see Offline. |
| Offline | ✅ Supported | Always offline: there is no network code. |
| Isolated | n/a Not applicable | There is no server and no connection to turn off. |
| Headless | – Not supported | No command-line tool is needed. Plans are made by hand and already come out as CSV and PDF. |
| Suite | 🟡 Partially supported | Installed from the dashboard's download page. No shared sign-in and no data connection. |

|  |  |
| --- | --- |
| **Default mode** | Offline, on the computer |
| **Runs on** | Windows 10 and 11 x64, macOS 13 or later on Apple Silicon, Linux x64 |
| **Installed alone** | A package from the GitHub release (zip, dmg, deb or tar.gz) with its own Java runtime. No server. |
| **Internet** | Nothing. Only downloading the package needs it. |
| **Local network** | None. |
| **Sign-in** | None. |
| **Where the data is** | One SQLite file, expense-calculator.db, in the user profile: %APPDATA%\JSP-IT\ExpenseCalculator, ~/Library/Application Support/ExpenseCalculator or ~/.local/share/expense-calculator. EXPENSE_CALCULATOR_DATA_DIR chooses another folder. |
| **Owns** | Cost and break-even scenarios |
| **Refers to** | none |
| **Connections out** | none |
| **Synchronization** | None. Two computers have separate data. |
| **Backup and restore** | Close the app and copy the database file; put it back to restore. Expenses of one scenario can also be exported and imported as CSV, without the scenario's own values. |
| **Optional connections** | [Running costs into the forecast](app-connections.md#running-costs-into-the-forecast) |
| **Settings** | `EXPENSE_CALCULATOR_DATA_DIR` |
| **Limitations** | One person at a time; no sharing; No automatic backup; The CSV has the expenses, not the scenario's revenue, VAT registration or target profit |
| **Tests** | Standalone: [UiTest.kt](https://github.com/JSP-IT/expense-calculator/blob/main/src/test/kotlin/fi/jspit/expensecalculator/UiTest.kt), [RepositoryTest.kt](https://github.com/JSP-IT/expense-calculator/blob/main/src/test/kotlin/fi/jspit/expensecalculator/RepositoryTest.kt). Offline: [UiTest.kt](https://github.com/JSP-IT/expense-calculator/blob/main/src/test/kotlin/fi/jspit/expensecalculator/UiTest.kt), [RepositoryTest.kt](https://github.com/JSP-IT/expense-calculator/blob/main/src/test/kotlin/fi/jspit/expensecalculator/RepositoryTest.kt) |

| When | What happens |
| --- | --- |
| The internet is away | No effect. |
| The dashboard is away | No effect: only the download page is there. |
| Another app is away | Cashflow Planner is not contacted. The CSV file waits until the person imports it. |

### CSV and Excel Toolbox

[JSP-IT/csv-excel-toolbox](https://github.com/JSP-IT/csv-excel-toolbox), checked in version 0.2.0. Made with: C#, .NET 10, Avalonia 12 (desktop).

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own. Needs no account and no other app. |
| Server | – Not supported | A desktop app for one person, without shared data. |
| Local | n/a Not applicable | Local mode is for browser apps. This app keeps its data on the device; see Offline. |
| Offline | ✅ Supported | Always offline: there is no network code. |
| Isolated | n/a Not applicable | There is no server and no connection to turn off. |
| Headless | ✅ Supported | A command-line tool runs a saved preset on files, for example on next month's files or from a scheduled task. |
| Suite | 🟡 Partially supported | Installed from the dashboard's download page. No shared sign-in and no data connection. |

|  |  |
| --- | --- |
| **Default mode** | Offline, on the computer |
| **Runs on** | Windows x64, macOS 14 or later (Intel and Apple Silicon), Linux x64 |
| **Installed alone** | A package from the GitHub release, extracted and started. The .NET runtime is included. No installer, no server. |
| **Internet** | Nothing. Only downloading the package needs it. |
| **Local network** | None. No HTTP code and no telemetry. |
| **Sign-in** | None. |
| **Where the data is** | The person's own CSV and Excel files where they are. Settings and presets as JSON in the user profile: %APPDATA%\CsvExcelToolbox on Windows, ~/Library/Application Support/CsvExcelToolbox on macOS, ~/.config/CsvExcelToolbox on Linux (or under $XDG_CONFIG_HOME). Large sorts use temporary files. |
| **Owns** | none |
| **Refers to** | none |
| **Connections out** | none |
| **Synchronization** | None. |
| **Backup and restore** | The app keeps no data of its own except presets and settings. A preset can be saved to a file and imported again; the folder can be copied. |
| **Optional connections** | none |
| **Limitations** | 100 files at a time in the app; 16 384 columns and 16 MB per CSV row; 1 048 576 rows per Excel sheet; 500 files per split export; Old .xls and password-protected workbooks are not read; Export settings (format, delimiter, split) are not part of a preset |
| **Tests** | Standalone: [WindowTests.cs](https://github.com/JSP-IT/csv-excel-toolbox/blob/main/tests/CsvExcelToolbox.App.Tests/WindowTests.cs). Offline: [WindowTests.cs](https://github.com/JSP-IT/csv-excel-toolbox/blob/main/tests/CsvExcelToolbox.App.Tests/WindowTests.cs). Headless: [CommandLineToolTests.cs](https://github.com/JSP-IT/csv-excel-toolbox/blob/main/tests/CsvExcelToolbox.App.Tests/CommandLineToolTests.cs) |

| When | What happens |
| --- | --- |
| The internet is away | No effect. |
| The dashboard is away | No effect: only the download page is there. |

### Stock Counter

[JSP-IT/stock-counter](https://github.com/JSP-IT/stock-counter), checked in version 0.2.1. Made with: Kotlin, Jetpack Compose, Room (SQLite).

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own. Needs no account and no other app. |
| Server | – Not supported | The phone app has no server of its own. It connects to Equipment Checkout for equipment counts. |
| Local | n/a Not applicable | Local mode is for browser apps. This app keeps its data on the device; see Offline. |
| Offline | ✅ Supported | Counting from CSV files never uses the network. An equipment count needs it only for downloading the list and sending the result. |
| Isolated | n/a Not applicable | There is no server. The connection to Equipment Checkout is off until the person sets it up. |
| Headless | – Not supported | No command-line tool is needed. Counting is done with the phone's camera. |
| Suite | ✅ Supported | Optional. Counts the items of Equipment Checkout 0.5.0 or later and sends the result back. Everything else in the app works without it. |

|  |  |
| --- | --- |
| **Default mode** | Offline, on the phone |
| **Runs on** | Android 8.0 or later |
| **Installed alone** | An APK from the GitHub release. Not in Google Play. |
| **Internet** | Nothing for counting from CSV files. An equipment count needs a network that reaches Equipment Checkout and the sign-in service, which may be inside the organisation. |
| **Local network** | HTTPS only, only to the addresses the person enters, only when they sign in, download or send. Redirects are not followed. |
| **Sign-in** | None for counting. For equipment counts: the suite account through the phone's browser (OpenID Connect with PKCE), or an Equipment Checkout API token. |
| **Where the data is** | The app's private Room (SQLite) database on the phone. The sign-in is encrypted with a key in the Android Keystore. |
| **Owns** | Stock counts made from a product list; An equipment count until it has been sent |
| **Refers to** | Equipment items (Equipment Checkout owns them) |
| **Connections out** | Equipment Checkout address (entered in the app): GET /api/v1/inventory/items, POST /api/v1/inventory/counts; Suite sign-in address, the issuer (entered in the app): discovery and token requests; the sign-in page opens in the browser |
| **Synchronization** | None. The equipment list is downloaded once, and the result is sent once, one way. |
| **Backup and restore** | No cloud backup and no backup file of the whole app. Each count can be exported as a CSV report, which is not a file that brings the count back. Moving straight to a new phone may bring the counts but never the sign-in. |
| **Optional connections** | [Counting equipment with a phone](app-connections.md#counting-equipment-with-a-phone) |
| **Settings** | `In the app: Settings, Set up equipment counting` |
| **Limitations** | One equipment count at a time; An equipment count is only sent to the address it was counted from: changing the address in between means a new count; The equipment list is as old as its download; Product counts are never sent anywhere: only equipment counts go to Equipment Checkout; A lost phone means lost counts unless they were exported or sent; Uninstalling deletes the data |
| **Tests** | Standalone: [CountingFlowTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/ui/CountingFlowTest.kt), [RepositoryTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/data/RepositoryTest.kt). Offline: [EquipmentFlowTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/ui/EquipmentFlowTest.kt), [EquipmentRepositoryTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/data/EquipmentRepositoryTest.kt). Suite: [SuiteClientTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/suite/SuiteClientTest.kt), [EquipmentFlowTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/ui/EquipmentFlowTest.kt) |

| When | What happens |
| --- | --- |
| The internet is away | Counting goes on. Signing in, downloading and sending say that the server could not be reached, and nothing is lost. |
| The dashboard is away | No effect. |
| The shared sign-in (Keycloak) is away | A new sign-in or an expired session has to wait; the count stays on the phone. An API token does not need Keycloak. |
| Another app is away | Without Equipment Checkout a new list cannot be downloaded. A finished count stays fixed on the phone, and Try sending again sends the same request. |
| A connection is turned off or lost | Turn off equipment counting forgets the addresses, the sign-in and the equipment count on the phone, also an unsent one. Product counts stay. |

### Mileage Tracker

[JSP-IT/mileage-tracker](https://github.com/JSP-IT/mileage-tracker), checked in version 0.1.1. Made with: Kotlin Multiplatform, Compose Multiplatform, SQLite.

| Mode | Support | In this app |
| --- | --- | --- |
| Standalone | ✅ Supported | Installed on its own. Needs no account and no other app. |
| Server | – Not supported | There is no server. An optional one is a possible later project and has not been decided. |
| Local | n/a Not applicable | Local mode is for browser apps. This app keeps its data on the device; see Offline. |
| Offline | ✅ Supported | Always offline: there is no network code, and the Android app asks for no network permission. |
| Isolated | n/a Not applicable | There is no server and no connection to turn off. |
| Headless | – Not supported | No command-line tool is needed. Journeys are entered by the driver; they come out as CSV. |
| Suite | 🟡 Partially supported | Installed from the dashboard's download page. No shared sign-in and no data connection. |

|  |  |
| --- | --- |
| **Default mode** | Offline, on the device |
| **Runs on** | Android 8.0 or later, Windows 10 and 11, macOS on Apple Silicon, Linux x64 |
| **Installed alone** | A package or an APK from the GitHub release. No server exists. |
| **Internet** | Nothing. Only downloading the package needs it. |
| **Local network** | None. |
| **Sign-in** | None. |
| **Where the data is** | One SQLite file, mileage.db. Android: the app's private storage. Linux: ~/.local/share/mileage-tracker. macOS: ~/Library/Application Support/JSP-MileageTracker. Windows: %LOCALAPPDATA%\JSP-MileageTracker. MILEAGE_TRACKER_DATA chooses another folder on a computer. |
| **Owns** | Vehicles and odometer readings; Journeys; Compensation rates |
| **Refers to** | none |
| **Connections out** | none |
| **Synchronization** | None. Each device has its own log, and logs cannot be merged. |
| **Backup and restore** | On a computer: close the app and copy mileage.db; put it back to restore. On Android: cloud backup is off, and there is no backup file. The CSV export is for a spreadsheet and cannot be imported. |
| **Optional connections** | none |
| **Settings** | `MILEAGE_TRACKER_DATA (computers only)` |
| **Limitations** | No import of any kind; If an Android phone is lost or broken, the journeys are lost; only the CSV files that were saved elsewhere remain; A phone and a computer have separate logs; No PDF reports, no location tracking, no iOS app; The official rates must be entered by hand |
| **Tests** | Standalone: [StoreTest.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/shared/src/jvmTest/kotlin/fi/jspit/mileagetracker/StoreTest.kt), [AppTest.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/desktopApp/src/test/kotlin/fi/jspit/mileagetracker/desktop/AppTest.kt), [PhoneTest.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/androidApp/src/androidTest/kotlin/fi/jspit/mileagetracker/android/PhoneTest.kt). Offline: [ci.yml](https://github.com/JSP-IT/mileage-tracker/blob/main/.github/workflows/ci.yml) |

| When | What happens |
| --- | --- |
| The internet is away | No effect. |
| The dashboard is away | No effect: only the download page is there. |
<!-- /appdocs:modes-by-app -->
