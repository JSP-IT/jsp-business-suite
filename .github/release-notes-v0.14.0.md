More apps can now send their deadlines and open matters as tasks to Business Checklists and Employee Onboarding, and follow how they are doing.

## Added

- **Contract deadlines as tasks:** in Contract Reminder, a contract's notice deadline, renewal decision, end or review date goes as a task to Business Checklists or to an onboarding in Employee Onboarding. When the task of a review is done, the review is done in Contract Reminder too.
- **Document renewals as tasks:** in Document Expiry Tracker, the renewal of an expiring or expired document goes as a task. When the task is done, the document's page asks you to record the new expiry date.
- **Activities as tasks:** in Business Calendar, an occurrence of an activity goes as a task, due on its date, and the occurrence is marked done when the task is done.
- **Handover follow-ups as tasks:** in Handover Log, an open follow-up of a handover goes as a task, and the follow-up is done when the task is done.
- Each app shows "Sent as a task to …" with a link and the task's status (open, done or cancelled). Sending again does not make a second task, and when the other app cannot be reached, the app says so and nothing is lost.

## Changed

- The images move to Contract Reminder `:0.9`, Document Expiry Tracker `:0.7`, Business Calendar `:0.7` and Handover Log `:0.4`.
- `compose.yaml` gives these four apps the addresses of Business Checklists and Employee Onboarding (`SUITE_TASK_URLS`).

## Fixed

- Office Booking 0.7.1 (pulled with the `:0.7` image): after changing the language, signing out ends the single sign-on session again.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed. If an app asks you to sign in again the first time you send a task, it is only once.

## Install

Download `jsp-business-suite-v0.14.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.14.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.14 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.14.0` (also `:0.14`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
