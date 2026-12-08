Every app on the server, and a suite you can try at once: Business Calendar and Price List Builder become server apps with single sign-on, and administrators can fill every app with example data with one button and remove it with another.

## Added

- **Example data** (for the suite's administrators, from the dashboard): realistic example data in every app with one button, with dates around today, so the dashboard numbers and Today show something at once. The same page removes it. Example data is marked in every app, so removing it never touches your own data, and no app sends email, reminders or invitations about it.
- `suite-portal env-update` adds the settings a newer suite needs to an existing `.env`, with fresh client secrets, and `keycloak/upgrade.sh` adds the missing clients and roles to an existing Keycloak.
- The integration contract describes the new example data and agenda endpoints of the apps.

## Changed

- **The suite is now called JSP-IT Business Suite**, on the dashboard, the sign-in pages and in the documentation. The repository, the container image and the Keycloak realm keep their names, so nothing changes in your installation besides the name.
- **Business Calendar and Price List Builder are server apps:** single sign-on, data on the server and shared by the organization, and the roles viewer, editor and admin (Administrators, Managers and Staff groups). They show numbers on the dashboard and appear in Today like the other apps.
- The app images move to `:0.4`, and Business Calendar and Price List Builder to `:0.3`.
- Every app runs in the suite's time zone (`SUITE_TIME_ZONE`).

## Update

Business Calendar and Price List Builder kept their data in each person's browser until now. **Before you update**, open each of them and save the data with **Settings → Export backup**. After the update, an administrator imports the file with **Settings → Import a backup**.

The two apps need new settings in `.env` and clients in Keycloak. Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.3 env-update < .env >> .env
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

The script also gives the sign-in pages the new name.

On Windows PowerShell, run the first command as `cmd /c "docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.3 env-update < .env >> .env"`. The README's upgrade section has the details.

## Install

Download `jsp-business-suite-v0.3.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.3.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.3 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.3.0` (also `:0.3`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
