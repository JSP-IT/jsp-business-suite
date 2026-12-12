Equipment Checkout in the suite moves to version 0.2.

## Changed

- **Equipment Checkout 0.2** (`ghcr.io/jsp-it/equipment-checkout:0.2`) follows the JSP-IT interoperability standard 1.0.0. Its webhooks accept only https addresses, check each delivery's address when they connect, and keep their signing secrets encrypted in `webhook-secrets.key` in the app's data volume. The suite uses none of its webhooks, so nothing changes in the suite itself.
- Handover Log 0.1.2 and Cashflow Planner 0.1.1 come in through their `0.1` images with `docker compose pull`.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed.

## Install

Download `jsp-business-suite-v0.6.1.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.6.1
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.6 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.6.1` (also `:0.6`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
