# Business Suite

[![CI](https://github.com/JSP-IT/jsp-business-suite/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/JSP-IT/jsp-business-suite/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/JSP-IT/jsp-business-suite)](https://github.com/JSP-IT/jsp-business-suite/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
![Go 1.27](https://img.shields.io/badge/Go-1.27-00add8)
![Keycloak](https://img.shields.io/badge/Keycloak-26-4d4d4d)
![Docker Compose](https://img.shields.io/badge/Docker-Compose-2496ed)

**Business Suite** brings seventeen JSP-IT business apps together into **one self-hosted suite** for a small or
medium-sized organization: one sign-in for every app, one dashboard that shows what needs attention in each of them,
and one Docker Compose setup that runs them all on your own server, behind a reverse proxy with automatic HTTPS.
Four desktop and mobile apps are installed from the dashboard. Finnish and English, light and dark theme.

- **Sign in once.** Keycloak signs people in to every app. Groups such as Administrators, Managers, Staff, Finance and HR give
  each person the right role in each app, and nobody needs a password per app.
- **See your day.** The dashboard shows each app's key numbers and a **Today** list of the person's deadlines,
  meetings, bookings and tasks from every app, always with the person's own permissions. The same items come to
  Outlook, Google Calendar or Apple Calendar with a personal calendar subscription.
- **Apps that work together.** Quotations take their prices from the price lists, meeting action items become
  tasks, an accepted quotation becomes a project and an invoice, approved hours are invoiced once, and more.
- **Notifications and messages.** One bell gathers what every app wants each person to know, and administrators
  write messages to everyone, such as a service break.
- **The apps for your field.** The administrator tells what the business does, for example retail or construction,
  and everyone's dashboard shows the apps that fit it.
- **Try it at once.** One button fills every app with realistic example data, and another removes it.
- **Your server, your data, no lock-in.** Each app keeps its own database on your own server. Everything moves to
  another installation in one encrypted file in open formats. The suite and its apps are open source under the MIT
  licence, and every app is also a standalone product: start with one app and add the suite later, or the other way
  round.

> **Status: v0.23.0.** See the [changelog](CHANGELOG.md).

![The dashboard: Today gathers deadlines, meetings, bookings and tasks from every app](docs/screenshots/dashboard.png)

## Contents

- [What is in the suite](#what-is-in-the-suite)
- **[Operating Modes and Deployment Options](#operating-modes-and-deployment-options)**: alone, on a server, offline, isolated or in a closed network
- **[Application Integrations](#application-integrations)**: what the apps do together
- [Quick start on your own computer](#quick-start-on-your-own-computer)
- [Using the suite](#using-the-suite)
  - [The dashboard](#the-dashboard) ·
    [The apps for your field](#the-apps-for-your-field) ·
    [Notifications and messages](#notifications-and-messages) ·
    [Calendar subscription](#calendar-subscription) ·
    [Desktop and mobile apps](#desktop-and-mobile-apps)
- [Running it for your organization](#running-it-for-your-organization)
- [People, groups and roles](#people-groups-and-roles)
- [Leaving apps out of the installation](#leaving-apps-out-of-the-installation)
- [Backup, restore and upgrades](#backup-restore-and-upgrades)
- [No lock-in: moving to another server](#no-lock-in-moving-to-another-server)
- [How it works](#how-it-works)
- [Dashboard configuration](#dashboard-configuration)
- [Security](#security)
- [Adding an app to the suite](#adding-an-app-to-the-suite) · [Development](#development) · [License](#license)

## What is in the suite

| App | Address | What it does |
| --- | --- | --- |
| **Dashboard** | `https://<domain>` | The apps you have access to, with their numbers: overdue tasks, contract deadlines, expiring documents and more. |
| [Business&nbsp;Checklists](https://github.com/JSP-IT/business-checklists) | <code>checklists.&#8288;&lt;domain&gt;</code> | Recurring routines with schedules, assignments and completion history. |
| [Meeting&nbsp;Minutes](https://github.com/JSP-IT/meeting-minutes) | <code>meetings.&#8288;&lt;domain&gt;</code> | Meeting minutes, decisions and action items. |
| [Office&nbsp;Booking](https://github.com/JSP-IT/office-booking) | <code>booking.&#8288;&lt;domain&gt;</code> | Meeting rooms, desks and shared resources. |
| [Contract&nbsp;Reminder](https://github.com/JSP-IT/contract-reminder) | <code>contracts.&#8288;&lt;domain&gt;</code> | Contract deadlines, notice periods and renewals. |
| [Document&nbsp;Expiry&nbsp;Tracker](https://github.com/JSP-IT/document-expiry-tracker) | <code>documents.&#8288;&lt;domain&gt;</code> | Certificates, permits, inspections and insurance that expire. |
| [Employee&nbsp;Onboarding](https://github.com/JSP-IT/employee-onboarding) | <code>onboarding.&#8288;&lt;domain&gt;</code> | Onboarding plans, tasks and confirmations for new employees. |
| [Quotation&nbsp;Calculator](https://github.com/JSP-IT/quotation-calculator) | <code>quotes.&#8288;&lt;domain&gt;</code> | Quotations with margins, discounts and VAT. |
| [Business&nbsp;Calendar](https://github.com/JSP-IT/business-calendar) | <code>calendar.&#8288;&lt;domain&gt;</code> | The business year on a planning wheel, with deadlines and who is responsible. |
| [Price&nbsp;List&nbsp;Builder](https://github.com/JSP-IT/price-list-builder) | <code>pricelists.&#8288;&lt;domain&gt;</code> | Branded product and service price lists as PDF. |
| [Equipment&nbsp;Checkout](https://github.com/JSP-IT/equipment-checkout) | <code>equipment.&#8288;&lt;domain&gt;</code> | Lending of shared equipment: checkouts, returns, due dates, reminders and inventory counts. |
| [Handover&nbsp;Log](https://github.com/JSP-IT/handover-log) | <code>handovers.&#8288;&lt;domain&gt;</code> | Written shift handovers with acknowledgements, amendments and follow-ups. |
| [Cashflow&nbsp;Planner](https://github.com/JSP-IT/cashflow-planner) | <code>cashflow.&#8288;&lt;domain&gt;</code> | The organisation's cash flow forecast with planned and actual payments and scenarios. |
| [Staff Manager](https://github.com/JSP-IT/staff-manager) | <code>staff.&#8288;&lt;domain&gt;</code> | People, teams and employments, absences with approvals, and leave balances. |
| [Timesheet](https://github.com/JSP-IT/timesheet) | <code>timesheet.&#8288;&lt;domain&gt;</code> | Working time by project, with weekly approval and reports. |
| [Customer Management](https://github.com/JSP-IT/customer-management) | <code>customers.&#8288;&lt;domain&gt;</code> | The common customer register: contacts, notes, duplicates, and what the other apps have about each customer. |
| [Project Management](https://github.com/JSP-IT/project-management) | <code>projects.&#8288;&lt;domain&gt;</code> | Projects with tasks, milestones and members, and planned hours and budget next to the actual ones. |
| [Invoicing](https://github.com/JSP-IT/invoicing) | <code>invoices.&#8288;&lt;domain&gt;</code> | Invoices and credit notes as PDF, payments, and reports for accounting. |
| Sign&#8209;in&nbsp;(Keycloak) | <code>auth.&#8288;&lt;domain&gt;</code> | Single sign-on, users, groups and passwords. |

People install these themselves from the dashboard's [download page](#desktop-and-mobile-apps):

| App | Runs on | What it does |
| --- | --- | --- |
| [Expense&nbsp;Calculator](https://github.com/JSP-IT/expense-calculator) | Windows, macOS, Linux | Operating costs, break-even and target profit, and alternative plans compared. |
| [CSV&nbsp;Excel&nbsp;Toolbox](https://github.com/JSP-IT/csv-excel-toolbox) | Windows, macOS, Linux | Cleaning, merging, converting and splitting CSV files and Excel workbooks on your own computer. |
| [Stock&nbsp;Counter](https://github.com/JSP-IT/stock-counter) | Android | Counts stock from a product list, and Equipment Checkout's items by their QR labels. |
| [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | Windows, macOS, Linux, Android | A mileage log: journeys, odometer readings and compensation by your own rates. |

Every app is also a standalone open-source product that works [without the suite](#operating-modes-and-deployment-options). The suite runs
their published container images unchanged.

## Operating Modes and Deployment Options

**You do not have to take everything, or put it on the internet.** Every app does its main work alone, without the dashboard, the
shared sign-in and the other apps. These are the ways to use them, and an app has those that suit its work:

| Way of use | What it means | Where the data is |
| --- | --- | --- |
| **Standalone** | One app by itself, with its own accounts if it needs any. Every app. | As in the app's other mode |
| **Server** | Everyone uses the same data with a browser. Needs a server, which can be in your own network. | In the app's database on the server |
| **Local** | A browser app without an account. What you enter is sent nowhere. | In that browser. Take backups. |
| **Offline** | A desktop or phone app that starts and works without a network. | On the computer or the phone |
| **Isolated** | A server app that opens no connections out: no email, no shared sign-in, no other apps. `ISOLATED_MODE=true`. | On its own server |
| **Headless** | A command-line tool that does the app's work on files, for example every night. | In your files |
| **Suite** | A place on the dashboard: from a download link to the shared sign-in, figures and connections between the apps. | In each app; nothing is moved to the suite |

An app can have several: Cashflow Planner is used alone in the browser, or on a server as a part of the suite. Isolated and suite
exclude each other. A **closed network** is a way to install the whole suite inside your own network without the internet.

### Which app supports what

What the released versions do. [Why, and the details of each app](docs/operating-modes.md#the-apps).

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
| [Business Calendar](https://github.com/JSP-IT/business-calendar) | ✅ | ✅ | ✅ | ✅ | 🟡 | – | ✅ |
| [Price List Builder](https://github.com/JSP-IT/price-list-builder) | ✅ | ✅ | ✅ | ✅ | 🟡 | ✅ | ✅ |
| [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Handover Log](https://github.com/JSP-IT/handover-log) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Cashflow Planner](https://github.com/JSP-IT/cashflow-planner) | ✅ | ✅ | ✅ | ✅ | 🟡 | – | ✅ |
| [Staff Manager](https://github.com/JSP-IT/staff-manager) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Timesheet](https://github.com/JSP-IT/timesheet) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Customer Management](https://github.com/JSP-IT/customer-management) | ✅ | ✅ | – | – | ✅ | – | ✅ |
| [Project Management](https://github.com/JSP-IT/project-management) | ✅ | ✅ | n/a | – | ✅ | – | ✅ |
| [Invoicing](https://github.com/JSP-IT/invoicing) | ✅ | ✅ | n/a | – | ✅ | – | ✅ |
| [Expense Calculator](https://github.com/JSP-IT/expense-calculator) | ✅ | – | n/a | ✅ | n/a | – | 🟡 |
| [CSV and Excel Toolbox](https://github.com/JSP-IT/csv-excel-toolbox) | ✅ | – | n/a | ✅ | n/a | ✅ | 🟡 |
| [Stock Counter](https://github.com/JSP-IT/stock-counter) | ✅ | – | n/a | ✅ | n/a | – | ✅ |
| [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | ✅ | – | n/a | ✅ | n/a | – | 🟡 |

✅ supported · 🟡 partially supported · – not supported · n/a not applicable
<!-- /appdocs:matrix -->

### Which one to choose

| You want | Choose | Example |
| --- | --- | --- |
| One app for a team, nothing else | **Standalone server app** | Staff Manager on the company's own server. The employee data is in its own PostgreSQL there. |
| To plan by yourself, now, without installing | **Local browser app** | Price List Builder in the browser: the price lists are in the browser, and the PDF on your computer. |
| To work on your own computer | **Offline desktop app** | CSV and Excel Toolbox cleans the files where they are. |
| To work where there is no connection | **Offline phone app** | Mileage Tracker keeps the journeys on the phone. Each device has its own log, and there is no common one. |
| Sensitive data kept apart from everything | **Isolated server app** | Contract Reminder with `ISOLATED_MODE=true`: the contracts and the accounts are on its server, and the reminders show in the app but are not emailed. |
| One sign-in and apps that help each other | **The suite** | `docker compose up -d` on your server. Each app has its own data volume there. |
| The same without the internet | **The suite in a closed network** | A factory's own network with its own names, certificates and Keycloak. [What it needs](docs/operating-modes.md#closed-network) |
| The same work on new files every month | **Headless** | A scheduled task runs a saved CSV and Excel Toolbox preset on the month's files and writes the result next to them. |

The network, the sign-in, the backup and what happens when a connection
breaks are in [Operating modes and deployment options](docs/operating-modes.md), and who owns which records in
[Data ownership](docs/data-ownership.md).

## Application Integrations

The apps are good alone and better together: what is typed once is used where it is needed, and each app shows how the matter goes on in
the others. **Every connection is optional**, and an app without the others does all of its own work. The suite's `compose.yaml` turns the
connections on.

<!-- appdocs:benefits -->
| Application | Works with | Business benefit | Status |
| --- | --- | --- | --- |
| Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management | Business Checklists, Employee Onboarding | What is agreed or falling due becomes a task where the work is done, and the app it came from shows when it is done. | ✅ Supported |
| Meeting Minutes | most of the other apps | Coming deadlines, bookings and other matters of the other apps are picked as topics of a meeting's agenda. | ✅ Supported |
| Business Calendar | most of the other apps | Every app's deadlines, and who is away, are seen on one business year. | ✅ Supported |
| Meeting Minutes | Office Booking | A free meeting room is booked while planning the meeting, and the booking follows when the meeting moves. | ✅ Supported |
| Employee Onboarding | Office Booking | A newcomer's desk or the room of the first meeting is booked from the onboarding plan. | ✅ Supported |
| Quotation Calculator, Invoicing | Price List Builder | Quotations and invoices take products and prices from the price lists, and a quotation tells when a price has changed since. | ✅ Supported |
| Quotation Calculator | Contract Reminder | An accepted quotation becomes a contract draft without typing it again. | ✅ Supported |
| Quotation Calculator | Project Management | An accepted quotation becomes a planned project with its customer, budget and tasks. | ✅ Supported |
| Quotation Calculator | Timesheet | The project made from a quotation is opened for recording hours at the same time. | ✅ Supported |
| Quotation Calculator | Invoicing | The rows of an accepted quotation become an invoice draft, all at once or in parts, and the same row is not invoiced twice by mistake. | ✅ Supported |
| Contract Reminder | Invoicing | The months of a maintenance or rental contract become an invoice draft without typing, and no month is invoiced twice. | ✅ Supported |
| Customer Management, Quotation Calculator, Contract Reminder, Timesheet, Meeting Minutes, Project Management, Invoicing | Customer Management, Quotation Calculator, Contract Reminder | A customer is written once in the common customer register, and the other apps fill it in from there instead of typing it again. | ✅ Supported |
| Customer Management | most of the other apps | The customer's page shows what is going on with the customer in the other apps. | ✅ Supported |
| Project Management | Staff Manager | The members of a project are chosen from the staff directory. | ✅ Supported |
| Timesheet, Meeting Minutes, Invoicing | Project Management | Hours, meetings and invoices are linked to the same project. | ✅ Supported |
| Project Management | Timesheet | The project shows the actual hours next to the planned ones. | ✅ Supported |
| Invoicing | Timesheet | Approved hours become rows of an invoice, and the same hour is not invoiced twice. | ✅ Supported |
| Timesheet | Invoicing | Timesheet shows which approved hours have not been invoiced yet, so that none are forgotten. | ✅ Supported |
| Timesheet | Staff Manager | A day without hours explains itself, and hours recorded on a day of absence are noticed before the week is approved. | ✅ Supported |
| Employee Onboarding | Staff Manager | A new employee gets an onboarding plan without typing the details twice, and nobody starts without one unnoticed. | ✅ Supported |
| Contract Reminder | Invoicing | The contract shows which months are still to be invoiced, so that none are forgotten. | ✅ Supported |
| Project Management | Invoicing | The project shows how much has been invoiced and what is still unpaid. | ✅ Supported |
| Contract Reminder, Employee Onboarding | Document Expiry Tracker | A contract's insurance certificate or a newcomer's safety card is followed in one place, and the app it belongs to shows how it is. | ✅ Supported |
| Handover Log | Equipment Checkout | Broken equipment noted at the end of a shift goes straight to those who look after the equipment. | ✅ Supported |
| Cashflow Planner | Quotation Calculator, Contract Reminder, Invoicing | The cash flow forecast shows what quotations, contracts and invoices are expected to bring in or cost, without typing them, and the same sale is counted once. | ✅ Supported |
| Cashflow Planner | Invoicing | The money that has come in is in the plan without typing it again, and the forecast does not fall when an invoice has been paid. | ✅ Supported |
| Stock Counter | Equipment Checkout | Equipment is counted by its QR labels with a phone, also in a cellar without a network, and the result updates the register. | ✅ Supported |
| Cashflow Planner | Expense Calculator (file) | The running costs worked out in Expense Calculator are brought into the cash flow plan from a file. | ✅ Supported |
| Cashflow Planner | Quotation Calculator (file) | Without the shared sign-in, the income from quotations is brought into the cash flow plan from a file. | ✅ Supported |
| Stock Counter | Business Checklists (file) | What does not match in a stock count becomes a task for the person who finds out why. | ✅ Supported |
| Expense Calculator | Quotation Calculator (file) | What an hour or a unit costs, worked out in Expense Calculator, becomes the cost of the rows of a quotation. | ✅ Supported |
| Customer Management, Project Management, Timesheet | Mileage Tracker (file) | The driver picks the customer and the project of a journey from a list instead of typing them. | ✅ Supported |
| Mileage Tracker | Invoicing (file) | The kilometres driven for a customer become rows of an invoice, and the same journey is not invoiced twice. | ✅ Supported |
| CSV and Excel Toolbox | most of the other apps (file) | A list from another program becomes a file that the app takes in, and mistakes are found before the import. | ✅ Supported |
<!-- /appdocs:benefits -->

For example:

- **From a price list to a contract.** The salesperson picks the products from the price list. When the customer accepts the quotation, one button
  makes the contract draft, and the income is in the cash flow forecast.
- **From a meeting to a finished task.** The meeting room is booked from the meeting. The action items go to the people's checklists, and
  the minutes show when they are done.
- **A newcomer's first day.** The supervisor books a desk from the onboarding plan and has the safety card followed, so that it does not expire
  unnoticed.
- **Counting the equipment.** A phone counts the items by their QR labels, also in a cellar without a network, and sends the result.

![Meeting Minutes: Send as a task, with Business Checklists and the onboardings in progress as targets](docs/screenshots/meetings-send-as-task.png)

![Quotation Calculator: Add from price list, with cleaning services found in the price lists](docs/screenshots/quotes-from-price-list.png)

The apps ask each other on the server with the person's own access token, so each app still decides what the person may see and do. Nothing
is copied in the background, and every record has [one owner](docs/data-ownership.md).

- [How the apps work together](docs/app-connections.md): who uses whom, every connection in detail, and ideas for the future
- [Integration contract](docs/integration.md): the technical interfaces
- [Operating modes](docs/operating-modes.md): where each app runs and keeps its data
- [Moving a suite by copying its volumes](docs/moving.md): when Export and import does not fit

## Quick start on your own computer

You need Docker with Compose. Nothing else: no DNS changes and no certificates, because browsers send every
`*.localhost` address to your own computer.

```bash
# Download the installation bundle (jsp-business-suite-vX.Y.Z.tar.gz) of the latest release, then:
tar xzf jsp-business-suite-v0.23.0.tar.gz && cd jsp-business-suite-v0.23.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.23 init > .env
docker compose up -d
```

`init` writes `.env` with the addresses and fresh random secrets. The first start takes a minute or two while
Keycloak sets up its database.

Open **http://localhost:8480** and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`.
Keycloak asks you to choose a new password. The dashboard then asks once what your business does, to show the
[apps that fit it](#the-apps-for-your-field); **Skip** shows every app.

On Windows PowerShell 5, `>` writes UTF-16, which Docker Compose cannot read. Let `cmd` write the file instead:

```powershell
cmd /c "docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.23 init > .env"
```

To stop: `docker compose down`. Your data stays in the Docker volumes. To start over from nothing:
`docker compose down -v` (deletes all data).

### Trying it with example data

To see the suite with something in it, choose **Example data** on the dashboard (shown to the suite's
administrators) and add example data to every app with one button: a small company's contracts, documents,
checklists, meetings, bookings, onboarding plans, quotations, price lists, business year, equipment loans, shift
handovers, cash flow plan, teams with their absences and working hours, customers, projects and invoices, with dates around
today. The same page removes
it again, and you can add it back at any time. Example data is marked in
every app, so removing it never touches your own data, and no app sends email about it. You need the administrator
role in each app, which the `Administrators` group gives. The apps tell of [one example company](docs/example-company.md)
with the same people, rooms and customers.

The example team of Timesheet and Staff Manager goes under your own supervisors, so that they have hours and an
absence to approve. The apps know a supervisor once the person has signed in to them, and Staff Manager also needs them
under **People** with their account. Add the example data again after that.

![The Example data page with the number of example records in each app](docs/screenshots/example-data.png)

## Using the suite

The screenshots show the suite with its example data in the dark theme. The dashboard and the apps follow the
light or dark setting of your device.

### The dashboard

The dashboard shows a tile for each app the person can use, with the app's key numbers: overdue tasks, contract
deadlines, expiring documents and more. Above the tiles, **Today** gathers the matters of every app: what is overdue or waits
for the person, the deadlines, meetings, bookings and tasks of today, what comes in the next seven days, and what has
happened today, such as completed checklists. They are the same matters that the apps themselves show and count for the
person. **Only my tasks** leaves out what belongs to others, which helps those who also see their team's matters. Each app
answers with the person's own access token, so people see only what they may see in the app.

![Tiles for the apps, each server app with its key numbers](docs/screenshots/dashboard-apps.png)

In **Customize**, the layout editor, everyone puts the tiles in the order they like, hides the ones they do not use
and chooses which apps appear under Today. The choices are saved in the dashboard's own small database and follow
the person to every device. An administrator can make their layout the default for everyone.

### The apps for your field

A small business should see the apps that fit its field without hiding a dozen tiles by hand. The first time a
suite administrator opens the dashboard, it asks **What does your business do?** and offers the sets below. The
choice can be skipped, which shows every app, and changed later at the top of **Customize**, where everyone sees
which set is in use.

![The first-run step "What does your business do?" with the industry app sets and All apps](docs/screenshots/first-run-app-set.png)

![The layout editor with the App set selector above the app tiles](docs/screenshots/customize-app-set.png)

| Set | Apps |
| --- | --- |
| **Office and professional services** (consulting, accounting, IT, agencies) | Meeting Minutes, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Staff Manager, Timesheet, Mileage Tracker, Customer Management, Quotation Calculator, Price List Builder, Project Management, Invoicing, Business Calendar, Expense Calculator, Cashflow Planner, CSV and Excel Toolbox |
| **Construction, installation and trades** | Customer Management, Quotation Calculator, Price List Builder, Project Management, Invoicing, Contract Reminder, Business Checklists, Document Expiry Tracker, Staff Manager, Timesheet, Mileage Tracker, Equipment Checkout, Stock Counter, Business Calendar, Expense Calculator, Cashflow Planner |
| **Cleaning and property maintenance** (cleaning companies, property maintenance) | Business Checklists, Handover Log, Customer Management, Quotation Calculator, Price List Builder, Invoicing, Contract Reminder, Equipment Checkout, Document Expiry Tracker, Employee Onboarding, Staff Manager, Timesheet, Mileage Tracker, Business Calendar |
| **Retail and shops** | Stock Counter, Price List Builder, Business Checklists, Handover Log, Business Calendar, Contract Reminder, Employee Onboarding, Staff Manager, Timesheet, Expense Calculator, Cashflow Planner, CSV and Excel Toolbox |
| **Restaurants, cafés and accommodation** | Handover Log, Business Checklists, Stock Counter, Document Expiry Tracker, Employee Onboarding, Staff Manager, Timesheet, Business Calendar, Contract Reminder, Expense Calculator, Cashflow Planner |
| **Care, health and wellbeing** (clinics, care homes, beauty and therapy) | Handover Log, Business Checklists, Document Expiry Tracker, Employee Onboarding, Staff Manager, Timesheet, Mileage Tracker, Equipment Checkout, Meeting Minutes, Business Calendar, Contract Reminder, Expense Calculator |
| **Education and training** (training companies, courses, coaches) | Office Booking, Business Calendar, Meeting Minutes, Equipment Checkout, Document Expiry Tracker, Employee Onboarding, Staff Manager, Timesheet, Customer Management, Quotation Calculator, Invoicing, Contract Reminder |
| **Maintenance, manufacturing and logistics** | Handover Log, Business Checklists, Equipment Checkout, Stock Counter, Document Expiry Tracker, Employee Onboarding, Staff Manager, Timesheet, Mileage Tracker, Project Management, Meeting Minutes, Business Calendar, Contract Reminder |
| **Events, media and rental** | Equipment Checkout, Customer Management, Quotation Calculator, Price List Builder, Project Management, Invoicing, Business Calendar, Office Booking, Business Checklists, Contract Reminder, Staff Manager, Timesheet, Mileage Tracker, Expense Calculator, Cashflow Planner |
| **Associations and clubs** (associations, sports clubs, volunteers) | Meeting Minutes, Business Calendar, Office Booking, Equipment Checkout, Business Checklists, Contract Reminder, Document Expiry Tracker, Cashflow Planner, Mileage Tracker, CSV and Excel Toolbox |
| **All apps** | Every app (the default) |

- **A default, not a lock.** The set decides which apps' tiles, Today items and calendar subscription events are on
  by default. In **Customize** each person can still show an app outside the set or hide one inside it, and these
  choices are kept when the set changes. People see only the apps they have a role in, as before.
- **Nothing breaks.** An app outside the set keeps running and keeps its data, and its integrations with the other
  apps keep working. Direct links and bookmarks to it work, and turning it back on shows everything again. Example
  data goes to every app, in the set or not.
- **Existing installations** have no set, which means all apps: nothing changes on anyone's dashboard after the
  upgrade. The first administrator who opens the dashboard is asked once.
- **The export** carries the set to the new installation.

The set only chooses what the dashboard shows. To leave an app out of the installation altogether, see
[Leaving apps out of the installation](#leaving-apps-out-of-the-installation).

### Notifications and messages

The **bell** in the top bar shows the number of the person's unread notifications, and its panel lists what the
apps want the person to know, newest first: tasks given to the person, deadlines that are near, changes made by
others, each with **Mark as read** and **Dismiss**. Each person chooses the apps and kinds of notifications they
want. Fourteen apps send notifications of their own; Business Calendar, Price List Builder and Customer Management have
nothing addressed to one person and add none.

![The notification panel opened from the bell: unread tasks, bookings, handovers and expired documents from Employee Onboarding, Office Booking, Handover Log and Document Expiry Tracker, each with Mark as read and Dismiss](docs/screenshots/bell-panel.png)

Suite administrators write **messages** to everyone: a notice or a warning, in Finnish and English, for a time
window, with an optional link. A message is shown as a banner under the top bar of the dashboard and of every app.
Each person can dismiss a message; a changed message is shown again.

![The warning "Service break on Saturday 10–12: the apps are not available." as a banner under the dashboard's top bar, with Read more and Dismiss](docs/screenshots/message-banner.png)

Every app shows the same message, and the bell with the same count, in its own top bar, here Business Checklists:

![The same warning at the top of Business Checklists, with the bell and its count next to the link back to the dashboard](docs/screenshots/message-banner-app.png)
### Calendar subscription

Everyone can see their deadlines, meetings, bookings and tasks from every app in their own calendar: choose
**Calendar subscription** on the dashboard and **Create my subscription address**. The page gives a private address
and short instructions for Outlook, Google Calendar and Apple Calendar; **Add to calendar** opens the calendar app
directly where the device supports it. Subscribe once and the calendar follows: it is read-only and the calendar app
fetches it again every 30 minutes or so (Google Calendar less often).

![The Calendar subscription page with the address and instructions for each calendar app](docs/screenshots/calendar-subscription.png)

- **What is in it:** every app's agenda items (the same items as under Today) from two weeks back to eleven weeks
  ahead, in the language the person used when creating the address. Each event links to its page in the app.
- **Whose permissions:** creating the address takes the person once through the sign-in service, which gives the
  dashboard an offline token for them. When the calendar app fetches the address, the dashboard gets a fresh access
  token with it and asks each app the person has a role in, so the calendar never shows more than the person may
  see in the apps. The dashboard builds a person's calendar at most every 15 minutes; an app that does not answer in
  5 seconds is left out until the next time.
- **The address is a secret:** anyone who has it sees the events. **Create a new address** replaces it and the old
  one stops working at once; **Stop the subscription** removes it.
- **It stops by itself** when Keycloak no longer accepts the offline token: when the person's account is disabled
  or deleted, when an administrator revokes the offline session in the Keycloak console (**Users → (person) →
  Sessions**, or **Clients → suite-portal → Sessions**), or when the calendar has not fetched the address for 30
  days (Keycloak's offline session idle time). The page then says so and the person can create a new address.
  Removing someone's roles takes effect at the calendar's next update.

### Desktop and mobile apps

Expense Calculator and CSV and Excel Toolbox (Windows, macOS and Linux), Stock Counter (Android) and Mileage Tracker
(all four) are installed on people's own computers and phones. They work on their own and need nothing from the suite;
Stock Counter can also
sign in with the suite's single sign-on to [count Equipment Checkout's
items](docs/integration.md#inventory-counts-from-stock-counter), and Cashflow Planner imports Expense Calculator's
costs from a CSV file. Other files go between the apps in the same way, such as the differences of a stock count to Business
Checklists and the projects to Mileage Tracker: see [how the apps work together](docs/app-connections.md). The tiles of the four apps open
the dashboard's download page for the app instead of GitHub, where a person would have to pick the right file among
archives and checksums:

- **The right file with one button.** The page suggests the package for the person's own system, from the browser's
  user agent, and lists the other systems below it. Each system has a button with a direct link to the latest
  release's file, and the other packages for the same system (for example Apple silicon and Intel, or `.deb` and
  `.tar.gz`) with their sizes.
- **Short installation steps** in Finnish and English for each system, with what to do when Windows SmartScreen or
  macOS Gatekeeper warns about a package that is not code-signed yet, and Android's permission to install unknown
  apps. For Stock Counter the page also says what to do about an earlier test-signed APK, which a later version
  cannot be installed over.
- **A QR code for the Android apps**: at a computer, scan it with the phone to download the APK straight to the phone.
  The dashboard draws the code itself; no outside service sees the link.
- **The version and release date**, and links to the release notes, `SHA256SUMS` and the app's full installation
  instructions.

![The download page of Expense Calculator on a Windows computer: the Windows package first, then macOS and Linux](docs/screenshots/download-page.png)

![Stock Counter's download page at a computer, with the QR code of the APK and the Android installation steps](docs/screenshots/download-page-qr.png)
The dashboard reads each app's latest release from GitHub's public API (`api.github.com`, without a token) at most
once a day, waits for it at most 4 seconds, and keeps the answer in its own database, so a restart does not ask
again. When GitHub cannot be reached, it tries again after an hour at the earliest and the page shows the last known
release, or a link to the app's releases page on GitHub. Only files under the app's own
`https://github.com/JSP-IT/<app>/releases/download/` address are shown. On a server without internet access, or to
keep the dashboard from contacting GitHub, set `SUITE_RELEASE_CHECK=false` in `.env`: the page then links to the
releases pages.

### Files from applications outside the suite

Four apps also open files of two applications that are not part of the suite. A person saves the file there, opens it here,
checks and corrects what it has, and only then is anything made. Nothing is connected, nothing is sent back, there is no
setting, and the apps work the same without them.

| A file from | Opened in | Becomes |
| --- | --- | --- |
| [AI Workflow Toolkit](https://github.com/JSP-IT/ai-workflow-toolkit) | Quotation Calculator, *Quotations → Open a draft file* | A [draft quotation](https://github.com/JSP-IT/quotation-calculator/blob/main/docs/quotation-draft-file.md) without prices: a person decides them |
| [AI Workflow Toolkit](https://github.com/JSP-IT/ai-workflow-toolkit) | Meeting Minutes, *Meetings → Import a draft* | A [planned meeting](https://github.com/JSP-IT/meeting-minutes/blob/main/docs/minutes-draft.md) with its topics, decisions and action items |
| [Security Audit Toolkit](https://github.com/JSP-IT/security-audit-toolkit) | Project Management, *Projects → Import corrective actions* | A [project](https://github.com/JSP-IT/project-management/blob/main/docs/corrective-actions.md) with a task for each corrective action |
| [Security Audit Toolkit](https://github.com/JSP-IT/security-audit-toolkit) | Business Checklists, *Import tasks* | A [checklist](https://github.com/JSP-IT/business-checklists/blob/main/docs/corrective-actions.md) for small corrections |

## Running it for your organization

You need a server with Docker, a domain for the suite and DNS records that point the domain and all its
sub-domains to the server, for example:

```
apps.example.com.     A     203.0.113.10
*.apps.example.com.   A     203.0.113.10
```

Then:

```bash
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.23 init \
  --domain apps.example.com --https --admin-email it@example.com --organization "Example Oy" > .env
docker compose up -d
```

With `--https` Caddy gets certificates from Let's Encrypt automatically. Port 443 must be reachable from the
internet for that. Add `--language en` for English as the default language.

### Email

- **Keycloak** sends password reset and verification emails. Set the server under **Realm settings → Email** in
  the Keycloak console, then turn on **Forgot password** under **Realm settings → Login**.
- **The apps** send their own email: reminders of contracts, documents, equipment loans and handovers, and Office
  Booking's booking confirmations. Business Checklists, Meeting Minutes, Employee Onboarding, Quotation Calculator
  and the browser apps send no email. Add each app's email settings (such as `SMTP_*`) to its service in
  `compose.yaml`; see each app's README.

### Settings in `.env`

| Variable | Meaning |
| --- | --- |
| `SUITE_DOMAIN`, `SUITE_PORT` | Base domain and public port. The apps get sub-domains of the domain. |
| `SUITE_BIND` | Address the proxy listens on: `127.0.0.1` (this computer only) or `0.0.0.0`. |
| `SUITE_HTTPS` | `true` when the addresses are `https`: the apps then use secure cookies. |
| `SUITE_LANGUAGE` | Default language: `fi` or `en`. |
| `SUITE_ORGANIZATION` | Organization name in the dashboard header. |
| `PORTAL_URL`, `AUTH_URL`, `<APP>_URL`, `OIDC_ISSUER` | Public addresses, derived from the domain by `init`. |
| `SUITE_ADMIN_EMAIL`, `SUITE_ADMIN_PASSWORD` | The first suite administrator (temporary password). Used only on the first start. |
| `KEYCLOAK_ADMIN_USER`, `KEYCLOAK_ADMIN_PASSWORD` | Keycloak's own administrator in the `master` realm, for Keycloak maintenance only. |
| `KEYCLOAK_DB_PASSWORD` | Password of Keycloak's database. |
| `PORTAL_CLIENT_SECRET`, `<APP>_CLIENT_SECRET` | Secrets that the dashboard and each app share with Keycloak. |

The realm (clients, roles, groups and the first administrator) is imported from
[`keycloak/jsp-suite-realm.json`](keycloak/jsp-suite-realm.json) on the first start only. After that, change it
in the Keycloak console. If you change a client secret in `.env` later, change it in Keycloak too (**Clients →
(client) → Credentials**). The dashboard's own settings are in [Dashboard configuration](#dashboard-configuration).

## People, groups and roles

People are managed in Keycloak. Suite administrators open **Manage users** on the dashboard, which leads to the
Keycloak console of the suite (`https://auth.<domain>/admin/jsp-suite/console/`), and sign in with their own
suite account.

To add a person:

1. **Users → Add user.** Fill in the email address, first and last name, and turn on **Email verified**. A verified
   email links the person to a user that may already exist in an app with the same address.
2. **Credentials → Set password.** Give a temporary password: Keycloak asks the person for a new one at the first
   sign-in.
3. **Groups → Join group.** Choose Staff, Managers or Administrators, and Finance or HR too when they fit.

| Group | Dashboard | Checklists | Meetings | Booking | Contracts | Documents | Onboarding | Quotes | Calendar | Price lists | Equipment | Handovers | Cashflow | Staff | Timesheet | Customers | Projects | Invoices |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Staff** | user | employee | editor | employee | – | viewer | employee | user | viewer | viewer | user | employee | – | employee | employee | viewer | employee | – |
| **Managers** | user | manager | editor | employee | editor | editor | supervisor | user | editor | editor | user | supervisor | editor | supervisor | supervisor | editor | manager | editor |
| **Administrators** | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin | admin |
| **Finance** | user | – | – | – | editor | – | – | user | – | editor | – | – | editor | – | – | editor | – | editor |
| **HR** | user | – | – | – | – | editor | admin | – | – | – | – | – | – | admin | – | – | – | – |

Staff, Managers and Administrators are the basic groups: everyone belongs to one of them. **Finance** and **HR** come on
top of it, for a person who takes care of the company's money or its people without being an administrator of everything.

**Who can invoice hours:** Timesheet gives the approved hours only to its supervisors and administrators. Someone in Finance
who makes invoices of everybody's hours therefore also needs the role `admin` of `timesheet`; a supervisor gets the hours of the
teams they lead.

In an installation from before 0.18, everyone in Staff can read the contracts and the cash flow plan. The upgrade script
adds the new groups but takes no roles away. To take these away, open **Groups → Staff → Role mapping** in Keycloak,
choose `contract-reminder` `viewer` and `cashflow-planner` `viewer`, and **Unassign**.

For anything else, give a person client roles directly: **Users → (person) → Role mapping → Assign role → Filter
by clients**. Each app's roles are listed under its client, for example `contract-reminder` has `viewer`, `editor`
and `admin`. A person with several roles in one app gets the most privileged one. A person with no role in an app
does not see it on the dashboard and cannot sign in to it.

Roles take effect at the person's next sign-in to the app. To take someone's access away, disable the user in
Keycloak (**Enabled** off) and end their sessions there (**Sessions → Sign out** on the user's page): Keycloak then signs
them out of the dashboard and every app. Disabling alone leaves the apps' own sessions open until they expire, which can
take up to a week.

The first administrator comes from `.env` (`SUITE_ADMIN_EMAIL`, `SUITE_ADMIN_PASSWORD`) and is in the
Administrators group. Their account can also manage users in Keycloak.

## Leaving apps out of the installation

To leave an app out, remove its service (and its volume) from `compose.yaml` and its block from `Caddyfile`. The
dashboard shows only the apps whose `<APP>_URL` it gets, so remove that line from the `portal` service as well.
Remove the app's address also from the other apps' integration settings, or they report it as not reachable:

- `SUITE_AGENDA_URLS` of the calendar and Meeting Minutes;
- `SUITE_TASK_URLS` of Meeting Minutes, Contract Reminder, Document Expiry Tracker, the calendar, Handover Log and Project
  Management;
- `SUITE_BOOKING_URL` of Meeting Minutes and Employee Onboarding;
- `SUITE_CATALOG_URL` of Quotation Calculator and Invoicing;
- `SUITE_CONTRACT_URL`, `SUITE_PROJECT_DRAFT_URL`, `SUITE_INVOICE_DRAFT_URL` and `SUITE_TIME_PROJECT_URL` of Quotation Calculator;
- `SUITE_DIRECTORY_URL` of Quotation Calculator, Contract Reminder, Timesheet, Meeting Minutes, Project Management and Invoicing,
  and `SUITE_DIRECTORY_URLS` of Customer Management;
- `SUITE_CUSTOMER_RECORDS_URLS` of Customer Management;
- `SUITE_PROJECTS_URL` of Timesheet, Meeting Minutes and Invoicing;
- `SUITE_INVOICED_TIME_URL` and `SUITE_ABSENCES_URL` of Timesheet;
- `SUITE_NEWCOMERS_URL` of Employee Onboarding;
- `SUITE_PEOPLE_URL`, `SUITE_HOURS_URL` and `SUITE_PROJECT_INVOICES_URL` of Project Management;
- `SUITE_BILLABLE_TIME_URL` of Invoicing;
- `SUITE_EQUIPMENT_URL` of Handover Log;
- `SUITE_DOCUMENTS_URL` of Contract Reminder and Employee Onboarding;
- `SUITE_CASHFLOW_URLS` and `SUITE_RECORDED_PAYMENTS_URL` of Cashflow Planner.

Its Keycloak client can stay. To only hide apps from the dashboard, choose an
[app set](#the-apps-for-your-field) instead.

## Backup, restore and upgrades

All data is in Docker volumes: Keycloak's database (`keycloak-db`), each app's data volume, the dashboard's
layouts and calendar subscriptions (`portal-data`) and the proxy's certificates. Back up `.env` too: it holds the
secrets.

- **Keycloak:** `docker compose exec keycloak-db pg_dump -U keycloak keycloak > keycloak.sql`
- **Staff Manager:** `docker compose exec staff-db pg_dump -U staffmanager staffmanager > staff.sql`
- **Project Management:** `docker compose exec projects-db pg_dump -U projectmanagement projectmanagement > projects.sql`
- **The apps:** each app's README describes its backup. The SQLite apps can be copied while stopped:
  `docker compose stop` and copy the volumes, for example with
  `docker run --rm -v jsp-business-suite_documents-data:/data -v "$PWD":/backup alpine tar czf /backup/documents.tgz -C /data .`

An [export](#no-lock-in-moving-to-another-server) is also a copy of all of the organization's data in one file, but
not a full backup: it leaves out passwords and Keycloak's own settings, and it is imported only into an empty
installation.

To upgrade, download the new release's bundle, keep your `.env`, read the [changelog](CHANGELOG.md) and run
`docker compose pull && docker compose up -d`. Each app migrates its own database on start.

When a release adds apps to the suite or needs new Keycloak settings, the changelog says so. New apps also need
settings in `.env` and a client in Keycloak, whose realm was imported only on the first start. Add them in the
suite's folder:

```bash
# Appends the missing settings, with fresh client secrets, to .env
docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.23 env-update < .env >> .env
docker compose pull && docker compose up -d
# Adds the missing clients and their roles to Keycloak; clients that exist are left as they are
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

**From 0.22 to 0.23:** there are no new apps or connections, so `docker compose pull && docker compose up -d` is enough with the new bundle.

**From 0.20 or 0.21:** do the same and run also `upgrade.sh`: without it, the connections that are new since your version, such as
absences in Timesheet, do not work or ask people to sign in again for nothing.

**From 0.19:** the commands above add Customer Management, Project Management and Invoicing with their addresses, secrets,
clients and roles. The script can take several minutes. The group Finance gets the role of an editor in Customer Management and Invoicing. If the DNS records of
your domain name every address separately, add `customers`, `projects` and `invoices`. People see the new apps after their next
sign-in to the dashboard. The customers of Quotation Calculator and Contract Reminder stay where they are. Bring them to Customer
Management once on its page **Import**, and from then on new customers are added there.

`upgrade.sh` also brings the realm's other settings up to date and can be run again at any time. It tells Keycloak where to
tell each app that a person has signed out; without it, signing out leaves the other apps open. For the
[calendar subscription](#calendar-subscription) it gives the dashboard's client (`suite-portal`) the optional client
scope `offline_access`, and gives the first administrator the realm's default roles, which include the
`offline_access` role (people added in the console have them already). Without these, creating a subscription
address says that the sign-in service did not allow it. For the [import](#no-lock-in-moving-to-another-server) it
gives the first administrator Keycloak's `view-clients` role, with which the dashboard finds the apps' roles, and
gives `suite-portal` the optional client scope `kc-admin-api`, without which the export and import cannot use
Keycloak's admin API: the page then tells you to run this script.

On Windows PowerShell, run the first command through `cmd`:
`cmd /c "docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.23 env-update < .env >> .env"`. The script signs in
as Keycloak's own administrator (`KEYCLOAK_ADMIN_USER` and `KEYCLOAK_ADMIN_PASSWORD` in `.env`); if you have
changed that password in Keycloak, pass the new one with `docker compose exec -e KC_ADMIN_PASSWORD=... keycloak ...`.

## No lock-in: moving to another server

Everything the organization has in the suite moves to another installation with one file: from a hosted suite to
your own server, to a new server, or from a test installation to the real one. **Export and import** on the
dashboard (shown to the suite's administrators) does it. The file is open: age, gzip and JSON, readable also
without the suite.

**What the file contains:** all of the organization's own data in every app (content and its history, shared
settings such as company details, VAT rates and logos, and the logs that keep reminders from being sent twice), the
people of Keycloak with their names, email addresses, language, groups and roles, the dashboard layouts, the
[app set](#the-apps-for-your-field), the administrators' messages with who dismissed them, and each person's
notification settings and read and dismissed marks. The notifications themselves come from the apps' data again.

**What it does not contain:** passwords, sessions, example data, calendar subscription addresses (people create new
ones), Keycloak's own settings and each person's own settings that an app keeps in the browser (such as Cashflow
Planner's language and periods). Each person gets a new password.

**To export**, open **Export and import**, give a passphrase of at least 12 characters twice and choose **Export**.
The dashboard asks every app for its data at the same time and gives one file,
`jsp-it-business-suite-YYYY-MM-DD.json.gz.age`. If any app does not answer, there is no file: the page tells which
app failed and why. You need the administrator role in each app (the Administrators group gives it). Keep the file
and the passphrase safe and apart from each other: anyone who has both can read everything, and nobody can open
the file without the passphrase.

**A limit:** the export takes at most 100 MB from one app. Invoicing sends the PDF file of every issued invoice, so its
limit comes at roughly 1,600 to 2,000 invoices. The export then stops and names the app. Move the suite by
[copying the volumes and databases](docs/moving.md) instead.

**To import into a new installation:**

1. Install the suite on the new server as in [Running it for your organization](#running-it-for-your-organization),
   with the same release or a newer one, and sign in as its first administrator. The addresses may differ from the
   old installation: links between the apps are moved to the new addresses.
2. Open **Export and import**, choose the file, give the passphrase and choose **Check the file**. Nothing changes
   yet: the page shows what the file contains and the state of each app. The import is possible when every app in
   the file is in use in the new installation and empty. Example data is fine: the import replaces it.
3. Choose **Import**. People who are not in the new Keycloak are created with a temporary password; people whose
   email address is already there (such as you) are reused and keep their password. Then each app takes its data,
   and the dashboard layouts, the app set, the messages and the notification settings follow.
4. The result page lists the **temporary passwords once**. Print the page or copy the table and give each person
   their password safely; Keycloak asks for a new one at the first sign-in.

If an app fails, the import stops and tells which apps were imported, which failed and why, and which were not
tried. Fix the problem and import the same file again: the apps already imported are skipped and the people already
created are reused. The checked file waits on the server, in memory only, for 15 minutes.

**To open the file without the suite**, use [age](https://age-encryption.org) and the passphrase:

```bash
age -d jsp-it-business-suite-2026-12-08.json.gz.age | gunzip > export.json
```

`export.json` is one JSON document: each app's data under `apps`, the people under `keycloak` and the layouts,
the app set, the messages and the notification settings under `portal`. The
[integration contract](docs/integration.md#export-package) describes the format.

## How it works

```
                 browser
                    │  https://<domain>, https://contracts.<domain>, https://auth.<domain> …
            ┌───────▼────────┐
            │  Caddy proxy   │  one host name per app, automatic HTTPS
            └─┬───┬───┬───┬──┘
   ┌──────────┘   │   │   └───────────────┐
┌──▼───────┐ ┌────▼───▼─────┐      ┌──────▼──────┐
│Dashboard │ │  the apps    │◄────►│  Keycloak   │  users, groups, roles,
│(portal)  │ │ (own data)   │ OIDC │ + PostgreSQL│  single sign-on
└──────────┘ └──────────────┘      └─────────────┘
```

- **One sign-in.** Every app signs people in through Keycloak with OpenID Connect. Signing in once gives access
  to every app the person has a role in. The apps have no passwords of their own in the suite.
- **Roles from groups.** Keycloak groups give each person a role in each app (see
  [People, groups and roles](#people-groups-and-roles)). Each app creates its user at the first sign-in.
- **The person's own token.** The dashboard's numbers, Today items, notifications and calendar subscriptions, and
  the apps' calls to each other, all ask the apps with the person's own access token, so each app decides what the
  person may see. For the calendar subscription the dashboard keeps an offline token for the person.
- **The dashboard's own data.** The dashboard keeps only the layouts, the app set, the calendar subscriptions, the
  administrators' messages and who has read or dismissed which notification. Everything else stays in the apps.
- **Separate data.** Every app keeps its own database in its own Docker volume. Apps never read each other's
  databases; they only use each other's suite endpoints.
- **One host name per app.** Each app runs at the root of its own host and keeps its own cookies.

The [integration contract](docs/integration.md) describes exactly what an app implements to join the suite.

## Dashboard configuration

The dashboard (`ghcr.io/jsp-it/jsp-business-suite`) reads environment variables; `compose.yaml` sets them from
`.env`.

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORTAL_URL` | – | The dashboard's public address. |
| `OIDC_ISSUER`, `OIDC_CLIENT_ID`, `OIDC_CLIENT_SECRET` (or `_FILE`) | –, `suite-portal`, – | Keycloak realm and the dashboard's client. The secret also seals the calendar subscriptions in the database: after changing it, people create their subscription addresses again. |
| `<APP>_URL` | – | Public address of an app; the app is shown only when this is set. `<APP>` is `CHECKLISTS`, `MEETINGS`, `BOOKING`, `CONTRACTS`, `DOCUMENTS`, `ONBOARDING`, `QUOTES`, `CALENDAR`, `PRICELISTS`, `EQUIPMENT`, `HANDOVERS`, `CASHFLOW`, `STAFF`, `TIMESHEET`, `CUSTOMERS`, `PROJECTS` or `INVOICES`. |
| `<APP>_INTERNAL_URL` | `<APP>_URL` | Where the dashboard asks a server app for its numbers, its Today items and the calendar subscriptions' agenda (inside the Compose network). |
| `SUITE_LANGUAGE` | `fi` | Default language when the browser does not ask for Finnish or English. The language a person chooses on the dashboard, or in any app, is then their language everywhere ([contract](docs/integration.md#language)). |
| `SUITE_ORGANIZATION` | – | Organization name in the header. |
| `SUITE_TIME_ZONE` | `Europe/Helsinki` | Time zone that defines "today" for the Today feed and the calendar subscriptions. |
| `PORTAL_DATABASE_PATH` | `/data/portal.db` | The dashboard's SQLite database: each person's layout, the default layout, the app set, the calendar subscriptions, the administrators' messages, each person's notification settings and marks, and the desktop and mobile apps' latest releases. |
| `SUITE_DOWNLOADS` | `true` | `false` hides the desktop and mobile apps. |
| `SUITE_RELEASE_CHECK` | `true` | `false` keeps the [download page](#desktop-and-mobile-apps) from reading the apps' latest releases from the GitHub API; it then links to the releases pages. |
| `SESSION_IDLE_HOURS`, `SESSION_MAX_HOURS` | `8`, `12` | Dashboard session limits. |
| `SUMMARY_CACHE_SECONDS` | `30` | How long a person's numbers, Today items and notifications are reused. |
| `COOKIE_SECURE` | from `PORTAL_URL` | Secure cookies (`__Host-` prefix) and HSTS. |
| `HOST`, `PORT`, `LOG_LEVEL` | `0.0.0.0`, `8080`, `info` | Listening address and logging. |

The image also has `suite-portal init` (writes `.env`; `--help` lists its options), `healthcheck` and `version`.

## Security

- **Sign-in** is OpenID Connect's authorization code flow with PKCE, `state` and `nonce`, in the dashboard and in
  every app. ID and access tokens are checked for signature, issuer, audience and expiry.
- **Signing out** of the dashboard or of any app signs the person out everywhere in that browser: Keycloak tells the
  dashboard and every app with a signed message inside the suite's network
  ([contract](docs/integration.md#sign-out-from-keycloak)). Other browsers and calendar subscriptions stay.
- **Keycloak** locks an account for a while after repeated failed sign-ins, requires passwords of at least 12
  characters and has self-registration turned off. The first administrator's password is temporary.
- **Numbers on the dashboard** come from each app with the person's own access token, whose audience must include
  that app. The apps count only what the person may see.
- **Secrets** are generated by `init` (256 bits each) and stay in `.env`. Keep it private.
- **Network.** Only the proxy publishes a port. Locally it listens on `127.0.0.1` only. Keycloak's `master` realm
  console is reachable at `auth.<domain>/admin/`; its administrator password is in `.env`. Restrict
  `auth.<domain>/admin/master` at the proxy if you do not need it.
- **The dashboard** keeps sessions in memory (a restart signs people in again with one redirect), sends a strict
  Content Security Policy and never stores tokens in the browser. Its database holds dashboard layouts, by
  Keycloak user id and email, the app set and calendar subscriptions; the Today items are fetched when the page
  opens and kept in memory for at most `SUMMARY_CACHE_SECONDS`.
- **Notifications and the apps' suite bars.** Notifications are fetched from the apps with the person's own access
  token and kept in memory for at most `SUMMARY_CACHE_SECONDS`; the database keeps only the person's settings and
  which notifications they read or dismissed (by the app's id, for 90 days). The endpoint for the apps' suite bars
  (`/api/suite-bar`) accepts only the person's access token from an app, checked for signature, issuer, expiry and
  the dashboard's audience, never cookies, and answers browsers only from the suite's own app addresses (CORS). A
  notification's link opens only under its app's own address.
- **Export and import.** The export file is encrypted with age to a passphrase of at least 12 characters (scrypt)
  and is streamed to the browser: the dashboard never writes it or the passphrase to disk or to the logs. A checked
  import file is kept decrypted in memory only, bound to the administrator's session, for at most 15 minutes, and
  is dropped after the import or at sign-out. The dashboard reads and creates people through Keycloak's admin API
  with the administrator's own token, so it can do only what the administrator may do; it has no service account.
  The ordinary sign-in does not ask for access to the admin API: when the administrator opens Export and import,
  the dashboard goes once more through Keycloak for a separate token with the scope `kc-admin-api`. That token is
  kept only in the server-side session, is used only for Keycloak's admin API, never for the apps, and is dropped
  at sign-out. Temporary passwords come from a cryptographic random generator, are shown once and are never logged.
- **Calendar subscriptions.** The subscription address carries a random 256-bit secret and is the only credential
  of the calendar feed, which uses no cookies: treat it like a password, and create a new address if it leaks. The
  database keeps only the secret's SHA-256 hash for finding the subscription, plus a sealed copy so that the page
  can show the address again. The person's Keycloak offline token is sealed too, with AES-256-GCM under a key
  derived from the dashboard's client secret (HKDF-SHA256) and bound to the person. Tokens never appear in the
  logs. A new address or stopping the subscription revokes the offline token at Keycloak; when Keycloak refuses
  the token (a disabled person, a revoked offline session), the dashboard marks the subscription broken. The feed
  answers 404 to an unknown, stopped or broken address without saying which, and its events come from the apps with
  the person's current permissions. Built calendars are kept in memory for at most 15 minutes.
- **Download page.** The dashboard asks GitHub's public API for the desktop and mobile apps' latest releases without
  a token and without anything about the people, at most once a day per app, and treats the answer as untrusted:
  only the release's own files under `https://github.com/JSP-IT/<app>/releases/download/` with plain file names are
  shown, and the release notes link is built from the version, not taken from the answer. The browser contacts
  GitHub only when the person downloads a file or opens a link. `SUITE_RELEASE_CHECK=false` turns the check off.

See [SECURITY.md](SECURITY.md) for reporting vulnerabilities.

## Adding an app to the suite

An app joins the suite by implementing the [integration contract](docs/integration.md): single sign-on with the
standard settings, roles from Keycloak client roles, a summary endpoint for the dashboard, export and import
endpoints for moving installations and a published container image. Then it gets a client in the realm and in
`keycloak/upgrade.sh`, a service in `compose.yaml`, a block in `Caddyfile` and an entry in
[`internal/modules`](internal/modules/modules.go). In the same change the
[industry app sets](#the-apps-for-your-field) are rebuilt: the new app goes into the sets of the fields it fits,
in [`internal/modules/sets.go`](internal/modules/sets.go), or into a new set for a new field. The app also follows
the [operating modes](docs/operating-modes.md): a browser app starts in local mode and proves that nothing leaves the
browser, an app with a server can be isolated with `ISOLATED_MODE=true`, and its README says whether a command-line
tool is worth it.

**Before any of this, go through the [checklist for a new app](docs/new-app-checklist.md)**: how the app works alone, its operating
modes, which records it owns, and which connections it really needs. The answers go to the
[registry](internal/modules/registry), and `go run ./scripts/appdocs -write` makes the tables of this page and `docs/` from
it. The tests fail for an app without them.

## Development

```bash
go test ./...                      # unit tests
go run ./scripts/checklicenses     # dependency licences
go run ./scripts/appdocs           # the tables about the apps, their counts and the links (-write writes the tables)
go run ./cmd/suite-portal init --port 8480 > .env
docker build -t ghcr.io/jsp-it/jsp-business-suite:0.23 .
docker compose up -d proxy keycloak portal
python3 scripts/e2e_signin.py -- http://localhost:8480 admin@example.com '<SUITE_ADMIN_PASSWORD>' '<new password>'
```

### Journeys through the suite

`scripts/journeys.sh` walks through a running suite in a real browser the way people use it: from the dashboard to an
app, from there to another app and back. It needs Node.js 20 or newer, Google Chrome or Microsoft Edge, the example
data and one person of each role (see `scripts/journeys.sh --help`).

```bash
cat > journeys.env <<'EOF'
PORTAL_URL=http://localhost:8480
JOURNEY_SUPERVISOR=supervisor@example.com
JOURNEY_EMPLOYEE=employee@example.com
JOURNEY_FINANCE=finance@example.com
JOURNEY_HR=hr@example.com
JOURNEY_ADMIN=admin@example.com
JOURNEY_PASSWORD=<their password>
EOF
scripts/journeys.sh --env journeys.env                 # every journey that only looks
scripts/journeys.sh --env journeys.env money meeting   # some of them
scripts/journeys.sh --env journeys.env --write         # also the ones that add, approve and delete
```

Together they walk most of the paths of every app and every connection between two apps: the work from beginning to end,
what the person has no right to, and the same thing tried twice. With `--coverage FILE` the script writes down which pages
it opened and what it changed, so that you can see what is still missing.

The journeys that only look run first, then those that write. The ones that change something for everyone, such as the
language or the example data, run last, one at a time. With
`--write`, the journey `example` removes the example data from every app and adds it again; your own data stays.
A failed journey tells what it did not find and saves a picture of the page. Lines with `*` are not failures but
things to improve, such as example data that does not match between two apps.

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). The dashboard's third-party licences are in
[THIRD_PARTY_LICENSES.txt](THIRD_PARTY_LICENSES.txt). Keycloak (Apache-2.0), Caddy (Apache-2.0), PostgreSQL
(PostgreSQL License) and each app run from their own images under their own licences.
