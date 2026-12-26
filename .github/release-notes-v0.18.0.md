Groups for finance and HR, one example company in every app, and no more false *sign in again* notices in the apps.

## Fixed

- Someone without a role in an app, such as Staff in Cashflow Planner, no longer sees *sign in again* and *not reachable* about that app in Business Calendar, Meeting Minutes and the other apps that use its data. An existing installation gets this from `upgrade.sh`, see below.

## Security

- A sign-in or language link whose return address had a tab after the first slash could send the person to another site, because browsers leave the tab out. Such addresses now lead to the start page.

## Added

- **Two groups that come on top of the basic one: Finance** (contracts, quotations, price lists and cash flow) **and HR** (staff, onboarding and documents). Add a person to them in Keycloak, beside Staff or Managers.

## Changed

- **The example data is about one company in every app**, with the same people, rooms and customers. Some matters go through several apps, such as a renovation from the quotation to the contract and the meetings. To get it, update the apps, remove the example data on the page **Example data** and add it again.
- The page **Example data** tells how your supervisors get the example team of JSP-Timesheet and JSP-StaffManager to approve.
- In a new installation the group **Staff** no longer sees the company's contracts and cash flow plan. An existing installation keeps its roles; the README tells how to take these away.

## Update

From 0.17 or 0.16, download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

The last command adds the new groups and the fix for people without a role; it can be run again at any time. No new settings are needed. From 0.15 or earlier, follow the [update instructions of 0.16.0](https://github.com/JSP-IT/jsp-business-suite/releases/tag/v0.16.0) with this version's bundle and image: that version added two apps, which need settings and clients in Keycloak.

## Install

Download `jsp-business-suite-v0.18.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.18.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.18 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.18.0` (also `:0.18`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
