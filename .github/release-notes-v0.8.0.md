Cashflow Planner now runs in server mode in the suite: the organisation has one shared cash flow plan on its own server, with single sign-on, roles, numbers on the dashboard, Today items, example data and the export and import, like the other apps. Accepted quotations become contract drafts in Contract Reminder, meetings and newcomers get rooms and desks from Office Booking, and Meeting Minutes follows the tasks it sent.

## Added

- **Contract drafts of accepted quotations:** in Quotation Calculator, an accepted quotation becomes a contract draft in Contract Reminder with one click, with the customer as the partner and links both ways. Contract Reminder shows the draft's source and asks to check the terms and activate it.

- **Meeting rooms and desks:** in Meeting Minutes, book a meeting room from Office Booking for a meeting; a new time or a cancelled meeting updates the booking. In Employee Onboarding, book a desk or room for a newcomer's first days.
- **Task status:** an action item that Meeting Minutes sent as a task to Business Checklists or Employee Onboarding shows how the task is doing there, and becomes done when the task is done.

## Changed

- The images of Contract Reminder move to `:0.6`, Quotation Calculator to `:0.7`, Office Booking to `:0.6`, and Business Checklists, Meeting Minutes and Employee Onboarding to `:0.7`.
- **Cashflow Planner** (`cashflow.<domain>`, image `ghcr.io/jsp-it/cashflow-planner:0.2`) keeps one shared plan on the server instead of a plan in each person's browser. Single sign-on with the roles viewer, editor and admin (Staff: viewer, Managers: editor, Administrators: admin).
- Its tile shows cash today, the lowest balance ahead and the payments and income of the next 7 days, to the people who have a role in it. Today, the calendar subscription and Business Calendar get the day's payments, income and balance warnings.
- **Example data** adds and removes an example company in Cashflow Planner too, and the **export and import** move its plan with everything else.
- The browser app kind of module and its tile are gone: every app in the suite now signs in through Keycloak. The integration contract's roles table lists `cashflow-planner`.

## Update

**Before you update**, ask everyone who keeps a plan in Cashflow Planner to save a backup in the app (**Settings → Export backup (JSON)**). After the update the app shows the shared plan from the server, which starts empty, and the plans kept in the browsers are no longer shown. To keep a plan, an administrator restores its backup in Cashflow Planner after the update.

Cashflow Planner needs a new setting in `.env` and a client in Keycloak. Download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.8 env-update < .env >> .env
docker compose pull
docker compose up -d
docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh
```

People who are signed in to Meeting Minutes or Employee Onboarding during the update sign in again once before their first room or desk booking. `env-update` adds `CASHFLOW_CLIENT_SECRET`. The script adds the client `cashflow-planner` with its roles and gives the Administrators, Managers and Staff groups their roles in it; it changes nothing that is already in place. People see Cashflow Planner after their next sign-in to the dashboard. People with directly assigned client roles, outside the groups, need a role in `cashflow-planner` assigned too.

On Windows PowerShell, run the first command as `cmd /c "docker run --rm -i ghcr.io/jsp-it/jsp-business-suite:0.8 env-update < .env >> .env"`. The README's upgrade section has the details.

## Known issues

- Business Calendar 0.5 does not know Cashflow Planner's name yet, so its layer names Cashflow Planner's items by the app's id (`cashflow-planner`). The dashboard, Today and the calendar subscription are not affected.

## Install

Download `jsp-business-suite-v0.8.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.8.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.8 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.8.0` (also `:0.8`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
