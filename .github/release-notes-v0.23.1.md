A smaller release that fixes two things: the dashboard could sign a person out by itself, and two apps left out links when the addresses of the suite had a common beginning.

## Fixed

- **The dashboard no longer signs a person out** when two pages, or a page and the bar of an app, renew the sign-in at the same moment. Keycloak took the second one for a stolen token. A page that was left while it was loading could do the same.
- **Links between the apps** work also when the addresses have a common beginning, such as `acme-contracts.example.com`. It is fixed in Cashflow Planner 0.8.1 and Meeting Minutes 0.13.1.
- `scripts/journeys.sh` works with such addresses, and when the language of the suite is English.

## Added

- [Moving a suite by copying its volumes](https://github.com/JSP-IT/jsp-business-suite/blob/v0.23.1/docs/moving.md): how to move a whole suite as it is to another computer, and how to bring a copy of the apps' volumes and databases into an installation that has its own addresses, Keycloak and people.

## How it has been tried

- All 71 journeys were walked through in a real browser as five people with different roles, in an installation whose addresses have a common beginning.

## Update

From 0.23.0, take a backup and run in the folder of the suite:

```bash
docker compose pull
docker compose up -d
```

There are no new apps, addresses or settings. From 0.22, download the new bundle below and copy your `.env` into its folder first. From 0.20 or 0.21, run also `docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh`. From older versions, see the [README](https://github.com/JSP-IT/jsp-business-suite#backup-restore-and-upgrades).

## Install

Download `jsp-business-suite-v0.23.1.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.23.1
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.23 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.23.1` (also `:0.23`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
