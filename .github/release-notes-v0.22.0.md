The apps hand over more by themselves: a contract's payments and the kilometres driven for a customer become an invoice, recorded payments reach the cash flow plan, the week shows who is away, and a new employee gets an onboarding plan.

## Added

- **From a contract to an invoice.** Choose the months, quarters or years of a contract that brings income in Contract Reminder, and Invoicing gets a draft with a row for each. The contract's page shows what has been invoiced already.
- **From an invoice to the cash flow plan.** The payments recorded in Invoicing can be taken to the actual payments of Cashflow Planner. You choose what each one is, so money that came from a bank statement too is not counted twice.
- **Absences on the week.** Timesheet shows on which days the person is away, from the approved absences of Staff Manager, without the type or the reason.
- **From a new employee to an onboarding plan.** Employee Onboarding offers the new employees of Staff Manager to their supervisor, with the details filled in.
- **From journeys to an invoice.** Mileage Tracker 0.3.0 saves the journeys made for customers and projects as a file, and Invoicing makes rows of them at the price you give. The file has no private journeys and nothing of the driver's compensation.

Nothing is sent, issued or approved by itself: a person checks each of these. A payment or a journey is on one invoice at a time, and an employee has one plan. A deleted draft or a credited invoice frees what was on it.

## How it has been tried

- 59 journeys walk through most of the paths of every app and every connection in a real browser, as five people with different roles. Run them yourself in a test installation with `scripts/journeys.sh`.

## Update

From 0.20 or 0.21, take a backup, download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
# Brings the settings of Keycloak up to date. This can take several minutes and can be run again at any time
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

Do not leave out the last command: the new connections need it. There are no new apps or addresses, and nothing to add to `.env`. The apps update their own databases at the start. From older versions, see the [README](https://github.com/JSP-IT/jsp-business-suite#backup-restore-and-upgrades).

## Install

Download `jsp-business-suite-v0.22.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.22.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.22 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.22.0` (also `:0.22`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
