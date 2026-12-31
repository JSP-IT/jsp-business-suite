# Data ownership

Every record has one owner: the app where it is made, changed and deleted, and whose word counts when two apps say
different things. This page says who owns what, and how the apps use each other's records without making a second original.
See also [operating modes](operating-modes.md) and [how the apps work together](app-connections.md).

## The rules

1. **One record, one owner.** The owner's server checks every change and the person's right to make it.
2. **No common database.** Each app has its own storage. The others use its documented interface, never its tables.
3. **Others refer, they do not copy the original.** They keep the record's stable identifier, its title and a link, and ask for
   the rest when it is needed.
4. **A copy is a picture of a moment.** The price on a quotation or the customer's address on a contract is meant to stay
   as it was. It is not updated from behind.
5. **Working alone.** Without the owner's app, the person types the same thing. The app then owns what was typed.

## Who owns what

<!-- appdocs:owners -->
| Record | Owner | Where it is stored |
| --- | --- | --- |
| Checklist templates and their schedules | [Business Checklists](https://github.com/JSP-IT/business-checklists) | On the server |
| Checklists, their items and completion history | [Business Checklists](https://github.com/JSP-IT/business-checklists) | On the server |
| Meetings, their agendas and minutes | [Meeting Minutes](https://github.com/JSP-IT/meeting-minutes) | On the server |
| Decisions | [Meeting Minutes](https://github.com/JSP-IT/meeting-minutes) | On the server |
| Action items | [Meeting Minutes](https://github.com/JSP-IT/meeting-minutes) | On the server |
| Rooms, desks and other bookable resources | [Office Booking](https://github.com/JSP-IT/office-booking) | On the server |
| Reservations and availability | [Office Booking](https://github.com/JSP-IT/office-booking) | On the server |
| Contracts and their drafts | [Contract Reminder](https://github.com/JSP-IT/contract-reminder) | On the server |
| Contract deadlines and reminders | [Contract Reminder](https://github.com/JSP-IT/contract-reminder) | On the server |
| Suppliers and other partners on contracts | [Contract Reminder](https://github.com/JSP-IT/contract-reminder) | On the server |
| Certificates, permits and other expiring documents | [Document Expiry Tracker](https://github.com/JSP-IT/document-expiry-tracker) | On the server |
| Document renewals and their reminders | [Document Expiry Tracker](https://github.com/JSP-IT/document-expiry-tracker) | On the server |
| Onboarding plans and their tasks | [Employee Onboarding](https://github.com/JSP-IT/employee-onboarding) | On the server |
| Onboarding confirmations and completion reports | [Employee Onboarding](https://github.com/JSP-IT/employee-onboarding) | On the server |
| Onboarding templates | [Employee Onboarding](https://github.com/JSP-IT/employee-onboarding) | On the server |
| Quotations and their revisions | [Quotation Calculator](https://github.com/JSP-IT/quotation-calculator) | On the server |
| Customers on quotations | [Quotation Calculator](https://github.com/JSP-IT/quotation-calculator) | On the server |
| Annual activities and their completions | [Business Calendar](https://github.com/JSP-IT/business-calendar) | In the browser, or on the server in server mode |
| Price lists, products and list prices | [Price List Builder](https://github.com/JSP-IT/price-list-builder) | In the browser, or on the server in server mode |
| Equipment and its condition | [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | On the server |
| Loans and returns | [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | On the server |
| Borrowers | [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | On the server |
| Problem reports of equipment | [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | On the server |
| Inventory counts of equipment | [Equipment Checkout](https://github.com/JSP-IT/equipment-checkout) | On the server |
| Shift handovers, acknowledgements and amendments | [Handover Log](https://github.com/JSP-IT/handover-log) | On the server |
| Follow-ups of handovers | [Handover Log](https://github.com/JSP-IT/handover-log) | On the server |
| Planned and actual payments | [Cashflow Planner](https://github.com/JSP-IT/cashflow-planner) | In the browser, or on the server in server mode |
| Cash flow scenarios and forecasts | [Cashflow Planner](https://github.com/JSP-IT/cashflow-planner) | In the browser, or on the server in server mode |
| Employees and the staff directory | [Staff Manager](https://github.com/JSP-IT/staff-manager) | On the server |
| Teams and supervisors | [Staff Manager](https://github.com/JSP-IT/staff-manager) | On the server |
| Employments | [Staff Manager](https://github.com/JSP-IT/staff-manager) | On the server |
| Absences and leave balances | [Staff Manager](https://github.com/JSP-IT/staff-manager) | On the server |
| Working time entries | [Timesheet](https://github.com/JSP-IT/timesheet) | On the server |
| Weekly approvals | [Timesheet](https://github.com/JSP-IT/timesheet) | On the server |
| Projects for working time | [Timesheet](https://github.com/JSP-IT/timesheet) | On the server |
| Customers of working time projects | [Timesheet](https://github.com/JSP-IT/timesheet) | On the server |
| Customers: organisations and people | [Customer Management](https://github.com/JSP-IT/customer-management) | On the server |
| Contact persons and addresses of customers | [Customer Management](https://github.com/JSP-IT/customer-management) | On the server |
| Notes, categories and tags of customers | [Customer Management](https://github.com/JSP-IT/customer-management) | On the server |
| References from a customer to records in other systems | [Customer Management](https://github.com/JSP-IT/customer-management) | On the server |
| Projects, their members and milestones | [Project Management](https://github.com/JSP-IT/project-management) | On the server |
| Tasks of projects | [Project Management](https://github.com/JSP-IT/project-management) | On the server |
| Budgets, planned hours and costs of projects | [Project Management](https://github.com/JSP-IT/project-management) | On the server |
| Notes and links of projects | [Project Management](https://github.com/JSP-IT/project-management) | On the server |
| Invoices and credit notes | [Invoicing](https://github.com/JSP-IT/invoicing) | On the server |
| Payments of invoices | [Invoicing](https://github.com/JSP-IT/invoicing) | On the server |
| VAT rates for invoices | [Invoicing](https://github.com/JSP-IT/invoicing) | On the server |
| Customers on invoices | [Invoicing](https://github.com/JSP-IT/invoicing) | On the server |
| Cost and break-even scenarios | [Expense Calculator](https://github.com/JSP-IT/expense-calculator) | On the device |
| Unit costs and hourly costs | [Expense Calculator](https://github.com/JSP-IT/expense-calculator) | On the device |
| Stock counts made from a product list | [Stock Counter](https://github.com/JSP-IT/stock-counter) | On the device |
| An equipment count until it has been sent | [Stock Counter](https://github.com/JSP-IT/stock-counter) | On the device |
| Vehicles and odometer readings | [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | On the device |
| Journeys | [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | On the device |
| Compensation rates | [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | On the device |
| The device's own list of customers and projects for journeys | [Mileage Tracker](https://github.com/JSP-IT/mileage-tracker) | On the device |
<!-- /appdocs:owners -->

CSV and Excel Toolbox owns nothing: it works on the person's own files.

People's **accounts, groups and passwords** belong to Keycloak in the suite, and to each app when it is used alone. An
employee in Staff Manager is a different thing from an account: a person may have either without the other.

### Alone and in the suite

| | The app alone | In the suite |
| --- | --- | --- |
| The app's own records | The app | The app |
| Who may sign in, and roles | The app | Keycloak |
| A customer | The app where it was typed | Customer Management. The others find the customer there and keep their own copy for the quotation, contract, project, hours or invoice. Without Customer Management each app has its own customers, and they can be filled in from each other. |
| A project | The app where it was typed | Project Management. Timesheet keeps its own projects for the hours, and an administrator links them to the common ones. |
| People who have onboardings or loans, or who do handovers | The app where they were typed | The same today. Staff Manager owns the employee records. Project Management finds the members of a project there and the calendar shows the absences, but the other apps do not read them yet. |

When an app joins the suite, its records stay its own and only the sign-in changes hands. When a new app starts to own a kind
of record, such as customers, moving the ownership is an explicit step: export, check, import, and only then the old place
starts to refer to the new one. Until that has been done, the old place is the owner.

**Moving the customers to Customer Management:** its page *Import* brings them from Quotation Calculator and Contract Reminder directly, and
from the export file of these and Timesheet. It shows first what would be added, what is there already and what differs, and
changes nothing in the other apps. Every customer remembers where it was brought from. After that new customers are added to Customer
Management. The old quotations, contracts and projects keep the details they were made with; their customers can be linked to the new record.

### Planned apps

These apps do not exist. The owner is agreed on beforehand, so that nobody builds a second one.

| Record | Owner when the app exists | Until then |
| --- | --- | --- |
| Travel expense claims | Travel Expenses | Outside the suite; journeys come from Mileage Tracker as CSV |
| Work shifts | Shift Planner | Outside the suite |
| Work orders | Work Orders | Outside the suite |
| Maintenance history | Maintenance Log | Equipment Checkout, for the dates of care |
| Service requests | Service Requests | Outside the suite |
| Field reports | Field Reporting, on the device | Outside the suite |

New shared business apps start as server apps that work alone, have isolated mode and an appropriate place in the suite, and have
neither offline editing nor synchronization. Field Reporting suits offline use.

## Synchronization

The apps do not synchronize. In this order, use:

1. a request at the moment of need, with the person's own permissions;
2. a link and a stable identifier;
3. a one-way submission that the person starts;
4. a file that the person exports and imports.

Not without a written need and a decision of its own: changes in both directions, copies of another app's database,
joining changes that conflict, "the last one wins", background copying, transactions across apps, CRDTs, event sourcing
or a message broker. The proposal then tells who owns the records, what happens in a conflict and on failure, how the data is
recovered and how it is tested.

## When data is sent to another app

- **The receiver decides.** It checks the person's rights and the content, even though the sender has done so.
- **The same thing once.** The request has an idempotency key made from the record. A lost answer is followed by the same request,
  which gives the same task, booking or document.
- **An old version does not overwrite a new one.** Records have a version, and a change based on an old one is refused with a
  message that a person understands.
- **Nothing is lost silently.** When the other app does not answer, the person's work stays where it was, with the reason and a way
  to try again. Tries are limited.
- **It can be seen.** The record shows what was sent, where and how it is doing.

## Work that is done offline

**Stock Counter and Equipment Checkout** are the model. The register belongs to Equipment Checkout. The phone takes a list
for one count, the count is done without a network, and the person sends the result. The first attempt fixes the result and
its key, so sending again cannot make a second count. Equipment Checkout compares the result with the register of that moment.

**Mileage Tracker and a future Travel Expenses.** The journeys belong to Mileage Tracker. The person would send the chosen
journeys once; Travel Expenses would own the claim and keep what was sent as it was, with a reference to the journeys. A
correction would be a new step in the claim, not a silent change. The mileage database would not be synchronized.

**A future Field Reporting and Business Checklists.** The report would belong to Field Reporting. A finished report could be
sent to make follow-up tasks, which belong to Business Checklists.

The last two do not exist.
