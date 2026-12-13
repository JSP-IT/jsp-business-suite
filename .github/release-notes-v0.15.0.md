The apps share more with each other: the cash flow forecast shows the money that quotations and contracts bring in or take out, documents that expire go from contracts and onboardings to Document Expiry Tracker, meetings take their agenda topics from the other apps, Stock Counter counts the shared equipment, and the desktop and mobile apps have their own download page.

## Added

- **Expected payments in the cash flow forecast:** Cashflow Planner shows the sent and accepted quotations of Quotation Calculator and the payments of Contract Reminder's contracts as lines of its forecast, linked back. A sent quotation counts once you give it a win probability, and you can leave any record out. Contracts now have a direction (cost or income), a VAT rate and a quarterly value period. A quotation that became a contract draft is counted once.
- **Documents from contracts and onboardings:** Contract Reminder adds the documents that a contract requires, such as an insurance certificate, and Employee Onboarding a newcomer's hygiene passport, work permit or driving licence to Document Expiry Tracker, which reminds about them. Both show how the documents are doing, including renewals.
- **Agenda topics from other apps:** in Meeting Minutes, add the other apps' upcoming deadlines, bookings and activities as topics of a meeting's agenda.
- **Inventory counts with Stock Counter:** Stock Counter on an Android phone signs in with the suite's single sign-on, counts Equipment Checkout's items by their QR labels and sends the result back. Items that were not found are marked missing in Equipment Checkout, with a filter, a badge and a figure on the dashboard.
- **Download page for the desktop and mobile apps:** the tiles of Expense Calculator, CSV Excel Toolbox and Stock Counter open a page in the dashboard that offers the right package for your system, short installation steps in Finnish and English, and for Stock Counter a QR code that takes the APK straight to the phone. The new optional setting `SUITE_RELEASE_CHECK` turns off the daily check of the latest releases on GitHub.
- The README tells how Cashflow Planner imports the running costs exported from Expense Calculator.

## Changed

- The images move to Meeting Minutes `:0.9`, Document Expiry Tracker `:0.8`, Contract Reminder `:0.11`, Employee Onboarding `:0.9`, Quotation Calculator `:0.10`, Equipment Checkout `:0.5` and Cashflow Planner `:0.5`.
- `compose.yaml` gives the apps the addresses they need: `SUITE_CASHFLOW_URLS` to Cashflow Planner, `SUITE_DOCUMENTS_URL` to Contract Reminder and Employee Onboarding, and `SUITE_AGENDA_URLS` to Meeting Minutes.
- Equipment Checkout's dashboard figure shows the items marked missing in place of the items on loan.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

No new settings are needed. `upgrade.sh` adds the sign-in client of Stock Counter; everything else works without it. If an app asks you to sign in again the first time it asks another app, it is only once.

## Install

Download `jsp-business-suite-v0.15.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.15.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.15 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.15.0` (also `:0.15`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
