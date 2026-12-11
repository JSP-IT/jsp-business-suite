Three new apps join the suite: Equipment Checkout for lending shared equipment, Handover Log for written shift handovers, and Cashflow Planner for planning the cash flow in the browser.

## Added

- **Equipment Checkout** (`equipment.<domain>`): checkouts, returns, due dates and reminders for shared equipment. Single sign-on with the roles user and admin (Staff and Managers: user, Administrators: admin). The dashboard shows overdue loans, loans due today, items on loan and items available, and Today, the calendar subscription and Business Calendar get the loans due.
- **Handover Log** (`handovers.<domain>`): written shift handovers with acknowledgements, amendments and follow-ups. Single sign-on with the roles employee, supervisor and admin (Staff: employee, Managers: supervisor, Administrators: admin). The dashboard shows the handovers to acknowledge, open and overdue follow-ups and drafts, and Today, the calendar subscription and Business Calendar get the follow-ups due and the handovers to acknowledge.
- Both take part in the example data and in the export and import, like the other apps.
- **Cashflow Planner** (`cashflow.<domain>`): a cash flow forecast with income, payments and scenarios. It runs in the browser: each person's plans stay in their own browser, with no sign-in and nothing on the server. Its tile on the dashboard, shown to everyone, opens the app.

## Security

- **Go 1.27.5**: the dashboard is built with the Go release that fixes six vulnerabilities in the Go standard library reaching its code, among them excessive memory use when parsing uploads and forms (GO-2026-7037, GO-2026-7038, GO-2026-7039, GO-2026-7049, GO-2026-7051, GO-2026-7052). Updating is recommended for every installation.

## Changed

- In the light theme, five tile colours are darker so that their monograms meet WCAG AA. The dark theme is unchanged.
- The integration contract describes browser apps, and its roles table lists every server app.

## Update

The new apps need new settings in `.env` and clients in Keycloak. Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.6 env-update < .env >> .env
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

`env-update` adds `EQUIPMENT_URL`, `EQUIPMENT_CLIENT_SECRET`, `HANDOVERS_URL`, `HANDOVERS_CLIENT_SECRET` and `CASHFLOW_URL`. The script adds the clients of Equipment Checkout and Handover Log with their roles and gives the Administrators, Managers and Staff groups their roles in them; it changes nothing that is already in place. People see the new apps after their next sign-in.

On Windows PowerShell, run the first command as `cmd /c "docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.6 env-update < .env >> .env"`. The README's upgrade section has the details.

## Install

Download `jsp-business-suite-v0.6.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.6.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.6 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.6.0` (also `:0.6`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
