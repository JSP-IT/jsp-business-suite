Handover Log reports broken or missing equipment to Equipment Checkout, and Equipment Checkout keeps the inspection, calibration and warranty dates of its items.

## Added

- **Equipment problems from handovers:** on a handover's page in Handover Log 0.2, find an item of Equipment Checkout 0.3, mark it broken or missing, write a note and, if needed, take it out of use. The handover links to the item and to the report, and the item's page shows where the report came from. A report that cannot be sent right now stays with the handover with the reason and a **Try again** button, and nothing is reported twice.
- **Inspection, calibration and warranty dates:** Equipment Checkout 0.3 keeps the next inspection, calibration and warranty end of each item and shows them in its own agenda and in Today, so they are also in Business Calendar and your calendar subscription. They are not copied to Document Expiry Tracker, so the same date never appears twice.
- The integration contract describes the new equipment endpoints of Equipment Checkout.

## Changed

- The images of Equipment Checkout move to `:0.3` and Handover Log to `:0.2`.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed. People who are signed in to Handover Log during the update sign in again once before their first equipment report.

## Install

Download `jsp-business-suite-v0.12.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.12.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.12 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.12.0` (also `:0.12`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
