A small business now sees the apps that fit its field from the start: the suite has industry app sets, chosen with one click and changeable at any time.

## Added

- **Industry app sets**: Office and professional services; Construction, installation and trades; Retail and shops; Restaurants, cafés and accommodation; Care, health and wellbeing; Maintenance, manufacturing and logistics; Events, media and rental; and All apps. The set decides which apps' tiles, Today items and calendar subscription events are on by default for everyone.
- **A default, not a lock**: in the layout editor each person can still show an app outside the set or hide one inside it, and these choices are kept when the set changes. Apps outside the set keep running with their data and integrations, direct links to them work, and example data covers them as before.
- **First-run step**: the first suite administrator who opens the dashboard is asked once **What does your business do?**. **Skip** keeps all apps.
- **App set selector** at the top of the layout editor (Customize): administrators change the set there, and everyone sees which set is in use.
- The export and import carry the app set to the new installation.
- The README and the integration contract list the sets and their apps.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed. Existing installations have no app set, which means all apps: nothing changes on anyone's dashboard. The first administrator who opens the dashboard is asked once what the business does; **Skip** keeps everything as it was.

## Install

Download `jsp-business-suite-v0.7.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.7.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.7 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.7.0` (also `:0.7`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
