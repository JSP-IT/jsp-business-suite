Meetings and newcomers get rooms and desks from Office Booking, and Meeting Minutes follows the tasks it sent to other apps.

## Added

- **Meeting rooms:** in Meeting Minutes, book a meeting room from Office Booking for a meeting. A new date, time or title updates the booking, and cancelling or deleting the meeting cancels it. When Office Booking cannot be reached, the meeting keeps its change and offers to try again.
- **Desks for newcomers:** in Employee Onboarding, book a desk or room from Office Booking for a newcomer's first days.
- **Task status:** an action item that Meeting Minutes sent as a task to Business Checklists or Employee Onboarding shows how the task is doing there, and becomes done when the task is done.

## Changed

- The images of Office Booking move to `:0.6`, and Business Checklists, Meeting Minutes and Employee Onboarding to `:0.7`.

## Update

Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

No new settings and no Keycloak changes are needed. People who are signed in to Meeting Minutes or Employee Onboarding during the update sign in again once before their first room or desk booking.

## Install

Download `jsp-business-suite-v0.9.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.9.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.9 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.9.0` (also `:0.9`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
