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
| Quotation → project → hours → invoice | An accepted quotation becomes a planned project with its budget and tasks, and the same project is opened in Timesheet when the person chooses it. The hours are recorded there and approved each week. The approved hours or the rows of the quotation become an invoice draft, which a person checks and issues. Timesheet shows the approved hours that are not on an invoice yet. | Project in Project Management; hours in Timesheet; invoice and payments in Invoicing; the forecast in Cashflow Planner counts the sale once | `delivery` |
| One customer in every app | A new customer is added to Customer Management. The quotation, the contract, the project and the invoice take the details from there, and the customer's page shows them all. | Customer in Customer Management; each document keeps the details it was made with | `register`, `customers` |
| Meeting → room → follow-up | The secretary adds topics from the other apps, books the room and sends the action items as tasks. | Minutes in Meeting Minutes; reservation in Office Booking; tasks in Business Checklists | `meeting`, `room`, `tasks`, `task` |
| A newcomer's first day | The supervisor makes the plan, books a desk and adds the safety card with its expiry date. | Plan in Employee Onboarding; reservation in Office Booking; document in Document Expiry Tracker | `hr` |
| Contract → its certificates | The person in charge of the contract adds the insurance certificate that it requires. Before it expires, the contract shows it, and the renewal can go as a task to Business Checklists. | Contract in Contract Reminder; certificate in Document Expiry Tracker; task in Business Checklists | `certificates`, `tasks` |
| Counting the equipment | A person downloads the list to the phone, counts without a network and sends the result. The equipment manager looks for what was not found. | Inventory count and the missing items in Equipment Checkout | `phone` |
| Broken equipment at the end of a shift | The shift writes the handover and reports the equipment from it. | Handover in Handover Log; problem report in Equipment Checkout | `handover` |
| Counting the stock | A person counts on the phone and saves the differences as a file. The supervisor imports it, and each becomes a task for the one who finds out why. | Count on the phone; tasks in Business Checklists | – |
| Journeys for a project | Customers and projects are exported to a file and imported on the phone. The driver picks them for the journeys. | Journeys in Mileage Tracker, with the names of that moment | – |
| Running costs → cash flow | The owner works out the costs in Expense Calculator, saves them as CSV and imports the file. | Cost scenario on the computer; planned payments in Cashflow Planner | – |
| Absences on the calendar | An employee asks for leave and the supervisor approves it. The approved days show on the calendar of those who may see them. | Absence in Staff Manager; the calendar stores nothing | `absence` |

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
#### Tasks and meetings

| Uses ↓ / is used → | Business Checklists | Employee Onboarding | Office Booking | Meeting Minutes | Business Calendar | Staff Manager |
| --- | :-: | :-: | :-: | :-: | :-: | :-: |
| **Meeting Minutes** | task ⇄<br>topic ← | task ⇄<br>topic ← | topic ←<br>room ⇄ |  | topic ← | topic ← |
| **Contract Reminder** | task ⇄ | task ⇄ |  |  |  |  |
| **Document Expiry Tracker** | task ⇄ | task ⇄ |  |  |  |  |
| **Employee Onboarding** |  |  | desk ⇄ |  |  | new employees ← |
| **Business Calendar** | task ⇄<br>day ← | task ⇄<br>day ← | day ← | day ← |  | day ← |
| **Handover Log** | task ⇄ | task ⇄ |  |  |  |  |
| **Timesheet** |  |  |  |  |  | absences ← |
| **Customer Management** |  |  |  | records ← |  |  |
| **Project Management** | task ⇄ | task ⇄ |  |  |  | people ← |
| **Stock Counter** | file → |  |  |  |  |  |

#### Customers, sales and money

| Uses ↓ / is used → | Customer Management | Quotation Calculator | Contract Reminder | Invoicing | Price List Builder | Cashflow Planner | Expense Calculator |
| --- | :-: | :-: | :-: | :-: | :-: | :-: | :-: |
| **Meeting Minutes** | customer ← | topic ←<br>customer ← | topic ←<br>customer ← | topic ← |  | topic ← |  |
| **Contract Reminder** | customer ← | customer ← |  | invoice draft →<br>invoiced payments ← |  |  |  |
| **Quotation Calculator** | customer ← |  | contract draft →<br>customer ← | invoice draft → | product ← |  |  |
| **Business Calendar** |  | day ← | day ← | day ← |  | day ← |  |
| **Cashflow Planner** |  | payment ←<br>file ← | payment ← | payment ←<br>recorded payment ← |  |  | file ⇄ |
| **Timesheet** | customer ← | customer ← | customer ← | invoiced hours ← |  |  |  |
| **Customer Management** |  | customer ←<br>records ← | customer ←<br>records ← | records ← |  |  |  |
| **Project Management** | customer ← | customer ← | customer ← | invoices ← |  |  |  |
| **Invoicing** | customer ← | customer ← | customer ← |  | product ← |  |  |
| **Expense Calculator** |  | file → |  |  |  |  |  |
| **CSV and Excel Toolbox** |  |  |  |  | file → | file → | file → |
| **Mileage Tracker** |  |  |  | file → |  |  |  |

#### Projects, hours and journeys

| Uses ↓ / is used → | Project Management | Timesheet | Mileage Tracker |
| --- | :-: | :-: | :-: |
| **Meeting Minutes** | topic ←<br>project ← |  |  |
| **Quotation Calculator** | project draft → | project → |  |
| **Business Calendar** | day ← |  |  |
| **Timesheet** | project ← |  | file → |
| **Customer Management** | records ← |  | file → |
| **Project Management** |  | hours ← | file → |
| **Invoicing** | project ← | billable hours ← |  |
| **CSV and Excel Toolbox** |  |  | file → |

#### Documents, equipment, stock and shifts

| Uses ↓ / is used → | Document Expiry Tracker | Equipment Checkout | Stock Counter | Handover Log |
| --- | :-: | :-: | :-: | :-: |
| **Meeting Minutes** | topic ← | topic ← |  | topic ← |
| **Contract Reminder** | certificate ⇄ |  |  |  |
| **Employee Onboarding** | certificate ⇄ |  |  |  |
| **Business Calendar** | day ← | day ← |  | day ← |
| **Handover Log** |  | problem ⇄ |  |  |
| **CSV and Excel Toolbox** |  | file → | file → |  |
| **Stock Counter** |  | count ⇄ |  |  |
<!-- /appdocs:who-uses-whom -->

## Every app

<!-- appdocs:all-apps -->
| Application | Uses | Is used by | Files | In the dashboard |
| --- | --- | --- | --- | --- |
| [Business Checklists](https://github.com/JSP-IT/business-checklists) | – | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management, Stock Counter | PDF of a checklist (export); CSV of a checklist and of the filtered history (export); Follow-up tasks of a stock count from Stock Counter (JSON), in (from version 0.10.0); Corrective actions of a security review from Security Audit Toolkit, which is not part of the suite (JSON), in (from version 0.11.0); The JSON document of the suite's export and import, both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Meeting Minutes](https://github.com/JSP-IT/meeting-minutes) | Business Checklists, Employee Onboarding, Office Booking, Contract Reminder, Document Expiry Tracker, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Business Calendar, Project Management, Invoicing, Customer Management | Business Calendar, Customer Management | PDF and Markdown of the minutes (export); Draft minutes from AI Workflow Toolkit, which is not part of the suite (JSON), in (from version 0.13.0); The JSON document of the suite's export and import, both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Office Booking](https://github.com/JSP-IT/office-booking) | – | Meeting Minutes, Business Calendar, Employee Onboarding | exports iCalendar (.ics): one booking, own bookings, a resource; a personal feed address; exports a person's data as JSON; exports and imports the suite's export document (JSON) through the dashboard | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Contract Reminder](https://github.com/JSP-IT/contract-reminder) | Business Checklists, Employee Onboarding, Invoicing, Customer Management, Quotation Calculator, Document Expiry Tracker | Meeting Minutes, Business Calendar, Quotation Calculator, Customer Management, Timesheet, Project Management, Invoicing, Cashflow Planner | Export: contract list as CSV; Export and import: the suite's JSON document contract-reminder-suite-export (through the suite only) | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Document Expiry Tracker](https://github.com/JSP-IT/document-expiry-tracker) | Business Checklists, Employee Onboarding | Meeting Minutes, Business Calendar, Contract Reminder, Employee Onboarding | CSV export of the filtered document list; PDF status report; JSON export and import through the suite (document-expiry-tracker-suite-export, version 1); SQLite backup | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Employee Onboarding](https://github.com/JSP-IT/employee-onboarding) | Office Booking, Staff Manager, Document Expiry Tracker | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management | Export: completion report as PDF; Export: a person's or a plan's data as JSON; Export and import: the suite's JSON document employee-onboarding-suite-export (through the suite only) | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Quotation Calculator](https://github.com/JSP-IT/quotation-calculator) | Price List Builder, Contract Reminder, Project Management, Timesheet, Invoicing, Customer Management | Meeting Minutes, Business Calendar, Customer Management, Contract Reminder, Timesheet, Project Management, Invoicing, Cashflow Planner, Expense Calculator | exports a quotation as PDF (Finnish or English); imports a logo (PNG or JPEG); exports and imports the suite's export document (JSON) through the dashboard; imports unit costs of Expense Calculator (JSON), from version 0.13.0; opens a quotation draft of AI Workflow Toolkit, which is not part of the suite (JSON), from version 0.15.0 | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Business Calendar](https://github.com/JSP-IT/business-calendar) | Business Checklists, Employee Onboarding, Office Booking, Contract Reminder, Document Expiry Tracker, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Meeting Minutes, Project Management, Invoicing | Meeting Minutes | out: PDF (wheel and activity list); out: iCalendar .ics (RFC 5545) for Outlook, Google Calendar and Apple Calendar; in and out: JSON backup (business-calendar-backup version 1) | shared sign-in, figures, today, calendar, bell in the app, example data, moving to another server |
| [Price List Builder](https://github.com/JSP-IT/price-list-builder) | – | Quotation Calculator, Invoicing, CSV and Excel Toolbox | out: PDF price list; in and out: CSV of rows (Finnish and English columns); in and out: JSON backup (price-list-builder-backup version 1); in: PNG or JPEG logo | shared sign-in, figures, today, bell in the app, example data, moving to another server |
| [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | – | Meeting Minutes, Business Calendar, Handover Log, Stock Counter, CSV and Excel Toolbox | CSV export of equipment, borrowers and loans; CSV import of equipment and borrowers with a preview; QR-code label sheets to print; JSON export and import through the suite (equipment-checkout-suite-export, version 1); SQLite backup | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Handover Log](https://github.com/JSP-IT/handover-log) | Business Checklists, Employee Onboarding, Equipment Checkout | Meeting Minutes, Business Calendar | exports handovers as PDF and CSV and follow-ups as CSV; exports a person's data as JSON; exports and imports the suite's export document (JSON) through the dashboard | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Cashflow Planner](https://github.com/JSP-IT/cashflow-planner) | Quotation Calculator, Contract Reminder, Invoicing, Expense Calculator | Meeting Minutes, Business Calendar, CSV and Excel Toolbox | in and out: CSV of planned payments; in: CSV of actual payments, for example a bank statement; out: CSV of the forecast; in: Expense Calculator CSV and Quotation Calculator JSON; out: Expense Calculator CSV; in and out: JSON backup (cashflow-planner-backup version 1); out: printed report, PDF through the browser's print dialog | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Staff Manager](https://github.com/JSP-IT/staff-manager) | – | Meeting Minutes, Business Calendar, Project Management, Timesheet, Employee Onboarding | People and approved absences as CSV, out; Everything about a person as JSON, out; Suite export and import document (JSON), both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Timesheet](https://github.com/JSP-IT/timesheet) | Customer Management, Quotation Calculator, Contract Reminder, Project Management, Invoicing, Staff Manager, Mileage Tracker | Quotation Calculator, Project Management, Invoicing | A week as CSV and PDF, out; Everything about a person as JSON, out; Project reference file with the chosen projects for Mileage Tracker (JSON), out (from version 0.3.0, with single sign-on); Suite export and import document (JSON), both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Customer Management](https://github.com/JSP-IT/customer-management) | Quotation Calculator, Contract Reminder, Project Management, Invoicing, Meeting Minutes, Mileage Tracker | Quotation Calculator, Contract Reminder, Timesheet, Meeting Minutes, Project Management, Invoicing | Customers and their main contacts as CSV, both ways; Customers from the export documents of Quotation Calculator, Contract Reminder and Timesheet, in; Project reference file with the chosen customers for Mileage Tracker (JSON), out; Suite export and import document (JSON), both ways | shared sign-in, figures, today, bell in the app, example data, moving to another server |
| [Project Management](https://github.com/JSP-IT/project-management) | Business Checklists, Employee Onboarding, Customer Management, Quotation Calculator, Contract Reminder, Staff Manager, Timesheet, Invoicing, Mileage Tracker | Meeting Minutes, Business Calendar, Quotation Calculator, Customer Management, Timesheet, Invoicing | Projects and tasks as CSV, out; A project as a printed page, PDF through the browser's print dialog; Project reference file with the chosen projects for Mileage Tracker (JSON), out; Corrective actions of a security review from Security Audit Toolkit, which is not part of the suite (JSON), in (from version 0.3.0); Backup file of the app (JSON), both ways; Suite export and import document (JSON), both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Invoicing](https://github.com/JSP-IT/invoicing) | Price List Builder, Customer Management, Quotation Calculator, Contract Reminder, Project Management, Timesheet | Meeting Minutes, Business Calendar, Quotation Calculator, Contract Reminder, Customer Management, Timesheet, Project Management, Cashflow Planner, Mileage Tracker | Invoices and credit notes as PDF in Finnish or English, out; Invoices and payments of a period as CSV for accounting, out; Journeys made for customers, from Mileage Tracker (JSON), in (from version 0.3.0); Suite export and import document (JSON), both ways | shared sign-in, figures, today, calendar, notifications, bell in the app, example data, moving to another server |
| [Expense Calculator](https://github.com/JSP-IT/expense-calculator) | Quotation Calculator | Cashflow Planner, CSV and Excel Toolbox | Expenses as CSV, both ways; Scenario and comparison summaries as PDF, out; Unit and hourly costs for Quotation Calculator (JSON), out (from version 0.2.0) | download page |
| [CSV and Excel Toolbox](https://github.com/JSP-IT/csv-excel-toolbox) | Mileage Tracker, Stock Counter, Price List Builder, Cashflow Planner, Expense Calculator, Equipment Checkout | – | Reads CSV, TSV, TXT, XLSX and XLSM; Writes CSV and XLSX; Imports and exports presets as JSON; Writes the import files of six apps with ready templates (from version 0.3.0) | download page |
| [Stock Counter](https://github.com/JSP-IT/stock-counter) | Equipment Checkout, Business Checklists | CSV and Excel Toolbox | Product lists as CSV, in; Discrepancy report as CSV, out; Chosen differences of a product count as follow-up tasks for Business Checklists (JSON), out (from version 0.3.0) | download page, shared sign-in |
| [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | Invoicing | Customer Management, Project Management, Timesheet, CSV and Excel Toolbox | Journeys of a month or a year as CSV, out; Journeys made for customers and projects, for Invoicing (JSON), out (from version 0.3.0); Journeys as CSV, in (from version 0.2.0); Customers and projects from a project reference file (JSON), in (from version 0.2.0); Backup of everything (JSON), both ways (from version 0.2.0) | download page |
<!-- /appdocs:all-apps -->

Timesheet gives a person's own weeks that are not submitted yet, for Today and the person's calendar subscription; they
are not offered to Business Calendar or Meeting Minutes. Price List Builder has neither dates nor notifications: a price
list's period of validity is a text on the document. Customer Management has nothing with a date to come. **Expense Calculator, CSV and
Excel Toolbox and Mileage Tracker** are in the suite as downloads, and only files go between them and the other apps.

## How the connections work

Who asks is a different thing from where the information goes: Cashflow Planner asks, and the information comes to it.

<!-- appdocs:technical -->
| Initiating app | Data source | Data destination | Method | Purpose | Status |
| --- | --- | --- | --- | --- | --- |
| Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management | Business Checklists, Employee Onboarding; the answer or status back | GET /api/suite/tasks/targets, POST /api/suite/tasks, GET /api/suite/tasks?ids= | [Follow-ups as tasks](#follow-ups-as-tasks) | ✅ Supported |
| Meeting Minutes | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Business Calendar, Project Management, Invoicing | Meeting Minutes | GET /api/suite/agenda?from=&to= | [Topics for a meeting](#topics-for-a-meeting) | ✅ Supported |
| Business Calendar | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Meeting Minutes, Project Management, Invoicing | Business Calendar | GET /api/suite/agenda?from=&to= | [Other apps' days on the calendar](#other-apps-days-on-the-calendar) | ✅ Supported |
| Meeting Minutes | Meeting Minutes | Office Booking; the answer or status back | GET /api/suite/bookings/availability; POST, GET, PUT and DELETE /api/suite/bookings | [A room for a meeting](#a-room-for-a-meeting) | ✅ Supported |
| Employee Onboarding | Employee Onboarding | Office Booking; the answer or status back | GET /api/suite/bookings/availability; POST, GET and DELETE /api/suite/bookings | [A desk for a newcomer](#a-desk-for-a-newcomer) | ✅ Supported |
| Quotation Calculator, Invoicing | Price List Builder | Quotation Calculator, Invoicing | GET /api/suite/catalog?q=, ?ids= | [Products from the price lists](#products-from-the-price-lists) | ✅ Supported |
| Quotation Calculator | Quotation Calculator | Contract Reminder | POST /api/suite/contract-drafts | [A contract from a quotation](#a-contract-from-a-quotation) | ✅ Supported |
| Quotation Calculator | Quotation Calculator | Project Management | POST /api/suite/project-drafts | [Quotation to project](#quotation-to-project) | ✅ Supported |
| Quotation Calculator | Quotation Calculator | Timesheet | POST /api/suite/time-projects | [Quotation project to Timesheet](#quotation-project-to-timesheet) | ✅ Supported |
| Quotation Calculator | Quotation Calculator | Invoicing | POST /api/suite/invoice-drafts | [Quotation to invoice](#quotation-to-invoice) | ✅ Supported |
| Contract Reminder | Contract Reminder | Invoicing | POST /api/suite/invoice-drafts | [Contract to invoice](#contract-to-invoice) | ✅ Supported |
| Customer Management, Quotation Calculator, Contract Reminder, Timesheet, Meeting Minutes, Project Management, Invoicing | Customer Management, Quotation Calculator, Contract Reminder | Customer Management, Quotation Calculator, Contract Reminder, Timesheet, Meeting Minutes, Project Management, Invoicing | GET /api/suite/directory?q=, ?ids= | [Customer and partner details](#customer-and-partner-details) | ✅ Supported |
| Customer Management | Quotation Calculator, Contract Reminder, Project Management, Invoicing, Meeting Minutes | Customer Management | GET /api/suite/customer-records?customer=&businessId= | [Everything about a customer](#everything-about-a-customer) | ✅ Supported |
| Project Management | Staff Manager | Project Management | GET /api/suite/people?q=, ?ids= | [People for a project](#people-for-a-project) | ✅ Supported |
| Timesheet, Meeting Minutes, Invoicing | Project Management | Timesheet, Meeting Minutes, Invoicing | GET /api/suite/projects?q=, ?ids= | [The project of hours, meetings and invoices](#the-project-of-hours-meetings-and-invoices) | ✅ Supported |
| Project Management | Timesheet | Project Management | GET /api/suite/project-hours?ids= | [Hours of a project](#hours-of-a-project) | ✅ Supported |
| Invoicing | Timesheet | Invoicing | GET /api/suite/billable-time?from=&to=, ?ids= | [Approved hours to an invoice](#approved-hours-to-an-invoice) | ✅ Supported |
| Timesheet | Invoicing | Timesheet | GET /api/suite/invoiced-time?from=&to= | [Hours that have been invoiced](#hours-that-have-been-invoiced) | ✅ Supported |
| Timesheet | Staff Manager | Timesheet | GET /api/suite/absences?from=&to=&email= | [Absences in the week of Timesheet](#absences-in-the-week-of-timesheet) | ✅ Supported |
| Employee Onboarding | Staff Manager | Employee Onboarding | GET /api/suite/newcomers?from=&to= | [Onboarding plan of a new employee](#onboarding-plan-of-a-new-employee) | ✅ Supported |
| Contract Reminder | Invoicing | Contract Reminder | GET /api/suite/source-invoices?app=&id= | [Payments that have been invoiced](#payments-that-have-been-invoiced) | ✅ Supported |
| Project Management | Invoicing | Project Management | GET /api/suite/project-invoices?ids= | [Invoices of a project](#invoices-of-a-project) | ✅ Supported |
| Contract Reminder, Employee Onboarding | Contract Reminder, Employee Onboarding | Document Expiry Tracker; the answer or status back | GET /api/suite/documents/targets, POST /api/suite/documents, GET /api/suite/documents?ids= | [Documents that expire](#documents-that-expire) | ✅ Supported |
| Handover Log | Handover Log | Equipment Checkout; the answer or status back | GET /api/suite/equipment?q=, POST /api/suite/equipment/{id}/problems | [Broken or missing equipment](#broken-or-missing-equipment) | ✅ Supported |
| Cashflow Planner | Quotation Calculator, Contract Reminder, Invoicing | Cashflow Planner | GET /api/suite/cashflow?from=&to= | [Expected payments in the forecast](#expected-payments-in-the-forecast) | ✅ Supported |
| Cashflow Planner | Invoicing | Cashflow Planner | GET /api/suite/recorded-payments?from=&to= | [Recorded payments as actual payments](#recorded-payments-as-actual-payments) | ✅ Supported |
| Stock Counter | Stock Counter | Equipment Checkout; the answer or status back | GET /api/v1/inventory/items, POST /api/v1/inventory/counts | [Counting equipment with a phone](#counting-equipment-with-a-phone) | ✅ Supported |
| Cashflow Planner | Cashflow Planner | Expense Calculator; the answer or status back | CSV file of Expense Calculator, read and written by both | [Running costs into the forecast](#running-costs-into-the-forecast) | ✅ Supported |
| Cashflow Planner | Quotation Calculator | Cashflow Planner | Quotation Calculator's export document (JSON) | [Quotations into the forecast from a file](#quotations-into-the-forecast-from-a-file) | ✅ Supported |
| Stock Counter | Stock Counter | Business Checklists | JSON file stock-counter-discrepancy-tasks, version 1, written by Stock Counter and read by Business Checklists | [Differences of a stock count as tasks](#differences-of-a-stock-count-as-tasks) | ✅ Supported |
| Expense Calculator | Expense Calculator | Quotation Calculator | JSON file of unit costs, version 1 | [Unit costs into a quotation](#unit-costs-into-a-quotation) | ✅ Supported |
| Customer Management, Project Management, Timesheet | Customer Management, Project Management, Timesheet | Mileage Tracker | JSON file business-suite/project-references, version 1 | [Customers and projects for journeys](#customers-and-projects-for-journeys) | ✅ Supported |
| Mileage Tracker | Mileage Tracker | Invoicing | JSON file business-suite/customer-journeys, version 1 | [Journeys on an invoice](#journeys-on-an-invoice) | ✅ Supported |
| CSV and Excel Toolbox | CSV and Excel Toolbox | Mileage Tracker, Stock Counter, Price List Builder, Cashflow Planner, Expense Calculator, Equipment Checkout | CSV file in the import format of the app | [Any table into an app](#any-table-into-an-app) | ✅ Supported |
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
| **Initiating app** | Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management |
| **Other app** | Business Checklists, Employee Onboarding |
| **Type** | Workflow integration, Status lookup |
| **Data** | A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done. |
| **Direction of the data** | To the other app, and an answer or status back when asked |
| **Owner** | The task belongs to the app that received it; the meeting, contract, document, activity, handover or project task to the app that sent it. |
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
| **Code** | [meeting-minutes: suite-tasks.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-tasks.ts), [document-expiry-tracker: client.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/suitetasks/client.go), [handover-log: SuiteTasks.cs](https://github.com/JSP-IT/handover-log/blob/main/src/HandoverLog/Suite/SuiteTasks.cs), [business-calendar: suite-tasks.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/src/services/suite-tasks.ts), [contract-reminder: Tasks](https://github.com/JSP-IT/contract-reminder/blob/main/app/Tasks), [business-checklists: suite-tasks.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/src/services/suite-tasks.ts), [employee-onboarding: Api](https://github.com/JSP-IT/employee-onboarding/blob/main/app/Http/Controllers/Api), [project-management: sent-tasks.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/services/sent-tasks.ts) |
| **Tests** | [meeting-minutes: suite-tasks.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-tasks.test.ts), [document-expiry-tracker: tasks_test.go](https://github.com/JSP-IT/document-expiry-tracker/blob/main/internal/web/tasks_test.go), [handover-log: FollowUpTaskTests.cs](https://github.com/JSP-IT/handover-log/blob/main/tests/HandoverLog.Tests/FollowUpTaskTests.cs), [contract-reminder: SuiteTasksTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteTasksTest.php), [employee-onboarding: SuiteTaskTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/SuiteTaskTest.php), [business-checklists: sso.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/sso.test.ts), [project-management: connections.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/connections.test.ts) |
| **Journeys** | `tasks`, `task`, `project`, `document`, `yearplan` |

### Topics for a meeting

Coming deadlines, bookings and other matters of the other apps are picked as topics of a meeting's agenda.

*Example:* Before the monthly meeting, the contract that must be renewed by the end of the month is added to the agenda from Contract Reminder.

|  |  |
| --- | --- |
| **Identifier** | `meeting-topics` |
| **Initiating app** | Meeting Minutes |
| **Other app** | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Business Calendar, Project Management, Invoicing |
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
| **Code** | [meeting-minutes: suite-calls.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-calls.ts), [project-management: items.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/suite/items.ts), [invoicing: SuiteReader.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteReader.cs) |
| **Tests** | [meeting-minutes: suite-agenda-topics.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-agenda-topics.test.ts), [project-management: suite.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/suite.test.ts), [invoicing: SuiteReadTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteReadTests.cs) |
| **Journeys** | `meeting`, `minutes` |

### Other apps' days on the calendar

Every app's deadlines, and who is away, are seen on one business year.

*Example:* The office manager sees on the calendar that two installers are on leave in the week when the premises' lease must be renewed.

|  |  |
| --- | --- |
| **Identifier** | `calendar-days` |
| **Initiating app** | Business Calendar |
| **Other app** | Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Meeting Minutes, Project Management, Invoicing |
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
| **Code** | [business-calendar: suite-layer.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/src/services/suite-layer.ts), [project-management: items.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/suite/items.ts), [invoicing: SuiteReader.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteReader.cs) |
| **Tests** | [business-calendar: suite.test.ts](https://github.com/JSP-IT/business-calendar/blob/main/server/test/suite.test.ts), [staff-manager: suite.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/suite.test.ts), [project-management: suite.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/suite.test.ts), [invoicing: SuiteReadTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteReadTests.cs) |
| **Journeys** | `calendar`, `absence`, `contract`, `document` |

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
| **Journeys** | `hr`, `newcomer` |

### Products from the price lists

Quotations and invoices take products and prices from the price lists, and a quotation tells when a price has changed since.

*Example:* The salesperson searches for "cleaning" and adds the weekly cleaning at its list price to the quotation.

|  |  |
| --- | --- |
| **Identifier** | `price-list-products` |
| **Initiating app** | Quotation Calculator, Invoicing |
| **Other app** | Price List Builder |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | Products and services with their prices. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The price list belongs to Price List Builder. The quotation or invoice keeps the price of the day it was made. |
| **Method** | GET /api/suite/catalog?q=, ?ids= ([integration contract](integration.md#catalog-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, editor or admin in Invoicing; any role in Price List Builder. |
| **Started by** | The person searches. In Quotation Calculator price changes are checked when a draft quotation is opened. |
| **If it fails** | A note tells that the price lists cannot be reached; rows are typed by hand. |
| **Duplicates** | Nothing is stored in the price list. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_CATALOG_URL in Quotation Calculator and Invoicing |
| **Code** | [quotation-calculator: PriceListCatalog.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/PriceListCatalog.cs), [invoicing: SuiteCatalog.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteCatalog.cs) |
| **Tests** | [quotation-calculator: SuiteCatalogTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteCatalogTests.cs), [quotation-calculator: CatalogPriceCheckTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/CatalogPriceCheckTests.cs), [invoicing: ConnectedAppsTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/ConnectedAppsTests.cs) |
| **Journeys** | `prices`, `sale`, `catalog`, `pricing` |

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

### Quotation to project

An accepted quotation becomes a planned project with its customer, budget and tasks.

*Example:* The club room renovation is accepted. The salesperson makes a project of it, and the project manager finds the customer, the budget and the tasks there.

|  |  |
| --- | --- |
| **Identifier** | `project-draft` |
| **Initiating app** | Quotation Calculator |
| **Other app** | Project Management |
| **Type** | Data submission, Workflow integration |
| **Data** | The name, customer, dates, total without VAT, the chosen rows as tasks and a link to the quotation. Back: the link of the project. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The project belongs to Project Management, the quotation to Quotation Calculator. Later changes in one do not change the other. |
| **Method** | POST /api/suite/project-drafts ([integration contract](integration.md#project-draft-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, manager or administrator in Project Management. |
| **Started by** | The person makes the project from an accepted quotation. |
| **If it fails** | A message tells that no project was made, and trying again is safe. |
| **Duplicates** | An idempotency key, and a second project of the same quotation only when the person confirms it. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_PROJECT_DRAFT_URL in Quotation Calculator |
| **Code** | [quotation-calculator: QuoteDrafts.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/QuoteDrafts.cs), [project-management: projects.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/suite/projects.ts) |
| **Tests** | [quotation-calculator: QuoteDraftTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/QuoteDraftTests.cs), [project-management: suite.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/suite.test.ts) |
| **Journeys** | `delivery`, `opening`, `invoice` |

### Quotation project to Timesheet

The project made from a quotation is opened for recording hours at the same time.

*Example:* The salesperson makes the project of the club room renovation and ticks that it is opened in Timesheet too. Hours can be recorded the same day.

|  |  |
| --- | --- |
| **Identifier** | `project-to-timesheet` |
| **Initiating app** | Quotation Calculator |
| **Other app** | Timesheet |
| **Type** | Data submission, Workflow integration |
| **Data** | The project's id, code and name in Project Management, and the customer. Back: the link of the project in Timesheet. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The hours and Timesheet's own project belong to Timesheet. It is linked to the project of Project Management, and later changes in one do not change the other. |
| **Method** | POST /api/suite/time-projects ([integration contract](integration.md#opening-a-project-in-timesheet)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, and administrator in Timesheet. |
| **Started by** | The person ticks it when making the project, or opens it later from the quotation. |
| **If it fails** | The project in Project Management stays. A message tells that it was not opened in Timesheet, and trying again is safe. |
| **Duplicates** | One project of Project Management is linked to at most one in Timesheet; asking again gives the same one. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_TIME_PROJECT_URL in Quotation Calculator |
| **Code** | [quotation-calculator: QuoteDrafts.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/QuoteDrafts.cs), [timesheet: SuiteTimeProjects.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteTimeProjects.cs) |
| **Tests** | [quotation-calculator: QuoteDraftTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/QuoteDraftTests.cs), [timesheet: TimeProjectTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/TimeProjectTests.cs) |
| **Journeys** | `opening` |

### Quotation to invoice

The rows of an accepted quotation become an invoice draft, all at once or in parts, and the same row is not invoiced twice by mistake.

*Example:* Half of the renovation is invoiced now: the salesperson chooses the first rows, and the invoice is finished and issued in Invoicing.

|  |  |
| --- | --- |
| **Identifier** | `invoice-draft` |
| **Initiating app** | Quotation Calculator |
| **Other app** | Invoicing |
| **Type** | Data submission, Workflow integration |
| **Data** | The customer, the chosen rows with their prices, discounts and VAT, the project and a link to the quotation. Back: the link of the draft. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The invoice belongs to Invoicing, the quotation to Quotation Calculator. A person always checks and issues the invoice. |
| **Method** | POST /api/suite/invoice-drafts ([integration contract](integration.md#invoice-draft-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, editor or administrator in Invoicing. |
| **Started by** | The person chooses the rows of an accepted quotation. |
| **If it fails** | A message tells that no draft was made, and trying again is safe. |
| **Duplicates** | An idempotency key, and Invoicing remembers which rows are on an invoice: the same row again only when the person confirms it. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_INVOICE_DRAFT_URL in Quotation Calculator |
| **Code** | [quotation-calculator: QuoteDrafts.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/QuoteDrafts.cs), [invoicing: InvoiceDrafts.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/InvoiceDrafts.cs) |
| **Tests** | [quotation-calculator: QuoteDraftTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/QuoteDraftTests.cs), [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs) |
| **Journeys** | `delivery`, `invoice` |

### Contract to invoice

The months of a maintenance or rental contract become an invoice draft without typing, and no month is invoiced twice.

*Example:* At the end of February the office chooses February on the maintenance contract, and the invoice is checked and issued in Invoicing.

|  |  |
| --- | --- |
| **Identifier** | `contract-invoice` |
| **Initiating app** | Contract Reminder |
| **Other app** | Invoicing |
| **Type** | Data submission, Workflow integration |
| **Data** | The customer, a row for each chosen payment with its period, sum without VAT and VAT rate, and a link to the contract. Back: the link of the draft. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The invoice belongs to Invoicing, the contract and its payments to Contract Reminder. A person always checks and issues the invoice. |
| **Method** | POST /api/suite/invoice-drafts ([integration contract](integration.md#invoice-draft-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Editor or administrator in Contract Reminder, for the contracts that the person sees, and in Invoicing. |
| **Started by** | The person chooses the payments of a contract that brings income. |
| **If it fails** | A message tells that no draft was made, and trying again is safe. |
| **Duplicates** | An idempotency key, and Invoicing remembers which payments are on an invoice. A second try shows the invoice. Deleting the draft or crediting the invoice frees the payment. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_INVOICE_DRAFT_URL in Contract Reminder |
| **Code** | [contract-reminder: SuiteInvoices.php](https://github.com/JSP-IT/contract-reminder/blob/main/app/Invoices/SuiteInvoices.php), [invoicing: InvoiceDrafts.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/InvoiceDrafts.cs) |
| **Tests** | [contract-reminder: SuiteInvoicesTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteInvoicesTest.php), [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs) |
| **Journeys** | `billing` |

### Customer and partner details

A customer is written once in the common customer register, and the other apps fill it in from there instead of typing it again.

*Example:* The invoice to Koivurinne gets the billing address and the payment term from Customer Management.

|  |  |
| --- | --- |
| **Identifier** | `customer-lookup` |
| **Initiating app** | Customer Management, Quotation Calculator, Contract Reminder, Timesheet, Meeting Minutes, Project Management, Invoicing |
| **Other app** | Customer Management, Quotation Calculator, Contract Reminder |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | Customers belong to Customer Management when it is used. Each app keeps its own copy of what it needs, and a document that has been made does not change by itself. Quotation Calculator, Project Management and the invoice drafts of Invoicing can show what has changed in the register since, and the person decides whether to take it. |
| **Method** | GET /api/suite/directory?q=, ?ids= ([integration contract](integration.md#directory-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | User or admin in Quotation Calculator, the right to edit partners in Contract Reminder, administrator in Timesheet, editor in Customer Management and Invoicing, manager in Project Management, the right to edit the meeting in Meeting Minutes; any role in the app that is asked. |
| **Started by** | The person searches and picks. Customer Management brings customers in only when an editor starts it. |
| **If it fails** | A note tells which app did not answer, and the others are shown; the details can be typed by hand. |
| **Duplicates** | The person picks one; the app keeps the id of the record it came from. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_DIRECTORY_URL in the asking app, one or more addresses separated by commas; in Customer Management SUITE_DIRECTORY_URLS. The first app is shown first. |
| **Code** | [customer-management: SuiteDirectoryController.php](https://github.com/JSP-IT/customer-management/blob/main/app/Http/Controllers/Api/SuiteDirectoryController.php), [customer-management: Directory](https://github.com/JSP-IT/customer-management/blob/main/app/Directory), [quotation-calculator: SuiteDirectory.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/SuiteDirectory.cs), [timesheet: SuiteDirectory.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteDirectory.cs), [contract-reminder: Directory](https://github.com/JSP-IT/contract-reminder/blob/main/app/Directory), [meeting-minutes: suite-references.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-references.ts), [project-management: connections.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/services/connections.ts), [invoicing: SuiteDirectory.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteDirectory.cs) |
| **Tests** | [customer-management: SuiteDirectoryTest.php](https://github.com/JSP-IT/customer-management/blob/main/tests/Feature/SuiteDirectoryTest.php), [customer-management: SuiteCallsTest.php](https://github.com/JSP-IT/customer-management/blob/main/tests/Feature/SuiteCallsTest.php), [quotation-calculator: SuiteDirectoryTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteDirectoryTests.cs), [timesheet: SuiteDataTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/SuiteDataTests.cs), [contract-reminder: SuiteDirectoryTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteDirectoryTest.php), [meeting-minutes: suite-references.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-references.test.ts), [project-management: connections.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/connections.test.ts), [invoicing: ConnectedAppsTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/ConnectedAppsTests.cs), [invoicing: BuyerCheckTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/BuyerCheckTests.cs) |
| **Journeys** | `customers`, `projects`, `details`, `customer`, `minutes` |

### Everything about a customer

The customer's page shows what is going on with the customer in the other apps.

*Example:* Before a call to Koivurinne, Aino opens the customer and sees the accepted quotation, the project that goes on and the invoice that is open.

|  |  |
| --- | --- |
| **Identifier** | `customer-records` |
| **Initiating app** | Customer Management |
| **Other app** | Quotation Calculator, Contract Reminder, Project Management, Invoicing, Meeting Minutes |
| **Type** | Read-only lookup |
| **Data** | The title, status, date and link of a customer's quotations, contracts, projects, invoices and meetings. No amounts. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | Every record belongs to its own app. Customer Management shows them and stores nothing. |
| **Method** | GET /api/suite/customer-records?customer=&businessId= ([integration contract](integration.md#records-of-a-customer)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Any role in Customer Management; in the other app what the person may open there. |
| **Started by** | When a customer's page is opened. |
| **If it fails** | The page names the app that does not answer and shows the others. |
| **Duplicates** | Nothing is stored. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_CUSTOMER_RECORDS_URLS in Customer Management |
| **Code** | [customer-management: CustomerRecords.php](https://github.com/JSP-IT/customer-management/blob/main/app/Records/CustomerRecords.php), [quotation-calculator: CustomerRecords.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/CustomerRecords.cs), [contract-reminder: SuiteCustomerRecordsController.php](https://github.com/JSP-IT/contract-reminder/blob/main/app/Http/Controllers/Api/SuiteCustomerRecordsController.php), [project-management: projects.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/suite/projects.ts), [invoicing: SuiteRecords.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteRecords.cs), [meeting-minutes: suite-references.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-references.ts) |
| **Tests** | [customer-management: SuiteCallsTest.php](https://github.com/JSP-IT/customer-management/blob/main/tests/Feature/SuiteCallsTest.php), [quotation-calculator: CustomerSourceTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/CustomerSourceTests.cs), [contract-reminder: SuiteCustomerRecordsTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteCustomerRecordsTest.php), [project-management: suite.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/suite.test.ts), [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs), [meeting-minutes: suite-references.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-references.test.ts) |
| **Journeys** | `register` |

### People for a project

The members of a project are chosen from the staff directory.

*Example:* The project manager writes "aino", and Aino comes to the project with her work email.

|  |  |
| --- | --- |
| **Identifier** | `project-people` |
| **Initiating app** | Project Management |
| **Other app** | Staff Manager |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | The name, team and work email of people in the staff directory. Nothing about employments or absences. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The person belongs to Staff Manager. The project keeps the name and the email. |
| **Method** | GET /api/suite/people?q=, ?ids= ([integration contract](integration.md#people-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | The project's owner or an administrator in Project Management; any role in Staff Manager, with the people the person sees there. |
| **Started by** | The person searches and picks. |
| **If it fails** | A note tells that the search did not succeed; the member can be typed. |
| **Duplicates** | The project keeps the id of the person, and the same person is a member once. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_PEOPLE_URL in Project Management |
| **Code** | [project-management: connections.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/services/connections.ts), [staff-manager: suite.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/src/routes/suite.ts) |
| **Tests** | [project-management: connections.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/connections.test.ts), [staff-manager: suite.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/suite.test.ts) |
| **Journeys** | `delivery`, `project` |

### The project of hours, meetings and invoices

Hours, meetings and invoices are linked to the same project.

*Example:* Timesheet's "Club house" is linked to the project P-2027-005, and its hours are seen in the project.

|  |  |
| --- | --- |
| **Identifier** | `project-lookup` |
| **Initiating app** | Timesheet, Meeting Minutes, Invoicing |
| **Other app** | Project Management |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | The code, name, status, dates and customer of a project; the hourly rate only for those who see it in Project Management. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The project belongs to Project Management. The other app keeps the name and the link; Timesheet keeps its own projects and entries. |
| **Method** | GET /api/suite/projects?q=, ?ids= ([integration contract](integration.md#projects-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Administrator in Timesheet, the right to edit the meeting in Meeting Minutes, editor in Invoicing; the projects that the person may open in Project Management. |
| **Started by** | The person searches and picks. |
| **If it fails** | A note tells that the search did not succeed; the work goes on without the link. |
| **Duplicates** | One project is linked to at most one project of Timesheet. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_PROJECTS_URL in the asking app |
| **Code** | [project-management: projects.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/suite/projects.ts), [timesheet: SuiteProjects.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteProjects.cs), [meeting-minutes: suite-references.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/src/services/suite-references.ts), [invoicing: SuiteProjects.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteProjects.cs) |
| **Tests** | [project-management: suite.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/suite.test.ts), [timesheet: ConnectedAppsTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/ConnectedAppsTests.cs), [meeting-minutes: suite-references.test.ts](https://github.com/JSP-IT/meeting-minutes/blob/main/server/test/suite-references.test.ts), [invoicing: ConnectedAppsTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/ConnectedAppsTests.cs) |
| **Journeys** | `delivery`, `minutes`, `week` |

### Hours of a project

The project shows the actual hours next to the planned ones.

*Example:* The renovation was planned for 120 hours, and the project page tells that 90 have been used.

|  |  |
| --- | --- |
| **Identifier** | `project-hours` |
| **Initiating app** | Project Management |
| **Other app** | Timesheet |
| **Type** | Read-only lookup |
| **Data** | Sums of recorded, approved and billable time. Never single entries or people. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The hours belong to Timesheet. The project shows them and stores nothing. |
| **Method** | GET /api/suite/project-hours?ids= ([integration contract](integration.md#hours-of-a-project)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Any role that sees the project; Timesheet gives everybody's hours to administrators, a team's to its supervisor and the person's own to others, and the page tells which. |
| **Started by** | When the project is opened. |
| **If it fails** | The project page tells that the hours cannot be read; everything else works. |
| **Duplicates** | Nothing is stored. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_HOURS_URL in Project Management |
| **Code** | [project-management: connections.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/services/connections.ts), [timesheet: SuiteTime.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteTime.cs) |
| **Tests** | [project-management: connections.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/connections.test.ts), [timesheet: ConnectedAppsTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/ConnectedAppsTests.cs) |
| **Journeys** | `delivery`, `week` |

### Approved hours to an invoice

Approved hours become rows of an invoice, and the same hour is not invoiced twice.

*Example:* The hours of January for the club room become rows of the invoice at the project's hourly rate.

|  |  |
| --- | --- |
| **Identifier** | `billable-hours` |
| **Initiating app** | Invoicing |
| **Other app** | Timesheet |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | Approved billable entries: day, length, description, the person's name, project and customer. No prices. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The hours belong to Timesheet and never change because of an invoice. The invoice keeps the ids and versions of its hours. |
| **Method** | GET /api/suite/billable-time?from=&to=, ?ids= ([integration contract](integration.md#billable-time)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Editor or administrator in Invoicing, and administrator or supervisor in Timesheet. |
| **Started by** | The person picks the hours. They are checked again before the invoice is issued. |
| **If it fails** | The hours cannot be added. An invoice that has hours is issued only when they have been checked, or when the person confirms it. |
| **Duplicates** | One entry is on one invoice at a time. A deleted draft frees its entries; a credit note only when the person chooses it. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_BILLABLE_TIME_URL in Invoicing |
| **Code** | [invoicing: SuiteTime.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteTime.cs), [timesheet: SuiteTime.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteTime.cs) |
| **Tests** | [invoicing: ConnectedAppsTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/ConnectedAppsTests.cs), [timesheet: ConnectedAppsTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/ConnectedAppsTests.cs) |
| **Journeys** | `delivery`, `week`, `invoiced` |

### Hours that have been invoiced

Timesheet shows which approved hours have not been invoiced yet, so that none are forgotten.

*Example:* At the end of January the supervisor sees that six hours of the club room are still without an invoice.

|  |  |
| --- | --- |
| **Identifier** | `invoiced-hours` |
| **Initiating app** | Timesheet |
| **Other app** | Invoicing |
| **Type** | Read-only lookup |
| **Data** | The id and version of each entry on an invoice, whether the invoice is a draft or issued, and its name and link. No amounts. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | Invoicing knows what has been invoiced. Timesheet shows it, stores nothing and changes no entry. |
| **Method** | GET /api/suite/invoiced-time?from=&to= ([integration contract](integration.md#invoiced-time)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Administrator or supervisor in Timesheet, and any role in Invoicing. |
| **Started by** | When the page of billable hours is opened. |
| **If it fails** | The page tells that it is not known what has been invoiced. Hours are never shown as not invoiced by guessing. |
| **Duplicates** | Nothing is stored. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_INVOICED_TIME_URL in Timesheet |
| **Code** | [invoicing: SuiteRecords.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteRecords.cs), [timesheet: SuiteInvoicedTime.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteInvoicedTime.cs) |
| **Tests** | [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs), [timesheet: InvoicedTimeTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/InvoicedTimeTests.cs) |
| **Journeys** | `invoiced` |

### Absences in the week of Timesheet

A day without hours explains itself, and hours recorded on a day of absence are noticed before the week is approved.

*Example:* An employee was away from Wednesday to Friday. The supervisor opens the week with two days of hours, sees why, and approves it without asking.

|  |  |
| --- | --- |
| **Identifier** | `person-absences` |
| **Initiating app** | Timesheet |
| **Other app** | Staff Manager |
| **Type** | Read-only lookup |
| **Data** | The approved days away of the person whose week is open, and a link. Not the type, the note or the reason. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The absences belong to Staff Manager and the hours to Timesheet. Nothing is copied. |
| **Method** | GET /api/suite/absences?from=&to=&email= ([integration contract](integration.md#absences-of-a-person)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Anyone who sees the week in Timesheet, and for the same person in Staff Manager's calendar: oneself, the own team, one's reports, or an administrator. |
| **Started by** | Automatic when a week is opened in Timesheet. |
| **If it fails** | The week tells why the absences are not known: no answer, no access, or a person who is not shown there. The hours can be recorded, sent and approved as before. |
| **Duplicates** | Not possible: nothing is stored, and an absence does not become hours. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_ABSENCES_URL in Timesheet. Timesheet 0.5.0 and Staff Manager 0.4.0 or later. |
| **Code** | [staff-manager: absences.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/src/services/absences.ts), [timesheet: SuiteAbsences.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Suite/SuiteAbsences.cs) |
| **Tests** | [staff-manager: suite.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/suite.test.ts), [timesheet: WeekAbsencesTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/WeekAbsencesTests.cs) |
| **Journeys** | `away` |

### Onboarding plan of a new employee

A new employee gets an onboarding plan without typing the details twice, and nobody starts without one unnoticed.

*Example:* HR adds a new installer to Staff Manager. The front page of Employee Onboarding tells the supervisor, who opens the filled-in form, chooses the templates and saves the plan.

|  |  |
| --- | --- |
| **Identifier** | `new-employees` |
| **Initiating app** | Employee Onboarding |
| **Other app** | Staff Manager |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | People whose first employment begins soon or began lately: name, work email, job title, team, first day, supervisor and a link. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The person belongs to Staff Manager and the plan to Employee Onboarding. The plan keeps a copy of the details, the reference and the link. |
| **Method** | GET /api/suite/newcomers?from=&to= ([integration contract](integration.md#new-employees)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | A supervisor or an administrator in both apps. A supervisor sees the own reports and an administrator everyone. |
| **Started by** | The list of new employees is opened, or the front page counts those without a plan. A person makes each plan. |
| **If it fails** | The list tells why the new employees are not known: no answer or no access. Plans can be made by hand as before, and connected later. |
| **Duplicates** | Each person has one plan: a second try opens the plan that there is, and the database refuses another. A deleted plan frees the person. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_NEWCOMERS_URL in Employee Onboarding. Employee Onboarding 0.11.0 and Staff Manager 0.4.0 or later. |
| **Code** | [staff-manager: employees.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/src/services/employees.ts), [employee-onboarding: StaffNewcomers.php](https://github.com/JSP-IT/employee-onboarding/blob/main/app/Newcomers/StaffNewcomers.php) |
| **Tests** | [staff-manager: suite.test.ts](https://github.com/JSP-IT/staff-manager/blob/main/server/test/suite.test.ts), [employee-onboarding: NewcomersTest.php](https://github.com/JSP-IT/employee-onboarding/blob/main/tests/Feature/NewcomersTest.php) |
| **Journeys** | `arrival` |

### Payments that have been invoiced

The contract shows which months are still to be invoiced, so that none are forgotten.

*Example:* The office sees that January has been paid, February is on a draft and March is still without an invoice.

|  |  |
| --- | --- |
| **Identifier** | `invoiced-payments` |
| **Initiating app** | Contract Reminder |
| **Other app** | Invoicing |
| **Type** | Read-only lookup |
| **Data** | Which payments of a contract are on an invoice, and the name, status and link of the invoice. No amounts. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | Invoicing knows what has been invoiced. Contract Reminder shows it and stores nothing. |
| **Method** | GET /api/suite/source-invoices?app=&id= ([integration contract](integration.md#invoices-of-a-record)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Editor or administrator in Contract Reminder, and any role in Invoicing. |
| **Started by** | When the payments to invoice are opened on the contract's page. |
| **If it fails** | The page tells that it is not known what has been invoiced, and nothing can be chosen. |
| **Duplicates** | Nothing is stored. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_INVOICE_DRAFT_URL in Contract Reminder |
| **Code** | [invoicing: SuiteRecords.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteRecords.cs), [contract-reminder: SuiteInvoices.php](https://github.com/JSP-IT/contract-reminder/blob/main/app/Invoices/SuiteInvoices.php) |
| **Tests** | [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs), [contract-reminder: SuiteInvoicesTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteInvoicesTest.php) |
| **Journeys** | `billing` |

### Invoices of a project

The project shows how much has been invoiced and what is still unpaid.

*Example:* The project manager sees that half of the renovation's budget has been invoiced.

|  |  |
| --- | --- |
| **Identifier** | `project-invoices` |
| **Initiating app** | Project Management |
| **Other app** | Invoicing |
| **Type** | Read-only lookup |
| **Data** | The number of invoices and drafts, the invoiced sum without VAT and what is unpaid. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The invoices belong to Invoicing. The project shows the sums and stores nothing. |
| **Method** | GET /api/suite/project-invoices?ids= ([integration contract](integration.md#invoices-of-a-project)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Those who see the project's money in Project Management, with any role in Invoicing. |
| **Started by** | When the project is opened. |
| **If it fails** | The project page tells that the invoices cannot be read; everything else works. |
| **Duplicates** | Nothing is stored. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_PROJECT_INVOICES_URL in Project Management |
| **Code** | [project-management: connections.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/services/connections.ts), [invoicing: SuiteRecords.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteRecords.cs) |
| **Tests** | [project-management: connections.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/connections.test.ts), [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs) |
| **Journeys** | `delivery`, `invoice` |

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
| **Journeys** | `certificates`, `hr`, `newcomer` |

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
| **Journeys** | `handover`, `problem` |

### Expected payments in the forecast

The cash flow forecast shows what quotations, contracts and invoices are expected to bring in or cost, without typing them, and the same sale is counted once.

*Example:* The accepted renovation is in the forecast for next month. When half of it has been invoiced, the forecast has the invoice and the other half of the quotation.

|  |  |
| --- | --- |
| **Identifier** | `expected-payments` |
| **Initiating app** | Cashflow Planner |
| **Other app** | Quotation Calculator, Contract Reminder, Invoicing |
| **Type** | Read-only lookup |
| **Data** | Expected income of sent and accepted quotations, the recurring payments of contracts and the open amounts of invoices: sum, day and link. From Invoicing also which quotation or contract each invoice is about. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The quotation, the contract and the invoice belong to their own apps. Cashflow Planner stores only the choices about them, such as leaving one out. |
| **Method** | GET /api/suite/cashflow?from=&to= ([integration contract](integration.md#cashflow-endpoint)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Any role in Cashflow Planner and in the other app; editors choose what is counted. |
| **Started by** | Automatic when the plan is opened in server mode, and with Refresh. |
| **If it fails** | The last known payments stay, marked with their time. |
| **Duplicates** | Each record has one id. A later record takes the place of the earlier one when it tells by id what it was made from; nothing is guessed from names or amounts. A payment also typed by hand is counted twice until one is left out. An invoice made from the payments of a contract tells which one it is for. Another invoice does not: when it is due inside the days of the forecast, it is taken from the earliest payment, also when it was for an earlier period. The person can count the contract in full. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_CASHFLOW_URLS in Cashflow Planner, server mode. Invoicing needs Cashflow Planner 0.7.0 or later. |
| **Code** | [cashflow-planner: suite-cashflow.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/src/services/suite-cashflow.ts), [quotation-calculator: SuiteCashflow.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Suite/SuiteCashflow.cs), [contract-reminder: SuiteCashflowController.php](https://github.com/JSP-IT/contract-reminder/blob/main/app/Http/Controllers/Api/SuiteCashflowController.php), [invoicing: SuiteRecords.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteRecords.cs) |
| **Tests** | [cashflow-planner: suite-cashflow.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/suite-cashflow.test.ts), [quotation-calculator: SuiteCashflowTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/SuiteCashflowTests.cs), [cashflow-planner: covers.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/test/covers.test.ts), [contract-reminder: SuiteCashflowTest.php](https://github.com/JSP-IT/contract-reminder/blob/main/tests/Feature/SuiteCashflowTest.php), [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs) |
| **Journeys** | `money`, `sale`, `contract`, `invoice`, `billing`, `payments` |

### Recorded payments as actual payments

The money that has come in is in the plan without typing it again, and the forecast does not fall when an invoice has been paid.

*Example:* The customer pays half of the renovation. The payment is recorded in Invoicing, and the office takes it to the plan. The forecast still expects the other half.

|  |  |
| --- | --- |
| **Identifier** | `recorded-payments` |
| **Initiating app** | Cashflow Planner |
| **Other app** | Invoicing |
| **Type** | Read-only lookup, Historical snapshot |
| **Data** | The day, amount and direction of each payment, and the name, customer and link of its invoice. Not the note of the payment. |
| **Direction of the data** | From the other app to the initiating app |
| **Owner** | The payment belongs to Invoicing. The entry in the plan belongs to Cashflow Planner, and nothing is added before a person chooses. |
| **Method** | GET /api/suite/recorded-payments?from=&to= ([integration contract](integration.md#recorded-payments)) |
| **Sign-in** | The signed-in person's own access token of the shared sign-in, passed on by the calling app's server. No service accounts. |
| **Roles** | Editor or administrator in Cashflow Planner, and any role in Invoicing. |
| **Started by** | Automatic when the plan is opened in server mode, and with Refresh. A person chooses what each payment is. |
| **If it fails** | The page tells that the payments are not known, and offers nothing. Actual payments can be added by hand and from a bank statement. |
| **Duplicates** | Each payment has an id that never changes, and can be in the plan once, also when two people save at the same time. An entry of the same amount within a week is suggested to be the same money. A payment that was removed in Invoicing is told, and a person deletes the entry or keeps it. |
| **Network** | The calling app's server must reach the other app's server. The internet is not needed. |
| **Isolated mode** | Off in the app that is isolated. Existing links stay, but their status is not refreshed. |
| **Without a connection** | Not available without the connection. Nothing is queued. |
| **Settings** | SUITE_RECORDED_PAYMENTS_URL in Cashflow Planner, server mode. Cashflow Planner 0.8.0 and Invoicing 0.3.0 or later. |
| **Code** | [cashflow-planner: received-payments.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/src/services/received-payments.ts), [cashflow-planner: received.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/src/forecast/received.ts), [invoicing: SuiteRecords.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteRecords.cs) |
| **Tests** | [cashflow-planner: received-payments.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/server/test/received-payments.test.ts), [cashflow-planner: received.test.ts](https://github.com/JSP-IT/cashflow-planner/blob/main/test/received.test.ts), [cashflow-planner: received.test.tsx](https://github.com/JSP-IT/cashflow-planner/blob/main/test/received.test.tsx), [invoicing: SuiteInvoiceTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/SuiteInvoiceTests.cs) |
| **Journeys** | `payments` |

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
| **Journeys** | `forecast` |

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
| **Journeys** | `forecast` |

### Differences of a stock count as tasks

What does not match in a stock count becomes a task for the person who finds out why.

*Example:* The count of the storeroom misses four boxes of gloves. Mikko exports the difference, and the supervisor imports it in Business Checklists as a task for Jari.

|  |  |
| --- | --- |
| **Identifier** | `stock-discrepancies` |
| **Initiating app** | Stock Counter |
| **Other app** | Business Checklists |
| **Type** | Explicit import/export, Workflow integration |
| **Data** | The chosen differences: product code, name, location, unit, expected and counted quantity, and the name and time of the count. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The count belongs to Stock Counter, the task to Business Checklists. Changing one does not change the other. |
| **Method** | JSON file stock-counter-discrepancy-tasks, version 1, written by Stock Counter and read by Business Checklists ([README of business-checklists](https://github.com/JSP-IT/business-checklists#tasks-from-a-stock-count)) |
| **Sign-in** | None: the person has the file. |
| **Roles** | The holder of the phone in Stock Counter. In Business Checklists a manager or an administrator, and an employee for their own checklists. |
| **Started by** | The person exports and imports the file. |
| **If it fails** | A file with a mistake is refused as a whole and nothing is created. |
| **Duplicates** | Importing the same file again tells which tasks were made from it already. |
| **Network** | None. |
| **Isolated mode** | Works: a file is not a connection. |
| **Without a connection** | Works without a network. |
| **Settings** | None |
| **Code** | [stock-counter: DiscrepancyTaskFile.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/main/java/fi/jspit/stockcounter/tasks/DiscrepancyTaskFile.kt), [business-checklists: discrepancy-tasks.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/src/services/discrepancy-tasks.ts) |
| **Tests** | [stock-counter: DiscrepancyTaskFileTest.kt](https://github.com/JSP-IT/stock-counter/blob/main/app/src/test/java/fi/jspit/stockcounter/tasks/DiscrepancyTaskFileTest.kt), [business-checklists: discrepancy-tasks.test.ts](https://github.com/JSP-IT/business-checklists/blob/main/server/test/discrepancy-tasks.test.ts) |
| **Journeys** | `discrepancies` |

### Unit costs into a quotation

What an hour or a unit costs, worked out in Expense Calculator, becomes the cost of the rows of a quotation.

*Example:* The painter's hour costs 41 euros with the car and the tools. The cost comes to the quotation from the file, and the margin is right.

|  |  |
| --- | --- |
| **Identifier** | `unit-costs` |
| **Initiating app** | Expense Calculator |
| **Other app** | Quotation Calculator |
| **Type** | Explicit import/export, Historical snapshot |
| **Data** | The chosen unit and hourly costs: name, unit, cost, VAT and how each was counted. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The calculation belongs to Expense Calculator, the row and its price to Quotation Calculator. |
| **Method** | JSON file of unit costs, version 1 ([README of quotation-calculator](https://github.com/JSP-IT/quotation-calculator#integrations-with-other-jsp-it-applications)) |
| **Sign-in** | None: the person has the file. |
| **Roles** | The person who has the calculation in Expense Calculator, user or admin in Quotation Calculator. |
| **Started by** | The person exports and imports the file. |
| **If it fails** | A file with a mistake is refused, and nothing changes in the quotation. |
| **Duplicates** | The person chooses which costs become rows or replace the costs of rows. |
| **Network** | None. |
| **Isolated mode** | Works: a file is not a connection. |
| **Without a connection** | Works without a network. |
| **Settings** | None |
| **Code** | [expense-calculator: UnitCostFile.kt](https://github.com/JSP-IT/expense-calculator/blob/main/src/main/kotlin/fi/jspit/expensecalculator/io/UnitCostFile.kt), [quotation-calculator: UnitCostFile.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/src/QuotationCalculator.Web/Services/UnitCostFile.cs), [quotation-calculator: unit-cost-file.md](https://github.com/JSP-IT/quotation-calculator/blob/main/docs/unit-cost-file.md) |
| **Tests** | [expense-calculator: UnitCostTest.kt](https://github.com/JSP-IT/expense-calculator/blob/main/src/test/kotlin/fi/jspit/expensecalculator/UnitCostTest.kt), [quotation-calculator: UnitCostFileTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/UnitCostFileTests.cs), [quotation-calculator: CostImportTests.cs](https://github.com/JSP-IT/quotation-calculator/blob/main/tests/QuotationCalculator.Web.Tests/CostImportTests.cs) |
| **Journeys** | `forecast` |

### Customers and projects for journeys

The driver picks the customer and the project of a journey from a list instead of typing them.

*Example:* Aino exports the active projects, and Mikko imports the file on the phone. A drive to Koivurinne is written on the project P-2027-005.

|  |  |
| --- | --- |
| **Identifier** | `project-references` |
| **Initiating app** | Customer Management, Project Management, Timesheet |
| **Other app** | Mileage Tracker |
| **Type** | Explicit import/export, Historical snapshot |
| **Data** | The names, codes and ids of the chosen customers and projects. No addresses, contacts or money. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | Customers belong to Customer Management, projects to Project Management or Timesheet, and journeys to Mileage Tracker. |
| **Method** | JSON file business-suite/project-references, version 1 ([integration contract](integration.md#project-reference-file)) |
| **Sign-in** | None: the person has the file. |
| **Roles** | Any role in Customer Management; the projects the person may open in Project Management; administrator in Timesheet. |
| **Started by** | The person exports and imports the file. |
| **If it fails** | A file with a mistake or an unknown version is refused as a whole. |
| **Duplicates** | Importing again updates the names of the same ids, adds new ones and removes none. Journeys keep the name they were recorded with. |
| **Network** | None. |
| **Isolated mode** | Works: a file is not a connection. |
| **Without a connection** | Works without a network. |
| **Settings** | None. In Timesheet the file needs the shared sign-in. |
| **Code** | [customer-management: ProjectReferenceController.php](https://github.com/JSP-IT/customer-management/blob/main/app/Http/Controllers/ProjectReferenceController.php), [project-management: exports.ts](https://github.com/JSP-IT/project-management/blob/main/server/src/services/exports.ts), [timesheet: ReferenceFileService.cs](https://github.com/JSP-IT/timesheet/blob/main/src/Timesheet/Work/ReferenceFileService.cs), [mileage-tracker: ReferenceFile.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/shared/src/commonMain/kotlin/fi/jspit/mileagetracker/io/ReferenceFile.kt) |
| **Tests** | [customer-management: ProjectReferenceTest.php](https://github.com/JSP-IT/customer-management/blob/main/tests/Feature/ProjectReferenceTest.php), [project-management: projects.test.ts](https://github.com/JSP-IT/project-management/blob/main/server/test/projects.test.ts), [timesheet: ConnectedAppsTests.cs](https://github.com/JSP-IT/timesheet/blob/main/tests/Timesheet.Tests/ConnectedAppsTests.cs), [mileage-tracker: ReferencesTest.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/shared/src/jvmTest/kotlin/fi/jspit/mileagetracker/ReferencesTest.kt) |
| **Journeys** | `references` |

### Journeys on an invoice

The kilometres driven for a customer become rows of an invoice, and the same journey is not invoiced twice.

*Example:* Mikko saves the journeys of January on the phone and sends the file to Aino. She picks it in an invoice draft for Koivurinne, chooses its three visits and gives the price of a kilometre.

|  |  |
| --- | --- |
| **Identifier** | `customer-journeys` |
| **Initiating app** | Mileage Tracker |
| **Other app** | Invoicing |
| **Type** | Explicit import/export, Historical snapshot |
| **Data** | The business journeys of a period that have a customer or a project: day, route, purpose, distance, customer and project. No private journeys, and nothing of the vehicle, the odometer, the notes or the driver's compensation. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The journeys belong to Mileage Tracker and the invoice to Invoicing. The row keeps the journey's id, version and day. |
| **Method** | JSON file business-suite/customer-journeys, version 1 ([integration contract](integration.md#journeys-for-invoices)) |
| **Sign-in** | None: the person has the file. |
| **Roles** | The driver exports the own journeys. An editor or an administrator of Invoicing takes them. |
| **Started by** | The driver exports the file, and a person chooses the journeys in Invoicing. |
| **If it fails** | A file with a mistake or an unknown version is refused as a whole, with the place of the mistake. |
| **Duplicates** | Each journey is on one live invoice: the file shows the invoice that has it, and the database refuses another. A deleted draft frees it, and a full credit when the person chooses so. |
| **Network** | None. |
| **Isolated mode** | Works: a file is not a connection. |
| **Without a connection** | Works without a network. |
| **Settings** | None. Mileage Tracker 0.3.0 and Invoicing 0.3.0 or later. |
| **Code** | [mileage-tracker: JourneyFile.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/shared/src/commonMain/kotlin/fi/jspit/mileagetracker/io/JourneyFile.kt), [invoicing: SuiteJourneys.cs](https://github.com/JSP-IT/invoicing/blob/main/src/Invoicing/Suite/SuiteJourneys.cs) |
| **Tests** | [mileage-tracker: JourneyFileTest.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/shared/src/commonTest/kotlin/fi/jspit/mileagetracker/JourneyFileTest.kt), [mileage-tracker: AppTest.kt](https://github.com/JSP-IT/mileage-tracker/blob/main/desktopApp/src/test/kotlin/fi/jspit/mileagetracker/desktop/AppTest.kt), [invoicing: CustomerJourneyTests.cs](https://github.com/JSP-IT/invoicing/blob/main/tests/Invoicing.Tests/CustomerJourneyTests.cs) |
| **Journeys** | `travel` |

### Any table into an app

A list from another program becomes a file that the app takes in, and mistakes are found before the import.

*Example:* The supplier's Excel price list becomes the rows of a price list: the template finds the columns, and a price that is not a number is told with its row.

|  |  |
| --- | --- |
| **Identifier** | `import-templates` |
| **Initiating app** | CSV and Excel Toolbox |
| **Other app** | Mileage Tracker, Stock Counter, Price List Builder, Cashflow Planner, Expense Calculator, Equipment Checkout |
| **Type** | Explicit import/export |
| **Data** | The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers. |
| **Direction of the data** | From the initiating app to the other |
| **Owner** | The imported rows belong to the app that took them in. The toolbox keeps no data. |
| **Method** | CSV file in the import format of the app ([README of csv-excel-toolbox](https://github.com/JSP-IT/csv-excel-toolbox#files-for-other-business-suite-apps)) |
| **Sign-in** | None: the person has the file. |
| **Roles** | Everyone on the computer in the toolbox; the right to import in the app. |
| **Started by** | The person makes the file and imports it. |
| **If it fails** | Rows with mistakes are listed, and nothing is exported before they are corrected or left out. |
| **Duplicates** | The app that imports decides, by its own rules. |
| **Network** | None. |
| **Isolated mode** | Works: a file is not a connection. |
| **Without a connection** | Works without a network. |
| **Settings** | None |
| **Code** | [csv-excel-toolbox: SuiteTemplates.cs](https://github.com/JSP-IT/csv-excel-toolbox/blob/main/src/CsvExcelToolbox.Core/Suite/SuiteTemplates.cs), [csv-excel-toolbox: suite-templates.md](https://github.com/JSP-IT/csv-excel-toolbox/blob/main/docs/suite-templates.md) |
| **Tests** | [csv-excel-toolbox: SuiteTemplateTests.cs](https://github.com/JSP-IT/csv-excel-toolbox/blob/main/tests/CsvExcelToolbox.Core.Tests/SuiteTemplateTests.cs) |
| **Journeys** | `tables` |
<!-- /appdocs:details -->

## App by app

<!-- appdocs:connections-by-app -->
### Business Checklists

Every connection is optional, and the app works without the others.

**Is used**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Differences of a stock count as tasks](#differences-of-a-stock-count-as-tasks), with Stock Counter. The chosen differences: product code, name, location, unit, expected and counted quantity, and the name and time of the count.

|  |  |
| --- | --- |
| **Owns** | Checklist templates and their schedules; Checklists, their items and completion history |
| **Files** | PDF of a checklist (export); CSV of a checklist and of the filtered history (export); Follow-up tasks of a stock count from Stock Counter (JSON), in (from version 0.10.0); Corrective actions of a security review from Security Audit Toolkit, which is not part of the suite (JSON), in (from version 0.11.0); The JSON document of the suite's export and import, both ways |
| **When another app is away** | The app calls no other business app. Tasks that were sent here stay as checklists; the link to the source does not open. |
| **In isolated mode** | The app works with its own accounts. Other apps cannot send tasks or show its days, and the bell and the dashboard messages are off. |
| **Synchronization** | None between installations or devices. All browsers use the same server. |

### Meeting Minutes

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Topics for a meeting](#topics-for-a-meeting), with Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Business Calendar, Project Management, Invoicing. The person's coming items in the other app: title, day and link.
- [A room for a meeting](#a-room-for-a-meeting), with Office Booking. Free rooms, and a booking with the meeting's time, title and link.
- [Customer and partner details](#customer-and-partner-details), with Customer Management, Quotation Calculator, Contract Reminder. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [The project of hours, meetings and invoices](#the-project-of-hours-meetings-and-invoices), with Project Management. The code, name, status, dates and customer of a project; the hourly rate only for those who see it in Project Management.

**Is used**

- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Everything about a customer](#everything-about-a-customer), with Customer Management. The title, status, date and link of a customer's quotations, contracts, projects, invoices and meetings. No amounts.

|  |  |
| --- | --- |
| **Owns** | Meetings, their agendas and minutes; Decisions; Action items |
| **Files** | PDF and Markdown of the minutes (export); Draft minutes from AI Workflow Toolkit, which is not part of the suite (JSON), in (from version 0.13.0); The JSON document of the suite's export and import, both ways |
| **When another app is away** | The dialog names the app that is not reachable and lists the others. A meeting is saved even if its room booking cannot be changed; the booking is shown as out of step with a Try again button. A task's status stays as last known. |
| **In isolated mode** | The app works with its own accounts. Tasks, rooms, projects, customers and topics of other apps are hidden; the links that are there stay. |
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
- [Contract to invoice](#contract-to-invoice), with Invoicing. The customer, a row for each chosen payment with its period, sum without VAT and VAT rate, and a link to the contract. Back: the link of the draft.
- [Customer and partner details](#customer-and-partner-details), with Customer Management, Quotation Calculator. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [Payments that have been invoiced](#payments-that-have-been-invoiced), with Invoicing. Which payments of a contract are on an invoice, and the name, status and link of the invoice. No amounts.
- [Documents that expire](#documents-that-expire), with Document Expiry Tracker. A document to follow: title, category, expiry date, the responsible person and a link. Back: whether it is valid, expiring or expired.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [A contract from a quotation](#a-contract-from-a-quotation), with Quotation Calculator. An accepted quotation: title, number, customer, dates, sum without VAT and a link.
- [Customer and partner details](#customer-and-partner-details), with Customer Management, Quotation Calculator, Timesheet, Meeting Minutes, Project Management, Invoicing. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [Everything about a customer](#everything-about-a-customer), with Customer Management. The title, status, date and link of a customer's quotations, contracts, projects, invoices and meetings. No amounts.
- [Expected payments in the forecast](#expected-payments-in-the-forecast), with Cashflow Planner. Expected income of sent and accepted quotations, the recurring payments of contracts and the open amounts of invoices: sum, day and link. From Invoicing also which quotation or contract each invoice is about.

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
- [Onboarding plan of a new employee](#onboarding-plan-of-a-new-employee), with Staff Manager. People whose first employment begins soon or began lately: name, work email, job title, team, first day, supervisor and a link.
- [Documents that expire](#documents-that-expire), with Document Expiry Tracker. A document to follow: title, category, expiry date, the responsible person and a link. Back: whether it is valid, expiring or expired.

**Is used**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Meeting Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log, Project Management. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

|  |  |
| --- | --- |
| **Owns** | Onboarding plans and their tasks; Onboarding confirmations and completion reports; Onboarding templates |
| **Files** | Export: completion report as PDF; Export: a person's or a plan's data as JSON; Export and import: the suite's JSON document employee-onboarding-suite-export (through the suite only) |
| **When another app is away** | Booking, adding documents and the list of new employees say so after at most 5 seconds; booked days and typed details are kept. The plan, its tasks and the PDF report work. |
| **In isolated mode** | The app works with its own accounts. Desk bookings, the follow-up of documents and the new employees of Staff Manager are off; links stay. |
| **Synchronization** | None. Bookings and documents are sent once; their status is read when a plan's page is opened. The details of a new employee are copied once to the plan. |

### Quotation Calculator

Every connection is optional, and the app works without the others.

**Uses**

- [Products from the price lists](#products-from-the-price-lists), with Price List Builder. Products and services with their prices.
- [A contract from a quotation](#a-contract-from-a-quotation), with Contract Reminder. An accepted quotation: title, number, customer, dates, sum without VAT and a link.
- [Quotation to project](#quotation-to-project), with Project Management. The name, customer, dates, total without VAT, the chosen rows as tasks and a link to the quotation. Back: the link of the project.
- [Quotation project to Timesheet](#quotation-project-to-timesheet), with Timesheet. The project's id, code and name in Project Management, and the customer. Back: the link of the project in Timesheet.
- [Quotation to invoice](#quotation-to-invoice), with Invoicing. The customer, the chosen rows with their prices, discounts and VAT, the project and a link to the quotation. Back: the link of the draft.
- [Customer and partner details](#customer-and-partner-details), with Customer Management, Contract Reminder. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Customer and partner details](#customer-and-partner-details), with Customer Management, Contract Reminder, Timesheet, Meeting Minutes, Project Management, Invoicing. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [Everything about a customer](#everything-about-a-customer), with Customer Management. The title, status, date and link of a customer's quotations, contracts, projects, invoices and meetings. No amounts.
- [Expected payments in the forecast](#expected-payments-in-the-forecast), with Cashflow Planner. Expected income of sent and accepted quotations, the recurring payments of contracts and the open amounts of invoices: sum, day and link. From Invoicing also which quotation or contract each invoice is about.
- [Quotations into the forecast from a file](#quotations-into-the-forecast-from-a-file), with Cashflow Planner. Accepted and, if wanted, sent quotations as expected income.
- [Unit costs into a quotation](#unit-costs-into-a-quotation), with Expense Calculator. The chosen unit and hourly costs: name, unit, cost, VAT and how each was counted.

|  |  |
| --- | --- |
| **Owns** | Quotations and their revisions; Customers on quotations |
| **Files** | exports a quotation as PDF (Finnish or English); imports a logo (PNG or JPEG); exports and imports the suite's export document (JSON) through the dashboard; imports unit costs of Expense Calculator (JSON), from version 0.13.0; opens a quotation draft of AI Workflow Toolkit, which is not part of the suite (JSON), from version 0.15.0 |
| **When another app is away** | Price List Builder away: no products can be added from it and prices are not checked; rows are typed by hand. Contract Reminder, Project Management or Invoicing away: no draft is made there and trying again is safe. Customers are typed by hand. Existing links stay. |
| **In isolated mode** | The app works with its own accounts. Price lists, drafts to other apps and the customer search are off; rows and customers are typed by hand. The file of unit costs works. |
| **Synchronization** | None. Products and customers are copied once; a draft quotation can check whether a price has changed since. |

### Business Calendar

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Checklists, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log, Cashflow Planner, Staff Manager, Meeting Minutes, Project Management, Invoicing. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.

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

- [Products from the price lists](#products-from-the-price-lists), with Quotation Calculator, Invoicing. Products and services with their prices.
- [Any table into an app](#any-table-into-an-app), with CSV and Excel Toolbox. The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers.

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
- [Any table into an app](#any-table-into-an-app), with CSV and Excel Toolbox. The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers.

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

- [Expected payments in the forecast](#expected-payments-in-the-forecast), with Quotation Calculator, Contract Reminder, Invoicing. Expected income of sent and accepted quotations, the recurring payments of contracts and the open amounts of invoices: sum, day and link. From Invoicing also which quotation or contract each invoice is about.
- [Recorded payments as actual payments](#recorded-payments-as-actual-payments), with Invoicing. The day, amount and direction of each payment, and the name, customer and link of its invoice. Not the note of the payment.
- [Running costs into the forecast](#running-costs-into-the-forecast), with Expense Calculator. The fixed expenses of a scenario, as recurring payments; and back as expenses.
- [Quotations into the forecast from a file](#quotations-into-the-forecast-from-a-file), with Quotation Calculator. Accepted and, if wanted, sent quotations as expected income.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Any table into an app](#any-table-into-an-app), with CSV and Excel Toolbox. The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers.

|  |  |
| --- | --- |
| **Owns** | Planned and actual payments; Cash flow scenarios and forecasts |
| **Files** | in and out: CSV of planned payments; in: CSV of actual payments, for example a bank statement; out: CSV of the forecast; in: Expense Calculator CSV and Quotation Calculator JSON; out: Expense Calculator CSV; in and out: JSON backup (cashflow-planner-backup version 1); out: printed report, PDF through the browser's print dialog |
| **When another app is away** | The payments it gave last stay in the forecast, marked last known with their time. |
| **In isolated mode** | Local mode works as before, because it connects nowhere. Server mode does not start, because it needs the shared sign-in. |
| **Synchronization** | None. Local mode: each browser has its own plan. Server mode: one shared plan; every record has a version, and a change based on an old version is refused as a whole. |

### Staff Manager

Every connection is optional, and the app works without the others.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [People for a project](#people-for-a-project), with Project Management. The name, team and work email of people in the staff directory. Nothing about employments or absences.
- [Absences in the week of Timesheet](#absences-in-the-week-of-timesheet), with Timesheet. The approved days away of the person whose week is open, and a link. Not the type, the note or the reason.
- [Onboarding plan of a new employee](#onboarding-plan-of-a-new-employee), with Employee Onboarding. People whose first employment begins soon or began lately: name, work email, job title, team, first day, supervisor and a link.

|  |  |
| --- | --- |
| **Owns** | Employees and the staff directory; Teams and supervisors; Employments; Absences and leave balances |
| **Files** | People and approved absences as CSV, out; Everything about a person as JSON, out; Suite export and import document (JSON), both ways |
| **When another app is away** | Uses no other app. |
| **In isolated mode** | The app works with its own accounts. The bell, the dashboard and the shared sign-in are off. |
| **Synchronization** | None. Others read the people and the absences when they need them, and nothing is copied back. |

### Timesheet

Every connection is optional, and the app works without the others.

**Uses**

- [Customer and partner details](#customer-and-partner-details), with Customer Management, Quotation Calculator, Contract Reminder. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [The project of hours, meetings and invoices](#the-project-of-hours-meetings-and-invoices), with Project Management. The code, name, status, dates and customer of a project; the hourly rate only for those who see it in Project Management.
- [Hours that have been invoiced](#hours-that-have-been-invoiced), with Invoicing. The id and version of each entry on an invoice, whether the invoice is a draft or issued, and its name and link. No amounts.
- [Absences in the week of Timesheet](#absences-in-the-week-of-timesheet), with Staff Manager. The approved days away of the person whose week is open, and a link. Not the type, the note or the reason.
- [Customers and projects for journeys](#customers-and-projects-for-journeys), with Mileage Tracker. The names, codes and ids of the chosen customers and projects. No addresses, contacts or money.

**Is used**

- [Quotation project to Timesheet](#quotation-project-to-timesheet), with Quotation Calculator. The project's id, code and name in Project Management, and the customer. Back: the link of the project in Timesheet.
- [Hours of a project](#hours-of-a-project), with Project Management. Sums of recorded, approved and billable time. Never single entries or people.
- [Approved hours to an invoice](#approved-hours-to-an-invoice), with Invoicing. Approved billable entries: day, length, description, the person's name, project and customer. No prices.

|  |  |
| --- | --- |
| **Owns** | Working time entries; Weekly approvals; Projects for working time; Customers of working time projects |
| **Files** | A week as CSV and PDF, out; Everything about a person as JSON, out; Project reference file with the chosen projects for Mileage Tracker (JSON), out (from version 0.3.0, with single sign-on); Suite export and import document (JSON), both ways |
| **When another app is away** | The search says which app does not answer, and a customer or a project can be typed. |
| **In isolated mode** | The app works with its own accounts. The searches, the bell and the shared sign-in are off, and the other apps cannot read the hours. |
| **Synchronization** | None. A customer or a project is copied once, and later changes in either app stay there. The hours are read by the other apps when they need them. |

### Customer Management

Every connection is optional, and the app works without the others.

**Uses**

- [Customer and partner details](#customer-and-partner-details), with Quotation Calculator, Contract Reminder. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [Everything about a customer](#everything-about-a-customer), with Quotation Calculator, Contract Reminder, Project Management, Invoicing, Meeting Minutes. The title, status, date and link of a customer's quotations, contracts, projects, invoices and meetings. No amounts.
- [Customers and projects for journeys](#customers-and-projects-for-journeys), with Mileage Tracker. The names, codes and ids of the chosen customers and projects. No addresses, contacts or money.

**Is used**

- [Customer and partner details](#customer-and-partner-details), with Quotation Calculator, Contract Reminder, Timesheet, Meeting Minutes, Project Management, Invoicing. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.

|  |  |
| --- | --- |
| **Owns** | Customers: organisations and people; Contact persons and addresses of customers; Notes, categories and tags of customers; References from a customer to records in other systems |
| **Files** | Customers and their main contacts as CSV, both ways; Customers from the export documents of Quotation Calculator, Contract Reminder and Timesheet, in; Project reference file with the chosen customers for Mileage Tracker (JSON), out; Suite export and import document (JSON), both ways |
| **When another app is away** | The customer's page and the import name the app that does not answer, and show the others. |
| **In isolated mode** | The app works with its own accounts, and all files work. The records of the other apps, the bell and the shared sign-in are off, and the other apps cannot search the customers. Links stay. |
| **Synchronization** | None. The other apps read a customer when they need it and keep their own copy; their records are read when a customer's page is opened. |

### Project Management

Every connection is optional, and the app works without the others.

**Uses**

- [Follow-ups as tasks](#follow-ups-as-tasks), with Business Checklists, Employee Onboarding. A task: title, details, due date, the responsible person and a link to where it came from. Back: whether it is done.
- [Customer and partner details](#customer-and-partner-details), with Customer Management, Quotation Calculator, Contract Reminder. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [People for a project](#people-for-a-project), with Staff Manager. The name, team and work email of people in the staff directory. Nothing about employments or absences.
- [Hours of a project](#hours-of-a-project), with Timesheet. Sums of recorded, approved and billable time. Never single entries or people.
- [Invoices of a project](#invoices-of-a-project), with Invoicing. The number of invoices and drafts, the invoiced sum without VAT and what is unpaid.
- [Customers and projects for journeys](#customers-and-projects-for-journeys), with Mileage Tracker. The names, codes and ids of the chosen customers and projects. No addresses, contacts or money.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Quotation to project](#quotation-to-project), with Quotation Calculator. The name, customer, dates, total without VAT, the chosen rows as tasks and a link to the quotation. Back: the link of the project.
- [Everything about a customer](#everything-about-a-customer), with Customer Management. The title, status, date and link of a customer's quotations, contracts, projects, invoices and meetings. No amounts.
- [The project of hours, meetings and invoices](#the-project-of-hours-meetings-and-invoices), with Timesheet, Meeting Minutes, Invoicing. The code, name, status, dates and customer of a project; the hourly rate only for those who see it in Project Management.

|  |  |
| --- | --- |
| **Owns** | Projects, their members and milestones; Tasks of projects; Budgets, planned hours and costs of projects; Notes and links of projects |
| **Files** | Projects and tasks as CSV, out; A project as a printed page, PDF through the browser's print dialog; Project reference file with the chosen projects for Mileage Tracker (JSON), out; Corrective actions of a security review from Security Audit Toolkit, which is not part of the suite (JSON), in (from version 0.3.0); Backup file of the app (JSON), both ways; Suite export and import document (JSON), both ways |
| **When another app is away** | The page names the app that does not answer within 5 seconds, and everything else works. Customers and members can always be typed. |
| **In isolated mode** | The app works with its own accounts. The questions to other apps, the bell and the shared sign-in are off, and the other apps cannot read the projects. Links stay. |
| **Synchronization** | None. Hours and invoices are asked for when a page shows them, and a task that is done in the other app becomes done here once. A project tells when its customer's details have changed in the register, and the person decides whether to take them. |

### Invoicing

Every connection is optional, and the app works without the others.

**Uses**

- [Products from the price lists](#products-from-the-price-lists), with Price List Builder. Products and services with their prices.
- [Customer and partner details](#customer-and-partner-details), with Customer Management, Quotation Calculator, Contract Reminder. Name, business ID, contact person, email, phone and address; from Customer Management also the billing details and the payment term.
- [The project of hours, meetings and invoices](#the-project-of-hours-meetings-and-invoices), with Project Management. The code, name, status, dates and customer of a project; the hourly rate only for those who see it in Project Management.
- [Approved hours to an invoice](#approved-hours-to-an-invoice), with Timesheet. Approved billable entries: day, length, description, the person's name, project and customer. No prices.

**Is used**

- [Topics for a meeting](#topics-for-a-meeting), with Meeting Minutes. The person's coming items in the other app: title, day and link.
- [Other apps' days on the calendar](#other-apps-days-on-the-calendar), with Business Calendar. The person's deadlines, bookings, meetings, loans, payments and absences: title, day and link.
- [Quotation to invoice](#quotation-to-invoice), with Quotation Calculator. The customer, the chosen rows with their prices, discounts and VAT, the project and a link to the quotation. Back: the link of the draft.
- [Contract to invoice](#contract-to-invoice), with Contract Reminder. The customer, a row for each chosen payment with its period, sum without VAT and VAT rate, and a link to the contract. Back: the link of the draft.
- [Everything about a customer](#everything-about-a-customer), with Customer Management. The title, status, date and link of a customer's quotations, contracts, projects, invoices and meetings. No amounts.
- [Hours that have been invoiced](#hours-that-have-been-invoiced), with Timesheet. The id and version of each entry on an invoice, whether the invoice is a draft or issued, and its name and link. No amounts.
- [Payments that have been invoiced](#payments-that-have-been-invoiced), with Contract Reminder. Which payments of a contract are on an invoice, and the name, status and link of the invoice. No amounts.
- [Invoices of a project](#invoices-of-a-project), with Project Management. The number of invoices and drafts, the invoiced sum without VAT and what is unpaid.
- [Expected payments in the forecast](#expected-payments-in-the-forecast), with Cashflow Planner. Expected income of sent and accepted quotations, the recurring payments of contracts and the open amounts of invoices: sum, day and link. From Invoicing also which quotation or contract each invoice is about.
- [Recorded payments as actual payments](#recorded-payments-as-actual-payments), with Cashflow Planner. The day, amount and direction of each payment, and the name, customer and link of its invoice. Not the note of the payment.
- [Journeys on an invoice](#journeys-on-an-invoice), with Mileage Tracker. The business journeys of a period that have a customer or a project: day, route, purpose, distance, customer and project. No private journeys, and nothing of the vehicle, the odometer, the notes or the driver's compensation.

|  |  |
| --- | --- |
| **Owns** | Invoices and credit notes; Payments of invoices; VAT rates for invoices; Customers on invoices |
| **Files** | Invoices and credit notes as PDF in Finnish or English, out; Invoices and payments of a period as CSV for accounting, out; Journeys made for customers, from Mileage Tracker (JSON), in (from version 0.3.0); Suite export and import document (JSON), both ways |
| **When another app is away** | The search says which app does not answer, and the details can be typed. An invoice with hours is not issued before the hours have been checked in Timesheet, unless the person confirms having checked them; the audit log has that. |
| **In isolated mode** | The app works with its own accounts. The searches, drafts from quotations, the bell and the shared sign-in are off, and Cashflow Planner does not get the invoices. Links stay. |
| **Synchronization** | None. What is taken from another app is copied, and an issued invoice never changes. A draft tells when its customer's details have changed in the register, and the person decides whether to take them. The hours of a draft are checked in Timesheet again before the invoice is issued. |

### Expense Calculator

Every connection is optional, and the app works without the others.

**Uses**

- [Unit costs into a quotation](#unit-costs-into-a-quotation), with Quotation Calculator. The chosen unit and hourly costs: name, unit, cost, VAT and how each was counted.

**Is used**

- [Running costs into the forecast](#running-costs-into-the-forecast), with Cashflow Planner. The fixed expenses of a scenario, as recurring payments; and back as expenses.
- [Any table into an app](#any-table-into-an-app), with CSV and Excel Toolbox. The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers.

|  |  |
| --- | --- |
| **Owns** | Cost and break-even scenarios; Unit costs and hourly costs |
| **Files** | Expenses as CSV, both ways; Scenario and comparison summaries as PDF, out; Unit and hourly costs for Quotation Calculator (JSON), out (from version 0.2.0) |
| **When another app is away** | Cashflow Planner and Quotation Calculator are not contacted. A file waits until the person imports it. |
| **Synchronization** | None. Two computers have separate data. |

### CSV and Excel Toolbox

Every connection is optional, and the app works without the others.

**Uses**

- [Any table into an app](#any-table-into-an-app), with Mileage Tracker, Stock Counter, Price List Builder, Cashflow Planner, Expense Calculator, Equipment Checkout. The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers.

|  |  |
| --- | --- |
| **Owns** | none |
| **Files** | Reads CSV, TSV, TXT, XLSX and XLSM; Writes CSV and XLSX; Imports and exports presets as JSON; Writes the import files of six apps with ready templates (from version 0.3.0) |
| **When another app is away** | No effect: the file waits on the computer until the person imports it. |
| **Synchronization** | None. |

### Stock Counter

Every connection is optional, and the app works without the others.

**Uses**

- [Counting equipment with a phone](#counting-equipment-with-a-phone), with Equipment Checkout. The list of items to count. Back: what was found, missing, on loan or unknown.
- [Differences of a stock count as tasks](#differences-of-a-stock-count-as-tasks), with Business Checklists. The chosen differences: product code, name, location, unit, expected and counted quantity, and the name and time of the count.

**Is used**

- [Any table into an app](#any-table-into-an-app), with CSV and Excel Toolbox. The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers.

|  |  |
| --- | --- |
| **Owns** | Stock counts made from a product list; An equipment count until it has been sent |
| **Files** | Product lists as CSV, in; Discrepancy report as CSV, out; Chosen differences of a product count as follow-up tasks for Business Checklists (JSON), out (from version 0.3.0) |
| **When another app is away** | Without Equipment Checkout a new list cannot be downloaded. A finished count stays fixed on the phone, and Try sending again sends the same request. |
| **Synchronization** | None. The equipment list is downloaded once, and the result is sent once, one way. |

### Mileage Tracker

Every connection is optional, and the app works without the others.

**Uses**

- [Journeys on an invoice](#journeys-on-an-invoice), with Invoicing. The business journeys of a period that have a customer or a project: day, route, purpose, distance, customer and project. No private journeys, and nothing of the vehicle, the odometer, the notes or the driver's compensation.

**Is used**

- [Customers and projects for journeys](#customers-and-projects-for-journeys), with Customer Management, Project Management, Timesheet. The names, codes and ids of the chosen customers and projects. No addresses, contacts or money.
- [Any table into an app](#any-table-into-an-app), with CSV and Excel Toolbox. The rows of the person's own table in the import format of the app: journeys, products, prices, payments, expenses, equipment or borrowers.

|  |  |
| --- | --- |
| **Owns** | Vehicles and odometer readings; Journeys; Compensation rates; The device's own list of customers and projects for journeys |
| **Files** | Journeys of a month or a year as CSV, out; Journeys made for customers and projects, for Invoicing (JSON), out (from version 0.3.0); Journeys as CSV, in (from version 0.2.0); Customers and projects from a project reference file (JSON), in (from version 0.2.0); Backup of everything (JSON), both ways (from version 0.2.0) |
| **When another app is away** | No effect: files are moved by the person, and no app is contacted. |
| **Synchronization** | None. Each device has its own log. A backup of one can be restored on another, which adds what is missing or replaces the log. |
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

Mileage Tracker and the planned Field Reporting could have connections of this kind. **They have none now.**

## Potential future integrations

**None of these exists.** They are ideas that have been thought through, so that a later decision starts from the right place. Many need
an app that does not exist yet (*planned*). Before building one, go through the [checklist](new-app-checklist.md).

| Integration | Benefit | Direction and owner | Method | Needs | Work |
| --- | --- | --- | --- | --- | --- |
| Staff Manager → Employee Onboarding | A new employee's name, team and first day are picked instead of typed | Read by Employee Onboarding; the person belongs to Staff Manager, the plan to Employee Onboarding | Read-only lookup when the plan is made | A staff directory endpoint in the contract | Small |
| Mileage Tracker → Travel Expenses | Chosen journeys become a claim without typing | Sent by the person; the journeys belong to Mileage Tracker, the claim to Travel Expenses | Submission of a snapshot; a CSV file does for the beginning | Travel Expenses (*planned*), an optional sign-in in the app | Medium |
| Mileage Tracker → Invoicing | Customer visits are invoiced by the kilometre | Sent once; the invoice row belongs to Invoicing | Submission or CSV | A mark on journeys that have been invoiced | Medium |
| Mileage Tracker → Project Management | A project's driving is seen in its costs | Sent once; the project belongs to Project Management | Submission or CSV | A cost endpoint in Project Management | Medium |
| Staff Manager → Shift Planner | Shifts take teams and absences into account | Read by Shift Planner; the absences belong to Staff Manager | Read-only lookup | Shift Planner (*planned*); the agenda endpoint already gives absences | Medium |
| Project Management → Invoicing | A project's stages are invoiced as agreed | Read by Invoicing | Lookup, kept as a snapshot | Instalments in Project Management's plan | Large |
| Field Reporting → Business Checklists | Follow-ups of a site visit become tasks | Sent by the person; the report belongs to Field Reporting, the task to Business Checklists | The [task endpoints](integration.md#task-endpoints), which exist | Field Reporting (*planned*) | Small after the app |
| Field Reporting → Work Orders | A report closes or opens a work order | Sent by the person; the order belongs to Work Orders | Submission with a version check | Both (*planned*) | Medium |
| Work Orders → Maintenance Log | Finished work is written into the history of the machine | Sent once; the history belongs to Maintenance Log | Submission | Both (*planned*); the border with Equipment Checkout | Medium |
| Work Orders → Invoicing | Finished work is invoiced | Read by Invoicing | Lookup, kept as a snapshot | Work Orders (*planned*) | Medium |
| Service Requests → Work Orders | A request becomes a work order, and the customer sees how it goes | Sent once, and the status asked; each belongs to its own app | Submission and status lookup, as with tasks | Both (*planned*) | Medium |

Checked and left out of the list, because it exists: a customer from Customer Management or Quotation Calculator to the other apps,
hours to a project and an invoice, a quotation to a project and an invoice, and absences from Staff Manager to Business Calendar.
