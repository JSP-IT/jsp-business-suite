Quotation Calculator and Contract Reminder share their customers and partners, and quotations tell when a price list price has changed.

## Added

- **Customers and partners from each other:** a new customer in Quotation Calculator, or a new partner in Contract Reminder, can be filled in from the other app with **Find in another app**. The saved record links back to where its details came from. The details are copied once; later changes stay in each app.
- **Price list price changes:** on a draft quotation, each row taken from a price list tells when the price in Price List Builder has changed since, with **Use the new price**, or when the item is no longer in the price list. Rows never change by themselves.

## Changed

- The images of Quotation Calculator move to `:0.8`, Contract Reminder to `:0.7` and Price List Builder to `:0.6`.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed. People who are signed in to Contract Reminder during the update sign in again once before their first search in another app.

## Install

Download `jsp-business-suite-v0.10.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.10.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.10 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.10.0` (also `:0.10`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
