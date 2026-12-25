# How the apps work together

Which app uses which, and the [journey](../README.md#journeys-through-the-suite) that tries it in a real browser.
The [integration contract](integration.md) describes each connection in detail. The apps call each other on the
server with the signed-in person's own access token, so nobody sees more through another app than in the app itself.

## Every app and the dashboard

Every app gives the dashboard its figures, today's items, notifications and example data, its data for moving to
another server, and takes sign-in from the suite. The journeys `access`, `morning`, `links`, `pages`, `roles` and
`signout` try these.

## Who uses whom

The app in the row uses the app in the column.

| | Checklists | Onboarding | Booking | Documents | Contracts | Quotations | Price lists | Equipment |
| --- | :-: | :-: | :-: | :-: | :-: | :-: | :-: | :-: |
| **Meeting Minutes** | task, topic | task, topic | room, topic | topic | topic | topic | topic | topic |
| **Business Calendar** | task, day | task, day | day | day | day | day | day | day |
| **Contract Reminder** | task | task | | certificate | – | customer | | |
| **Document Expiry Tracker** | task | task | | – | | | | |
| **Handover Log** | task | task | | | | | | problem |
| **Employee Onboarding** | | – | desk | certificate | | | | |
| **Quotation Calculator** | | | | | contract draft, customer | – | product | |
| **Cashflow Planner** | | | | | payment | payment | | |
| **JSP-Timesheet** | | | | | | customer | | |
| **Stock Counter** (Android) | | | | | | | | count |

Meeting Minutes takes topics, and Business Calendar shows days, also of Handover Log, Cashflow Planner and
JSP-StaffManager, and of each other.

| Connection | What it means | Journey |
| --- | --- | --- |
| task | An item is sent as a task, and its app shows when the task is done | `tasks`, `task` |
| topic | The other app's coming items as topics of a meeting's agenda | `meeting` |
| day | The other app's deadlines on the calendar | `calendar`, `absence` |
| room, desk | A booking in Office Booking | `meeting`, `room`, `hr` |
| certificate | A document whose validity Document Expiry Tracker follows | `certificates`, `hr` |
| customer | A customer or partner is found and filled in | `customers`, `projects` |
| product | A product and its price from a price list | `prices`, `sale` |
| contract draft | An accepted quotation becomes a contract draft | `sale` |
| payment | Expected payments in the forecast | `money`, `sale` |
| problem | Broken or missing equipment is reported | `handover` (finds the equipment, sends nothing) |
| count | The phone's inventory count | `phone` |

Employee Onboarding as the place of a task needs an onboarding in progress that the person takes care of, so the
journeys try the tasks with Business Checklists only. Cashflow Planner also imports the CSV file of Expense
Calculator (desktop), which no journey tries.

## Apps that use no other app yet

JSP-StaffManager uses no other app: the others only show its absences. Business Checklists, Office Booking, Price
List Builder and Equipment Checkout are used by others and use none themselves. JSP-MileageTracker, Expense
Calculator, CSV Excel Toolbox and Field Reporting work on their own without a connection to the suite.
