Sign-in without extra clicks: the dashboard and the apps take a person signed in to the suite straight to the page they wanted.

## Changed

- **Apps go straight to single sign-on.** Open any server app directly, for example from a bookmark, and you land on the page you wanted, signed in, without the app's sign-in page. After signing out the app's sign-in page stays, with a "You have signed out." notice. This comes with document-expiry-tracker 0.2.2 and the other server apps 0.2.1, which the suite's `:0.2` images now point to.
- **The dashboard opens apps through single sign-on**, so each tile and each number leads straight into the app.
- The integration contract describes going straight to single sign-on, the sign-out notice and the loop guard. The suite's sign-in check now also opens a deep page of every app directly.

## Fixed

- A sign-in page left open too long, or opened before the dashboard restarted, no longer ends on "Sign-in did not succeed": the dashboard starts the sign-in again, and with the Keycloak session still valid you are signed in without a question.
- `init` no longer writes a secret that starts with `-`, which command-line tools could take for an option.

## Update

In the folder of your installation:

```bash
docker compose pull
docker compose up -d
```

## Install

Download `jsp-business-suite-v0.1.1.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.1.1
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.1 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.1.1` (also `:0.1`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
