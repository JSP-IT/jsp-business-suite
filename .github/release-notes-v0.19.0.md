One language and one sign-out in the whole suite, a **Today** that also shows what is late, and the same way back in every app. This version uses new versions of all fourteen apps.

## Security

- **Signing out of the dashboard or of any app signs you out everywhere** in that browser. Before, the other apps stayed open until their own sessions expired, which could take up to a week. An existing installation gets this from `upgrade.sh`, see below.

## Fixed

- **One language in the whole suite.** Every app opens in the language you chose on the dashboard, and changing the language in an app changes it on the dashboard and in the other apps too. The suite remembers your language, also in another browser.

## Added

- The page **About the apps**, linked under the apps of the dashboard, tells what each app needs, where its data is, whether it works without a connection and which apps it can work with.
- The example records of the apps open each other: for example the contract draft of the club room renovation opens its quotation. Remove the example data on the page **Example data** and add it again to get this.
- The apps can be used in a closed network: with `ISOLATED_MODE=true` an app makes no connections to other servers. It is for an app that is used alone, not for the apps of the suite. See [operating modes](https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/operating-modes.md).
- New documentation: [operating modes](https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/operating-modes.md), [data ownership](https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/data-ownership.md) and [how the apps work together](https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/app-connections.md).

## Changed

- **Today** also shows what is overdue or waits for you, and what comes in the next seven days. **Only my tasks** leaves out the matters of others.
- The link **← Business Suite** is first in the header of every app, also on a phone, always with the whole name.
- In Finnish, every app has its Finnish name everywhere, for example **Sopimusmuistuttaja** for Contract Reminder. No name has *JSP-* or *JSP-IT* in front of it any more: the suite is **Business Suite**, and its newest apps are **Staff Manager**, **Timesheet** and **Mileage Tracker**.

## Update

From 0.16 or later, take a backup, download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

The apps update their own databases at the start. The last command makes signing out reach every app; it can be run again at any time. No new settings are needed. From 0.15 or earlier, follow the [update instructions of 0.16.0](https://github.com/JSP-IT/jsp-business-suite/releases/tag/v0.16.0) with this version's bundle and image: that version added two apps, which need settings and clients in Keycloak.

## Install

Download `jsp-business-suite-v0.19.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.19.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.19 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.19.0` (also `:0.19`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
