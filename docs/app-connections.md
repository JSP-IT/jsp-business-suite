# How the apps work together

Which app uses which, what information moves, and what it is good for. The
[README](../README.md#application-integrations) has the short version, the [integration contract](integration.md) the exact
interfaces, [data ownership](data-ownership.md) the rules for records, and
[operating modes](operating-modes.md) how the apps are installed and where their data is.

**Every connection is optional.** Each app does its own work without the others. The tables are written from the
[registry](../internal/modules/registry) and tell what the released versions do.

- [What the connections are good for](#what-the-connections-are-good-for)
- [Work that goes through several apps](#work-that-goes-through-several-apps)
- [Who uses whom](#who-uses-whom)
- [Every app](#every-app)
- [How the connections work](#how-the-connections-work)
- [The connections in detail](#the-connections-in-detail)
- [App by app](#app-by-app)
- [Computers and phones](#computers-and-phones)
- [Potential future integrations](#potential-future-integrations)

## What the connections are good for

<!-- appdocs:benefits -->
| Application | Works with | Business benefit | Status |
| --- | --- | --- | --- |
| Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log | Business Checklists, Employee Onboarding | What is agreed or falling due becomes a task where the work is done, and the app it came from shows when it is done. | ✅ Supported |
| Meeting Minutes | most of the other apps | Coming deadlines, bookings and other matters of the other apps are picked as topics of a meeting's agenda. | ✅ Supported |
| Business Calendar | most of the other apps | Every app's deadlines, and who is away, are seen on one business year. | ✅ Supported |
| Meeting Minutes | Office Booking | A free meeting room is booked while planning the meeting, and the booking follows when the meeting moves. | ✅ Supported |
| Employee Onboarding | Office Booking | A newcomer's desk or the room of the first meeting is booked from the onboarding plan. | ✅ Supported |
| Quotation Calculator | Price List Builder | Quotations take products and prices from the price lists, and tell when a price has changed since. | ✅ Supported |
| Quotation Calculator | Contract Reminder | An accepted quotation becomes a contract draft without typing it again. | ✅ Supported |
| Quotation Calculator, Contract Reminder, JSP-Timesheet | Quotation Calculator, Contract Reminder (each other) | A customer that is already in one app is filled in from there instead of typing it again. | ✅ Supported |
| Contract Reminder, Employee Onboarding | Document Expiry Tracker | A contract's insurance certificate or a newcomer's safety card is followed in one place, and the app it belongs to shows how it is. | ✅ Supported |
| Handover Log | Equipment Checkout | Broken equipment noted at the end of a shift goes straight to those who look after the equipment. | ✅ Supported |
| Cashflow Planner | Quotation Calculator, Contract Reminder | The cash flow forecast shows what quotations and contracts are expected to bring in or cost, without typing them. | ✅ Supported |
| Stock Counter | Equipment Checkout | Equipment is counted by its QR labels with a phone, also in a cellar without a network, and the result updates the register. | ✅ Supported |
| Cashflow Planner | Expense Calculator (file) | The running costs worked out in Expense Calculator are brought into the cash flow plan from a file. | ✅ Supported |
| Cashflow Planner | Quotation Calculator (file) | Without the shared sign-in, the income from quotations is brought into the cash flow plan from a file. | ✅ Supported |
<!-- /appdocs:benefits -->

## Work that goes through several apps

What people do, and which record each step leaves. All of these are in the released versions, and the
[journeys](../README.md#journeys-through-the-suite) try them in a real browser where the last column says so.

**From a price list to a contract**

```mermaid
flowchart LR
  A[Price List Builder<br>product and price] -->|the person searches| B[Quotation Calculator<br>quotation]
  B -->|accepted: Make a contract draft| C[Contract Reminder<br>contract draft]
  B -.->|expected income| D[Cashflow Planner<br>forecast]
  C -.->|recurring payments| D
```

**From a meeting to a finished task**

```mermaid
flowchart LR
  A[Other apps<br>coming deadlines] -->|the person picks topics| B[Meeting Minutes<br>agenda and minutes]
  B -->|Book a room| C[Office Booking<br>reservation]
  B -->|Send as a task| D[Business Checklists<br>checklist]
  D -.->|done, when asked| B
```

| Work | Who does what | What is left where | Journeys |
| --- | --- | --- | --- |
| Price list → quotation → contract | Sales picks products from the price list and sends the quotation. When it is accepted, one button makes the contract draft. A person completes the dates and the notice period. | Price list in Price List Builder; quotation with the prices of the day; contract draft with a link to the quotation | `prices`, `sale`, `money` |
| Meeting → room → follow-up | The secretary adds topics from the other apps, books the room and sends the action items as tasks. | Minutes in Meeting Minutes; reservation in Office Booking; tasks in Business Checklists | `meeting`, `room`, `tasks`, `task` |
| A newcomer's first day | The supervisor makes the plan, books a desk and adds the safety card with its expiry date. | Plan in Employee Onboarding; reservation in Office Booking; document in Document Expiry Tracker | `hr` |
| Contract → its certificates | The person in charge of the contract adds the insurance certificate that it requires. Before it expires, the contract shows it, and the renewal can go as a task to Business Checklists. | Contract in Contract Reminder; certificate in Document Expiry Tracker; task in Business Checklists | `certificates`, `tasks` |
| Counting the equipment | A person downloads the list to the phone, counts without a network and sends the result. The equipment manager looks for what was not found. | Inventory count and the missing items in Equipment Checkout | `phone` |
| Broken equipment at the end of a shift | The shift writes the handover and reports the equipment from it. | Handover in Handover Log; problem report in Equipment Checkout | `handover` |
| Running costs → cash flow | The owner works out the costs in Expense Calculator, saves them as CSV and imports the file. | Cost scenario on the computer; planned payments in Cashflow Planner | – |
| Absences on the calendar | An employee asks for leave and the supervisor approves it. The approved days show on the calendar of those who may see them. | Absence in JSP-StaffManager; the calendar stores nothing | `absence` |

## Who uses whom

The app in the row starts the connection to the app in the column. The arrow tells which way the information goes, seen from
the row:

- **←** the app gets information and changes nothing in the other;
- **→** the app sends information;
- **⇄** the app sends something, and gets an answer or its status when it asks. This is not synchronization: nothing is copied
  in the background.

"file" is a file that the person exports and imports. Everything here is released; what is only an idea is under
[potential future integrations](#potential-future-integrations).

<!-- appdocs:who-uses-whom -->
#### Tasks, meetings and time

| Uses ↓ / is used → | Business Checklists | Employee Onboarding | Office Booking | Meeting Minutes | Business Calendar | JSP-StaffManager |
| --- | :-: | :-: | :-: | :-: | :-: | :-: |
| **Meeting Minutes** | task ⇄<br>topic ← | task ⇄<br>topic ← | topic ←<br>room ⇄ |  | topic ← | topic ← |
| **Contract Reminder** | task ⇄ | task ⇄ |  |  |  |  |
| **Document Expiry Tracker** | task ⇄ | task ⇄ |  |  |  |  |
| **Employee Onboarding** |  |  | desk ⇄ |  |  |  |
| **Business Calendar** | task ⇄<br>day ← | task ⇄<br>day ← | day ← | day ← |  | day ← |
| **Handover Log** | task ⇄ | task ⇄ |  |  |  |  |

#### Sales and money

| Uses ↓ / is used → | Quotation Calculator | Contract Reminder | Price List Builder | Cashflow Planner | Expense Calculator |
| --- | :-: | :-: | :-: | :-: | :-: |
| **Meeting Minutes** | topic ← | topic ← |  | topic ← |  |
| **Contract Reminder** | customer ← |  |  |  |  |
| **Quotation Calculator** |  | contract draft →<br>customer ← | product ← |  |  |
| **Business Calendar** | day ← | day ← |  | day ← |  |
| **Cashflow Planner** | payment ←<br>file ← | payment ← |  |  | file ⇄ |
| **JSP-Timesheet** | customer ← | customer ← |  |  |  |

#### Documents, equipment and shifts

| Uses ↓ / is used → | Document Expiry Tracker | Equipment Checkout | Handover Log |
| --- | :-: | :-: | :-: |
| **Meeting Minutes** | topic ← | topic ← | topic ← |
| **Contract Reminder** | certificate ⇄ |  |  |
| **Employee Onboarding** | certificate ⇄ |  |  |
| **Business Calendar** | day ← | day ← | day ← |
| **Handover Log** |  | problem ⇄ |  |
| **Stock Counter** |  | count ⇄ |  |
<!-- /appdocs:who-uses-whom -->

## Every app

<!-- appdocs:all-apps -->
| Application | Uses | Is used by | Files | In the dashboard |
| --- | --- | --- | --- | --- |
| [Business Checklists](https://github.com/JSP-IT/business-checklists) | – | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log | PDF of a checklist (export); CSV of a checklist and of the filtered history (export); No file import in the app itself; the JSON document of the suite's export and import | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Meeting Minutes](https://github.com/JSP-IT/meeting-minutes) | Business Checklists, Employee Onboarding, Office Booking, Contract Reminder, Document Expiry Tracker, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Business Calendar | Business Calendar | PDF and Markdown of the minutes (export); No file import in the app itself; the JSON document of the suite's export and import | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Office Booking](https://github.com/JSP-IT/office-booking) | – | Meeting Minutes, Business Calendar, Employee Onboarding | exports iCalendar (.ics): one booking, own bookings, a resource; a personal feed address; exports a person's data as JSON; exports and imports the suite's export document (JSON) through the dashboard | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Contract Reminder](https://github.com/JSP-IT/contract-reminder) | Business Checklists, Employee Onboarding, Quotation Calculator, Document Expiry Tracker | Meeting Minutes, Business Calendar, Quotation Calculator, JSP-Timesheet, Cashflow Planner | Export: contract list as CSV; Export and import: the suite's JSON document contract-reminder-suite-export (through the suite only) | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Document Expiry Tracker](https://github.com/JSP-IT/document-expiry-tracker) | Business Checklists, Employee Onboarding | Meeting Minutes, Business Calendar, Contract Reminder, Employee Onboarding | CSV export of the filtered document list; PDF status report; JSON export and import through the suite (document-expiry-tracker-suite-export, version 1); SQLite backup | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Employee Onboarding](https://github.com/JSP-IT/employee-onboarding) | Office Booking, Document Expiry Tracker | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log | Export: completion report as PDF; Export: a person's or a plan's data as JSON; Export and import: the suite's JSON document employee-onboarding-suite-export (through the suite only) | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Quotation Calculator](https://github.com/JSP-IT/quotation-calculator) | Price List Builder, Contract Reminder | Meeting Minutes, Business Calendar, Contract Reminder, JSP-Timesheet, Cashflow Planner | exports a quotation as PDF (Finnish or English); imports a logo (PNG or JPEG); exports and imports the suite's export document (JSON) through the dashboard | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Business Calendar](https://github.com/JSP-IT/business-calendar) | Business Checklists, Employee Onboarding, Office Booking, Contract Reminder, Document Expiry Tracker, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Meeting Minutes | Meeting Minutes | out: PDF (wheel and activity list); out: iCalendar .ics (RFC 5545) for Outlook, Google Calendar and Apple Calendar; in and out: JSON backup (business-calendar-backup version 1) | shared sign-in, figures, today, calendar, bell in the app, example data, moving to another server |
| [Price List Builder](https://github.com/JSP-IT/price-list-builder) | – | Quotation Calculator | out: PDF price list; in and out: CSV of rows (Finnish and English columns); in and out: JSON backup (price-list-builder-backup version 1); in: PNG or JPEG logo | shared sign-in, figures, today, bell in the app, example data, moving to another server |
| [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | – | Meeting Minutes, Business Calendar, Handover Log, Stock Counter | CSV export of equipment, borrowers and loans; CSV import of equipment and borrowers with a preview; QR-code label sheets to print; JSON export and import through the suite (equipment-checkout-suite-export, version 1); SQLite backup | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Handover Log](https://github.com/JSP-IT/handover-log) | Business Checklists, Employee Onboarding, Equipment Checkout | Meeting Minutes, Business Calendar | exports handovers as PDF and CSV and follow-ups as CSV; exports a person's data as JSON; exports and imports the suite's export document (JSON) through the dashboard | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Cashflow Planner](https://github.com/JSP-IT/cashflow-planner) | Quotation Calculator, Contract Reminder, Expense Calculator | Meeting Minutes, Business Calendar | in and out: CSV of planned payments; in: CSV of actual payments, for example a bank statement; out: CSV of the forecast; in: Expense Calculator CSV and Quotation Calculator JSON; out: Expense Calculator CSV; in and out: JSON backup (cashflow-planner-backup version 1); out: printed report, PDF through the browser's print dialog | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [JSP-StaffManager](https://github.com/JSP-IT/staff-manager) | – | Meeting Minutes, Business Calendar | People and approved absences as CSV, out; Everything about a person as JSON, out; Suite export and import document (JSON), both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [JSP-Timesheet](https://github.com/JSP-IT/timesheet) | Quotation Calculator, Contract Reminder | – | A week as CSV and PDF, out; Everything about a person as JSON, out; Suite export and import document (JSON), both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Expense Calculator](https://github.com/JSP-IT/expense-calculator) | – | Cashflow Planner | Expenses as CSV, both ways; Scenario and comparison summaries as PDF, out | download page |
| [CSV Excel Toolbox](https://github.com/JSP-IT/csv-excel-toolbox) | – | – | Reads CSV, TSV, TXT, XLSX and XLSM; Writes CSV and XLSX; Imports and exports presets as JSON | download page |
| [Stock Counter](https://github.com/JSP-IT/stock-counter) | Equipment Checkout | – | Product lists as CSV, in; Discrepancy report as CSV, out | download page, shared sign-in |
| [JSP-MileageTracker](https://github.com/JSP-IT/mileage-tracker) | – | – | Journeys of a month or a year as CSV, out only | download page |
<!-- /appdocs:all-apps -->

JSP-Timesheet gives a person's own weeks that are not submitted yet, for Today and the person's calendar subscription; they
are not offered to Business Calendar or Meeting Minutes. Price List Builder has neither dates nor notifications: a price
list's period of validity is a text on the document. **Expense Calculator, CSV Excel Toolbox and JSP-MileageTracker** are in the suite
as downloads only.

## How the connections work

Who asks is a different thing from where the information goes: Cashflow Planner asks, and the information comes to it.

<!-- appdocs:technical -->
| Initiating app | Data source | Data destination | Method | Purpose | Status |
| --- | --- | --- | --- | --- | --- |
| Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log | Business Checklists, Employee Onboarding; the answer or status back | GET /api/suite/tasks/targets, POST /api/suite/tasks, GET /api/suite/tasks?ids= | [Follow-ups as tasks](#follow-ups-as-tasks) | ✅ Supported |
| Meeting Minutes | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Business Calendar | Meeting Minutes | GET /api/suite/agenda?from=&to= | [Topics for a meeting](#topics-for-a-meeting) | ✅ Supported |
| Business Calendar | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Meeting Minutes | Business Calendar | GET /api/suite/agenda?from=&to= | [Other apps' days on the calendar](#other-apps-days-on-the-calendar) | ✅ Supported |
| Meeting Minutes | Meeting Minutes | Office Booking; the answer or status back | GET /api/suite/bookings/availability; POST, GET, PUT and DELETE /api/suite/bookings | [A room for a meeting](#a-room-for-a-meeting) | ✅ Supported |
| Employee Onboarding | Employee Onboarding | Office Booking; the answer or status back | GET /api/suite/bookings/availability; POST, GET and DELETE /api/suite/bookings | [A desk for a newcomer](#a-desk-for-a-newcomer) | ✅ Supported |
| Quotation Calculator | Price List Builder | Quotation Calculator | GET /api/suite/catalog?q=, ?ids= | [Products from the price lists](#products-from-the-price-lists) | ✅ Supported |
| Quotation Calculator | Quotation Calculator | Contract Reminder | POST /api/suite/contract-drafts | [A contract from a quotation](#a-contract-from-a-quotation) | ✅ Supported |
| Quotation Calculator, Contract Reminder, JSP-Timesheet | Quotation Calculator, Contract Reminder | Quotation Calculator, Contract Reminder, JSP-Timesheet | GET /api/suite/directory?q= | [Customer and partner details](#customer-and-partner-details) | ✅ Supported |
| Contract Reminder, Employee Onboarding | Contract Reminder, Employee Onboarding | Document Expiry Tracker; the answer or status back | GET /api/suite/documents/targets, POST /api/suite/documents, GET /api/suite/documents?ids= | [Documents that expire](#documents-that-expire) | ✅ Supported |
| Handover Log | Handover Log | Equipment Checkout; the answer or status back | GET /api/suite/equipment?q=, POST /api/suite/equipment/{id}/problems | [Broken or missing equipment](#broken-or-missing-equipment) | ✅ Supported |
| Cashflow Planner | Quotation Calculator, Contract Reminder | Cashflow Planner | GET /api/suite/cashflow?from=&to= | [Expected payments in the forecast](#expected-payments-in-the-forecast) | ✅ Supported |
| Stock Counter | Stock Counter | Equipment Checkout; the answer or status back | GET /api/v1/inventory/items, POST /api/v1/inventory/counts | [Counting equipment with a phone](#counting-equipment-with-a-phone) | ✅ Supported |
| Cashflow Planner | Cashflow Planner | Expense Calculator; the answer or status back | CSV file of Expense Calculator, read and written by both | [Running costs into the forecast](#running-costs-into-the-forecast) | ✅ Supported |
| Cashflow Planner | Quotation Calculator | Cashflow Planner | Quotation Calculator's export document (JSON) | [Quotations into the forecast from a file](#quotations-into-the-forecast-from-a-file) | ✅ Supported |
<!-- /appdocs:technical -->

The types of connections:

| Type | Meaning |
| --- | --- |
| Read-only lookup | An app asks another for information and changes nothing there. |
| Data submission | An app sends information that makes or changes a record in the other app, with the person's permission there. |
| Explicit import/export | The person exports a file from one app and imports it into the other. |
| Historical snapshot | An app keeps the information as it was at that moment, on purpose. |
| Workflow integration | Something done in one app makes a step of the work in another. |
| Status lookup | An app asks how something it sent earlier is doing. |
| Dashboard integration | The app gives the suite its sign-in, figures, notifications or installation package. |

None of the connections synchronizes. What is common to all of them:

- **Permissions.** The calling app's server passes on the signed-in person's own access token. The other app applies its own
  roles, so nobody sees or does more through another app than in it.
- **When the other app is away,** the app says which one it is, and its own work goes on. There are short time limits, and what the person
  wrote stays. Nothing is sent later behind the person's back.
- **Isolated mode** cuts the app's connections out, and those in that use the shared sign-in. Existing links stay as they are. Files work,
  and so does Stock Counter with an API token.

### The dashboard

A server app gives the dashboard its figures, today's items, coming dates, notifications and example data, and its data for moving to
another server. Each of these is optional. The journeys `access`, `today`, `morning`, `links`, `pages`, `roles`, `language` and `signout` try them.
When the dashboard is away, the apps work and are signed in to as before, without the bell and the messages.

## The connections in detail

<!-- appdocs:details -->
### Follow-ups as tasks

What is agreed or falling due becomes a task where the work is done, and the app it came from shows when it is done.

*Example:* An action item of the weekly meeting goes to Business Checklists as a checklist for Mikko. When he ticks it off, Meeting Minutes shows it as done.

|  |  |
| --- | --- |
| **Identifier** | `tasks` |
| **Initiating app** | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log |
| **Other app** | Business Checklists, Employee Onboarding |
| **Type** | Workflow integration, Status lookup |
| **Data** | A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | The task belongs to the app that received it; the meeting, contract, document, activity or handover to the app that sent it. |
| **Method** | GET /api/suite/tasks/targets, POST /api/suite/tasks, GET /api/suite/tasks?ids= ([integration contract](integration.md#task-endpoints)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | The right to edit the record in the sending app, and any role in Business Checklists or the care of an onboarding in progress in Employee Onboarding. |
| **Started by** | The person sends the task. The status is asked when the record is looked at. |
| **If it fails** | The sending app says that the other app cannot be reached, and nothing is lost: the person sends the task again. |
| **Duplicates** | An idempotency key made from the record: sending again gives the same task. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_TASK_URLS in the sending app |
| **Code** | [meeting-minutes: suite-tasks.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-tasks.ts), [document-expiry-tracker: client.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/suitetasks/client.go), [handover-log: SuiteTasks.cs](https://github.com/JSP-IT/handover-log/blob/main/src/HandoverLog/Suite/SuiteTasks.cs), [business-calendar: suite-tasks.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/src/services/suite-tasks.ts), [contract-reminder: Tasks](https://github.com/JSP-IT/contract-reminder/blob/main/app/Tasks), [business-checklists: suite-tasks.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/src/services/suite-tasks.ts), [employee-onboarding: Api](https://github.com/JSP-IT/employee-onboarding/blob/main/app/Http/Controllers/Api) |
| **Tests** | [meeting-minutes: suite-tasks.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-tasks.test.ts), [document-expiry-tracker: tasks_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/tasks_test.go), [handover-log: FollowUpTaskTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/FollowUpTaskTests.cs), [contract-reminder: SuiteTasksTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteTasksTest.php), [employee-onboarding: SuiteTaskTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/SuiteTaskTest.php), [business-checklists: sso.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/sso.test.ts) |
| **Journeys** | `tasks`, `task` |

### Topics for a meeting

Coming deadlines, bookings and other matters of the other apps are picked as topics of a meeting's agenda.

*Example:* Before the monthly meeting, the contract that must be renewed by the end of the month is added to the agenda from Contract Reminder.

|  |  |
| --- | --- |
| **Identifier** | `meeting-topics` |
| **Initiating app** | Meeting Minutes |
| **Other app** | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Business Calendar |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | The person's coming items in the other app: title, day and link. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The item belongs to the app it came from. The topic keeps the title of that day and a link. |
| **Method** | GET /api/suite/agenda?from=&to= ([integration contract](integration.md#agenda-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | An editor in Meeting Minutes, any role in the other app. Only what the person may see there. |
| **Started by** | The person opens Add from other apps. |
| **If it fails** | The app that does not answer is named, and the others' items are shown. |
| **Duplicates** | The same item is added to a meeting once. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_AGENDA_URLS in Meeting Minutes |
| **Code** | [meeting-minutes: suite-calls.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-calls.ts) |
| **Tests** | [meeting-minutes: suite-agenda-topics.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-agenda-topics.test.ts) |
| **Journeys** | `meeting` |

### Other apps' days on the calendar

Every app's deadlines, and who is away, are seen on one business year.

*Example:* The office manager sees on the calendar that two installers are on leave in the week when the premises' lease must be renewed.

|  |  |
| --- | --- |
| **Identifier** | `calendar-days` |
| **Initiating app** | Business Calendar |
| **Other app** | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Meeting Minutes |
| **Type** | Read-only lookup |
| **Data** | The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | Each day belongs to the app it came from. The calendar does not store it. |
| **Method** | GET /api/suite/agenda?from=&to= ([integration contract](integration.md#agenda-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Any role in both. Only what the person may see in the other app. |
| **Started by** | Automatic when the calendar is open in server mode. |
| **If it fails** | The app that does not answer is named, and the rest of the calendar is shown. |
| **Duplicates** | Nothing is stored. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_AGENDA_URLS in Business Calendar, server mode |
| **Code** | [business-calendar: suite-layer.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/src/services/suite-layer.ts) |
| **Tests** | [business-calendar: suite.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/suite.test.ts), [staff-manager: suite.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/suite.test.ts) |
| **Journeys** | `calendar`, `absence` |

### A room for a meeting

A free meeting room is booked while planning the meeting, and the booking follows when the meeting moves.

*Example:* The steering group is moved from Tuesday to Wednesday: the booking of the room Saimaa moves too, or Meeting Minutes tells that the room is taken.

|  |  |
| --- | --- |
| **Identifier** | `meeting-room` |
| **Initiating app** | Meeting Minutes |
| **Other app** | Office Booking |
| **Type** | Workflow integration, Status lookup |
| **Data** | Free rooms, and a booking with the meeting's time, title and link. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | The booking belongs to Office Booking, which decides whether the room is free. The meeting belongs to Meeting Minutes. |
| **Method** | GET /api/suite/bookings/availability; POST, GET, PUT and DELETE /api/suite/bookings ([integration contract](integration.md#booking-endpoints)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | An editor in Meeting Minutes, employee or admin in Office Booking. The booking is the person's own and follows every booking rule. |
| **Started by** | The person books, moves or cancels. |
| **If it fails** | Meeting Minutes says that the booking did not succeed; the meeting is kept. |
| **Duplicates** | An idempotency key: repeating gives the same booking. A taken time is refused. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_BOOKING_URL in Meeting Minutes |
| **Code** | [meeting-minutes: suite-bookings.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-bookings.ts), [office-booking: SuiteBookings.cs](https://github.com/JSP-IT/office-booking/blob/main/src/OfficeBooking/Suite/SuiteBookings.cs) |
| **Tests** | [meeting-minutes: suite-bookings.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-bookings.test.ts), [office-booking: SuiteBookingsTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/SuiteBookingsTests.cs) |
| **Journeys** | `meeting`, `room` |

### A desk for a newcomer

A newcomer's desk or the room of the first meeting is booked from the onboarding plan.

*Example:* Antti Laine's supervisor books the desk B2 for his first day in his plan.

|  |  |
| --- | --- |
| **Identifier** | `newcomer-desk` |
| **Initiating app** | Employee Onboarding |
| **Other app** | Office Booking |
| **Type** | Workflow integration, Status lookup |
| **Data** | Free desks and rooms, and a booking for a day of the onboarding. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | The booking belongs to Office Booking, the plan to Employee Onboarding. |
| **Method** | GET /api/suite/bookings/availability; POST, GET and DELETE /api/suite/bookings ([integration contract](integration.md#booking-endpoints)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | The person who takes care of the onboarding; employee or admin in Office Booking. The booking is the person's own. |
| **Started by** | The person books or cancels. |
| **If it fails** | The plan says that the booking did not succeed, and nothing else changes. |
| **Duplicates** | An idempotency key: repeating gives the same booking. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_BOOKING_URL in Employee Onboarding |
| **Code** | [employee-onboarding: Booking](https://github.com/JSP-IT/employee-onboarding/blob/main/app/Booking), [office-booking: SuiteBookings.cs](https://github.com/JSP-IT/office-booking/blob/main/src/OfficeBooking/Suite/SuiteBookings.cs) |
| **Tests** | [employee-onboarding: WorkspaceBookingTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/WorkspaceBookingTest.php), [office-booking: SuiteBookingsTests.cs](https://github.com/JSP-IT/office-booking/blob/main/tests/OfficeBooking.Tests/SuiteBookingsTests.cs) |
| **Journeys** | `hr` |

### Products from the price lists

Quotations take products and prices from the price lists, and tell when a price has changed since.

*Example:* The salesperson searches for "cleaning" and adds the weekly cleaning at its list price to the quotation.

|  |  |
| --- | --- |
| **Identifier** | `price-list-products` |
| **Initiating app** | Quotation Calculator |
| **Other app** | Price List Builder |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | Products and services with their prices. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The price list belongs to Price List Builder. The quotation keeps the price of the day it was made. |
| **Method** | GET /api/suite/catalog?q=, ?ids= ([integration contract](integration.md#catalog-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, any role in Price List Builder. |
| **Started by** | The person searches. Price changes are checked when a draft quotation is opened. |
| **If it fails** | A note tells that the price lists cannot be reached; rows are typed by hand. |
| **Duplicates** | Nothing is stored in the price list. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_CATALOG_URL in Quotation Calculator |
| **Code** | [quotation-calculator: PriceListCatalog.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/PriceListCatalog.cs) |
| **Tests** | [quotation-calculator: SuiteCatalogTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteCatalogTests.cs), [quotation-calculator: CatalogPriceCheckTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/CatalogPriceCheckTests.cs) |
| **Journeys** | `prices`, `sale` |

### A contract from a quotation

An accepted quotation becomes a contract draft without typing it again.

*Example:* Koivurinne accepts the renovation of the club room. One button makes the draft in Contract Reminder, with the customer and the sum.

|  |  |
| --- | --- |
| **Identifier** | `contract-draft` |
| **Initiating app** | Quotation Calculator |
| **Other app** | Contract Reminder |
| **Type** | Workflow integration, Historical snapshot |
| **Data** | An accepted quotation: title, number, customer, dates, sum without VAT and a link. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The quotation belongs to Quotation Calculator, the contract to Contract Reminder. |
| **Method** | POST /api/suite/contract-drafts ([integration contract](integration.md#contract-draft-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, the right to add contracts in Contract Reminder. |
| **Started by** | The person makes the draft from an accepted quotation. |
| **If it fails** | A note tells what went wrong; the quotation does not change and the person tries again. |
| **Duplicates** | An idempotency key: one quotation gives one draft. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_CONTRACT_URL in Quotation Calculator |
| **Code** | [quotation-calculator: ContractReminderDrafts.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/ContractReminderDrafts.cs), [contract-reminder: ContractDrafts.php](https://github.com/JSP-IT/contract-reminder/blob/main/app/Drafts/ContractDrafts.php) |
| **Tests** | [quotation-calculator: ContractDraftTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/ContractDraftTests.cs), [contract-reminder: SuiteContractDraftTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteContractDraftTest.php) |
| **Journeys** | `sale` |

### Customer and partner details

A customer that is already in one app is filled in from there instead of typing it again.

*Example:* The project for Koivurinne in JSP-Timesheet gets its customer from the quotations' customers.

|  |  |
| --- | --- |
| **Identifier** | `customer-lookup` |
| **Initiating app** | Quotation Calculator, Contract Reminder, JSP-Timesheet |
| **Other app** | Quotation Calculator, Contract Reminder |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | Name, business ID, contact person, email, phone and address. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | Each app keeps its own copy of what it needs. Later changes are not followed, because there is no common customer register yet. |
| **Method** | GET /api/suite/directory?q= ([integration contract](integration.md#directory-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, the right to edit partners in Contract Reminder, administrator in JSP-Timesheet; any role in the app that is asked. |
| **Started by** | The person searches and picks. |
| **If it fails** | A note tells that the search did not succeed; the details are typed by hand. |
| **Duplicates** | The person picks one; the app keeps the id of the record it came from. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_DIRECTORY_URL in the asking app: one app at a time. In the suite JSP-Timesheet asks Quotation Calculator. |
| **Code** | [quotation-calculator: SuiteDirectory.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/SuiteDirectory.cs), [timesheet: SuiteDirectory.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteDirectory.cs), [contract-reminder: Directory](https://github.com/JSP-IT/contract-reminder/blob/main/app/Directory) |
| **Tests** | [quotation-calculator: SuiteDirectoryTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteDirectoryTests.cs), [timesheet: SuiteDataTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/SuiteDataTests.cs) |
| **Journeys** | `customers`, `projects` |

### Documents that expire

A contract's insurance certificate or a newcomer's safety card is followed in one place, and the app it belongs to shows how it is.

*Example:* The liability insurance of a subcontractor is added from the contract. A month before it ends, the contract shows that it is expiring.

|  |  |
| --- | --- |
| **Identifier** | `expiring-document` |
| **Initiating app** | Contract Reminder, Employee Onboarding |
| **Other app** | Document Expiry Tracker |
| **Type** | Data submission, Status lookup |
| **Data** | A document to follow: title, category, expiry date, the responsible person and a link. Back: whether it is valid, expiring or expired. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | The document and its dates belong to Document Expiry Tracker, the contract and the plan to their own apps. |
| **Method** | GET /api/suite/documents/targets, POST /api/suite/documents, GET /api/suite/documents?ids= ([integration contract](integration.md#document-endpoints)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | The right to edit the contract or the plan; editor or admin in Document Expiry Tracker. |
| **Started by** | The person adds the document. The status is asked when the contract or the plan is opened. |
| **If it fails** | The page tells that the tracker cannot be reached, and shows the last known status or none. |
| **Duplicates** | An idempotency key: adding again gives the same document. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_DOCUMENTS_URL in the sending app |
| **Code** | [contract-reminder: SuiteDocuments.php](https://github.com/JSP-IT/contract-reminder/blob/main/app/Documents/SuiteDocuments.php), [employee-onboarding: NewcomerDocuments.php](https://github.com/JSP-IT/employee-onboarding/blob/main/app/Documents/NewcomerDocuments.php), [document-expiry-tracker: suite_documents.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/suite_documents.go) |
| **Tests** | [contract-reminder: SuiteDocumentsTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteDocumentsTest.php), [employee-onboarding: NewcomerDocumentsTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/NewcomerDocumentsTest.php), [document-expiry-tracker: suite_documents_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/suite_documents_test.go) |
| **Journeys** | `certificates`, `hr` |

### Broken or missing equipment

Broken equipment noted at the end of a shift goes straight to those who look after the equipment.

*Example:* The evening shift reports the broken pallet truck. Equipment Checkout takes it out of use, and nobody borrows it.

|  |  |
| --- | --- |
| **Identifier** | `equipment-problem` |
| **Initiating app** | Handover Log |
| **Other app** | Equipment Checkout |
| **Type** | Read-only lookup, Data submission |
| **Data** | Equipment found by its name or tag; a report that it is broken or missing, with a link to the handover. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | The equipment and the report belong to Equipment Checkout, the handover to Handover Log. |
| **Method** | GET /api/suite/equipment?q=, POST /api/suite/equipment/{id}/problems ([integration contract](integration.md#equipment-endpoints)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Those who can open the submitted handover; user or admin in Equipment Checkout. |
| **Started by** | The person reports the problem. |
| **If it fails** | The report is kept in the handover with the reason and a Try again button. |
| **Duplicates** | An idempotency key: a report is never made twice. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_EQUIPMENT_URL in Handover Log |
| **Code** | [handover-log: EquipmentCheckout.cs](https://github.com/JSP-IT/handover-log/blob/main/src/HandoverLog/Suite/EquipmentCheckout.cs), [equipment-checkout: suite_equipment.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/suite_equipment.go) |
| **Tests** | [handover-log: EquipmentProblemTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/EquipmentProblemTests.cs), [equipment-checkout: suite_equipment_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/suite_equipment_test.go) |
| **Journeys** | `handover` |

### Expected payments in the forecast

The cash flow forecast shows what quotations and contracts are expected to bring in or cost, without typing them.

*Example:* The rent of the premises and the accepted renovation are in the forecast for next month as soon as they are in the other apps.

|  |  |
| --- | --- |
| **Identifier** | `expected-payments` |
| **Initiating app** | Cashflow Planner |
| **Other app** | Quotation Calculator, Contract Reminder |
| **Type** | Read-only lookup |
| **Data** | Expected income of sent and accepted quotations, and the recurring payments of contracts: sum, day and link. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The quotation and the contract belong to their own apps. Cashflow Planner stores only the choices about them, such as leaving one out. |
| **Method** | GET /api/suite/cashflow?from=&to= ([integration contract](integration.md#cashflow-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Any role in Cashflow Planner and in the other app; editors choose what is counted. |
| **Started by** | Automatic when the plan is opened in server mode, and with Refresh. |
| **If it fails** | The last known payments stay, marked with their time. |
| **Duplicates** | Each record has one id and is counted once. A payment also typed by hand is counted twice until one is left out. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_CASHFLOW_URLS in Cashflow Planner, server mode |
| **Code** | [cashflow-planner: suite-cashflow.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/src/services/suite-cashflow.ts), [quotation-calculator: SuiteCashflow.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/SuiteCashflow.cs) |
| **Tests** | [cashflow-planner: suite-cashflow.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/suite-cashflow.test.ts), [quotation-calculator: SuiteCashflowTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteCashflowTests.cs) |
| **Journeys** | `money`, `sale` |

### Counting equipment with a phone

Equipment is counted by its QR labels with a phone, also in a cellar without a network, and the result updates the register.

*Example:* Pekka downloads the list in the office, counts the warehouse and sends the result when he is back. What was not found is marked missing.

|  |  |
| --- | --- |
| **Identifier** | `inventory-count` |
| **Initiating app** | Stock Counter |
| **Other app** | Equipment Checkout |
| **Type** | Historical snapshot, Data submission |
| **Data** | The list of items to count. Back: what was found, missing, on loan or unknown. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | The equipment register belongs to Equipment Checkout. Stock Counter has a copy of the list for one count, and the result until it is sent. |
| **Method** | GET /api/v1/inventory/items, POST /api/v1/inventory/counts ([integration contract](integration.md#inventory-counts-from-stock-counter)) |
| **Sign-in** | The person's own sign-in through the shared sign-in, or an API token made in Equipment Checkout. |
| **Roles** | User or admin in Equipment Checkout. |
| **Started by** | The person downloads the list and sends the result. |
| **If it fails** | The result stays unchanged on the phone and is sent again with the same key. |
| **Duplicates** | An idempotency key fixed at the first try: the same count is recorded once. |
| **Network** | The phone must reach Equipment Checkout, and the shared sign-in if it is used, when downloading and sending. The internet is not needed. |
| **Isolated mode** | With Equipment Checkout isolated, the shared sign-in does not work, but an API token does: it is an inbound connection. |
| **Without a connection** | Counting works without a network between downloading and sending. |
| **Settings** | The address and the sign-in are entered in Stock Counter. Off until then. |
| **Code** | [stock-counter: EquipmentApi.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/main/java/fi/jspit/stockcounter/suite/EquipmentApi.kt), [equipment-checkout: inventory.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/inventory.go) |
| **Tests** | [stock-counter: EquipmentFlowTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/ui/EquipmentFlowTest.kt), [stock-counter: EquipmentRepositoryTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/data/EquipmentRepositoryTest.kt), [equipment-checkout: inventory_test.go](https://github.com/JSP-IT/equipment-checkout/blob/main/internal/web/inventory_test.go) |
| **Journeys** | `phone` |

### Running costs into the forecast

The running costs worked out in Expense Calculator are brought into the cash flow plan from a file.

*Example:* The café plans its costs in Expense Calculator, saves them as CSV and imports the file. A newer file updates the same payments.

|  |  |
| --- | --- |
| **Identifier** | `costs-to-forecast` |
| **Initiating app** | Cashflow Planner |
| **Other app** | Expense Calculator |
| **Type** | Explicit import/export |
| **Data** | The fixed expenses of a scenario, as recurring payments; and back as expenses. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | Each app owns its own figures. The file is a copy of that moment. |
| **Method** | CSV file of Expense Calculator, read and written by both ([README of cashflow-planner](https://github.com/JSP-IT/cashflow-planner#quotation-calculator-and-expense-calculator)) |
| **Sign-in** | None: the person has the file. |
| **Roles** | Editor or admin in server mode; everyone in local mode. |
| **Started by** | The person exports and imports the file. |
| **If it fails** | Rows with problems are listed, and nothing is saved before the person confirms. |
| **Duplicates** | A newer file updates the payments of the earlier import, matched by name. |
| **Network** | None. |
| **Isolated mode** | Works: a file is not a connection. |
| **Without a connection** | Works without a network. |
| **Settings** | None |
| **Code** | [cashflow-planner: expense-calculator.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/src/io/expense-calculator.ts) |
| **Tests** | [cashflow-planner: integrations.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/test/integrations.test.ts), [cashflow-planner: app.spec.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/e2e/app.spec.ts) |

### Quotations into the forecast from a file

Without the shared sign-in, the income from quotations is brought into the cash flow plan from a file.

*Example:* A consultant who plans the cash flow in the browser imports the export file of the quotations.

|  |  |
| --- | --- |
| **Identifier** | `quotations-from-file` |
| **Initiating app** | Cashflow Planner |
| **Other app** | Quotation Calculator |
| **Type** | Explicit import/export |
| **Data** | Accepted and, if wanted, sent quotations as expected income. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The quotation belongs to Quotation Calculator. The plan has a copy of that moment. |
| **Method** | Quotation Calculator's export document (JSON) ([README of cashflow-planner](https://github.com/JSP-IT/cashflow-planner#quotation-calculator-and-expense-calculator)) |
| **Sign-in** | None: the person has the file. |
| **Roles** | Admin in Quotation Calculator to export; editor or admin in server mode to import. |
| **Started by** | The person exports and imports the file. |
| **If it fails** | A file that is not valid is refused, and nothing changes. |
| **Duplicates** | Importing the file again adds only the quotations not imported before. |
| **Network** | None. |
| **Isolated mode** | Works: a file is not a connection. |
| **Without a connection** | Works without a network. |
| **Settings** | None |
| **Code** | [cashflow-planner: quotation-calculator.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/src/io/quotation-calculator.ts) |
| **Tests** | [cashflow-planner: app.spec.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/e2e/app.spec.ts) |
<!-- /appdocs:details -->

## App by app

<!-- appdocs:connections-by-app -->
### Business Checklists

Every connection is optional, and the app works without the others.

**Is used**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Checklist templates and their schedules; Checklists, their items and completion history |
| **Files** | PDF of a checklist (export); CSV of a checklist and of the filtered history (export); No file import in the app itself; the JSON document of the suite's export and import |
| **When another app is away** | The app calls no other business app. Tasks that were sent here stay as checklists; the link to the source does not open. |
| **In isolated mode** | The app works with its own accounts. Other apps cannot send tasks or show its days, and the bell and the dashboard messages are off. |
| **Synchronization** | None between installations or devices. All browsers use the same server. |

### Meeting Minutes

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Topics for a meeting](#topics-for-a-meeting), with Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Business Calendar. The person's coming items in the other app: title, day and link.
- [A room for a meeting](#a-room-for-a-meeting), with Office Booking. Free rooms, and a booking with the meeting's time, title and link.

**Is used**

- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Meetings, their agendas and minutes; Decisions; Action items |
| **Files** | PDF and Markdown of the minutes (export); No file import in the app itself; the JSON document of the suite's export and import |
| **When another app is away** | The dialog names the app that is not reachable and lists the others. A meeting is saved even if its room booking cannot be changed; the booking is shown as out of step with a Try again button. A task's status stays as last known. |
| **In isolated mode** | The app works with its own accounts. Tasks, rooms and topics of other apps are hidden; the links that are there stay. |
| **Synchronization** | None between installations or devices. A room booking follows its meeting one way; a done task marks its action item done once. |

### Office Booking

Every connection is optional, and the app works without the others.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [A room for a meeting](#a-room-for-a-meeting), with Meeting Minutes. Free rooms, and a booking with the meeting's time, title and link.
- [A desk for a newcomer](#a-desk-for-a-newcomer), with Employee Onboarding. Free desks and rooms, and a booking for a day of the onboarding.

|  |  |
| --- | --- |
| **Owns** | Rooms, desks and other bookable resources; Reservations and availability |
| **Files** | exports iCalendar (.ics): one booking, own bookings, a resource; a personal feed address; exports a person's data as JSON; exports and imports the suite's export document (JSON) through the dashboard |
| **When another app is away** | The app calls no other app. A booking made from Meeting Minutes or Employee Onboarding stays here when that app is away. |
| **In isolated mode** | The app works with its own accounts and sends no email. Other apps cannot book, and the calendar feed works inside the network. |
| **Synchronization** | None. Calendar programs read a personal iCalendar feed address; changes made there do not come back. |

### Contract Reminder

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Customer and partner details](#customer-and-partner-details), with Quotation Calculator. Name, business ID, contact person, email, phone and address.
- [Documents that expire](#documents-that-expire), with Document Expiry Tracker. A document to follow: title, category, expiry date, the responsible person and a link. Back: whether it is valid, expiring or expired.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [A contract from a quotation](#a-contract-from-a-quotation), with Quotation Calculator. An accepted quotation: title, number, customer, dates, sum without VAT and a link.
- [Customer and partner details](#customer-and-partner-details), with Quotation Calculator, JSP-Timesheet. Name, business ID, contact person, email, phone and address.
- [Expected payments in the forecast](#expected-payments-in-the-forecast), with Cashflow Planner. Expected income of sent and accepted quotations, and the recurring payments of contracts: sum, day and link.

|  |  |
| --- | --- |
| **Owns** | Contracts and their drafts; Contract deadlines and reminders; Suppliers and other partners on contracts |
| **Files** | Export: contract list as CSV; Export and import: the suite's JSON document contract-reminder-suite-export (through the suite only) |
| **When another app is away** | The form that needs the other app says so after at most 5 seconds and keeps what was typed; everything else works. The last known status stays. |
| **In isolated mode** | The app works with its own accounts and shows its deadlines, but sends no email. Tasks, documents and the customer search are off; links stay. |
| **Synchronization** | None. Records are sent once or looked up; status of sent tasks and documents is read when a contract's page is opened. |

### Document Expiry Tracker

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Documents that expire](#documents-that-expire), with Contract Reminder, Employee Onboarding. A document to follow: title, category, expiry date, the responsible person and a link. Back: whether it is valid, expiring or expired.

|  |  |
| --- | --- |
| **Owns** | Certificates, permits and other expiring documents; Document renewals and their reminders |
| **Files** | CSV export of the filtered document list; PDF status report; JSON export and import through the suite (document-expiry-tracker-suite-export, version 1); SQLite backup |
| **When another app is away** | The page for sending a task shows the app as not reachable right now and nothing is sent. Sent tasks keep the last known status and link. |
| **In isolated mode** | The app works with its own accounts and shows what expires, but sends no email. Tasks are off, and other apps cannot add documents. |
| **Synchronization** | None. A document and its source or task are separate records in each app; only the status of an unfinished task is asked again. |

### Employee Onboarding

Every connection is optional, and the app works without the others.

**Uses**

- [A desk for a newcomer](#a-desk-for-a-newcomer), with Office Booking. Free desks and rooms, and a booking for a day of the onboarding.
- [Documents that expire](#documents-that-expire), with Document Expiry Tracker. A document to follow: title, category, expiry date, the responsible person and a link. Back: whether it is valid, expiring or expired.

**Is used**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Onboarding plans and their tasks; Onboarding confirmations and completion reports; Onboarding templates |
| **Files** | Export: completion report as PDF; Export: a person's or a plan's data as JSON; Export and import: the suite's JSON document employee-onboarding-suite-export (through the suite only) |
| **When another app is away** | Booking and adding documents say so after at most 5 seconds; booked days and typed details are kept. The plan, its tasks and the PDF report work. |
| **In isolated mode** | The app works with its own accounts. Desk bookings and the follow-up of documents are off; links stay. |
| **Synchronization** | None. Bookings and documents are sent once; their status is read when a plan's page is opened. |

### Quotation Calculator

Every connection is optional, and the app works without the others.

**Uses**

- [Products from the price lists](#products-from-the-price-lists), with Price List Builder. Products and services with their prices.
- [A contract from a quotation](#a-contract-from-a-quotation), with Contract Reminder. An accepted quotation: title, number, customer, dates, sum without VAT and a link.
- [Customer and partner details](#customer-and-partner-details), with Contract Reminder. Name, business ID, contact person, email, phone and address.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Customer and partner details](#customer-and-partner-details), with Contract Reminder, JSP-Timesheet. Name, business ID, contact person, email, phone and address.
- [Expected payments in the forecast](#expected-payments-in-the-forecast), with Cashflow Planner. Expected income of sent and accepted quotations, and the recurring payments of contracts: sum, day and link.
- [Quotations into the forecast from a file](#quotations-into-the-forecast-from-a-file), with Cashflow Planner. Accepted and, if wanted, sent quotations as expected income.

|  |  |
| --- | --- |
| **Owns** | Quotations and their revisions; Customers on quotations |
| **Files** | exports a quotation as PDF (Finnish or English); imports a logo (PNG or JPEG); exports and imports the suite's export document (JSON) through the dashboard |
| **When another app is away** | Price List Builder away: no products can be added from it and prices are not checked; rows are typed by hand. Contract Reminder away: no draft is made and trying again is safe; customers are typed by hand. Existing links stay. |
| **In isolated mode** | The app works with its own accounts. Price lists, contract drafts and the customer search are off; rows and customers are typed by hand. |
| **Synchronization** | None. Products and customers are copied once; a draft quotation can check whether a price has changed since. |

### Business Calendar

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, JSP-StaffManager, Meeting Minutes. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Annual activities and their completions |
| **Files** | out: PDF (wheel and activity list); out: iCalendar .ics (RFC 5545) for Outlook, Google Calendar and Apple Calendar; in and out: JSON backup (business-calendar-backup version 1) |
| **When another app is away** | Its deadlines are missing and a note names the app; the others are shown. A task cannot be sent to it, nothing is recorded, and the person can try again. The last known status of sent tasks stays. |
| **In isolated mode** | Local mode works as before, because it connects nowhere. Server mode does not start, because it needs the shared sign-in. |
| **Synchronization** | None. Local mode: each browser has its own plan. Server mode: one shared plan; every record has a version, and a save based on an old version is refused. Unsaved changes are kept in the open page and sent again. |

### Price List Builder

Every connection is optional, and the app works without the others.

**Is used**

- [Products from the price lists](#products-from-the-price-lists), with Quotation Calculator. Products and services with their prices.

|  |  |
| --- | --- |
| **Owns** | Price lists, products and list prices |
| **Files** | out: PDF price list; in and out: CSV of rows (Finnish and English columns); in and out: JSON backup (price-list-builder-backup version 1); in: PNG or JPEG logo |
| **When another app is away** | Price List Builder calls no other app, so nothing changes in it. |
| **In isolated mode** | Local mode works as before, because it connects nowhere. Server mode does not start, because it needs the shared sign-in. |
| **Synchronization** | None. Local mode: each browser has its own data. Server mode: shared data; every record has a version, and a save based on an old version is refused. |

### Equipment Checkout

Every connection is optional, and the app works without the others.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Broken or missing equipment](#broken-or-missing-equipment), with Handover Log. Equipment found by its name or tag; a report that it is broken or missing, with a link to the handover.
- [Counting equipment with a phone](#counting-equipment-with-a-phone), with Stock Counter. The list of items to count. Back: what was found, missing, on loan or unknown.

|  |  |
| --- | --- |
| **Owns** | Equipment and its condition; Loans and returns; Borrowers; Problem reports of equipment; Inventory counts of equipment |
| **Files** | CSV export of equipment, borrowers and loans; CSV import of equipment and borrowers with a preview; QR-code label sheets to print; JSON export and import through the suite (equipment-checkout-suite-export, version 1); SQLite backup |
| **When another app is away** | The app needs no other app. A problem reported from a handover stays with its link even when Handover Log is away. |
| **In isolated mode** | The app works with its own accounts and sends no email or webhooks. Stock Counter can still send counts with an API token, but not with the shared sign-in. |
| **Synchronization** | None. Other systems read the API and hear about changes from webhook events; the register does not fetch data from them. |

### Handover Log

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Broken or missing equipment](#broken-or-missing-equipment), with Equipment Checkout. Equipment found by its name or tag; a report that it is broken or missing, with a link to the handover.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Shift handovers, acknowledgements and amendments; Follow-ups of handovers |
| **Files** | exports handovers as PDF and CSV and follow-ups as CSV; exports a person's data as JSON; exports and imports the suite's export document (JSON) through the dashboard |
| **When another app is away** | Equipment Checkout away: the problem is stored with the reason and can be sent again with one button. A task app away: the follow-up says why and can be sent again. Links stay. |
| **In isolated mode** | The app works with its own accounts and sends no email or webhooks. Equipment problems and tasks are off; the API with its own keys works. |
| **Synchronization** | None. The status of a sent task is asked when the follow-up is looked at, at most once a minute. |

### Cashflow Planner

Every connection is optional, and the app works without the others.

**Uses**

- [Expected payments in the forecast](#expected-payments-in-the-forecast), with Quotation Calculator, Contract Reminder. Expected income of sent and accepted quotations, and the recurring payments of contracts: sum, day and link.
- [Running costs into the forecast](#running-costs-into-the-forecast), with Expense Calculator. The fixed expenses of a scenario, as recurring payments; and back as expenses.
- [Quotations into the forecast from a file](#quotations-into-the-forecast-from-a-file), with Quotation Calculator. Accepted and, if wanted, sent quotations as expected income.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Planned and actual payments; Cash flow scenarios and forecasts |
| **Files** | in and out: CSV of planned payments; in: CSV of actual payments, for example a bank statement; out: CSV of the forecast; in: Expense Calculator CSV and Quotation Calculator JSON; out: Expense Calculator CSV; in and out: JSON backup (cashflow-planner-backup version 1); out: printed report, PDF through the browser's print dialog |
| **When another app is away** | The payments it gave last stay in the forecast, marked last known with their time. |
| **In isolated mode** | Local mode works as before, because it connects nowhere. Server mode does not start, because it needs the shared sign-in. |
| **Synchronization** | None. Local mode: each browser has its own plan. Server mode: one shared plan; every record has a version, and a change based on an old version is refused as a whole. |

### JSP-StaffManager

Every connection is optional, and the app works without the others.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Employees and the staff directory; Teams and supervisors; Employments; Absences and leave balances |
| **Files** | People and approved absences as CSV, out; Everything about a person as JSON, out; Suite export and import document (JSON), both ways |
| **When another app is away** | Uses no other app. |
| **In isolated mode** | The app works with its own accounts. The bell, the dashboard and the shared sign-in are off. |
| **Synchronization** | None. Others read the absences when they need them, and nothing is copied back. |

### JSP-Timesheet

Every connection is optional, and the app works without the others.

**Uses**

- [Customer and partner details](#customer-and-partner-details), with Quotation Calculator, Contract Reminder. Name, business ID, contact person, email, phone and address.

|  |  |
| --- | --- |
| **Owns** | Working time entries; Weekly approvals; Projects for working time; Customers of working time projects |
| **Files** | A week as CSV and PDF, out; Everything about a person as JSON, out; Suite export and import document (JSON), both ways |
| **When another app is away** | The customer search says that the other app does not answer, and the customer can be typed. |
| **In isolated mode** | The app works with its own accounts. The customer search, the bell and the shared sign-in are off. |
| **Synchronization** | None. A customer is copied once, and later changes in either app stay there. |

### Expense Calculator

Every connection is optional, and the app works without the others.

**Is used**

- [Running costs into the forecast](#running-costs-into-the-forecast), with Cashflow Planner. The fixed expenses of a scenario, as recurring payments; and back as expenses.

|  |  |
| --- | --- |
| **Owns** | Cost and break-even scenarios |
| **Files** | Expenses as CSV, both ways; Scenario and comparison summaries as PDF, out |
| **When another app is away** | Cashflow Planner is not contacted. The CSV file waits until the person imports it. |
| **Synchronization** | None. Two computers have separate data. |

### CSV Excel Toolbox

**No connections to other apps.** It works with any CSV and Excel files, also those that the other apps export, but nothing in it is made for a certain app.

|  |  |
| --- | --- |
| **Owns** | none |
| **Files** | Reads CSV, TSV, TXT, XLSX and XLSM; Writes CSV and XLSX; Imports and exports presets as JSON |
| **Synchronization** | None. |

### Stock Counter

Every connection is optional, and the app works without the others.

**Uses**

- [Counting equipment with a phone](#counting-equipment-with-a-phone), with Equipment Checkout. The list of items to count. Back: what was found, missing, on loan or unknown.

|  |  |
| --- | --- |
| **Owns** | Stock counts made from a product list; An equipment count until it has been sent |
| **Files** | Product lists as CSV, in; Discrepancy report as CSV, out |
| **When another app is away** | Without Equipment Checkout a new list cannot be downloaded. A finished count stays fixed on the phone, and Try sending again sends the same request. |
| **Synchronization** | None. The equipment list is downloaded once, and the result is sent once, one way. |

### JSP-MileageTracker

**No connections to other apps.** The mileage log is for one person and has nowhere to send journeys yet; they come out as CSV.

|  |  |
| --- | --- |
| **Owns** | Vehicles and odometer readings; Journeys; Compensation rates |
| **Files** | Journeys of a month or a year as CSV, out only |
| **Synchronization** | None. Each device has its own log, and logs cannot be merged. |
<!-- /appdocs:connections-by-app -->

## Computers and phones

A desktop or phone app can use another app's interface **without a server of its own**. It works alone and keeps its data on the device, and
the person may set up a connection: sign in to the other app, get a chosen list, send a result, or exchange a file. The connection is
off until then, can be turned off, and its lack never stops the app's main work.

**Stock Counter with Equipment Checkout is the model:**

1. Without a connection, Stock Counter counts from any CSV product list. No account, no network.
2. The person gives the address of Equipment Checkout and signs in, or enters an API token.
3. The phone gets the list for one count. The count itself needs no network.
4. The person sends the result. If the network breaks, the same request is sent again and is recorded once.
5. Turning the connection off removes the sign-in from the phone, and counting from CSV files goes on.

JSP-MileageTracker and the planned Field Reporting could have connections of this kind. **They have none now.**

## Potential future integrations

**None of these exists.** They are ideas that have been thought through, so that a later decision starts from the right place. Many need
an app that does not exist yet (*planned*). Before building one, go through the [checklist](new-app-checklist.md).

| Integration | Benefit | Direction and owner | Method | Needs | Work |
| --- | --- | --- | --- | --- | --- |
| JSP-StaffManager → Employee Onboarding | A new employee's name, team and first day are picked instead of typed | Read by Employee Onboarding; the person belongs to JSP-StaffManager, the plan to Employee Onboarding | Read-only lookup when the plan is made | A staff directory endpoint in the contract | Small |
| Quotation Calculator → JSP-Timesheet | An accepted quotation becomes a project for the hours | Sent once; the project belongs to JSP-Timesheet until Project Management exists | Submission with an idempotency key, as with contract drafts | A project endpoint | Small |
| JSP-MileageTracker → Travel Expenses | Chosen journeys become a claim without typing | Sent by the person; the journeys belong to JSP-MileageTracker, the claim to Travel Expenses | Submission of a snapshot; a CSV file does for the beginning | Travel Expenses (*planned*), an optional sign-in in the app | Medium |
| JSP-MileageTracker → Invoicing | Customer visits are invoiced by the kilometre | Sent once; the invoice row belongs to Invoicing | Submission or CSV | Invoicing (*planned*) | Medium |
| JSP-MileageTracker → Project Management | A project's driving is seen in its costs | Sent once; the project belongs to Project Management | Submission or CSV | Project Management (*planned*) | Medium |
| JSP-Timesheet → Invoicing | Approved hours become invoice rows | Read by Invoicing; the hours belong to JSP-Timesheet, the invoice to Invoicing | Lookup of approved weeks, kept as a snapshot | Invoicing (*planned*); a mark on hours that have been invoiced | Medium |
| JSP-Timesheet → Project Management | Used hours beside the plan | Read by Project Management | Read-only lookup | Project Management (*planned*); moving the ownership of projects | Medium |
| JSP-StaffManager → Shift Planner | Shifts take teams and absences into account | Read by Shift Planner; the absences belong to JSP-StaffManager | Read-only lookup | Shift Planner (*planned*); the agenda endpoint already gives absences | Medium |
| Customer Management → Quotation Calculator | One customer register for everyone | Read by the others; the customers would belong to Customer Management | The [directory endpoint](integration.md#directory-endpoint), which exists | Customer Management (*planned*); a step that moves today's customers | Large, because of the move |
| Quotation Calculator → Invoicing | An accepted quotation becomes an invoice | Sent once; the invoice belongs to Invoicing | Submission with an idempotency key | Invoicing (*planned*) | Medium |
| Project Management → Invoicing | A project's stages are invoiced as agreed | Read by Invoicing | Lookup, kept as a snapshot | Both (*planned*) | Large |
| Field Reporting → Business Checklists | Follow-ups of a site visit become tasks | Sent by the person; the report belongs to Field Reporting, the task to Business Checklists | The [task endpoints](integration.md#task-endpoints), which exist | Field Reporting (*planned*) | Small after the app |
| Field Reporting → Work Orders | A report closes or opens a work order | Sent by the person; the order belongs to Work Orders | Submission with a version check | Both (*planned*) | Medium |
| Work Orders → Maintenance Log | Finished work is written into the history of the machine | Sent once; the history belongs to Maintenance Log | Submission | Both (*planned*); the border with Equipment Checkout | Medium |
| Work Orders → Invoicing | Finished work is invoiced | Read by Invoicing | Lookup, kept as a snapshot | Both (*planned*) | Medium |
| Service Requests → Work Orders | A request becomes a work order, and the customer sees how it goes | Sent once, and the status asked; each belongs to its own app | Submission and status lookup, as with tasks | Both (*planned*) | Medium |

Checked and left out of the list, because it exists: a customer from Quotation Calculator to JSP-Timesheet, and absences from
JSP-StaffManager to Business Calendar.
