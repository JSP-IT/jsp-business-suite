The suite takes the latest app versions: Finnish sample data in Meeting Minutes and Quotation Calculator, and the fixes released in the apps today.

## Changed

- **Meeting Minutes `:0.10`:** Finnish sample data, and the other suite apps are named by their English product names in every language (in Finnish the send-as-task dialog no longer calls Employee Onboarding "Perehdytys").
- **Quotation Calculator `:0.11`:** Finnish sample data, and the pages stay within narrow phone screens.
- With the images the suite already uses, `docker compose pull` also brings Business Calendar 0.7.3 and Price List Builder 0.7.1 (no console error on static hosts), Business Checklists 0.8.2 (singular counts such as "1 aktiivinen aikataulu"), and Document Expiry Tracker 0.8.2 and Equipment Checkout 0.5.2 (the suite's example data is the same in English and Finnish; Equipment Checkout also lists the latest checkouts and returns by the time they happened).
- The README screenshots now also come in Finnish.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes. Equipment Checkout adds a database index automatically at start.

## Install

Download `jsp-business-suite-v0.15.1.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.15.1
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.15 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. See the README for a public installation.
