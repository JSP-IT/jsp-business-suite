#!/usr/bin/env bash
# Walks through a running suite in a real browser the way people use it, from app to app, and tells what broke.
# Run with --help for the journeys and the settings.
set -euo pipefail

usage() {
  cat <<'TEXT'
Usage: scripts/journeys.sh [options] [journey ...]

Journeys (all of them without a name):
  access        everyone    every app on the person's dashboard opens signed in
  today         everyone    Today has the same overdue, waiting and due items as the apps' own numbers; Only my tasks
  header        admin       every app's header fits from a phone to a wide screen, the link back first
  widths        admin       every page in the apps' menus fits a phone, no button or field is cut away
  language      supervisor  every app follows the dashboard's language, and the dashboard the switch in an app (2 minutes)
  morning       supervisor  today's list leads to the right page in each app and back
  links         supervisor  a link from an email opens its page in every app, also when the sign-in comes in between
  pages         supervisor  the dashboard's own pages, the downloads and the language
  roles         employee    what the person has no role for stays closed
  signout       employee    signing out of the dashboard, or of one app, signs out everywhere
  calendar      supervisor  the other apps' deadlines show in Business Calendar and open in their app
  meeting       supervisor  a meeting finds free rooms and topics from the other apps
  tasks         supervisor  five apps can send a task to Business Checklists
  money         finance     an accepted quotation and the contracts are in the cash flow forecast
  customers     finance     Quotation Calculator and Contract Reminder find each other's customers and partners
  prices        finance     a quotation finds the products of Price List Builder
  certificates  finance     a contract offers the documents of Document Expiry Tracker
  projects      admin       a project of Timesheet finds the customers of Quotation Calculator
  register      finance     a customer's page shows the records of the other apps, and a quotation finds the customer
  delivery      admin       a project finds its customer; hours and invoices find the project and the approved hours
  hr            hr          a newcomer's plan shows free desks and offers the documents
  handover      supervisor  a handover finds equipment to report a problem of
  phone         supervisor  Stock Counter's sign-in and requests work as from an Android phone (a count with --write)
 With --write also:
  absence       employee, supervisor  request, approval, shared calendar and cancelling
  hours         employee    a time entry is added and deleted
  desk          employee    a desk is booked and the booking is cancelled
  room          supervisor  a meeting gets a room in Office Booking and gives it up
  task          supervisor  an action item is sent, done in Business Checklists and shown as done (over a minute)
  sale          finance     from the price list to a quotation, a contract draft and the cash flow forecast
  opening       supervisor, admin  a quotation's project is opened in Timesheet, once, and only by an administrator
  invoiced      admin       Timesheet shows which approved hours are not invoiced, on a draft and on an invoice
  details       supervisor, admin  a project and an invoice draft tell that the customer's address has changed
  project       supervisor, employee, admin  a project with a member, tasks, costs and a note; a task is done in Business Checklists (2 minutes)
  week          supervisor, employee, admin  a week of hours is sent, returned, corrected and approved, and shows in the project and for an invoice
  staffing      hr, supervisor, employee  a new person with employment, team and leave balance; an absence is refused with a reason
  away          supervisor, employee, admin  an approved absence shows in the week of Timesheet, without its reason and not as hours
  arrival       hr, supervisor, employee  a new person of Staff Manager gets an onboarding plan, one and not two, and a plan made by hand is connected
  newcomer      hr, supervisor, employee, admin  an onboarding plan from a template, its tasks, a desk and a document
  checklist     supervisor, employee, admin  a checklist from a template is ticked, completed and reopened; a schedule is added and deleted
  references    admin, employee  the customer and project files of three apps for Mileage Tracker agree with each other
  invoice       admin, employee  a quotation on two invoice drafts, issued, paid and credited, in the project and the forecast
  catalog       finance, employee  a row of an invoice draft from a price list, with the right price
  contract      finance, admin, employee  a contract made by hand, its deadline and payments in the other apps, renewed, ended, deleted
  billing       finance, admin, employee  the months of a contract on an invoice draft, each once, in the forecast, credited and free again
  payments      finance, employee  payments of an invoice become actual payments of the plan, each once; left out, taken back, removed
  travel        finance, admin, employee  a file of Mileage Tracker's journeys on an invoice, each once; wrong files refused, credited and free again
  tables        finance, admin, employee  files of CSV and Excel Toolbox in a price list, the plan and the equipment register; mistakes are refused
  customer      finance, admin, employee  a customer with a contact person and a note, a duplicate merged, archived, restored, deleted
  import        finance, admin, employee  customers of two apps are imported to Customer Management, and not twice
  pricing       finance, employee  a new price goes to a new quotation and not to a saved one
  proposal      finance     a quotation draft of AI Workflow Toolkit is corrected and becomes a draft quotation without prices; wrong files are refused
  forecast      finance, admin, employee  payments added by hand and from files to the plan, and unit costs to a quotation
  loan          admin, supervisor, employee  an item is lent to a new borrower, extended, shown in Today and returned; no second loan
  problem       supervisor, employee, admin  a handover with a follow-up is acknowledged, and a problem is reported to Equipment Checkout once
  document      supervisor, employee, admin  a document's renewal is sent as a task, done, renewed, archived, deleted (over a minute)
  minutes       supervisor, employee, admin  a meeting from a template with topics, project, customer, decision and action; files, deletion
  yearplan      supervisor, employee, admin  a deadline in Business Calendar is moved, sent as a task, done, deleted (over a minute)
  discrepancies supervisor, employee, admin  a task file of Stock Counter is imported to Business Checklists once; damaged files are refused
  corrections   supervisor, admin  the corrective actions of a security review are imported to Business Checklists once; a changed file is refused
  remediation   supervisor, employee, admin  the corrective actions of a security review become a project, each once; wrong files are refused
  transcript    supervisor, employee, admin  draft minutes of AI Workflow Toolkit are corrected and become a meeting, once; names are not connected by themselves
  notices       admin, supervisor, employee  a message to everyone is written, seen, closed, changed and ended; the bell counts right
  example       admin       example data is removed from every app and added again (the organisation's own data stays)

Options:
  --write            also run the journeys that write. They clean up after themselves, but the history of the apps
                     and the notifications keep a trace, and what the apps do not delete stays: credited
                     invoices, closed projects and a team in Timesheet, a refused and a cancelled absence, cancelled
                     bookings, a retired item with its loan, a handover in a team out of use, an inventory count, a
                     finished checklist and an archived contract draft. Use a test installation.
  --env FILE         read the settings below from FILE (lines NAME=value; it is not run as a script)
  --pictures FOLDER  save a picture of each step there. A failure always saves one (default: a temporary folder).
  --headed           show the browser
  --coverage FILE    write the pages that were opened and the requests that changed something to FILE
  --list             list the names of the journeys

Settings, from the environment or --env FILE:
  PORTAL_URL                 address of the suite, default http://localhost:8480
  JOURNEY_SUPERVISOR         email of a person in the group Managers
  JOURNEY_EMPLOYEE           email of a person in the group Staff, whose supervisor the one above is in
                             Staff Manager
  JOURNEY_FINANCE            email of a person who sees contracts, quotations and cash flow
  JOURNEY_HR                 email of a person who sees onboarding
  JOURNEY_ADMIN              email of an administrator. Many journeys with --write need one to delete what they made
  JOURNEY_PASSWORD           their password, or JOURNEY_<ROLE>_PASSWORD for each
  BROWSER_CHANNEL            chrome (default) or msedge: the locally installed browser
A journey whose person is not set is skipped. The people must have signed in once and chosen their own password.
The journeys look for the example data, so add it first on the dashboard's page Example data.

The exit code is 0 when nothing failed, 1 when a journey failed and 2 when the settings are wrong.
TEXT
}

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
args=()
while [ $# -gt 0 ]; do
  case $1 in
    -h | --help) usage; exit 0 ;;
    --env)
      [ -r "${2:-}" ] || { echo "Cannot read the settings file: ${2:-(none given)}" >&2; exit 2; }
      while IFS= read -r line || [ -n "$line" ]; do
        line=${line%$'\r'}
        case $line in
          PORTAL_URL=* | BROWSER_CHANNEL=* | JOURNEY_*=*)
            name=${line%%=*}
            [[ $name =~ ^[A-Z_]+$ ]] && export "$name=${line#*=}"
            ;;
        esac
      done < "$2"
      shift 2
      ;;
    *) args+=("$1"); shift ;;
  esac
done

command -v node > /dev/null || { echo "Node.js 20 or newer is needed: https://nodejs.org/" >&2; exit 2; }

# Playwright drives the locally installed browser, so only the small library is fetched, once, into the user's cache.
version=1.66.1
modules=${XDG_CACHE_HOME:-$HOME/.cache}/jsp-suite-journeys/$version
if [ ! -d "$modules/node_modules/playwright-core" ]; then
  echo "Fetching playwright-core $version into $modules" >&2
  mkdir -p "$modules"
  npm install --silent --no-save --ignore-scripts --prefix "$modules" "playwright-core@$version" >&2
fi

exec node "$here/journeys.mjs" --modules "$modules" "${args[@]}"
