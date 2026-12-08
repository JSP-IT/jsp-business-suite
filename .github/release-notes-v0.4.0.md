The apps work together, and your day comes to your own calendar: the business calendar shows every app's deadlines, quotations take products from the price lists, action items from meetings become tasks, and everyone can subscribe to their own calendar in Outlook, Google Calendar or Apple Calendar.

## Added

- **Business Calendar shows every app's deadlines** as a layer on the business year: contract deadlines, expiring documents, meetings, bookings, tasks and more.
- **Quotations from the price lists:** Quotation Calculator adds products and prices from Price List Builder to a quotation.
- **Action items become tasks:** Meeting Minutes sends an action item as a task to Business Checklists or to an onboarding in Employee Onboarding. Sending it again does not create a second task.
- **Calendar subscription:** on the dashboard's new Calendar subscription page, everyone creates a private, read-only calendar address with their deadlines, meetings, bookings and tasks from every app, with instructions for Outlook, Google Calendar and Apple Calendar. The address can be replaced with a new one or stopped at any time.
- The integration contract describes the new catalog and task endpoints and how the apps call each other.

The apps always ask each other with the person's own access token, so each app still decides what the person may see and do.

## Changed

- The images of Business Checklists, Meeting Minutes, Employee Onboarding and Quotation Calculator move to `:0.5`, and Business Calendar and Price List Builder to `:0.4`. Document Expiry Tracker, Contract Reminder and Office Booking stay at `:0.4`.

## Update

No new settings are needed in `.env`. Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

The script allows the calendar subscription in Keycloak (the optional client scope `offline_access` for the dashboard, and the realm's default roles for the first administrator). It changes nothing that is already in place. The README's upgrade section has the details.

## Install

Download `jsp-business-suite-v0.4.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.4.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.4 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.4.0` (also `:0.4`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
