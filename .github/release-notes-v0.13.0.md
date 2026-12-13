Every app now shows the bell and the administrators' messages, and ten apps send their own notifications to it.

## Added

- **The bell in every app:** each app shows the bell with your number of unread notifications next to the link back to the dashboard, and the bell opens the dashboard's notification panel. The count is the same everywhere.
- **The administrators' messages in every app:** a message is shown under the top bar of every app as well as the dashboard, and dismissing it in one place dismisses it everywhere.
- **Notifications from the apps:** Business Checklists, Meeting Minutes, Office Booking, Contract Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log and Cashflow Planner now tell you what is yours to do: checklists, tasks and action items given to you, deadlines and reminders that are near or passed, loans due back, handovers and amendments to acknowledge, a booking someone else cancelled, a quotation about to expire and a cashflow forecast under the minimum balance. Business Calendar and Price List Builder have nothing addressed to one person, so they add no notifications but show the bell.
- Each app asks the dashboard from its own server with your own access token, at most once a minute; your browser never gets the token. When the dashboard is not reachable, the apps work as before without the bell.

## Changed

- The images move to Document Expiry Tracker `:0.6`, Business Checklists and Meeting Minutes `:0.8`, Office Booking `:0.7`, Contract Reminder and Employee Onboarding `:0.8`, Quotation Calculator `:0.9`, Business Calendar `:0.6`, Price List Builder `:0.7`, Equipment Checkout `:0.4`, Handover Log `:0.3` and Cashflow Planner `:0.3`.
- `compose.yaml` gives every app the dashboard's internal address (`SUITE_INTERNAL_URL`).

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed. The bell appears in an app after your next sign-in to it.

## Install

Download `jsp-business-suite-v0.13.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.13.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.13 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.13.0` (also `:0.13`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
