First release of JSP Business Suite: the JSP-IT business apps as one self-hosted suite with one sign-in and one dashboard.

## Highlights

- **One sign-in** for every app through Keycloak, with a ready realm: a client and roles for every app, the groups Staff, Managers and Administrators, and Finnish and English sign-in pages.
- **Dashboard** that shows each person the apps they can use, with numbers from each app: overdue tasks, contract deadlines, expiring documents and more.
- **One Docker Compose setup** behind a Caddy reverse proxy, one host name per app, automatic HTTPS.
- **`init`** writes the `.env` file with addresses and random secrets, for your own computer or for a server.

## Install

Download `jsp-business-suite-v0.1.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.1.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.1 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.1.0` (also `:0.1`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
