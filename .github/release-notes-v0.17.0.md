Three new app sets, for cleaning and property maintenance, education and training, and associations and clubs, and the new apps by their right names everywhere.

## Added

- **Three app sets.** The administrator chooses the organisation's set when the suite is opened for the first time, or later under **Customize**. Nothing changes until then.
  - **Cleaning and property maintenance:** Business Checklists, Handover Log, Quotation Calculator, Price List Builder, Contract Reminder, Equipment Checkout, Document Expiry Tracker, Employee Onboarding, JSP-StaffManager, JSP-Timesheet, JSP-MileageTracker and Business Calendar.
  - **Education and training:** Office Booking, Business Calendar, Meeting Minutes, Equipment Checkout, Document Expiry Tracker, Employee Onboarding, JSP-StaffManager, JSP-Timesheet, Quotation Calculator and Contract Reminder.
  - **Associations and clubs:** Meeting Minutes, Business Calendar, Office Booking, Equipment Checkout, Business Checklists, Contract Reminder, Document Expiry Tracker, Cashflow Planner, JSP-MileageTracker and CSV Excel Toolbox.

## Changed

- The app set **Events, media and rental** has JSP-StaffManager and JSP-Timesheet too. If your organisation uses that set, people who have a role in the apps see them on the dashboard after the update. Everyone can hide them under **Customize**.
- Meeting Minutes 0.10.2, Business Calendar 0.7.4, Cashflow Planner 0.5.3, Contract Reminder 0.11.2, Document Expiry Tracker 0.8.3 and Quotation Calculator 0.11.1 show JSP-StaffManager and JSP-Timesheet by their names, and not by their ids. They come with the image tags that the suite already uses.

## Update

From 0.16, download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings are needed. From 0.15 or earlier, follow the [update instructions of 0.16.0](https://github.com/JSP-IT/jsp-business-suite/releases/tag/v0.16.0) with this version's bundle and image: that version added two apps, which need settings and clients in Keycloak.

## Install

Download `jsp-business-suite-v0.17.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.17.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.17 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.17.0` (also `:0.17`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
