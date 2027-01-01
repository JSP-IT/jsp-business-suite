Nothing is left uninvoiced: Timesheet shows which approved hours have been invoiced, a quotation's project opens in Timesheet at the same time, and projects and invoice drafts tell when the customer's details have changed.

## Added

- **Hours that have not been invoiced.** The page *Invoicing status* in Timesheet shows for a chosen period which approved hours are not on an invoice, on a draft or invoiced, by project and by entry.
- **From a quotation to Timesheet.** When you make a project from an accepted quotation, you can choose to open it in Timesheet at the same time. It needs the administrator's role in Timesheet.
- **Changed customers.** A project and an invoice draft show the earlier and the current details side by side when they have changed in Customer Management, and you decide whether to take them. An issued invoice never changes.
- Quotation Calculator can give its data as a file, which Cashflow Planner reads.

## Fixed

- Two quick presses of "Report" make one equipment problem of a handover.
- A quotation number is never given twice, also when the newest quotation has been deleted.
- Business Calendar names only the apps that really do not answer.
- Single sign-on of Contract Reminder, Customer Management and Employee Onboarding lets in a large office behind one network address.

## How it has been tried

- 53 journeys walk through most of the paths of every app and every connection in a real browser, as five people with different roles. Run them yourself in a test installation with `scripts/journeys.sh`.

## Update

From 0.20, take a backup, download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
# Brings the settings of Keycloak up to date. This can take several minutes and can be run again at any time
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

There are no new apps, settings or addresses. The apps update their own databases at the start. From older versions, see the [README](https://github.com/JSP-IT/jsp-business-suite#backup-restore-and-upgrades).

## Install

Download `jsp-business-suite-v0.21.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.21.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.21 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.21.0` (also `:0.21`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
