# Integration contract

This document describes what a JSP-IT app implements to join JSP-IT Business Suite: single sign-on through
Keycloak, a summary endpoint for the suite dashboard, a link back to the suite and a published container image.
Every part is optional for the app: with the settings below left empty, the app works exactly as it does on its
own.

Contract version: **1**.

## Host names

The suite serves every module on its own host name under one base domain (`SUITE_DOMAIN`):

| Host | Module |
|------|--------|
| `SUITE_DOMAIN` | Suite dashboard (portal) |
| `auth.SUITE_DOMAIN` | Keycloak |
| `quotes.SUITE_DOMAIN` | quotation-calculator |
| `checklists.SUITE_DOMAIN` | business-checklists |
| `meetings.SUITE_DOMAIN` | meeting-minutes |
| `booking.SUITE_DOMAIN` | office-booking |
| `contracts.SUITE_DOMAIN` | contract-reminder |
| `documents.SUITE_DOMAIN` | document-expiry-tracker |
| `onboarding.SUITE_DOMAIN` | employee-onboarding |
| `calendar.SUITE_DOMAIN` | business-calendar |
| `pricelists.SUITE_DOMAIN` | price-list-builder |

Apps always run at the root of their host, so no app needs sub-path support. Each app keeps its own cookies.

Inside the Compose network every host name above is a network alias of the reverse proxy. An app therefore
reaches Keycloak at the same issuer URL as the browser, and the issuer in tokens always matches.

## Settings

The names are the same in every app, whatever its framework.

| Variable | Meaning |
|----------|---------|
| `OIDC_ISSUER` | Issuer URL, e.g. `https://auth.example.com/realms/jsp-suite`. Single sign-on is on when this is set. Discovery uses `OIDC_ISSUER/.well-known/openid-configuration`. |
| `OIDC_CLIENT_ID` | The app's client id. In the suite this is the repository name, e.g. `contract-reminder`. |
| `OIDC_CLIENT_SECRET`, `OIDC_CLIENT_SECRET_FILE` | Client secret (confidential client), or a file that holds it. |
| `OIDC_PROVIDER_NAME` | Optional name on the sign-in button, e.g. `JSP-IT Business Suite`. Default: a translated "single sign-on". |
| `AUTH_LOCAL_LOGIN` | `true` (default) or `false`. With `false`, and single sign-on on, the app has no password sign-in, no first-run setup page and no password management: people are managed in Keycloak. An app that has no password sign-in at all ignores it. |
| `SUITE_URL` | Optional URL of the suite dashboard. When set, the app shows a link back to it. |

Each app also has a setting for its own public base URL (its existing one, such as `APP_URL` or `BASE_URL`). The
redirect URIs are built from it:

- Redirect URI: `<public base URL>/auth/oidc/callback`
- Post-logout redirect URI: `<public base URL>/`

## Sign-in

- Authorization code flow with PKCE (`S256`), `state` and `nonce`. Scopes: `openid profile email`.
- `GET /auth/oidc/login?next=<path>` starts sign-in. `next` must be a local path (it starts with a single `/`);
  anything else falls back to `/`. The dashboard opens the app, and the page behind each summary number, through
  this address, so it must work also for a person who is already signed in to the app.
- The `state`, `nonce`, PKCE verifier and `next` are kept in a short-lived (10 minutes), `HttpOnly`,
  `SameSite=Lax` cookie or in the server-side session. `SameSite=Strict` does not work here, because the callback
  is a cross-site navigation from Keycloak.
- The callback validates the ID token: signature (keys from the discovery document's `jwks_uri`), `iss`,
  `aud` contains the client id, `exp`, `nonce`.
- If the token gives the person no role in this app (see [Roles](#roles)), the app refuses with a translated
  "You do not have access to this app. Ask your administrator." page and status 403, and creates no session.
- On success the app starts its normal session for the linked local user.

### Going straight to single sign-on

With single sign-on on and `AUTH_LOCAL_LOGIN=false`, the app's sign-in page has nothing to ask but the click on
its one button. So a request that would show the sign-in page, directly or because a protected page sent the
person there, redirects to `/auth/oidc/login?next=<the page the person wanted>` instead. A person who is signed in
to the suite opens any page of the app, for example from a bookmark, without seeing a sign-in page.

The sign-in page is shown as before, with its button, when:

- it shows a message: a sign-in error, access refused, an account that is deactivated, and the like;
- the person has just signed out. The page then says "You have signed out." (translated). Sign-out goes through
  Keycloak and comes back to `<public base URL>/`, so the app sets a short-lived cookie (a few minutes) before it
  redirects to Keycloak, and the sign-in page reads it. An automatic redirect would only show Keycloak's password
  form here, because the Keycloak session has ended too;
- the app sent this browser to single sign-on automatically less than a minute ago. The app sets a cookie for
  60 seconds when it redirects, and while it is there the page is shown instead. This stops a redirect loop if
  the app's session cookie is lost for some reason.

Both cookies are `HttpOnly`, `SameSite=Lax`, `Path=/` and `Secure` like the app's other cookies. An app whose
pages are drawn in the browser does the same through its session status endpoint, which tells the web client to go
to `/auth/oidc/login`. With password sign-in on, or single sign-on off, nothing changes.

### Linking people to local users

Each user table gets an `oidc_subject` column (unique, nullable): the token's `sub`.

1. A user whose `oidc_subject` equals `sub` is that person.
2. Otherwise, a user whose email equals the token's `email` (case-insensitive) is linked, but only when
   `email_verified` is `true`. If the email is taken and not verified, sign-in is refused with a translated
   message.
3. Otherwise a new user is created.

On every sign-in the app updates the user's name, email and role from the token. A user deactivated in the app
stays blocked: the app's own active/disabled flag still applies. Users created by single sign-on have no usable
password.

### Roles

Keycloak puts the person's roles for the app in the claim `resource_access.<client id>.roles` of the ID token
and the access token. The role names are the app's own role names in lowercase. Matching is case-insensitive.
When the claim holds more than one of the app's roles, the most privileged one wins. Roles that the app does not
know are ignored.

| App | Roles, least to most privileged |
|-----|---------------------------------|
| quotation-calculator | `user`, `admin` |
| business-checklists | `employee`, `manager`, `admin` |
| meeting-minutes | `viewer`, `editor`, `admin` |
| office-booking | `employee`, `admin` |
| contract-reminder | `viewer`, `editor`, `admin` |
| document-expiry-tracker | `viewer`, `editor`, `admin` |
| employee-onboarding | `employee`, `supervisor`, `admin` |

With single sign-on on, Keycloak decides each person's role. An app that lets admins edit roles says next to the
role that it is managed in Keycloak, and the next sign-in overwrites a local change.

The last-admin guards of the apps do not apply to roles that come from Keycloak.

### Sign-out

Sign-out ends the app session and then, if the session came from single sign-on, redirects to the discovery
document's `end_session_endpoint` with `id_token_hint` and `post_logout_redirect_uri`. The app keeps the ID token
(or at least what it needs for the hint) with its session.

Signing out of one app ends the Keycloak session. Sessions that other apps already have run until they expire.

## Summary endpoint

The suite dashboard shows a few numbers from each app.

```
GET /api/suite/summary
Authorization: Bearer <access token>
Accept-Language: fi
```

- The access token is a Keycloak JWT that the dashboard got for the person. The app validates its signature, `iss`
  and `exp`, and requires that `aud` contains the app's client id. The dashboard client has an audience mapper
  for every app client, so its tokens qualify.
- The person is resolved as in [Linking](#linking-people-to-local-users) (a new user may be created). The role
  comes from the access token. A person with no role in the app gets 403. A deactivated user gets 403.
- The numbers respect the person's permissions in the app, just like the app's own pages do.
- The endpoint is available only when `OIDC_ISSUER` is set; otherwise it answers 404.
- Errors: 401 with `WWW-Authenticate: Bearer` for a missing or invalid token, 403 as above.
- Responses carry `Cache-Control: no-store`.
- `Accept-Language` chooses `fi` or `en` for the labels (default: the app's default language).

Response:

```json
{
  "contract": 1,
  "app": "contract-reminder",
  "items": [
    {
      "id": "notice_due",
      "label": "Notice periods ending within 30 days",
      "value": 3,
      "tone": "warning",
      "url": "https://contracts.example.com/contracts?filter=notice"
    }
  ]
}
```

- At most four items, in the order the app wants them shown.
- `id`: stable, lowercase with underscores. `label`: translated, short. `value`: a whole number.
- `tone`: `neutral`, `good`, `warning` or `danger`. Use `warning` and `danger` only when the value is not zero.
- `url`: absolute URL of the app page that lists the counted things, built from the app's public base URL.

## Feed endpoint

The dashboard's "Today" feed shows what is on each person's day in every app, and what has happened there today.
The dashboard asks the apps when the page is opened (a pull model): the app decides what the person may see, so
nothing is stored or filtered in the dashboard. An app without this endpoint (404) is left out of the feed.

```
GET /api/suite/feed?date=2026-12-07&tz=Europe/Helsinki
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, the person, roles, errors (401, 403, 404 when single sign-on is off), `Cache-Control: no-store`
  and `Accept-Language` work as for the [summary endpoint](#summary-endpoint).
- `date` is the day (`YYYY-MM-DD`) and `tz` an IANA time zone that defines it. Without them the app uses today in
  its own time zone. An invalid `date` or `tz` gives 400.
- The items respect the person's permissions in the app, like its own pages. Show what concerns the person:
  their own tasks, meetings and bookings, deadlines they are responsible for or can see, and what others did today
  in things the person follows. Leave out what only fills the list.
- The app uses the data it already has: an activity item needs a stored time and, where it names someone, a
  stored person. No new tables are needed for the feed.

Response:

```json
{
  "contract": 1,
  "app": "meeting-minutes",
  "date": "2026-12-07",
  "items": [
    {
      "id": "meeting:12",
      "kind": "agenda",
      "time": "2026-12-07T10:00:00+02:00",
      "end": "2026-12-07T11:00:00+02:00",
      "allDay": false,
      "title": "Weekly team meeting",
      "detail": "Meeting room 2",
      "tone": "neutral",
      "url": "https://meetings.example.com/meetings/12"
    }
  ]
}
```

- At most 50 items, sorted by `time`.
- `id`: stable and unique in the app's answer, `^[a-z0-9_.:-]{1,80}$`, e.g. `meeting:12` or `deadline:42:notice`.
- `kind`: `agenda` for something on the day (a meeting, a booking, a deadline, a task that is due) or
  `activity` for something that happened during the day (a checklist completed, a quotation accepted).
- `time`: RFC 3339 with an offset. For `agenda` the start; for `activity` when it happened, at most now.
- `allDay`: `true` for an `agenda` item that has a date but no time (a deadline, a due date); `time` is then the
  start of the day in `tz`. `end` (optional) is the end of a timed `agenda` item.
- `title`: translated plain text, at most 160 characters; it says what the item is, e.g.
  "Notice period ends: Cleaning contract". `detail` (optional): translated plain text, at most 200 characters.
- `tone`: as in the summary. Use `warning` or `danger` for a deadline that is today, `good` for something done.
- `url`: absolute URL of the item's page in the app, built from the app's public base URL.

## Agenda endpoint

The agenda is the feed's `agenda` items over a range of days. It is the base for showing every app's deadlines in
other places, such as Business Calendar and a personal calendar subscription.

```
GET /api/suite/agenda?from=2026-12-01&to=2027-02-28&tz=Europe/Helsinki
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, the person, roles, errors and headers work as for the [feed endpoint](#feed-endpoint).
- `from` and `to` are days (`YYYY-MM-DD`), both included, at most 92 days apart; `tz` defines them. A missing or
  invalid value, `to` before `from` or a longer range gives 400.
- The response is the feed's, with `from` and `to` in place of `date`, and only `agenda` items: the ones the
  feed would show on each day of the range, with the same `id`s. An item that repeats has one item per day, so
  its `id` includes the day (e.g. `schedule:7:2026-12-08`).
- At most 500 items, sorted by `time`; the nearest ones are kept.

The suite dashboard uses the agenda endpoint for each person's **calendar subscription**, an iCalendar address that
the person adds to Outlook, Google Calendar or Apple Calendar:

- The dashboard calls it from its server with the person's own access token, which it gets from the person's
  offline token at Keycloak, so the app applies the person's current roles and permissions as usual. The app needs
  nothing besides this endpoint; the token is an ordinary access token of the person.
- The range is 92 days, from two weeks back, in the suite's time zone (`SUITE_TIME_ZONE`), and `Accept-Language` is
  the language the person used when creating the address. The dashboard asks at most every 15 minutes per person and
  waits 5 seconds; an app that does not answer is left out of the calendar until the next time.
- Every item becomes one event. Its `UID` is `<app>.<id>@<dashboard host>`, so keep `id`s stable: a changed `id`
  is a new event in the person's calendar. An all-day item is an all-day event on its date; a timed item lasts
  from `time` to `end` (or is a moment without `end`). `title` is the event's title, `detail` and the app's name
  its description, and `url` (only under the app's public base URL) its link, which opens through single sign-on.
- The dashboard treats the answer as untrusted and leaves out an item with a bad `id`, a `kind` other than
  `agenda`, a missing `time`, an empty or too long `title` or `detail`, or an `end` before `time`.

## Example data endpoint

The suite's administrator can fill every app with example data, and remove it again, from one page of the
dashboard.

```
GET    /api/suite/demo
POST   /api/suite/demo?tz=Europe/Helsinki
DELETE /api/suite/demo
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication and errors as for the [summary endpoint](#summary-endpoint). `GET` is for any role; `POST` and
  `DELETE` need the app's `admin` role (403 otherwise). The requests have no body. As they carry only a bearer
  token, the app's CSRF check does not apply to them.
- `POST` adds a fresh set of realistic example data, in the language of `Accept-Language`, with dates counted from
  today in `tz`, so the dashboard and Today show something at once. A second `POST` replaces the set.
- `DELETE` removes the set. `GET` tells whether there is one.
- Every row of example data is marked in the app's database, and `DELETE` removes only marked rows: the
  organization's own data is never touched. Real records that refer to example data are kept.
- Example data never sends anything: no email, reminders or invitations.
- Example people have addresses under `demo.invalid`; they can never sign in or be linked by single sign-on.

Response, for every method:

```json
{
  "contract": 1,
  "app": "business-checklists",
  "demo": { "present": true, "items": 42 }
}
```

- `items`: the number of rows of example data, 0 when there are none.

## Calls between apps

Some apps use another app's suite endpoint: Business Calendar shows the other apps' deadlines (the agenda
endpoint), Quotation Calculator takes products from Price List Builder (the catalog endpoint) and Meeting Minutes
sends action items as tasks to Business Checklists and Employee Onboarding (the task endpoints).

- The calling app calls **from its server**, with the signed-in person's **own** access token. Keycloak's built-in
  `roles` client scope puts every client the person has a role in into the token's `aud`, so the other app accepts
  the token and applies the person's own role and permissions there. There are no service accounts or shared
  secrets between apps.
- The calling app keeps the person's access token, refresh token and expiry on its server (in the server-side
  session, encrypted, or in memory), never in the browser and never in logs, and discards them at sign-out. It
  refreshes a token that expires within 30 seconds with `grant_type=refresh_token`, one refresh per session at a
  time. Without a token (a session from before the feature, or password sign-in) or when the refresh fails, the
  page asks the person to sign in again.
- Timeout 5 seconds per call; calls to several apps run in parallel, and one app failing never hides the others.
  200 is used; 401 means sign in again; 403 means no role in that app; 404 or 405 means that app version does not
  offer the endpoint; anything else is "not reachable right now".
- The other apps' **internal** addresses come from a setting of the calling app (`SUITE_AGENDA_URLS`,
  `SUITE_CATALOG_URL`, `SUITE_TASK_URLS`); `compose.yaml` sets them. Without the setting, or without single
  sign-on, the feature is hidden and the app works alone.
- Answers are untrusted input: the calling app checks `contract`, field types and lengths, shows text escaped and
  links only `http` and `https` addresses.

## Catalog endpoint

Price List Builder gives the items of its price lists for other apps, such as Quotation Calculator.

```
GET /api/suite/catalog?q=cleaning&limit=20
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, errors and headers as for the [summary endpoint](#summary-endpoint); any role.
- `q` optional, at most 100 characters, matched without regard to case on the item's name and description.
  `limit` optional, 1 to 50, default 20. An invalid value gives 400.
- Only real priced rows, sorted by price list name and then the rows' order in the list.

```json
{
  "contract": 1,
  "app": "price-list-builder",
  "items": [
    {
      "id": "list-7:row-42",
      "list": { "id": "list-7", "name": "Cleaning services 2027" },
      "name": "Office cleaning",
      "description": "Weekly, up to 200 m²",
      "unit": "h",
      "price": "42.50",
      "currency": "EUR",
      "vatRate": "25.5",
      "vatIncluded": false,
      "url": "https://pricelists.example.com/#/lists/list-7"
    }
  ]
}
```

- `id` stable, `^[A-Za-z0-9_.:-]{1,80}$`. `price` is a decimal string with a dot (no floating-point numbers in
  transit); `vatRate` is a decimal string in percent, or `null` without VAT information; `vatIncluded` tells whether
  `price` includes VAT. `name` at most 200 characters, `description` at most 2000, `unit` at most 30; `description`
  and `unit` may be empty. `currency` is ISO 4217. `url` opens the price list.

## Task endpoints

Business Checklists and Employee Onboarding take tasks from other apps, such as action items from Meeting Minutes.

```
GET  /api/suite/tasks/targets
POST /api/suite/tasks
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, errors and headers as for the [summary endpoint](#summary-endpoint). The roles that may create
  such things in the app's own pages may post; others get 403 on `POST` and an empty `targets` list on `GET`.

`GET` tells where a task can go:

```json
{
  "contract": 1,
  "app": "business-checklists",
  "name": "Business Checklists",
  "targets": [
    { "id": "new", "title": "New one-off checklist", "detail": "A checklist with the task as its only item" }
  ]
}
```

- `name` is the app's display name. At most 100 targets; `id` `^[A-Za-z0-9_.:-]{1,80}$`; `title` and `detail` are
  translated plain text. Business Checklists offers a new one-off checklist; Employee Onboarding offers the
  onboardings in progress that the person may add tasks to (`plan:<id>`).

`POST` (`Content-Type: application/json`) creates the task:

```json
{
  "target": "new",
  "title": "Order the year-end inventory list",
  "detail": "Agreed in the weekly meeting.",
  "due": "2026-12-15",
  "assignee": "maija.virtanen@example.com",
  "source": { "app": "meeting-minutes", "title": "Weekly meeting 7.12.2026", "url": "https://meetings.example.com/meetings/12" }
}
```

- `target` and `title` (1 to 160 characters) are required; `detail` at most 2000 characters; `due` `YYYY-MM-DD` or
  `null`; `assignee` an email address or `null`; `source` with `app` (`^[a-z0-9-]{1,40}$`), `title` (at most 200)
  and an `http` or `https` `url` (at most 500). Unknown fields are ignored. Invalid input gives 400, an unknown
  target 404.
- `assignee` is matched without regard to case to an active user of the app. When there is no such user, the
  task goes to the caller (or stays unassigned where the app has that); the response tells who got it.
- The task shows its source in the app ("From Meeting Minutes: Weekly meeting 7.12.2026", with the link) and
  appears in the app's lists, numbers, feed and agenda like any other task.
- `Idempotency-Key` (optional, `^[A-Za-z0-9_.:-]{1,80}$`): the same key from the same person returns the task
  created earlier with 200 instead of creating another one. Meeting Minutes sends
  `meeting-minutes:action:<action id>:<app>`.

Response 201 (200 for a repeated key):

```json
{
  "contract": 1,
  "app": "business-checklists",
  "task": {
    "id": "checklist-981",
    "title": "Order the year-end inventory list",
    "url": "https://checklists.example.com/checklists/981",
    "assignee": "maija.virtanen@example.com"
  }
}
```

- `assignee` is the email address the task actually went to, or `null` when unassigned. An app may add fields;
  callers ignore the ones they do not know.

## Container image

Each release publishes a multi-arch (`linux/amd64`, `linux/arm64`) image to GitHub Container Registry:

- `ghcr.io/jsp-it/<repository>:<version>` (e.g. `0.2.0`) and `ghcr.io/jsp-it/<repository>:<major>.<minor>`.
- OCI labels: `org.opencontainers.image.source`, `.version`, `.revision`, `.licenses`, `.title`,
  `.description`.
- Only the publishing job has `packages: write`.

## Testing

Each app tests at least:

- role mapping (several roles, unknown roles, no role, case),
- linking (by `sub`, by verified email, refused unverified email, new user, deactivated user),
- token validation (wrong issuer, wrong audience, expired, bad signature, wrong nonce), with a test key set and
  no network access,
- the summary endpoint (401, 403, 404 when single sign-on is off, a valid response with labels in both
  languages),
- the feed endpoint (as the summary endpoint, plus 400 for a bad `date` or `tz`, items only of the day,
  all-day items at the start of the day in `tz`, activity never in the future, and nothing the person cannot
  open in the app),
- the agenda endpoint (as the feed endpoint, plus 400 for a missing, reversed or too long range),
- the example data endpoint (403 for `POST` and `DELETE` without `admin`, adding twice replaces the set,
  removing keeps the organization's own data, and nothing is sent about example data),
- the catalog and task endpoints, if the app has them (shapes, roles, validation, idempotency and the source shown
  with the task),
- calls to other apps, if the app makes them: tokens kept on the server and refreshed, sign in again when the
  refresh fails, each app's failure on its own, and untrusted answers checked; with fakes for the provider and the
  other apps, no network,
- that `AUTH_LOCAL_LOGIN=false` turns off password sign-in and the setup page,
- going straight to single sign-on: the redirect keeps the wanted page in `next`, and the sign-in page is shown
  with a message, after sign-out (with the notice) and with the loop-guard cookie,
- that the app behaves as before when `OIDC_ISSUER` is empty.

The suite's own check, `scripts/e2e_signin.py`, signs in to every app from the dashboard's link and by opening a
deep page of the app directly, and checks that every app answers the Today feed.
