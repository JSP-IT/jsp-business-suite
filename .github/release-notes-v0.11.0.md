The dashboard gets a bell for each person's notifications from the apps, and administrators can write messages to everyone.

## Added

- **Notifications:** a bell in the dashboard's top bar shows the number of your unread notifications, and the notification panel lists what the apps want you to know, newest first. Mark one as read, dismiss it, or mark all as read; opening a notification marks it read and opens it in its app through single sign-on.
- **Your own notification settings:** choose the apps and the kinds of notifications you want. The settings and your read and dismissed marks are your own.
- **Notifications come from the apps:** the dashboard asks the apps that offer the new optional endpoint `GET /api/suite/notifications?since=` with your own access token, like the Today feed, so you only see what you may see in the app. The apps add the endpoint in their next releases; until then the bell stays at zero. There is no email digest: the apps keep sending their own emails.
- **Messages from the administrators:** suite administrators write a message to everyone, a notice or a warning, in Finnish and English, for a time window and with an optional link, for example about a service break. It is shown as a banner under the top bar until each person dismisses it. A changed message is shown again, and an administrator can end it at once or delete it.
- **For the apps' top bars:** `GET /api/suite-bar` gives an app the person's number of unread notifications and the messages to show, with the person's own access token and CORS only for the suite's own app addresses. The integration contract describes the notifications endpoint and what each app adds to its own top bar.
- **Export and import** keep the messages with who dismissed them, and each person's notification settings and read and dismissed marks.
- The bell, the panel, the settings and the banners work in Finnish and English, in the light and dark theme, with the keyboard and with a screen reader, and without JavaScript.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed. The dashboard adds its new tables to its database when it starts.

## Install

Download `jsp-business-suite-v0.11.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.11.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.11 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.11.0` (also `:0.11`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
