Customers, projects and invoices join the suite: three new apps, and the whole way from a quotation to the money. The suite now has 21 apps, 17 of them on the dashboard.

## Added

- **Customer Management**, **Project Management** and **Invoicing** are new apps of the suite. In Finnish they are Asiakkuudenhallinta, Projektinhallinta and Laskutus.
- **One customer in every app.** Quotations, contracts, projects, meetings, working time and invoices take the customer from Customer Management, and the customer's page shows what the other apps have about the customer.
- **From a quotation to the money.** An accepted quotation becomes a project and invoice drafts, the project shows the recorded hours and what has been invoiced, and approved hours become rows of an invoice, each hour once. The cash flow forecast also has the open invoices and counts the same sale once.
- Meetings and working time are linked to a project, and tasks of a project can be sent to Business Checklists and Employee Onboarding.
- **Files between the apps that work without a server:** differences of a stock count become tasks in Business Checklists, unit costs of Expense Calculator become costs in a quotation, customers and projects can be picked for journeys in Mileage Tracker, and CSV and Excel Toolbox makes import files for six apps. See [how the apps work together](https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/app-connections.md).
- Business Calendar and Price List Builder also open without a network in local mode, after the first visit.

## Changed

- The group **Finance** gets the role of an editor in Customer Management and Invoicing. Someone in it who invoices everybody's hours also needs the administrator's role in Timesheet.
- The instructions for a [closed network](https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/operating-modes.md#closed-network) have been tried with a whole suite without the internet, and now tell step by step how to use certificates of your own.

## Good to know

- Invoicing does not send invoices: there is no email, e-invoice or bank connection, and the only currency is the euro. Check your invoices yourself; the app is not legal or tax advice.
- A payment that you record only in Cashflow Planner is counted together with the open invoice until the invoice is marked as paid in Invoicing.
- An accepted quotation is in the forecast only until the month of its expected payment has ended. An open invoice stays there until it is paid, so make the invoice in time.

## Update

From 0.19, take a backup, download the new bundle below, copy your `.env` into its folder and run there:

```bash
# Appends the settings of the three new apps, with fresh secrets, to .env
docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.20 env-update < .env >> .env
docker compose pull
docker compose up -d
# Adds the new apps to Keycloak. This can take several minutes and can be run again at any time
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

The apps update their own databases at the start. If the DNS records of your domain name every address separately, add `customers`, `projects` and `invoices`. People see the new apps after their next sign-in to the dashboard. The customers of Quotation Calculator and Contract Reminder stay where they are: bring them to Customer Management once on its page **Import**. On Windows, and from older versions, see the [README](https://github.com/JSP-IT/jsp-business-suite#backup-restore-and-upgrades).

## Install

Download `jsp-business-suite-v0.20.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.20.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.20 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.20.0` (also `:0.20`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
