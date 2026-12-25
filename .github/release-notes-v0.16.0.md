Three new apps: JSP-StaffManager for people and absences, JSP-Timesheet for working time, and JSP-MileageTracker, a mileage log for computers and phones. The bell inside an app now counts that app's own notifications too.

## Added

- **JSP-StaffManager** (`staff.<domain>`): people, teams and employments, absences with approvals, and leave balances. Its numbers, Today items, agenda and notifications are on the dashboard and in the calendar subscription, without the types of absences or what people have written about them.
- **JSP-Timesheet** (`timesheet.<domain>`): working time by project, with weekly approval and reports. A project's customer is found among the customers of Quotation Calculator.
- **JSP-MileageTracker** on the download page: journeys, odometer readings and compensation by your own rates, on Windows, macOS, Linux and Android. It works on its own and sends nothing to the suite.
- The integration contract describes the apps' operating modes: local mode for the browser apps and isolated mode for the apps with a server.

The groups get their roles in JSP-StaffManager and JSP-Timesheet by themselves: employee (Staff), supervisor (Managers) and admin (Administrators).

## Changed

- The download page no longer asks about an earlier test-signed APK of an app that never had one.

## Fixed

- The bell inside an app left out that app's own notifications, so its count was smaller than on the dashboard. People get the fix when they sign in to the app again.
- The monograms of Business Calendar and Office Booking are easier to read in the dark theme.
- The README names the apps that send email.

## Update

The new apps need settings in `.env` and clients in Keycloak. Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.16 env-update < .env >> .env
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

On Windows PowerShell, run the first command through `cmd`, as the README tells. With your own domain, add `staff.<domain>` and `timesheet.<domain>` to DNS, if you do not have a wildcard record. The new apps need more memory on the server; the README tells how to leave out apps that you do not use.

JSP-StaffManager keeps its data in its own PostgreSQL database (`staff-db`): add it to your backups, as the README tells.

## Install

Download `jsp-business-suite-v0.16.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.16.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.16 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.16.0` (also `:0.16`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
