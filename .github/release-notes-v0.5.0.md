No lock-in: everything your organization has in the suite moves to another installation with one encrypted file, for example from a hosted suite to your own server or to a new server. The file is open, so you can also read it without the suite.

## Added

- **Export and import:** on the dashboard's new Export and import page, an administrator exports every app's data, the users with their groups and roles, and the dashboard layouts into one file, `jsp-it-business-suite-YYYY-MM-DD.json.gz.age`, protected with a passphrase. If any app cannot be exported, no file is made.
- **Import into a new installation:** the page first shows what the file contains and whether each app can take it (an app must be empty; example data is replaced). Then it creates the users in Keycloak with temporary passwords, which are shown once, imports each app's data with the links between the apps moved to the new addresses, and restores the layouts. If something fails, the import stops and says where, and importing the same file again continues.
- **An open file:** one JSON document, compressed with gzip and encrypted with age. Open it with `age -d jsp-it-business-suite-2026-12-08.json.gz.age | gunzip > export.json`. The integration contract describes the format and the apps' new export and import endpoints.

Passwords, sessions, example data and calendar subscription addresses are not exported: each person gets a new password and creates a new calendar address.

## Changed

- The images of Business Checklists, Meeting Minutes, Employee Onboarding and Quotation Calculator move to `:0.6`, and Document Expiry Tracker, Office Booking, Contract Reminder, Business Calendar and Price List Builder to `:0.5`.

## Fixed

- In a new installation, the first administrator is now asked to change the password from `.env` at the first sign-in, as the README says. Existing installations are not changed.

## Update

No new settings are needed in `.env`. Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

The script gives the first administrator Keycloak's `view-clients` role, which the import needs to give people their roles in the apps, and gives the dashboard's client the optional client scope `kc-admin-api`, which the export and import need for Keycloak's admin API. It changes nothing that is already in place. The README's upgrade section has the details.

## Install

Download `jsp-business-suite-v0.5.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.5.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.5 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. To look around, choose **Example data** on the dashboard and add example data to the apps. To move an existing suite here, choose **Export and import** instead. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.5.0` (also `:0.5`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
