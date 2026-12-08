Your day at a glance, and a dashboard of your own: the new **Today** section gathers what matters today from every app, and everyone can arrange the dashboard the way they work.

## Added

- **Today** above the app tiles: deadlines, meetings, bookings and tasks due today, and what has happened today, such as completed checklists and renewed documents. Each app answers with your own access token, so you see only what you may see in the app. An app that cannot be reached is named, and the rest of the day still shows.
- **Customize the dashboard:** put the tiles in any order, hide the ones you do not use and choose which apps appear under Today. Your layout is saved on the server and follows you to every device. An administrator can make their layout the default for everyone.
- The dashboard's own small database (`portal-data` volume) for the layouts.
- `SUITE_TIME_ZONE` (default `Europe/Helsinki`) defines "today"; `init` writes it (`--time-zone`).

## Changed

- The server apps move to their 0.3.0 releases (images `:0.3`), which add the feed endpoint of the integration contract.

## Update

This release changes `compose.yaml` (new app image tags and the dashboard's volume). Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

`SUITE_TIME_ZONE` is optional: without it "today" is the day in Europe/Helsinki.

## Install

Download `jsp-business-suite-v0.2.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.2.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.2 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.2.0` (also `:0.2`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
