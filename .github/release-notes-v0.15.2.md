The notification bell and subscribed calendars follow the example data at once, and the apps' example data is cleaner in both languages.

## Fixed

- **Example data and the bell:** adding or removing the example data now also clears the kept notifications and subscribed calendars. Before, the bell panel could show the old data's notifications (for example in the other language) for up to `SUMMARY_CACHE_SECONDS`, and a subscribed calendar could show the old example data for up to 15 minutes.
- The README's dashboard and notification screenshots are retaken; the English and Finnish notification screenshots now each show only their own language.

## Changed

- With the images the suite already uses, `docker compose pull` also brings Meeting Minutes 0.10.1 (the English sample data is English throughout), Handover Log 0.4.2 (the example handovers vary, so nobody has the same follow-up open twice, and the Finnish day shift is "Päivävuoro") and Cashflow Planner 0.5.1 (the Finnish example data shows the categories in Finnish on the dashboard).

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes.

## Install

Download `jsp-business-suite-v0.15.2.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.15.2
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.15 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. See the README for a public installation.
