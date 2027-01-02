# Changelog

All notable changes to this project are documented in this file. The format is based on
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.23.1] - 2027-01-02

### Added

- [Moving a suite by copying its volumes](docs/moving.md): how to move a whole suite as it is to another computer, and how to bring a copy of the
  apps' volumes and databases into an installation that has its own addresses, Keycloak and people.

### Fixed

- The dashboard no longer signs a person out when two pages, or a page and the bar of an app, renew the sign-in at the same moment. Keycloak took
  the second one for a stolen token. A page that was left while it was loading could do the same.
- Cashflow Planner 0.8.1 and Meeting Minutes 0.13.1: links to the other apps work also when the addresses have a common beginning, such as
  `acme-contracts.example.com`. `docker compose pull` brings them.
- `scripts/journeys.sh` works also when the addresses of the apps have a common beginning, such as `acme-contracts.example.com`, and when the
  language of the suite is English.

## [0.23.0] - 2027-01-01

### Added

- Business Checklists makes tasks of the corrective actions of a security review. Security Audit Toolkit, which is not part of the suite, saves them to a file, and a person checks them before they are made. Each action becomes a task once, and nothing is sent back. Nothing is connected, so there is no setting. `scripts/journeys.sh` has the journey `corrections` for it.
- Larger corrections of a security review become a project instead: Project Management opens the same file, a person chooses and corrects the actions, and each becomes a task that links to its risk. Each action is a task once. `scripts/journeys.sh` has the journey `remediation` for it.
- Quotation Calculator opens a quotation draft and Meeting Minutes opens draft minutes that a person has approved and saved in AI Workflow Toolkit, which is not part of the suite. The quotation has no prices until a person gives them, and names in the minutes are connected to people only by a person's choice. `scripts/journeys.sh` has the journeys `proposal` and `transcript` for them.

### Changed

- Business Checklists 0.11, Meeting Minutes 0.13, Project Management 0.3 and Quotation Calculator 0.15.
- Keycloak 26.8.4-2.

## [0.22.0] - 2027-01-01

### Added

- The months, quarters or years of a contract that brings income become an invoice draft in Invoicing. A person chooses them on the contract's page in Contract Reminder, which shows what has been invoiced already, and checks and issues the draft in Invoicing. Each payment is invoiced once, and a deleted draft or a credited invoice frees it. The forecast of Cashflow Planner puts the invoice in the place of the right month. An existing installation gets the connection from `upgrade.sh`.
- The payments recorded in Invoicing can be taken to the actual payments of Cashflow Planner. A person chooses what each payment is: a new entry, the same money as an entry that came from a bank statement or by hand, or nothing. Each payment is in the plan at most once, and a payment that is removed in Invoicing is told.
- The week in Timesheet tells on which days the person is away, from the approved absences of Staff Manager, without the type or the reason. An absence does not become hours, and hours recorded on a day of absence are told. An existing installation gets the connection from `upgrade.sh`.
- A new employee of Staff Manager gets an onboarding plan in Employee Onboarding with one click: the name, the job title, the team, the supervisor and the first day are filled in, and a person checks them. Each employee has one plan, a plan made by hand can be connected, and the front page tells of new employees without a plan. An existing installation gets the connection from `upgrade.sh`.
- The journeys of Mileage Tracker that were made for a customer or a project become rows of an invoice in Invoicing. The driver saves them as a file, which has no private journeys and nothing of the driver's compensation, and a person chooses them in Invoicing and gives the price of a kilometre. Each journey is invoiced once, and a deleted draft or a credited invoice frees it. Nothing is connected, so there is no setting.
- `scripts/journeys.sh` has the journeys `billing`, `payments`, `away`, `arrival` and `travel` for these. `tables` takes the files of CSV and Excel Toolbox to the apps that read them in a browser: a price list, the plan of Cashflow Planner, and the equipment and borrowers of Equipment Checkout.

## [0.21.0] - 2027-01-01

### Added

- Timesheet shows which approved hours have been invoiced and which have not, so that none are forgotten. Invoicing tells it, and Timesheet's entries do not change.
- A project made from a quotation can be opened in Timesheet at the same time, when the person chooses it.
- Projects and invoice drafts tell when the customer's details have changed in Customer Management. The person decides whether to take them, and an issued invoice never changes.
- Two new connections between apps, from Timesheet to Invoicing and from Quotation Calculator to Timesheet, tell a person without a role in the other app so, instead of asking to sign in again. An existing installation gets this from `upgrade.sh`.

### Changed

- The [table of connections](docs/app-connections.md) tells for every connection which journeys try it in a running suite. An employee can also import the tasks of a stock count, to their own checklists.
- `scripts/journeys.sh` has 23 new journeys, so that they now cover most of the paths of every app and every connection in all roles, also refusals and doing the same thing twice. `--coverage` writes down what they opened and changed.

### Fixed

- Two quick presses of "Report" make one equipment problem of a handover, and a quotation number is never given twice, also when the newest quotation has been deleted.
- Business Calendar names only the apps that really do not answer.
- Single sign-on of Contract Reminder, Customer Management and Employee Onboarding lets in a large office behind one network address.

## [0.20.0] - 2027-01-01

### Added

- Three new apps join the suite. **Customer Management** (Asiakkuudenhallinta) is the common customer register, **Project Management** (Projektinhallinta) has the projects with their tasks, members and budgets, and **Invoicing** (Laskutus) makes the invoices as PDF and follows the payments. To an existing installation, add them with `env-update` and `upgrade.sh` as the [README](README.md#backup-restore-and-upgrades) tells.
- One customer in every app: quotations, contracts, projects, meetings, working time and invoices take the customer from Customer Management, and the customer's page shows what the other apps have about the customer.
- From a quotation to the money: an accepted quotation becomes a project and invoice drafts, the project shows the recorded hours and what has been invoiced, and approved hours become rows of an invoice, each hour once. The cash flow forecast also has the open invoices and counts the same sale once.
- Meetings and working time are linked to a project of Project Management, and tasks of a project can be sent to Business Checklists and Employee Onboarding.
- Files between the apps that work without a server: differences of a stock count become tasks in Business Checklists, unit costs of Expense Calculator become costs in a quotation, customers and projects can be picked for journeys in Mileage Tracker, and CSV and Excel Toolbox makes import files for six apps. They are listed in [how the apps work together](docs/app-connections.md).
- Business Calendar and Price List Builder also open without a network in local mode, after the first visit.

### Changed

- The group **Finance** gets the role of an editor in Customer Management and Invoicing. Someone in it who invoices everybody's hours also needs the administrator's role in Timesheet.
- The [integration contract](docs/integration.md#customers-projects-and-invoices) describes customers, projects and invoices, and how several apps can be searched for a customer at once. Everything is an addition: older versions of the apps keep working.
- The instructions for a [closed network](docs/operating-modes.md#closed-network) have been tried with a whole suite without the internet, and now tell step by step how to use certificates of your own.

## [0.19.0] - 2026-12-26

### Added

- The page **About the apps**, linked under the apps of the dashboard, tells what each app needs, where its data is, whether it works without a connection and which apps it can work with. The same facts are on the download page of the desktop and mobile apps.
- The example records of the apps open each other: for example the contract draft of the club room renovation opens its quotation. Add the example data again after updating.
- The README tells in which ways each app can be used, alone, on a server, offline, isolated or in a closed network, and what the apps do together. The details are in [operating modes](docs/operating-modes.md), [data ownership](docs/data-ownership.md) and [how the apps work together](docs/app-connections.md).

### Changed

- **Today** also shows what is overdue or waits for you, and what comes in the next seven days. Before, an overdue contract or task was only a number on the app's tile. With **Only my tasks** you leave out the matters of others.
- The link back to the dashboard is in the same place in every app: first in the header, also on a phone.
- The suite is called **Business Suite** on every page and in the link back to the dashboard, which has the whole name in every app and on every screen. Before, some apps and small screens said only *Suite*.
- When the language is Finnish, the apps have their Finnish names everywhere, for example **Sopimusmuistuttaja** for Contract Reminder. Before, the dashboard had only the English names and the apps a mix of both. No name has *JSP-* or *JSP-IT* in front of it any more: the suite is **Business Suite**, and its newest apps are **Staff Manager**, **Timesheet** and **Mileage Tracker**, in Finnish **Henkilöstö**, **Tuntikirjaus** and **Ajopäiväkirja**.
- Every new app and connection between apps is assessed before it joins the suite; the [checklist](docs/new-app-checklist.md) is also for AI coding agents.

### Fixed

- One language in the whole suite: every app opens in the language you chose on the dashboard, and changing the language in an app changes it in the dashboard and the other apps too. Before, each app went by the browser's language or its own earlier choice. The suite remembers your language, also in another browser.

### Security

- Signing out of the dashboard or of any app now signs the person out everywhere. Before, the other apps stayed open in the browser until their own sessions expired, which could take up to a week. An existing installation gets this from `upgrade.sh`.

## [0.18.0] - 2026-12-26

### Fixed

- Someone without a role in an app, such as Staff in Cashflow Planner, no longer sees *sign in again* and *not reachable* about that app in Business Calendar, Meeting Minutes and the other apps that use its data. An existing installation gets this from `upgrade.sh`.

### Security

- A sign-in or language link whose return address had a tab after the first slash could send the person to another site, because browsers leave the tab out. Return addresses with control characters now lead to the start page.

### Added

- Two groups that come on top of the basic one: **Finance** (contracts, quotations, price lists and cash flow) and **HR** (staff, onboarding and documents). `upgrade.sh` adds them to an existing installation.

### Changed

- The example data of every app is now about one company with the same people, rooms and customers, and some matters go through several apps, such as a renovation from the quotation to the contract and the meetings. It comes with the next versions of the apps; add the example data again after updating.
- In a new installation the group **Staff** no longer sees the company's contracts and cash flow plan. An existing installation keeps its roles; the README tells how to take these away.
- The page **Example data** tells how your supervisors get the example team of JSP-Timesheet and JSP-StaffManager to approve. It needs the next versions of the two apps.

## [0.17.0] - 2026-12-25

### Added

- Three app sets for more kinds of organisations: **Cleaning and property maintenance**, **Education and training** and **Associations and clubs**. The administrator chooses the set under **Customize**; nothing changes until then.

### Changed

- The app set **Events, media and rental** has JSP-StaffManager and JSP-Timesheet too. Everyone whose organisation uses that set, and who has a role in the apps, sees them on the dashboard after the update.
- The app fixes released today come with the images the suite already uses: Meeting Minutes 0.10.2, Business Calendar 0.7.4, Cashflow Planner 0.5.3, Contract Reminder 0.11.2, Document Expiry Tracker 0.8.3 and Quotation Calculator 0.11.1 show JSP-StaffManager and JSP-Timesheet by their names, and not by their ids.

## [0.16.0] - 2026-12-25

### Added

- The integration contract describes the apps' operating modes: local mode for the browser apps (a Content Security Policy with `connect-src 'self'` and a test that nothing leaves the browser), isolated mode for the apps with a server (`ISOLATED_MODE=true` turns off every outbound connection: single sign-on, the suite calls, email and webhooks, with a notice in the app), and when an app's calculation or conversion is worth a command-line tool. New apps follow them too.
- **JSP-StaffManager** (`staff.<domain>`, image `ghcr.io/jsp-it/staff-manager:0.1`): people, teams and employments, absences with approvals, and leave balances. Its numbers, Today items, agenda and notifications are on the dashboard and in the calendar subscription, without the types of absences or what people have written about them. The groups get the roles employee (Staff), supervisor (Managers) and admin (Administrators). It keeps its data in its own PostgreSQL database (`staff-db`).
- **JSP-Timesheet** (`timesheet.<domain>`, image `ghcr.io/jsp-it/timesheet:0.1`): working time by project, weekly approval and reports, with the same roles as JSP-StaffManager. A project's customer is found among the customers of Quotation Calculator.
- **JSP-MileageTracker** on the download page: a mileage log for Windows, macOS, Linux and Android that people install themselves. It works on its own and sends nothing to the suite.

### Changed

- The download page no longer asks about an earlier test-signed APK of an app that never had one.
- The README screenshots show the new apps.

### Upgrading

- The new apps need `STAFF_URL`, `STAFF_CLIENT_SECRET`, `STAFF_DB_PASSWORD`, `TIMESHEET_URL` and `TIMESHEET_CLIENT_SECRET` in `.env` (`suite-portal env-update`) and clients in Keycloak (`keycloak/upgrade.sh`), as [the README](README.md#backup-restore-and-upgrades) tells.

### Fixed

- The monograms of Business Calendar and Office Booking are easier to read in the dark theme (WCAG AA).
- The bell inside an app left out that app's own notifications, so its count was smaller than on the dashboard. Keycloak's access tokens now include the app itself in their audience. Existing installations get the setting by running `keycloak/upgrade.sh`, and people get it when they sign in to the app again.
- The README's email section now names the apps that send email: Business Checklists and Employee Onboarding send none, and Office Booking sends booking confirmations.

## [0.15.2] - 2026-12-14

### Fixed

- Adding or removing the example data now also clears the kept notifications and subscribed calendars, so the bell panel no longer shows the old data's notifications (for example in the other language) for up to `SUMMARY_CACHE_SECONDS` afterwards, and a calendar subscription gets the new example data at its next refresh.
- The README's dashboard and notification screenshots are retaken: the dashboard shows the whole Today section, and the English and Finnish notification screenshots each show only their own language.

### Changed

- The app fixes released today come with the images the suite already uses: Meeting Minutes 0.10.1 (the English sample data is English throughout), Handover Log 0.4.2 (the example handovers vary, so nobody has the same follow-up open twice, and the Finnish day shift is "Päivävuoro") and Cashflow Planner 0.5.1 (the Finnish example data shows the categories in Finnish on the dashboard).

## [0.15.1] - 2026-12-14

### Changed

- The images move to Meeting Minutes `:0.10` (Finnish sample data; the other suite apps named by their English product names in every language) and Quotation Calculator `:0.11` (Finnish sample data, phone layout fix). The app fixes released today come with the images the suite already uses: Business Calendar 0.7.3 and Price List Builder 0.7.1 (no console error on static hosts), Business Checklists 0.8.2 (singular counts), Document Expiry Tracker 0.8.2 and Equipment Checkout 0.5.2 (the same example data in English and Finnish; Equipment Checkout also lists the latest checkouts and returns by the time they happened).
- The README screenshots now also come in Finnish (`docs/screenshots/fi/`), taken with the new `scripts/screenshots.mjs`, and the English screenshots show 0.15.

## [0.15.0] - 2026-12-13

### Added

- **Expected payments in the cash flow forecast** (#36, #37): Cashflow Planner 0.5 shows the money that the sent and accepted quotations of Quotation Calculator 0.10 and the contracts of Contract Reminder 0.11 are expected to bring in or take out, as read-only lines linked back to the quotation or contract. A sent quotation counts once the person gives it a win probability, and a record can be left out. The integration contract has the new generic cashflow endpoint (`GET /api/suite/cashflow`), and `compose.yaml` gives Cashflow Planner the two apps' addresses (`SUITE_CASHFLOW_URLS`). Contract Reminder 0.11 gets a direction (cost or income), a VAT rate and a quarterly value period for contracts; a quotation made into a contract draft is counted once.
- **Documents that expire, from other apps** (#20): Contract Reminder adds the documents that a contract requires, such as an insurance certificate, and Employee Onboarding a newcomer's hygiene passport, work permit or driving licence to Document Expiry Tracker 0.8, and both show how the documents are doing, including renewals. The integration contract has the new document endpoints, and `compose.yaml` gives both apps Document Expiry Tracker's address (`SUITE_DOCUMENTS_URL`).
- **Agenda topics from other apps** (#22): in Meeting Minutes 0.9, an editor adds the other apps' upcoming deadlines, bookings and activities as agenda topics of a meeting. `compose.yaml` gives Meeting Minutes the apps' addresses (`SUITE_AGENDA_URLS`).
- **Inventory counts with Stock Counter** (#46): Stock Counter 0.2 (Android) signs in with the suite's single sign-on, counts Equipment Checkout's items by their QR labels and sends the result to Equipment Checkout 0.5, which marks the items that were not found as missing for follow-up. The realm gets the public client `stock-counter` (PKCE, Equipment Checkout's audience and roles), and the integration contract describes the counts.
- **Expense Calculator's costs in Cashflow Planner** (#47): the README tells how Cashflow Planner imports the running costs exported from Expense Calculator as a CSV file.
- **Download page for the desktop and mobile apps for the desktop and mobile apps** (#45): the tiles of Expense Calculator, CSV Excel Toolbox and Stock Counter open a page in the dashboard instead of GitHub. It suggests the package for the person's own system from the browser and lists the other systems below, each with a button to the latest release's file, short installation steps in Finnish and English (including the SmartScreen and Gatekeeper warnings while the packages are not code-signed, Android's permission to install unknown apps and Stock Counter's test-signed APKs), the version and release date, and links to the release notes and `SHA256SUMS`. At a computer, a QR code takes Stock Counter's APK straight to the phone; the dashboard draws it itself with the module `rsc.io/qr` (BSD-3-Clause).
- The dashboard reads the apps' latest releases from GitHub's public API at most once a day and keeps them in its database; without network access the page links to the releases pages. The new optional setting `SUITE_RELEASE_CHECK` (default `true`, passed by `compose.yaml`) turns the check off.

### Changed

- The images move to Meeting Minutes `:0.9`, Document Expiry Tracker `:0.8`, Contract Reminder `:0.11`, Employee Onboarding `:0.9`, Quotation Calculator `:0.10`, Equipment Checkout `:0.5` and Cashflow Planner `:0.5`.
- Equipment Checkout's dashboard figure shows the items marked missing in place of the items on loan.
- The README's "Choosing the apps" lists every integration setting that names another app.

### Upgrading from 0.14

- Download the new bundle, copy your `.env` into its folder, and run `docker compose pull` and `docker compose up -d`. No new settings in `.env` are needed.
- For Stock Counter's inventory counts, run `keycloak/upgrade.sh` once (see the README's upgrade section): it adds the client `stock-counter`. Everything else works without it.

## [0.14.0] - 2026-12-13

### Added

- **More "Send as a task"** (#19, #26): Contract Reminder 0.9 sends a contract's deadlines, Document Expiry Tracker 0.7 the renewal of an expiring document, Business Calendar 0.7 an occurrence of an activity and Handover Log 0.4 an open follow-up as a task to Business Checklists or to an onboarding in Employee Onboarding, and each shows the task's status. A done task finishes a review in Contract Reminder, the occurrence in Business Calendar and the follow-up in Handover Log once; in Document Expiry Tracker it asks for the new expiry date. `compose.yaml` gives the four apps the task apps' internal addresses (`SUITE_TASK_URLS`), and the integration contract lists every caller's idempotency key and what a done task does.

### Changed

- The images move to Contract Reminder `:0.9`, Document Expiry Tracker `:0.7`, Business Calendar `:0.7` and Handover Log `:0.4`.

### Fixed

- Office Booking 0.7.1 (pulled with the `:0.7` image): after changing the language, signing out ends the single sign-on session again.

### Upgrading from 0.13

- No new settings in `.env` and no Keycloak changes are needed: download the new bundle, copy your `.env` into its folder, and run `docker compose pull` and `docker compose up -d`. If an app asks you to sign in again the first time you send a task, it is only once.

## [0.13.0] - 2026-12-13

### Added

- **The bell and the administrators' messages in every app** (#39, #40): each app shows the bell with the person's number of unread notifications and the administrators' messages under its own top bar, and the dismissal works in every app. The apps' servers ask the dashboard with the person's own access token; the browser never gets it.
- **Notifications from the apps** (#39, #38): Business Checklists, Meeting Minutes, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log and Cashflow Planner send the person's own notifications to the bell: tasks and checklists given to them, deadlines and reminders, overdue loans, handovers to acknowledge, a cancelled booking and a forecast under the minimum balance. Business Calendar and Price List Builder have nothing addressed to one person and add none.
- `compose.yaml` gives every app the dashboard's internal address, `SUITE_INTERNAL_URL: http://portal:8080`, and the integration contract describes it and the apps' own suite bar endpoints.

### Changed

- The images move to Document Expiry Tracker `:0.6`, Business Checklists and Meeting Minutes `:0.8`, Office Booking `:0.7`, Contract Reminder and Employee Onboarding `:0.8`, Quotation Calculator `:0.9`, Business Calendar `:0.6`, Price List Builder `:0.7`, Equipment Checkout `:0.4`, Handover Log `:0.3` and Cashflow Planner `:0.3`.

### Upgrading from 0.12

- No new settings in `.env` and no Keycloak changes are needed: download the new bundle, copy your `.env` into its folder, and run `docker compose pull` and `docker compose up -d`. The bell appears in an app after the person's next sign-in to it.

## [0.12.0] - 2026-12-12

### Added

- **Equipment problems from handovers** (#27): on a handover's page, Handover Log 0.2 finds an item in Equipment Checkout 0.3 and reports it broken or missing, optionally taking it out of use, with links both ways. A report that cannot be sent stays with the handover with the reason and **Try again**. `compose.yaml` gives Handover Log Equipment Checkout's internal address (`SUITE_EQUIPMENT_URL`), and the integration contract describes the equipment endpoints.
- **Inspection, calibration and warranty dates** (#31): Equipment Checkout 0.3 keeps the next inspection, calibration and warranty end of each item and shows them in its own agenda and Today feed, so they are in Business Calendar and the calendar subscription. They are not copied to Document Expiry Tracker, so the same date never appears twice; the integration contract says so.

### Changed

- The images of Equipment Checkout move to `:0.3` and Handover Log to `:0.2`.

### Upgrading from 0.11

- No new settings in `.env` and no Keycloak changes are needed: download the new bundle, copy your `.env` into its folder, and run `docker compose pull` and `docker compose up -d`. People who are signed in to Handover Log during the upgrade sign in again once before their first equipment report.

## [0.11.0] - 2026-12-12

### Added

- **Notifications** (#39): a bell in the dashboard's top bar shows the number of the person's unread notifications, and the notification panel (`/notifications`) lists what the apps want the person to know, newest first, with mark as read, dismiss and mark all as read. Opening a notification marks it read and opens it in its app through single sign-on. Each person chooses the apps and the kinds of notifications they want (`/notifications/settings`). The dashboard asks the apps that offer the new optional endpoint `GET /api/suite/notifications?since=` with the person's own access token, like the Today feed; apps without it add nothing. The dashboard keeps only the read and dismissed marks and the settings. No email digest: the apps keep sending their own emails.
- **Messages from the administrators** (#40): suite administrators write a message to everyone (`/messages`): a notice or a warning, in Finnish and English, for a time window, with an optional link. It is shown as a banner under the top bar until the person dismisses it; a changed message is shown again, and an administrator can end or delete it.
- **For the apps' suite bars**: `GET /api/suite-bar` gives an app the person's number of unread notifications and the messages to show, with the person's own access token and CORS only for the suite's own app addresses, and `POST /api/suite-bar/messages/{id}/dismiss` dismisses a message there. The integration contract describes the notifications endpoint and what each app adds to its suite bar: a bell with the count, the banner and the link to the panel.
- Export and import keep the messages with who dismissed them, and each person's notification settings and read and dismissed marks.
- The CI sign-in check opens the bell's count and the notification panel, checks that the suite bar endpoint asks for a token, and writes, dismisses and deletes a message.

### Upgrading from 0.10

- No new settings in `.env` and no Keycloak changes are needed: download the new bundle, copy your `.env` into its folder, and run `docker compose pull` and `docker compose up -d`. The dashboard adds its new tables to its database at start.
- The bell counts notifications from the apps whose versions offer them; the apps add the endpoint and their own bell and banner in their next releases.

## [0.10.0] - 2026-12-12

### Added

- **Customers and partners from each other** (#21): Quotation Calculator 0.8 and Contract Reminder 0.7 fill in a new customer or partner from the other app's customers and partners (**Find in another app**), and the saved record links back to where its details came from. `compose.yaml` gives both the other app's internal address (`SUITE_DIRECTORY_URL`), and the integration contract describes the directory endpoint.
- **Price list price changes** (#23): on a draft quotation, Quotation Calculator 0.8 tells row by row when a price in Price List Builder 0.6 has changed since the row was added, with **Use the new price**, or when the item is gone. The integration contract describes the catalog lookup by `ids`.

### Changed

- The images of Quotation Calculator move to `:0.8`, Contract Reminder to `:0.7` and Price List Builder to `:0.6`.

### Upgrading from 0.9

- No new settings in `.env` and no Keycloak changes are needed: download the new bundle, copy your `.env` into its folder, and run `docker compose pull` and `docker compose up -d`. People who are signed in to Contract Reminder during the upgrade sign in again once before their first search in another app.

## [0.9.0] - 2026-12-12

### Added

- **Meeting rooms and desks from Office Booking** (#17, #18): Meeting Minutes 0.7 books a meeting room for a meeting and keeps the booking in step with it, and Employee Onboarding 0.7 books a desk or room for a newcomer's first days, both from Office Booking 0.6 with links both ways. `compose.yaml` gives both Office Booking's internal address (`SUITE_BOOKING_URL`), and the integration contract describes the booking endpoints.
- **The status of tasks sent from Meeting Minutes** (#15): Business Checklists 0.7 and Employee Onboarding 0.7 tell how a task is doing (`GET /api/suite/tasks?ids=`), and Meeting Minutes 0.7 shows it with the action item and marks the item done when the task is done. The integration contract describes the task status.

### Changed

- The images of Office Booking move to `:0.6`, and Business Checklists, Meeting Minutes and Employee Onboarding to `:0.7`.

### Upgrading from 0.8

- No new settings in `.env` and no Keycloak changes are needed: download the new bundle, copy your `.env` into its folder, and run `docker compose pull` and `docker compose up -d`. People who are signed in to Meeting Minutes or Employee Onboarding during the upgrade sign in again once before their first room or desk booking.

## [0.8.0] - 2026-12-12

### Added

- **Contract drafts of accepted quotations** (#16): Quotation Calculator 0.7 makes a contract draft of an accepted quotation in Contract Reminder 0.6, with the customer as the partner and links both ways. `compose.yaml` gives Quotation Calculator Contract Reminder's internal address (`SUITE_CONTRACT_URL`), and the integration contract describes the contract draft endpoint.

### Changed

- The images of Contract Reminder move to `:0.6` and Quotation Calculator to `:0.7`.

- **Cashflow Planner runs in server mode** (image `ghcr.io/jsp-it/cashflow-planner:0.2`): the organisation has one shared cash flow plan on the server instead of a plan in each person's browser. It is a server app like the others, with single sign-on and the roles `viewer`, `editor` and `admin` (Staff: viewer, Managers: editor, Administrators: admin). Its data is in the new volume `cashflow-data`.
- Its tile is shown to the people who have a role in it, with cash today, the lowest balance ahead and the payments and income of the next 7 days. Today and the calendar subscription get the day's payments, income and balance warnings, and Business Calendar shows them as a layer.
- Cashflow Planner takes part in the example data (an example company that the example data page adds and removes) and in the export and import (`cashflow-planner-suite-export`, version 1). The dashboard names its records as planned payments, actual payments and scenarios.
- The CI sign-in check signs in to Cashflow Planner like the other apps, from the dashboard's link and by opening the app directly.

### Removed

- The browser app kind of module, the browser app tile ("the data stays in this browser") and the section on browser apps in the integration contract: no app in the suite is one any more. The contract's roles table lists `cashflow-planner`.

### Upgrading from 0.7

- Cashflow Planner needs a client secret in `.env` (`CASHFLOW_CLIENT_SECRET`) and a client in Keycloak. In the new bundle's folder, with your `.env`: `docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.8 env-update < .env >> .env`, then `docker compose pull && docker compose up -d`, then `docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh`. The script adds the client `cashflow-planner` with its roles and gives the Administrators, Managers and Staff groups their roles; it leaves everything else as it is.
- People see Cashflow Planner after their next sign-in to the dashboard. People with directly assigned client roles, outside the groups, need a role in `cashflow-planner` assigned too.
- **Before you upgrade**, ask everyone who keeps a plan in Cashflow Planner to save a backup in the app (**Settings → Export backup (JSON)**). Until 0.7 the plans were in each person's browser; after the upgrade the app shows the shared plan from the server, which starts empty, and the plans in the browsers are no longer shown. To keep a plan, an administrator restores its backup in the suite's Cashflow Planner after the upgrade.

### Known issues

- Business Calendar 0.5 does not know Cashflow Planner's name yet, so its layer names Cashflow Planner's items by the app's id (`cashflow-planner`), as it does for Equipment Checkout and Handover Log. The dashboard, Today and the calendar subscription are not affected.

## [0.7.0] - 2026-12-12

### Added

- **Industry app sets.** One choice turns on the apps that fit the organisation's field: Office and professional services; Construction, installation and trades; Retail and shops; Restaurants, cafés and accommodation; Care, health and wellbeing; Maintenance, manufacturing and logistics; Events, media and rental; or All apps. The set decides which apps' tiles, Today items and calendar subscription events are on by default for everyone. It is a default, not a lock: in the layout editor each person can still show an app outside the set or hide one inside it, and these choices are kept when the set changes. Apps outside the set keep running with their data and integrations, direct links to them work, and example data covers them as before.
- A first-run step, **What does your business do?**, which the first suite administrator who opens the dashboard sees once while no set has been chosen. **Skip** keeps all apps.
- An **App set** selector at the top of the layout editor (Customize): administrators change the set there, and everyone sees which set is in use. The dashboard notes how many other apps are available.
- `POST` and `PUT /settings/app-set` for administrators, with the session's CSRF token, store the organisation setting `app_set`. A person's layout gets `shown`, the apps outside the set that they turned on.
- The export carries the app set (`portal.appSet`), and the import restores it. Packages from earlier versions have none and leave the set as it is.
- The sets live in one table in `internal/modules` with Finnish and English names and descriptions and tests. CONTRIBUTING.md says that adding an app to the suite rebuilds the sets in the same change; a test fails while a new app is in no industry set.
- The CI sign-in check skips the first-run step and checks that an app set leaves the apps outside it off the dashboard and that the earlier set brings them back.
- The README and the integration contract describe the sets, with screenshots of the first-run step and the selector in the light and dark themes.

### Upgrading from 0.6

- No new settings and no Keycloak changes are needed. Existing installations have no app set, which means all apps: nothing changes on anyone's dashboard after the upgrade. The first suite administrator who opens the dashboard is asked once what the business does; **Skip** keeps everything as it was.

## [0.6.1] - 2026-12-12

### Changed

- Equipment Checkout runs as 0.2 (`ghcr.io/jsp-it/equipment-checkout:0.2`), which follows the JSP-IT interoperability standard 1.0.0. Its webhooks accept only https addresses, check each delivery's address when they connect, and keep their signing secrets encrypted in `webhook-secrets.key` in the app's data volume. The suite uses none of its webhooks, so nothing changes in the suite itself. Handover Log 0.1.2 and Cashflow Planner 0.1.1 come in through their `0.1` images.

## [0.6.0] - 2026-12-11

### Security

- The dashboard is built with Go 1.27.5, which fixes six vulnerabilities in the Go standard library that reach the
  dashboard's code, among them excessive memory use when parsing uploads and forms (GO-2026-7037, GO-2026-7038,
  GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052). The CI and release builds now always use the newest Go
  patch release.

### Added

- **Equipment Checkout** (`equipment.<domain>`, image `ghcr.io/jsp-it/equipment-checkout:0.1`): lending of shared equipment with checkouts, returns, due dates and reminders. A server app with single sign-on and the roles `user` and `admin` (Staff and Managers: user, Administrators: admin). On the dashboard it shows overdue loans, loans due today, items on loan and items available; Today and the calendar subscription get the loans due and the day's checkouts and returns, and Business Calendar shows the due dates as a layer. It takes part in the example data and in the export and import.
- **Handover Log** (`handovers.<domain>`, image `ghcr.io/jsp-it/handover-log:0.1`): written shift handovers with acknowledgements, amendments and follow-ups. A server app with single sign-on and the roles `employee`, `supervisor` and `admin` (Staff: employee, Managers: supervisor, Administrators: admin). On the dashboard it shows the handovers to acknowledge, the person's open and overdue follow-ups and drafts; Today, the calendar subscription and Business Calendar get the follow-ups due and the handovers to acknowledge. It takes part in the example data and in the export and import.
- **Cashflow Planner** (`cashflow.<domain>`, image `ghcr.io/jsp-it/cashflow-planner:0.1`): a cash flow forecast with income, payments and scenarios. It is a browser app: each person's plans stay in their own browser, with no sign-in and nothing on the server, so it has no Keycloak client, numbers, Today items, example data or export. The dashboard shows it to everyone as a tile that opens the app and says that the data stays in the browser. The container runs read-only.
- A new kind of module for such browser apps in `internal/modules`, and a section on browser apps in the integration contract. The contract's roles table also lists Business Calendar and Price List Builder, which were missing from it.
- `keycloak/upgrade.sh` adds the clients of Equipment Checkout and Handover Log with their own roles and the roles of the default groups; it now takes each app's roles instead of assuming viewer, editor and admin.
- The CI sign-in check signs in to the two new server apps and opens Cashflow Planner from the dashboard (`scripts/e2e_signin.py --web-app`).

### Changed

- The suite has twelve apps: the README and the welcome page name the new ones, and the dashboard's `<APP>_URL` takes `EQUIPMENT`, `HANDOVERS` and `CASHFLOW`.
- In the light theme, the tile colours of Business Checklists, Employee Onboarding, Quotation Calculator, Price List Builder and CSV Excel Toolbox are darker, so that the white monograms meet WCAG AA (at least 4.5:1). The dark theme is unchanged.

### Upgrading from 0.5

- The new apps need new settings in `.env` (`EQUIPMENT_URL`, `EQUIPMENT_CLIENT_SECRET`, `HANDOVERS_URL`, `HANDOVERS_CLIENT_SECRET`, `CASHFLOW_URL`) and clients in Keycloak, whose realm was imported only on the first start. In the new bundle's folder, with your `.env`: `docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.6 env-update < .env >> .env`, then `docker compose pull && docker compose up -d`, then `docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh`. The script leaves existing clients as they are. With a domain of your own, the DNS wildcard record already covers the new host names; with `--https`, Caddy gets their certificates when it starts.
- People see the new server apps after their next sign-in to the dashboard. People who were added to groups by hand get the new apps' roles through their groups; people with directly assigned client roles need the new apps' roles assigned too.
- The images of the existing apps stay as they were.

### Known issues

- Business Calendar 0.5 does not know the names of the new apps yet, so its layer of the other apps' deadlines names their items by the apps' ids (`equipment-checkout`, `handover-log`). The dashboard, Today and the calendar subscription are not affected.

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

[Unreleased]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.23.1...HEAD
[0.23.1]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.23.0...v0.23.1
[0.23.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.22.0...v0.23.0
[0.22.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.21.0...v0.22.0
[0.21.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.20.0...v0.21.0
[0.20.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.19.0...v0.20.0
[0.19.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.18.0...v0.19.0
[0.18.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.17.0...v0.18.0
[0.17.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.16.0...v0.17.0
[0.16.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.15.2...v0.16.0
[0.15.2]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.15.1...v0.15.2
[0.15.1]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.15.0...v0.15.1
[0.15.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.14.0...v0.15.0
[0.14.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.13.0...v0.14.0
[0.13.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.12.0...v0.13.0
[0.12.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.11.0...v0.12.0
[0.11.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.10.0...v0.11.0
[0.10.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.9.0...v0.10.0
[0.9.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.8.0...v0.9.0
[0.8.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.7.0...v0.8.0
[0.7.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.5.0...v0.6.0
[0.5.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/JSP-IT/jsp-business-suite/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/JSP-IT/jsp-business-suite/releases/tag/v0.1.0
