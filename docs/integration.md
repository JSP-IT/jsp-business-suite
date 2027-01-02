# Integration contract

This document describes what a JSP-IT app implements to join Business Suite: single sign-on through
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
| `equipment.SUITE_DOMAIN` | equipment-checkout |
| `handovers.SUITE_DOMAIN` | handover-log |
| `cashflow.SUITE_DOMAIN` | cashflow-planner |
| `staff.SUITE_DOMAIN` | staff-manager |
| `timesheet.SUITE_DOMAIN` | timesheet |
| `customers.SUITE_DOMAIN` | customer-management |
| `projects.SUITE_DOMAIN` | project-management |
| `invoices.SUITE_DOMAIN` | invoicing |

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
| `OIDC_PROVIDER_NAME` | Optional name on the sign-in button, e.g. `Business Suite`. Default: a translated "single sign-on". |
| `AUTH_LOCAL_LOGIN` | `true` (default) or `false`. With `false`, and single sign-on on, the app has no password sign-in, no first-run setup page and no password management: people are managed in Keycloak. An app that has no password sign-in at all ignores it. |
| `SUITE_URL` | Optional URL of the suite dashboard. When set, the app shows a link back to it, and with single sign-on its [suite bar](#suite-bar) (the bell and the administrators' messages). |
| `ISOLATED_MODE` | `true` or `false` (default). With `true` the app makes no outbound connections at all and ignores the settings above that would make one; see [isolated mode](#isolated-mode). |

Each app also has a setting for its own public base URL (its existing one, such as `APP_URL` or `BASE_URL`). The
redirect URIs are built from it:

- Redirect URI: `<public base URL>/auth/oidc/callback`
- Post-logout redirect URI: `<public base URL>/`

## Sign-in

- Authorization code flow with PKCE (`S256`), `state` and `nonce`. Scopes: `openid profile email`.
- `GET /auth/oidc/login?next=<path>` starts sign-in. `next` must be a local path (it starts with a single `/`);
  anything else falls back to `/`. The dashboard opens the app, and the page behind each summary number, through
  this address, so it must work also for a person who is already signed in to the app.
- The dashboard's links also have `lang`, the person's [language](#language).
- The `state`, `nonce`, PKCE verifier, `next` and `lang` are kept in a short-lived (10 minutes), `HttpOnly`,
  `SameSite=Lax` cookie or in the server-side session. `SameSite=Strict` does not work here, because the callback
  is a cross-site navigation from Keycloak.
- The callback validates the ID token: signature (keys from the discovery document's `jwks_uri`), `iss`,
  `aud` contains the client id, `exp`, `nonce`.
- If the token gives the person no role in this app (see [Roles](#roles)), the app refuses with a translated
  "You do not have access to this app. Ask your administrator." page and status 403, and creates no session.
- On success the app starts its normal session for the linked local user.

### Language

The suite has one language for a person: what the person chooses on the dashboard or in any app holds everywhere until
they choose again. The dashboard keeps the choice, and an app learns it in two ways:

- **From the address.** The dashboard's links to `/auth/oidc/login` have `lang=fi` or `lang=en` beside `next`. The app
  keeps it with `next` during the sign-in and takes it into use before it shows the first page. Any other value is
  ignored. The app also sends it to the sign-in service as `ui_locales`.
- **From the [suite bar](#suite-bar).** The answer has `"language": "fi"` or `"en"`; it is missing when the person has not
  chosen yet or the dashboard is older. When it is not the language of the page, the app takes it into use. This covers a
  page opened from another app, a bookmark or an email.

Taking a language into use does the same as the app's own switch: it is saved for the person (or the browser, where the
app keeps it there), and emails and later sessions follow it. An app whose pages are drawn in the browser changes the texts
in place. An app whose pages are made on the server loads the page again, but only for the first answer after the page
opened, only once for each page, and never when the person has already typed something: then the next page is in the new
language.

When the person uses the app's own switch, the app changes its language at once and its server tells the dashboard:

```
PUT <SUITE_URL>/api/suite-bar/language
Authorization: Bearer <the person's access token>
Content-Type: application/json

{"language": "en"}
```

- 204 on success, 400 `invalid_request` for another language, otherwise the errors of the suite bar. The call goes to
  `SUITE_INTERNAL_URL` like the other calls of the bar, takes at most 3 seconds, and a failure never stops the switch.
- The app forgets the bar it has kept for that session, so that an older answer does not turn the language back. A new
  sign-in never uses a bar that was kept before it.
- Without single sign-on or `SUITE_URL`, and in isolated mode, the app sends nothing and its language is its own.

Tests: `lang` in the sign-in address decides the first page, also for a person whose saved language is the other one; an
unknown `lang` changes nothing; the bar's `language` changes the page and is saved; a missing or unknown `language` changes
nothing; the app's switch sends the `PUT` with the person's token and drops the kept bar; a failed `PUT` still changes the
app; nothing is sent without the suite and in isolated mode.

### Names

People see each app by one name: its Finnish name when the language is Finnish, and its English name when it is English. The
name is the same on the dashboard, in the app itself and in the other apps, also inside sentences, emails and notifications.
An app names the others by their ids from this table and never shows a name that another app sent in one language only.
The suite is `Business Suite` in both languages.

No name has *JSP-IT* or *JSP-* in front of it, neither on the pages nor in the documentation. The documentation, the releases and
their files use the English names.

| Id | English | Finnish |
| --- | --- | --- |
| `business-checklists` | Business Checklists | Tarkistuslistat |
| `meeting-minutes` | Meeting Minutes | Kokousmuistio |
| `office-booking` | Office Booking | Tilavaraus |
| `contract-reminder` | Contract Reminder | Sopimusmuistuttaja |
| `document-expiry-tracker` | Document Expiry Tracker | Asiakirjaseuranta |
| `employee-onboarding` | Employee Onboarding | Perehdytys |
| `quotation-calculator` | Quotation Calculator | Tarjouslaskuri |
| `business-calendar` | Business Calendar | Vuosikello |
| `price-list-builder` | Price List Builder | Hinnastotyökalu |
| `equipment-checkout` | Equipment Checkout | Lainausrekisteri |
| `handover-log` | Handover Log | Vuoronvaihto |
| `cashflow-planner` | Cashflow Planner | Kassavirtasuunnittelu |
| `staff-manager` | Staff Manager | Henkilöstö |
| `timesheet` | Timesheet | Tuntikirjaus |
| `customer-management` | Customer Management | Asiakkuudenhallinta |
| `project-management` | Project Management | Projektinhallinta |
| `invoicing` | Invoicing | Laskutus |
| `expense-calculator` | Expense Calculator | Kululaskuri |
| `csv-excel-toolbox` | CSV and Excel Toolbox | CSV- ja Excel-työkalut |
| `stock-counter` | Stock Counter | Inventaariolaskuri |
| `mileage-tracker` | Mileage Tracker | Ajopäiväkirja |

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
   `email_verified` is `true` and the user has no other `oidc_subject`. Otherwise sign-in is refused with a translated
   message. ([Moving the apps' data](moving.md#the-data-of-the-apps-into-another-installation) to another Keycloak clears the column first.)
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
| business-calendar | `viewer`, `editor`, `admin` |
| price-list-builder | `viewer`, `editor`, `admin` |
| equipment-checkout | `user`, `admin` |
| handover-log | `employee`, `supervisor`, `admin` |
| cashflow-planner | `viewer`, `editor`, `admin` |
| staff-manager | `employee`, `supervisor`, `admin` |
| timesheet | `employee`, `supervisor`, `admin` |
| customer-management | `viewer`, `editor`, `admin` |
| project-management | `employee`, `manager`, `admin` |
| invoicing | `viewer`, `editor`, `admin` |

With single sign-on on, Keycloak decides each person's role. An app that lets admins edit roles says next to the
role that it is managed in Keycloak, and the next sign-in overwrites a local change.

The last-admin guards of the apps do not apply to roles that come from Keycloak.

### Sign-out

Sign-out ends the app session and then, if the session came from single sign-on, redirects to the discovery
document's `end_session_endpoint` with `id_token_hint` and `post_logout_redirect_uri`. The app keeps the ID token
(or at least what it needs for the hint) with its session.

Signing out of the dashboard or of one app signs the person out everywhere: Keycloak ends its session and tells every
app that has a session from it, through the endpoint below.

### Sign-out from Keycloak

```
POST /auth/oidc/backchannel-logout
Content-Type: application/x-www-form-urlencoded

logout_token=<signed JWT>
```

This is OpenID Connect Back-Channel Logout 1.0. Keycloak calls the app's **internal** address (the client's setting
`backchannel.logout.url`, such as `http://contracts:8080/auth/oidc/backchannel-logout`) when the person signs out anywhere
in the suite, and when an administrator ends the person's sessions in Keycloak. The app ends its own sessions that came
from that Keycloak session, at once and also for pages that are open.

- The app keeps the ID token's `sid` with each session that comes from single sign-on, where it can find the sessions by it.
- The logout token is validated like an ID token, with the same keys: the signature (never `none`), `iss`, `aud` contains
  the client id, `iat` and `exp` with the usual small leeway. In addition `events` is an object with the member
  `http://schemas.openid.net/event/backchannel-logout`, there is a `sid` or a `sub`, and there is **no** `nonce`. An ID
  token or an access token is therefore never accepted here.
- With `sid` the app ends the sessions of that `sid` only: the person may be signed in with another browser too. Without
  `sid` it ends all the sessions of `sub` that came from single sign-on. Password sessions are never touched.
- Answers: 200 with an empty body when the token is valid, also when there is no such session; 400 with
  `{"error": "invalid_request"}` when it is missing or not valid; 503 with `{"error": "unavailable"}` when the keys
  cannot be fetched; 404 without single sign-on and in isolated mode. Always `Cache-Control: no-store`.
- The endpoint takes no cookies and needs no CSRF token: the signature is the authorization. It reads at most 64 KB. The
  token is never logged.
- An app whose session is only a signed cookie keeps the ended `sid`s, until such cookies have expired, and refuses them.
- After this a page that is open behaves as with an expired session: the next request leads to the sign-in.
- Requests with an access token (`/api/suite/...`) and the calendar subscription's offline token are not sessions of the
  app, and this does not touch them.
- An app that does not answer keeps its session until it expires; Keycloak does not try again.

Tests each app has: a valid token ends the session with that `sid`, and another browser's session of the same person and
a password session stay; a token with a wrong signature, issuer, audience, an expired one, one without `events` and one with a
`nonce` (such as the session's own ID token) are refused and end nothing; an unknown `sid` answers 200; a token with only
`sub` ends all of the person's sessions from single sign-on; 404 without single sign-on.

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
- `mine` (boolean): `true` when the item is the person's own: they are responsible for it, it is assigned to them, they
  borrowed or booked it, they take part in it, they asked for it, or it waits for their answer. `false` for the rest: a
  team's or another person's matter that the person can see. **Only my tasks** in Today shows the items with `true`. Compare
  the person by the app's own user, or by email address where the record has only an address, never by name. An app
  that leaves `mine` out is named beside the choice, because its items cannot be told apart.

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
- **An open item stays on its day when the day has passed.** A task, a deadline, a loan or a document that still waits for
  someone is in the agenda of its due date with the tone `danger`, until it is done. Today shows these under **Overdue or
  waiting**. What was done is `good` or left out, and what is simply over, such as a meeting that was held or a reminder
  that was sent, is `neutral` or left out.
- `scope` (optional): `all` gives everything that the app's own lists and numbers count for this person, also the
  matters of others that they can see, such as a supervisor's team. Without it the agenda keeps to what concerns the
  person, as in a personal calendar. The dashboard's Today asks with `scope=all`, and the
  [feed endpoint](#feed-endpoint) always gives the day's items like that. The calendar subscription, Business Calendar and
  Meeting Minutes ask without it. An unknown value is ignored.
- With `scope=all`, what waits for the person's own answer without a due date (an absence or a week to approve, a handover
  to acknowledge) is an all-day item on the day it came, with the tone `warning` and `mine` `true`, until it is answered.
- **The same logic as in the app.** With `scope=all`, the number of open items before today equals the overdue number of
  the [summary endpoint](#summary-endpoint), and the items of today equal its number due today, for the same person at
  the same moment. Use the same query or rule for both, so that they cannot drift apart. Tests that every app has:
  1. an open item whose date has passed is in the agenda, and is gone or `good` when it is done;
  2. for each role, the overdue and due today numbers equal the items of `scope=all`;
  3. `mine` is `true` for the person's own item and `false` for another's;
  4. without `scope` a person gets no items of others that they did not get before.
- At most 500 items, sorted by `time`; the nearest ones are kept.
- A date is in the agenda of one app only, the app that owns it. Equipment Checkout's inspection, calibration and
  warranty dates of items are in its own agenda (ids `inspection:<item id>`, `calibration:<item id>` and
  `warranty:<item id>`, all-day); they are not copied to Document Expiry Tracker, so the same date never appears
  twice in Today, Business Calendar or the calendar subscription.
- Meeting Minutes lets an editor pick items from the other apps' agendas (from today to two weeks after a meeting) as
  topics of the meeting's agenda. It asks with the person's own access token, as in [Calls between
  apps](#calls-between-apps), and keeps the app's id, the item's `id`, its title and its `url` (only under the app's
  own address), so keep `id`s stable: the same item is never added to a meeting twice, and a changed `id` is a new
  item. It leaves out its own agenda (`app` `meeting-minutes`) when its address is in the list.

The dashboard's **Today** asks for 92 days with `scope=all`, from 84 days back to 7 days ahead, and shows the open
earlier items under **Overdue or waiting** and the later ones under **Coming in the next 7 days**, a repeating item once.
The day itself comes from the [feed endpoint](#feed-endpoint).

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

## Notifications endpoint

The dashboard's bell and notification panel show what each app wants a person to know: a task given to them, a
deadline that is near, something another person did that needs their answer. Like the feed, the dashboard asks the
apps (a pull model) with the person's own access token, and the app decides what the person may see. The endpoint is
optional: an app without it (404 or 405, an app version that does not offer it) adds nothing to the bell, and
nothing says so.

```
GET /api/suite/notifications?since=2026-11-12T08:00:00Z
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, the person, roles, errors (401, 403, 404 when single sign-on is off), `Cache-Control: no-store`
  and `Accept-Language` work as for the [summary endpoint](#summary-endpoint).
- `since` (RFC 3339) is the oldest time the dashboard wants; it asks for the last 30 days. Without it the app uses
  30 days back. An invalid value gives 400.
- A notification is personal: something the person must do or know, never everything that happens in the app.
  The app uses the data it already has (a responsible person, an assignee, a due date, a stored time of a change);
  a kind that would need new data is left out until the app has it. The notifications respect the person's
  permissions like the app's own pages.
- The app does not keep track of what the person has read: the dashboard keeps the read and dismissed marks.

Response:

```json
{
  "contract": 1,
  "app": "handover-log",
  "kinds": [
    { "id": "handover_to_acknowledge", "label": "Handovers to acknowledge" },
    { "id": "follow_up_assigned", "label": "Follow-ups given to you" }
  ],
  "items": [
    {
      "id": "handover:41",
      "kind": "handover_to_acknowledge",
      "severity": "warning",
      "title": "Evening shift handover waits for your acknowledgement",
      "detail": "Ward 2",
      "time": "2026-12-11T21:05:00+02:00",
      "url": "https://handovers.example.com/handovers/41"
    }
  ]
}
```

- `kinds`: every kind the app can send to this person, with a translated `label` (at most 80 characters), so that
  the person can turn kinds off in the dashboard's settings even before one has arrived. At most 30.
- At most 100 items, newest first; the dashboard keeps the 100 newest.
- `id`: stable and unique in the app's answer, `^[a-z0-9_.:-]{1,80}$`. The same thing keeps its `id` while it is
  the same notification: the dashboard keeps the person's read and dismissed marks by `id`.
- `kind`: one of `kinds`, `^[a-z0-9_]{1,40}$`.
- `severity`: `info`, `warning` (needs attention soon) or `danger` (late or urgent). Anything else is read as
  `info`.
- `time`: RFC 3339 with an offset, when the notification arose (the change, the assignment, the day the reminder
  became due), at most now. A notification whose `time` changes later is new again: if the app updates the same
  `id` with a later `time`, the person sees it as unread even after reading or dismissing it. Keep `time` the same
  while nothing new has happened.
- `title`: translated plain text, at most 160 characters. `detail` (optional): translated plain text, at most 200
  characters.
- `url` (optional): absolute URL of the item's page in the app, built from the app's public base URL. The
  dashboard opens it through the app's single sign-on.

What the dashboard does:

- It asks every app the person has a role in, and has not turned off in their notification settings, at the same
  time, waiting 4 seconds per app. Notifications are the person's own: the organisation's industry app set does not
  limit them. A complete answer is kept for `SUMMARY_CACHE_SECONDS` per person; one app that does not answer is
  named on the panel and asked again next time.
- The answer is untrusted: an item with a bad `id` or `kind`, an empty `title`, a missing time, a time before
  `since` or in the future is left out, texts are shortened and a `url` outside the app's public base URL is dropped.
- The person's marks are in the dashboard's database: read (opened, marked read or all marked read) and dismissed
  (gone from the panel until its `time` changes). Marks are kept for 90 days after the notification's time.
- The bell in the top bar shows the number of unread notifications; the panel (`GET /notifications`) lists them,
  newest first, with mark read, dismiss and mark all read. The settings page (`/notifications/settings`) turns off
  apps and kinds per person.
- No email digest: each app keeps sending its own emails as before.

Possible later: an app could push a notification at once to a webhook of the dashboard instead of waiting for the
next pull. The dashboard has no such receiver yet; the pull above is the contract.

## Suite bar

An app shows a few things from the dashboard at the top of its pages when `SUITE_URL` is set: the
[link back to the dashboard](#link-back-to-the-dashboard), a bell with the person's number of unread notifications that opens the dashboard's
notification panel, and the administrators' messages as a banner. The dashboard has one small endpoint for this.

```
GET <SUITE_URL>/api/suite-bar
Authorization: Bearer <access token>
Accept-Language: fi
```

- The token is the person's own access token in the app. Its `aud` contains `suite-portal` because the person has
  a role in the dashboard (Keycloak's `roles` client scope), so the dashboard accepts it. The dashboard checks the
  signature, issuer, expiry, audience and that it is an access token, and asks every app for the person's
  notifications with the same token, also the app that sent it. Keycloak leaves the client that got a token out of its
  `aud`, so each app's client has an audience mapper (`own audience`) that adds it.
- Errors in the interoperability standard's form, `{"error": "...", "message": "..."}`: 401 (`unauthorized` without
  a token, `invalid_token` with `WWW-Authenticate: Bearer` for a token it does not accept), 403 `forbidden` without a
  role in the dashboard, 503 `unavailable` when the sign-in service cannot be reached.
- CORS: the dashboard answers a browser only from the suite's own app addresses (the configured public URLs of the
  server apps), with `Access-Control-Allow-Origin` set to that address, methods `GET, POST, PUT` and
  headers `Authorization, Accept-Language, Content-Type`. Cookies are never used. `Cache-Control: no-store`.

Response:

```json
{
  "contract": 1,
  "unread": 3,
  "unreadText": "3 unread",
  "complete": true,
  "panelUrl": "https://apps.example.com/notifications",
  "language": "fi",
  "messages": [
    {
      "id": 7,
      "severity": "warning",
      "text": "Service break on Saturday from 8 to 10.",
      "link": "https://status.example.com/",
      "ends": "2026-12-13T08:00:00Z"
    }
  ]
}
```

- `unread`: the number of unread notifications after the person's settings; `unreadText` the same in words for
  screen readers. `complete` is `false` when an app did not answer, so the number may be too small.
- `panelUrl`: the dashboard's notification panel, where the bell leads.
- `language`: the person's language in the whole suite, see [Language](#language).
- `messages`: the administrators' messages shown now that the person has not dismissed, warnings first, in the
  language of `Accept-Language` (the other language when the message has only one). `severity` is `info` or
  `warning`; `link` is an `http` or `https` address or `null`.
- `POST <SUITE_URL>/api/suite-bar/messages/<id>/dismiss` with the same token dismisses a message for the person,
  also on the dashboard and in the other apps: 204, or 404 `not_found` for an unknown message.

What each app adds to its suite bar:

- **Bell with the count.** A link to `panelUrl` (until the answer has come, `<SUITE_URL>/notifications`) with a
  bell icon, the visible text or `aria-label` "Notifications" (translated), and the number as a badge when it is not
  zero. The badge's words come from `unreadText`, so that a screen reader hears "3 unread"; a visually hidden
  `aria-live="polite"` region tells only when the number grows while the page is open.
- **Banner.** Each message as a banner directly under the app's top bar: `info` and `warning` styled like the
  app's own notices, the severity in words (not only colour), the `text` escaped, a "Read more" link when `link` is
  set, and a "Dismiss" button that sends the dismissal and removes the banner, moving focus to the page's main
  content. Both themes meet WCAG AA.
- **Link to the panel.** The bell is that link; nothing else is needed.
- **How to load.** An app whose pages are made on the server may call the endpoint from its server with the
  person's stored access token (see [Calls between apps](#calls-between-apps)), or let the page's script call it
  from the browser with a token it already has. An app whose pages are drawn in the browser asks its own server,
  which calls the dashboard with the person's token; the browser never gets the token. Load the bar after the page
  has appeared, wait at most 3 seconds, refresh the count every few minutes at most, and on any error or without a
  token show only the link back to the dashboard. The dashboard being down never breaks the app's page.
- **The dashboard's address for server calls.** A call from an app's server goes to the setting
  `SUITE_INTERNAL_URL`, the dashboard's address inside the suite network (`compose.yaml` sets
  `http://portal:8080`), and falls back to `SUITE_URL`; the public address may not be reachable from inside a
  container. `panelUrl` and the links stay public: an app uses `panelUrl` only when it is under `SUITE_URL`.
- **The app's own endpoints.** Every app of the suite loads the bar the same way: its server keeps the person's
  tokens (only when single sign-on and `SUITE_URL` are on), calls the dashboard at most once a minute per session,
  and gives its pages `GET /suite-bar` (or `GET /api/suite-bar` in an app whose server routes are all under
  `/api/`), which answers the checked bar or 204 when there is none, and
  `POST /suite-bar/messages/{id}/dismiss` with the app's own CSRF protection, which always answers 204. The
  browser never gets the token.
- Without `SUITE_URL`, or without single sign-on, there is no bell and no banner, and the app works alone.

### Link back to the dashboard

The link is in the same place in every app, so people find it without looking:

- It is the first item of the header, at its left edge, before the app's icon and name. Only a menu button may be
  before it. An app with a sidebar has it first in the sidebar, and in the top bar on a narrow screen. It is visible at
  every width without opening a menu.
- Its text is always `← Business Suite`, never a shorter one. Where it does not fit beside the app's icon and name,
  such as on a phone, it is on a row of its own above them.
- The header fits at every width from 320 px up, with the longest texts and the menu of an administrator: nothing is cut
  or on top of something else, and the page does not scroll sideways. A menu that does not fit goes behind a button.
- It goes to `<SUITE_URL>/`. Without `SUITE_URL`, and in isolated mode, there is no link.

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

### Links between the example records

An app does not know the other apps' addresses when it adds its example data, so the dashboard joins the records
afterwards. Both parts are optional.

An app whose example records are named in other apps gives their public addresses in the answer of `GET` and `POST`, by
fixed keys. A record that is gone is left out, and so is `records` when the app does not know its own public address:

```json
"demo": { "present": true, "items": 42, "records": { "quotation-clubroom": "https://quotes.example.com/quotes/4" } }
```

After adding the example data to every app, the dashboard gives each of them all the addresses it got:

```
PUT /api/suite/demo/links
Authorization: Bearer <access token>
Content-Type: application/json

{ "links": { "quotation-clubroom": "https://quotes.example.com/quotes/4" } }
```

- Authentication, the `admin` role and errors as for `POST`; the answer is that of `GET`. An app without the endpoint
  answers `404`, and the dashboard goes on without its links.
- The app sets the links on **its example rows only**, for the keys it knows, and ignores the others. Repeating the
  request changes nothing. A body of another shape, more than 100 links or an address that is not `http` or `https` or
  is longer than 2000 characters is a `400`.
- The dashboard passes on only addresses in the app that gave them.
- The link is only for opening the page: the status of a linked example record is never asked.

| Key | Record | Given by | Shown by |
| --- | --- | --- | --- |
| `quotation-clubroom` | the accepted quotation of the club room renovation | quotation-calculator | contract-reminder, project-management, invoicing |
| `contract-clubroom` | the contract draft made from it | contract-reminder | document-expiry-tracker, project-management |
| `contract-maintenance` | the maintenance contract of Koivurinne | contract-reminder | meeting-minutes |
| `document-clubroom-insurance` | the liability insurance certificate | document-expiry-tracker | contract-reminder |
| `document-safety-card` | Antti Laine's occupational safety card | document-expiry-tracker | employee-onboarding |
| `onboarding-antti` | Antti Laine's onboarding | employee-onboarding | document-expiry-tracker |
| `task-contract-deadline` | the task sent from Contract Reminder | business-checklists | contract-reminder |
| `task-document-renewal` | the task sent from Document Expiry Tracker | business-checklists | document-expiry-tracker |
| `handover-evening` | the evening shift's handover | handover-log | equipment-checkout |
| `customer-koivurinne` | the customer Koivurinne in the common register | customer-management | project-management, invoicing |
| `project-clubroom` | the project of the club room renovation | project-management | invoicing |
| `invoice-clubroom` | the draft of the invoice for the first part of it | invoicing | project-management |

## Export and import endpoints

The suite's administrator moves everything from one suite installation to another, for example from a hosted suite
to the organization's own server, with one export and one import on the dashboard. The dashboard gathers every
app's export document into one encrypted [package](#export-package) and later feeds each document to the same app
of an empty installation.

```
GET  /api/suite/export
GET  /api/suite/import
POST /api/suite/import
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, errors (401, 403, 404 when single sign-on is off), `Cache-Control: no-store` and the person's
  linking work as for the [example data endpoint](#example-data-endpoint). All three need the app's most privileged
  role (`admin`); otherwise 403. As the requests carry only a bearer token, the app's CSRF check does not apply.

### Export

`GET /api/suite/export` answers 200 with the app's whole export document (`Content-Type: application/json`):

```json
{
  "contract": 1,
  "app": "contract-reminder",
  "format": "contract-reminder-suite-export",
  "formatVersion": 1,
  "appVersion": "0.5.0",
  "exportedAt": "2026-12-08T10:15:00Z",
  "users": [
    { "ref": "u1", "email": "maija@example.com", "name": "Maija Virtanen", "active": true, "prefs": {} }
  ],
  "data": { },
  "counts": { "contracts": 18, "partners": 9 }
}
```

- `app` is the app's client id; `format` is `<app>-suite-export` and `formatVersion` starts at 1.
- `data` holds every piece of the organization's own content and shared settings, in a shape the app chooses and
  documents: all content and its history (renewals, completions, comments, decisions...), shared settings
  (organization name, VAT rates, company details, opening hours, reminder settings...), logos (base64 with their
  content type) and the logs that keep the app from doing something twice (such as sent reminders and the time of
  the last reminder run), so an imported installation does not send old reminders again.
- Never in it: example data (rows marked as such), sessions, password hashes, single sign-on subjects, calendar feed
  tokens, security stamps and API keys. A reference from the organization's own data to example data is left out
  (`null`), as removing the example data does. The columns that link a record to its source in another app, such as
  `source_app`, `source_url`, `suite_key` and `idempotency_key`, stay.
- Records keep their ids, so links within the suite (addresses with ids) keep working.
- `users` lists every local user that `data` refers to and every other local user who is not example data, so
  nobody is lost. `data` refers to them by `ref`, any string that is unique in the document. `email` (in lower
  case) is a person's identity across installations, `name` the display name, `active` is `false` for a deactivated
  user and `prefs` holds the person's own settings in the app (language, email reminders...) or `{}`. Never
  passwords or subjects. Copies of names kept with records (such as `author_name`) stay in `data`.
- `counts`: the number of exported records of each main kind, for the dashboard; users are not counted.
- The same database gives the same document apart from `exportedAt`: arrays are sorted by id.
- The document can be large: typically a few megabytes, and it must work up to at least 50 MB. The dashboard
  accepts at most 100 MB from one app and waits at most 5 minutes.
- Known limit: Invoicing's document has the PDF file of every issued invoice, because an issued invoice must stay as it
  was sent. A file takes about 60 kB in Base64, so the dashboard's limit comes at roughly 1,600 to 2,000 invoices. After
  that Invoicing is moved by copying its database, as the "Backup and restore" section of its README tells.

### Import status

`GET /api/suite/import` tells whether the app can take an import:

```json
{
  "contract": 1,
  "app": "contract-reminder",
  "empty": true,
  "blocking": {},
  "demo": false,
  "accepts": [ { "format": "contract-reminder-suite-export", "formatVersions": [1] } ],
  "importedFrom": null
}
```

- `empty`: the app has none of the organization's own content in the tables that `data` covers. Shared settings,
  users (people who have signed in) and example data do not count.
- `blocking`: the number of own records of each kind that make the app not empty (`{}` when it is empty).
- `demo`: example data is present.
- `accepts`: the formats and versions the app can import. Later releases keep reading older versions.
- `importedFrom`: the `exportId` of the last successful import, or `null`.

### Import

`POST /api/suite/import` (`Content-Type: application/json`) imports a document:

```json
{
  "contract": 1,
  "exportId": "3f0c6b9e-6c1e-4d47-9a8e-2d5a8f0e7b21",
  "document": { "...": "the app's export document" },
  "urlRewrites": [ { "from": "https://contracts.old.example", "to": "https://contracts.example.com" } ]
}
```

- The app takes a body of at least 60 MB on this route.
- 409 `{"error": "not_empty", "blocking": {...}}` when the app is not empty (as in the status). Example data does not
  block: the import removes it first, as `DELETE /api/suite/demo` does, in the same transaction.
- 400 `{"error": "unsupported_format"}` when `format` is not the app's or `formatVersion` is newer than the app
  knows; 400 `{"error": "invalid_document", "detail": "..."}` when the document is not valid (wrong types, broken
  references, duplicate ids, values the app's own pages would refuse). The app checks everything before it writes
  anything.
- All or nothing: one transaction; after an error nothing has changed.
- Users: each entry of `users` becomes the local user with the same email address (case-insensitive) if there is
  one, such as the administrator who runs the import; otherwise a new user with that email and name, no password,
  no single sign-on subject, the app's lowest role, `active` and `prefs` as exported. Such a user is linked at their
  first single sign-on, by verified email as usual, and gets their role from the sign-in. Every `ref` in `data` is
  mapped to the local user.
- Records keep their ids, and the database's id sequences are moved past them, so new records do not collide.
- Shared settings are replaced by the imported ones, and an example data mark on them is cleared.
- `urlRewrites`: in stored absolute addresses that point to suite apps (such as `source_url` and `task_url`), a
  leading `from` is replaced with `to` (exact prefix, longest `from` first). Other text is left alone. The
  dashboard sends a rewrite for every app address and for the dashboard's own address that differs between the two
  installations.
- The app stores `exportId` as its last import, for `importedFrom`.
- Importing never sends email, reminders or invitations by itself, and the imported reminder logs keep reminders
  that were already sent from going out again.

Response 200:

```json
{
  "contract": 1,
  "app": "contract-reminder",
  "imported": { "contracts": 18, "partners": 9 },
  "users": { "matched": 1, "created": 4 }
}
```

The apps whose pages are drawn in the browser (Business Calendar, Price List Builder, Cashflow Planner) offer the
endpoints in server mode only (404 in local mode, like their other suite endpoints). Their `data` is the app's own
backup format (`business-calendar-backup`, `price-list-builder-backup`, `cashflow-planner-backup`, version 1)
without personal settings, with `createdBy` and `updatedBy` refs where the records have them; the import checks it
as a restored backup is checked.

### What the dashboard does

- **Export:** it asks every app in use for its export at the same time, with the administrator's own access token,
  and reads the people from Keycloak's admin REST API. Keycloak accepts only tokens meant for its admin API, so
  for that the dashboard asks the administrator's sign-in once more for a separate token with the optional client
  scope `kc-admin-api` (audience `<issuer>/admin/realms/<realm>`), which it uses only for the admin API and never
  sends to the apps. The apps get the ordinary token. If any app or Keycloak fails, there is
  no file: the page shows each part with its reason.
- **Check:** after opening the file, it asks every app in use for its import status. The import is offered only
  when every app in the file is in use here and is empty, has only example data, or was already imported from this
  file (`importedFrom` equals the package's `exportId`). Apps in use here but missing from the file are only noted.
- **Import:** first the people into Keycloak (see the [package](#export-package)), then each app that was not yet
  imported from this file, one at a time, with `exportId`, the app's document and `urlRewrites`. At the first error
  it stops and reports which apps were imported, which failed and why, and which were not tried. Importing the same
  file again continues: imported apps are skipped and existing people are reused. Last, the dashboard's own layouts,
  app set, messages and notification settings.

### Export package

The dashboard writes one JSON document, compresses it with gzip and encrypts it with [age](https://age-encryption.org)
to the administrator's passphrase (an scrypt recipient, work factor 2^18), as
`jsp-it-business-suite-YYYY-MM-DD.json.gz.age`. It can be opened without the suite:

```bash
age -d jsp-it-business-suite-2026-12-08.json.gz.age | gunzip > export.json
```

```json
{
  "format": "jsp-it-business-suite-export",
  "formatVersion": 1,
  "exportId": "3f0c6b9e-6c1e-4d47-9a8e-2d5a8f0e7b21",
  "exportedAt": "2026-12-08T10:15:00Z",
  "suiteVersion": "0.5.0",
  "source": {
    "portalUrl": "https://apps.example.com",
    "apps": { "contract-reminder": "https://contracts.apps.example.com" }
  },
  "keycloak": {
    "realm": "jsp-suite",
    "users": [
      {
        "username": "maija@example.com", "email": "maija@example.com", "firstName": "Maija", "lastName": "Virtanen",
        "enabled": true, "emailVerified": true, "attributes": { "locale": ["fi"] },
        "groups": ["/Staff"], "realmRoles": [], "clientRoles": { "contract-reminder": ["editor"] }
      }
    ]
  },
  "portal": {
    "layouts": [ { "email": "maija@example.com", "layout": { "hidden": ["quotes"], "shown": ["stock"] } } ],
    "defaultLayout": { "feedOff": ["booking"] },
    "appSet": "retail",
    "messages": [
      {
        "severity": "warning", "text": { "fi": "Huoltokatko lauantaina.", "en": "Service break on Saturday." },
        "link": "https://status.example.com/", "starts": "2026-12-12T06:00:00Z", "ends": "2026-12-12T10:00:00Z",
        "createdBy": "maija@example.com", "createdAt": "2026-12-08T09:00:00Z", "dismissedBy": ["pekka@example.com"]
      }
    ],
    "notifications": [
      {
        "email": "maija@example.com", "settings": { "appsOff": ["quotes"], "kindsOff": { "handovers": ["follow_up_due"] } },
        "marks": [ { "app": "handovers", "id": "handover:41", "time": "2026-12-07T19:05:00Z", "read": "2026-12-07T19:30:00Z" } ]
      }
    ]
  },
  "apps": { "contract-reminder": { "...": "the app's export document" } },
  "counts": { "contract-reminder": { "contracts": 18, "partners": 9 } }
}
```

- `exportId` is a random UUID (version 4); `source` has the public addresses of the exporting installation, by app
  client id, for `urlRewrites`.
- `keycloak.users`: every person of the realm except service accounts, with groups by path, realm roles and client
  roles by client id, leaving out the realm's default roles (`default-roles-<realm>` and what it contains). Of the
  attributes only `locale`. No credentials, ids or links to other identity providers.
- `portal`: each person's dashboard layout by their email address, the default layout and the organisation's
  [industry app set](#industry-app-sets) (`appSet`, the set's id; missing when none was chosen, as in packages of
  suite 0.6 and earlier, which then leaves the set of the new installation as it is). A set the reading suite does
  not know is left out. In a layout, `hidden` are tiles the person hid and `shown` apps outside the app set that the
  person turned on. Calendar subscription addresses are secrets and are not exported: people create new ones.
- `portal.messages` (missing in packages of suite versions before messages): the administrators' messages with their texts by
  language, time window and the email addresses of the people who dismissed each. A package with messages replaces
  the messages of the new installation; one without leaves them as they are. A message without text or with an
  invalid time window is left out, and a link that is not `http` or `https` is dropped.
- `portal.notifications` (likewise optional): per person, by email address, the notification `settings` (the module
  ids of the apps and the kinds per app that the person turned off) and the read and dismissed `marks` (app module
  id, the app's notification `id` and `time`, when read and, if so, when dismissed). The notifications themselves
  are not exported: the apps make them again from their own data, and the marks then still apply. Data of people
  who are not in the realm after the import is left out.
- On import, a person whose email address is already in the realm is left as they are (their password is not
  touched; missing groups are added). Others are created with the same username (the email address if the username
  is taken), names, `enabled` as exported, a verified email, the `locale`, their groups and roles, and a random
  temporary password that Keycloak makes them change at the first sign-in. Groups that do not exist, and roles that
  do not exist or that the administrator may not grant, are reported and not created. The temporary passwords are
  shown once, on the result page, and never logged.
- A reader of a newer `formatVersion` than it knows refuses the file.

## Calls between apps

Some apps use another app's suite endpoint: Business Calendar shows the other apps' deadlines and Meeting Minutes
adds them as agenda topics of a meeting (the agenda endpoint), Quotation Calculator takes products from Price List
Builder and checks their prices again later (the catalog endpoint) and makes contract drafts of accepted quotations
in Contract Reminder (the contract draft endpoint), projects in Project Management and invoice drafts in Invoicing, the apps
that need a customer find it in Customer Management, Quotation Calculator and Contract Reminder (the directory endpoint), Meeting
Minutes, Contract Reminder, Document Expiry Tracker, Business Calendar, Handover Log and Project Management send action items,
contract deadlines, document renewals, activities, open follow-ups and project tasks as tasks to Business Checklists and Employee
Onboarding and follow their status (the task endpoints), Meeting Minutes and Employee Onboarding book rooms and desks from Office Booking (the booking
endpoints), Handover Log reports equipment problems of a handover to Equipment Checkout (the equipment endpoints),
Contract Reminder and Employee Onboarding add the documents that expire, such as a contract's insurance certificate
or a newcomer's work permit, to Document Expiry Tracker and show how they are doing (the document endpoints), and
Cashflow Planner shows the money that Quotation Calculator, Contract Reminder and Invoicing expect to come in or go out in its
forecast (the cashflow endpoint). Customer Management, Project Management and Invoicing also ask the other apps for a customer's records,
the people, hours and invoices of a project, and the approved hours (see [customers, projects and
invoices](#customers-projects-and-invoices)). The phone app Stock Counter counts Equipment Checkout's items by their QR labels
and sends the result back as an inventory record (see [inventory counts from Stock
Counter](#inventory-counts-from-stock-counter)); as a phone app it calls with the person's token from the phone, not
from a server.

- The calling app calls **from its server**, with the signed-in person's **own** access token. Keycloak's built-in
  `roles` client scope puts every client the person has a role in into the token's `aud`, so the other app accepts
  the token and applies the person's own role and permissions there. There are no service accounts or shared
  secrets between apps.
- The client of a calling app also has an audience mapper for every app it calls (`<client id> audience`). Without it an
  app where the person has no role would refuse the token with 401, and the page would ask the person to sign in again
  for nothing. With it the app answers 403, and the calling app leaves it out. A new call between apps needs its mapper
  in the realm and in `keycloak/upgrade.sh`.
- The calling app keeps the person's access token, refresh token and expiry on its server (in the server-side
  session, encrypted, or in memory), never in the browser and never in logs, and discards them at sign-out. It
  refreshes a token that expires within 30 seconds with `grant_type=refresh_token`, one refresh per session at a
  time. Without a token (a session from before the feature, or password sign-in) or when the refresh fails, the
  page asks the person to sign in again.
- Timeout 5 seconds per call; calls to several apps run in parallel, and one app failing never hides the others.
  200 is used; 401 means sign in again; 403 means no role in that app; 404 or 405 means that app version does not
  offer the endpoint; anything else is "not reachable right now".
- The other apps' **internal** addresses come from a setting of the calling app (`SUITE_AGENDA_URLS`,
  `SUITE_CATALOG_URL`, `SUITE_CONTRACT_URL`, `SUITE_DIRECTORY_URL`, `SUITE_TASK_URLS`, `SUITE_BOOKING_URL`,
  `SUITE_EQUIPMENT_URL`, `SUITE_DOCUMENTS_URL`, `SUITE_CASHFLOW_URLS`, `SUITE_CUSTOMER_RECORDS_URLS`, `SUITE_PEOPLE_URL`,
  `SUITE_PROJECTS_URL`, `SUITE_HOURS_URL`, `SUITE_BILLABLE_TIME_URL`, `SUITE_PROJECT_INVOICES_URL`, `SUITE_PROJECT_DRAFT_URL`,
  `SUITE_INVOICE_DRAFT_URL`, `SUITE_TIME_PROJECT_URL`, `SUITE_INVOICED_TIME_URL`, `SUITE_RECORDED_PAYMENTS_URL`,
  `SUITE_ABSENCES_URL`, `SUITE_NEWCOMERS_URL`); `compose.yaml` sets them. Without the setting, or without single sign-on, the feature is hidden and the app works alone.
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

Looking up items by id, for example to tell whether a price has changed since a quotation row was added:

```
GET /api/suite/catalog?ids=list-7:row-42,list-7:row-43
```

- `ids` optional: a comma-separated list of at most 50 item ids, each `^[A-Za-z0-9_.:-]{1,80}$`; an invalid list
  gives 400. With `ids`, `limit` defaults to 50 and the answer has only the asked items that are still in the
  catalog, in the usual order. An item whose row or price list was removed, or that is no longer a priced row, is
  left out.
- An older app version ignores `ids`. The caller tells this from the answer: an item that was not asked for means
  the lookup is not supported, and the caller then shows no hints rather than wrong ones.
- Quotation Calculator remembers on each row taken from a price list the item's `id`, `price` and `vatIncluded`.
  On a draft quotation it looks the rows up again and tells, row by row, when the price list price has changed
  (with **Use the new price**) or the item is gone. It never changes a row by itself, and sent, accepted or
  rejected quotations are not checked.

## Directory endpoint

Customer Management (the common customer register), Quotation Calculator (its customers) and Contract Reminder (its partners)
give the organizations they know for other apps to fill in their own forms, so the same customer is not typed twice. What
Customer Management gives in addition is in [additions to the directory endpoint](#additions-to-the-directory-endpoint).

```
GET /api/suite/directory?q=northwind&limit=20
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, errors and headers as for the [summary endpoint](#summary-endpoint); any role. Errors follow the
  JSP-IT interoperability standard: `{"error": …, "message": …}` with `message` in the language of
  `Accept-Language`.
- `q` optional, at most 100 characters, matched without regard to case on the name, business ID, contact person and
  email address. `limit` optional, 1 to 50, default 20. An invalid value gives 400 `validation`.
- Sorted by name. Read only: nothing in the app changes.

```json
{
  "contract": 1,
  "app": "contract-reminder",
  "name": "Sopimusmuistuttaja",
  "items": [
    {
      "id": "partner:3",
      "name": "Northwind Facilities Oy",
      "businessId": "1234567-8",
      "contactPerson": "Aino Example",
      "email": "aino@example.com",
      "phone": "+358 40 123 4567",
      "address": "Example Street 1\n00100 Helsinki",
      "url": "https://contracts.example.com/partners/3"
    }
  ]
}
```

- `name` is the app's own name in the language of `Accept-Language`, for the calling app to show ("Found in …").
- `id` stable, `^[A-Za-z0-9_.:-]{1,80}$` (`customer:<id>` in Customer Management and Quotation Calculator,
  `partner:<id>` in Contract Reminder; the same id in two apps is not the same customer). `name` 1 to 200 characters; `businessId` at most 50, `contactPerson` at most 150, `email` at most 255,
  `phone` at most 50 and `address` at most 500 (it may have line breaks); a missing detail is an empty string.
  `url` opens the record in the app. Notes, websites and other details stay in the app.
- The calling app searches from its server with the person's own token (see [Calls between apps](#calls-between-apps)),
  checks the answer, leaves out entries that do not fit and details its own form would not accept, and fills in its
  form for the person to check and save. The saved record keeps where it came from (the app id, the name there and
  `url`) and shows it with a link; the suite export and import keep that link and rewrite it with `urlRewrites`.
  The details are copied once; later changes in either app stay in that app.

## Task endpoints

Business Checklists and Employee Onboarding take tasks from other apps: action items from Meeting Minutes, contract
deadlines from Contract Reminder, document renewals from Document Expiry Tracker, occurrences of activities from
Business Calendar, open follow-ups from Handover Log and tasks of projects from Project Management.

```
GET  /api/suite/tasks/targets
POST /api/suite/tasks
GET  /api/suite/tasks?ids=checklist-981,checklist-982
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
  created earlier with 200 instead of creating another one. The callers' keys:
  - Meeting Minutes: `meeting-minutes:action:<action id>:<app>`.
  - Contract Reminder: `contract-reminder:deadline:<contract id>:<type>:<YYYY-MM-DD>:<app>`, where `type` is
    `notice`, `decision`, `expiry` or `review`.
  - Document Expiry Tracker: `document-expiry-tracker:renewal:<document id>-<expiry date as YYYYMMDD>:<app>`, so
    that the renewal of the next expiry date becomes a new task.
  - Business Calendar: one task per occurrence of an activity, `business-calendar:activity:<activity id>:<date>:<app>`.
  - Handover Log: `handover-log:followup:<follow-up id>:<app>`.
  - A caller whose key would be longer than 80 characters shortens it with a SHA-256 hash: Contract Reminder sends
    `contract-reminder:deadline:` and the first 40 hex digits of the hash of the whole key; Business Calendar replaces
    the activity id with `x` and the first 15 hex digits of its hash (its web client's activity ids are UUIDs).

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

### Task status

`GET /api/suite/tasks?ids=<id>,<id>` tells the caller how the tasks it created are doing (a pull model), so that
the calling app can show it and finish its own item when the task is done:

- Any role. `ids` are 1 to 50 task ids as `POST` gave them (`^[A-Za-z0-9_.:-]{1,80}$`), separated by commas;
  repeated ids count once (the limit counts distinct ids). A missing, empty or invalid list, more than 50 distinct
  ids, or the `ids` parameter given more than once, gives 400.
- A 404 without the error `not_found`, or a 405, means that the installed version of the app does not offer the
  endpoint: the caller shows no status.
- The answer has the tasks that still exist and that the person may open in the app's own pages, in the order of
  `ids`. A task that was deleted, or that the person may not see, is left out: the caller keeps what it knew.

```json
{
  "contract": 1,
  "app": "business-checklists",
  "tasks": [
    {
      "id": "checklist-981",
      "title": "Order the year-end inventory list",
      "url": "https://checklists.example.com/checklists/981",
      "assignee": "maija.virtanen@example.com",
      "status": "done",
      "doneAt": "2026-12-14T13:20:00Z"
    }
  ]
}
```

- `status`: `open` (not done yet), `done` or `cancelled` (it will not be done). `doneAt`: when it was done, RFC 3339
  in UTC, possibly with fractions of a second; `null` unless `status` is `done`. `title`, `url` and `assignee` as in
  the `POST` answer. An app may add fields; callers ignore the ones they do not know.
- Business Checklists: the checklist made from the task is `done` when completed and `cancelled` when cancelled.
  Employee Onboarding: the task is `done` when it is finished (done, and confirmed by the employee when it asks for
  that), and `cancelled` when its onboarding is archived before the task was finished.
- Meeting Minutes asks when an editor opens a meeting's action items or the action item list, at most once a minute
  for each task, and only for the action items on the page whose tasks are not yet `done` or `cancelled`. The
  action item shows the status with a link to the task. When a task becomes `done`, the action item becomes done
  too, once: a person who opens it again in Meeting Minutes keeps it open.
- The other callers ask the same way: when someone who may change the item opens its page, at most once a minute
  for each task, only for tasks that are not yet `done` or `cancelled`. The item shows "Sent as a task to <app>:
  <title>" with the status and a link to the task. A `cancelled` task only shows its status. What `done` does:
  - Contract Reminder: the task of a review date finishes the review: the review date is removed from the contract,
    once, if it is still the date that was sent. A notice deadline, a renewal decision or a contract end has no single
    "done" (notice may or may not be given, a renewal may or may not be agreed), so their tasks only show the status.
    Renewal dates are not sent; they follow from the notice deadline.
  - Document Expiry Tracker: a `done` task does not renew the document, because the new expiry date is still
    recorded in the tracker; the document's page asks the person to do that.
  - Business Calendar (asks also when the person comes back to the calendar's tab): the occurrence is marked done
    once, with `doneAt` (or the current time if `doneAt` is later); a person who opens it again keeps it open.
  - Handover Log (asks on a handover's page and on the follow-up list): the follow-up becomes done once, in the name
    of the other app; a person who opens it again keeps it open.
  - Project Management: the task of the project becomes done once; a person who opens it again keeps it open.

## Booking endpoints

Office Booking lets other apps see which rooms, desks and shared resources are free and book one for the signed-in
person, such as a meeting room for a meeting in Meeting Minutes or a desk for a newcomer's first days in Employee
Onboarding.

```
GET    /api/suite/bookings/availability?start=2026-12-15T10:00:00+02:00&end=2026-12-15T11:00:00+02:00&type=room&attendees=6
GET    /api/suite/bookings/availability?date=2027-01-04&type=desk
POST   /api/suite/bookings
GET    /api/suite/bookings/{id}
PUT    /api/suite/bookings/{id}
DELETE /api/suite/bookings/{id}
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, the person, roles and headers as for the [summary endpoint](#summary-endpoint). Every role that
  may book in the app's own pages may use them. A booking is always the person's own: it is made for the person
  behind the token, with that person's rights, and nobody books for someone else through these endpoints. A
  person may read, change and cancel their own bookings; an administrator of Office Booking also others', as on
  its pages. As the requests carry only a bearer token, the app's CSRF check does not apply.
- Office Booking's own rules apply exactly as on its pages: the 15-minute steps, the opening hours, unavailable
  periods, the resource's capacity and longest booking, how far ahead bookings can be made, no times in the past
  and no overlaps.
- Errors are a JSON object with `error` (a stable code) and `message` (translated, from `Accept-Language`), as in
  the JSP-IT interoperability standard: 400 `validation`, 401 and 403 as for the summary endpoint, 403
  `forbidden` for another person's booking that the person may see but not change, 404 `not_found` (an unknown
  resource, or a booking the person may not see), 409 `not_bookable` with a `reason` (below), 412
  `version_mismatch`, 422 `idempotency_key_reused`.

**Time.** Either `start` and `end`, RFC 3339 times with an offset that fall on one day in Office Booking's time
zone and on its 15-minute steps; or `date` (`YYYY-MM-DD`), which means the opening hours of that day, for a whole
working day. One of the two, not both.

**Availability.** `type` (optional) is `room`, `desk` or `shared`; `attendees` (optional) 1 to 1000 people. The
answer lists the resources in use, at most 200, sorted by type and name, each with whether it can be booked for
the time and, if not, why:

```json
{
  "contract": 1,
  "app": "office-booking",
  "start": "2026-12-15T10:00:00+02:00",
  "end": "2026-12-15T11:00:00+02:00",
  "resources": [
    {
      "id": "3",
      "name": "Meeting room Aalto",
      "type": "room",
      "location": "2nd floor",
      "capacity": 8,
      "available": true,
      "reason": null,
      "message": null
    },
    {
      "id": "4",
      "name": "Meeting room Koivu",
      "type": "room",
      "location": "2nd floor",
      "capacity": 10,
      "available": false,
      "reason": "booked",
      "message": "Already booked at 10:00–11:30."
    }
  ]
}
```

- `start` and `end` are the time asked for in Office Booking's time zone; with `date`, the opening hours of that
  day, or `null` when the office is closed then.
- `reason`, when `available` is `false`: `booked`, `unavailable` (an unavailable period, such as a holiday),
  `closed`, `outside_opening_hours`, `in_past`, `too_far_ahead`, `too_long`, `over_capacity`, `not_on_grid` or
  `nonexistent_time` (a time skipped by a daylight saving change). `message` says the same in words. The same
  reasons come with 409 `not_bookable`, which also has `ended` and `cancelled` for a booking that can no longer be
  changed.

**Booking.** `POST /api/suite/bookings` (`Content-Type: application/json`):

```json
{
  "resource": "3",
  "start": "2026-12-15T10:00:00+02:00",
  "end": "2026-12-15T11:00:00+02:00",
  "title": "Weekly meeting",
  "notes": "Booked for the meeting in Meeting Minutes.",
  "attendees": 6,
  "private": false,
  "source": { "app": "meeting-minutes", "title": "Weekly meeting 15.12.2026", "url": "https://meetings.example.com/meetings/12" }
}
```

- `resource`, the time and `title` (1 to 150 characters) are required; `notes` at most 1000 characters; `attendees`
  `null` or 1 to 1000; `private` (default `false`) hides the title and notes from other employees; `source` as in
  the [task endpoints](#task-endpoints). Unknown fields are ignored.
- `Idempotency-Key` (optional, `^[A-Za-z0-9_.:-]{1,80}$`): the same key from the same person returns the booking
  made earlier, as it is now, with 200 and `Idempotent-Replayed: true` instead of booking again; the same key with
  another body gives 422 `idempotency_key_reused`. Meeting Minutes sends
  `meeting-minutes:meeting:<meeting id>:booking:<n>` and Employee Onboarding
  `employee-onboarding:plan:<plan id>:<date>:<n>`, where `n` grows when the earlier booking was cancelled and a new
  one is made.
- The booking shows its source in Office Booking ("From Meeting Minutes: Weekly meeting 15.12.2026", with the
  link) and is like any other booking of the person: in My bookings, the calendars, emails, feed and agenda.

Response 201 (200 for a repeated key), and the answer of `GET`, `PUT` and `DELETE`:

```json
{
  "contract": 1,
  "app": "office-booking",
  "booking": {
    "id": "12",
    "version": 1,
    "status": "active",
    "title": "Weekly meeting",
    "start": "2026-12-15T10:00:00+02:00",
    "end": "2026-12-15T11:00:00+02:00",
    "resource": { "id": "3", "name": "Meeting room Aalto", "type": "room", "location": "2nd floor" },
    "url": "https://booking.example.com/bookings/12"
  }
}
```

- `status` is `active` or `cancelled`. `version` grows with every change and is also sent as `ETag: "<version>"`.
  `url` opens the booking in Office Booking.
- `PUT /api/suite/bookings/{id}` changes the booking: the body is that of `POST` (a missing `source` keeps the
  stored one). `If-Match: "<version>"` (optional) makes a stale change fail with 412 `version_mismatch`. A booking
  that has started keeps its start and resource; one that has ended or was cancelled gives 409 `not_bookable`.
- `DELETE /api/suite/bookings/{id}` cancels the booking and answers 200 with it; cancelling a cancelled booking
  answers the same. `If-Match` as for `PUT`. Cancelling sends the person the usual cancellation email if they have
  asked for them.
- Meeting Minutes keeps the booking of a meeting in step: a new date, time or title changes it, and cancelling or
  deleting the meeting, or removing its time, cancels it. Employee Onboarding books a desk or room for each of a
  newcomer's first working days (with `date`, the day's opening hours) and cancels them from the plan. When Office
  Booking is not reachable or refuses a change, the calling app keeps its own change, shows that the booking was not
  updated and offers to try again.

## Contract draft endpoint

Contract Reminder makes contract drafts of other apps' records, such as accepted quotations of Quotation
Calculator.

```
POST /api/suite/contract-drafts
Authorization: Bearer <access token>
Accept-Language: fi
Content-Type: application/json
Idempotency-Key: quotation-calculator:quote:42:contract
```

- Authentication and headers as for the [summary endpoint](#summary-endpoint). The roles that may add contracts in
  Contract Reminder's own pages (`admin`, `editor`) may post; others get 403.
- Errors follow the JSP-IT interoperability standard 1.0.0: `{"error": "...", "message": "..."}` with `message` in
  the language of `Accept-Language`, and `issues` (`[{"path": "...", "message": "..."}]`) for `validation`. Codes:
  401 `unauthorized` or `invalid_token`, 403 `forbidden`, 503 `unavailable` (the provider cannot be reached), 400
  `invalid_json` (not a JSON object, or not `application/json`), 400 `validation`, 422 `idempotency_key_reused`.
  Without single sign-on the endpoint answers 404.

```json
{
  "title": "Club room renovation",
  "reference": "Q-2026-0042",
  "partner": {
    "name": "Asunto Oy Koivurinne",
    "businessId": "1234567-8",
    "contactPerson": "Anna Laine",
    "email": "anna.laine@example.com",
    "phone": "040 123 4567",
    "address": "Koivukuja 3\n00100 Helsinki"
  },
  "startDate": "2027-01-04",
  "endDate": "2027-03-31",
  "value": { "amount": "7460.00", "currency": "EUR", "period": "one_time" },
  "notes": null,
  "source": { "app": "quotation-calculator", "title": "Q-2026-0042 Club room renovation", "url": "https://quotes.example.com/quotes/42" }
}
```

- `title` (1 to 200 characters, one line) and `startDate` (`YYYY-MM-DD`, 1900 to 2199) are required.
  `reference` at most 100 characters; `endDate` `YYYY-MM-DD` or `null` (not before `startDate`; without it the
  contract is valid until further notice); `notes` at most 10 000 characters.
- `partner` is optional; with it, `name` (at most 200) is required and `businessId` (50), `contactPerson` (150),
  `email` (255), `phone` (50) and `address` (500) are optional. An email address or phone number that Contract
  Reminder's own form would refuse is left out rather than refused.
- `value` is optional: `amount` a decimal string with a dot and at most two decimals (`^\d{1,12}(\.\d{1,2})?$`),
  `currency` ISO 4217, `period` `one_time` (the default), `monthly` or `annual`.
- `source` is optional: `app` (`^[a-z0-9-]{1,40}$`), `title` (at most 200) and an `http` or `https` `url` (at most
  500). Unknown fields are ignored.
- Two optional references tell the exact records: `source.id` (such as `quote:42`), from which the contract's payments get their `origin`, and
  `partner.app` with `partner.id` (such as `customer-management` and `customer:12`), the customer in the directory. A customer that was typed in the
  caller is told as the caller's own record, such as `quotation-calculator` and `customer:3`. The caller sends them when it
  knows them, and an older Contract Reminder ignores them.
- The partner: an existing partner with the same business ID (compared without spaces and case) is used; otherwise
  one with the same name (without regard to case and extra spaces), no other business ID and no reference to another customer of the same app; otherwise a new one is
  added. An existing partner is never changed, and example data is never used.
- The draft has the status `draft`: no deadlines, no reminders, and it is not counted as an active contract in the
  summary. Its owner is the caller. Its page shows the source ("From Quotation Calculator: Q-2026-0042 Club room
  renovation", with the link) and asks to check the terms and activate it; the dashboard tells how many drafts are
  waiting.
- `Idempotency-Key` (optional, `^[A-Za-z0-9_.:-]{1,80}$`), per person, with a fingerprint of the request: the same
  key with the same body returns the draft made earlier with 200 and `Idempotent-Replayed: true`; the same key with
  another body gives 422 `idempotency_key_reused` and makes nothing. A refused request does not use up the key.
  Quotation Calculator sends `quotation-calculator:quote:<quotation id>:contract`.

Response 201 (200 for a repeated key):

```json
{
  "contract": 1,
  "app": "contract-reminder",
  "draft": {
    "id": "contract:12",
    "title": "Club room renovation",
    "status": "draft",
    "url": "https://contracts.example.com/contracts/12",
    "partner": { "id": "partner:3", "name": "Asunto Oy Koivurinne" }
  }
}
```

- `id` `^[A-Za-z0-9_.:-]{1,80}$`; `url` opens the contract (from the app's public address); `partner` is `null` without one.
  `status` is the contract's current status (a replay after activation says `active`). An app may add fields;
  callers ignore the ones they do not know.
- The caller stores `id` and `url` with its record and links to the contract. Quotation Calculator offers the
  action on a saved, accepted quotation, and its suite export keeps the link (`contractLink`), which `urlRewrites`
  move on import. Contract Reminder's export keeps `sourceApp`, `sourceTitle`, `sourceUrl` and the idempotency key,
  and rewrites `sourceUrl` on import.

## Equipment endpoints

Equipment Checkout lets other apps find its items and report a problem with one, such as a broken or missing item
noted in a handover of Handover Log.

```
GET  /api/suite/equipment?q=pallet&limit=20
POST /api/suite/equipment/{id}/problems
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, the person, roles and headers as for the [summary endpoint](#summary-endpoint). As the requests
  carry only a bearer token, the app's CSRF check does not apply. Without single sign-on the endpoints answer 404.
- Errors follow the JSP-IT interoperability standard 1.0.0: a JSON object with `error` (a stable code) and
  `message` (translated, from `Accept-Language`), and `issues` (`[{"path": "...", "message": "..."}]`) for
  `validation`. Codes: 401 `unauthorized` or `invalid_token`, 403 `forbidden`, 404 `not_found`, 400 `invalid_json`
  and `validation`, 422 `idempotency_key_reused`, 503 `unavailable` (the sign-in provider cannot be reached).

`GET /api/suite/equipment` finds items (any role):

- `q` optional, at most 100 characters, matched without regard to case on the asset tag, name, serial number,
  location and description; an item whose asset tag equals `q` comes first. `limit` optional, 1 to 50, default 20.
  An invalid value gives 400 `validation`.
- Retired items are left out; the others are sorted by asset tag.

```json
{
  "contract": 1,
  "app": "equipment-checkout",
  "items": [
    {
      "id": "5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814",
      "assetTag": "TL-012",
      "name": "Pallet jack",
      "category": "Tools",
      "location": "Storage room",
      "status": "active",
      "availability": "available",
      "url": "https://equipment.example.com/equipment/5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814"
    }
  ]
}
```

- `id` is the item's UUID. `category` is `null` without one; `location` may be empty. `status` is `active` or
  `maintenance`; `availability` is `available`, `on_loan` or `maintenance`. `url` opens the item.

`POST /api/suite/equipment/{id}/problems` (`Content-Type: application/json`) reports a problem with the item:

```json
{
  "kind": "broken",
  "note": "The lifting handle is loose. Do not use.",
  "maintenance": true,
  "source": { "app": "handover-log", "title": "Evening shift 12.12.2026", "url": "https://handovers.example.com/handovers/42" }
}
```

- The roles that may lend in Equipment Checkout (`user`, `admin`) may post; others get 403. An unknown or retired
  item gives 404 `not_found`, and so does an Equipment Checkout older than 0.3.0, which has no such endpoint; the
  caller cannot tell the two apart, so it keeps the problem and its message names both.
- `kind` is required: `broken` or `missing`. `note` at most 1000 characters (line breaks allowed), may be empty.
  `maintenance` (default `false`) takes an item that is in use out of use: its status becomes `maintenance` and it
  cannot be lent. Only an administrator puts it back in use, on Equipment Checkout's own pages. `source` is
  optional, as in the [task endpoints](#task-endpoints): `app` (`^[a-z0-9-]{1,40}$`), `title` (1 to 200) and an
  `http` or `https` `url` (at most 500). Unknown fields are ignored; invalid input gives 400 `validation`.
- The item's page shows the report: its kind, note, who reported it and when, and its source ("From Handover Log:
  Evening shift 12.12.2026", with the link). An administrator marks it resolved there. The report is in the item's
  audit trail, and a change of status sends the usual `equipment.updated` webhook event.
- `Idempotency-Key` (optional, `^[A-Za-z0-9_.:-]{1,80}$`), per person, with a fingerprint of the request: the same
  key with the same body returns the report made earlier with `Idempotent-Replayed: true`; the same key with
  another body gives 422 `idempotency_key_reused`. The item also remembers the key: the same key on the same item
  never makes a second report, even after the stored answer has expired. Handover Log sends
  `handover-log:equipment-problem:<problem uid>`.

Response 201 (a repeat answers like the first request, or 200 when only the item remembered the key):

```json
{
  "contract": 1,
  "app": "equipment-checkout",
  "problem": {
    "id": "0f7d2a9e-6b1c-4e58-8a3d-2c9e5b71d460",
    "kind": "broken",
    "reportedAt": "2026-12-12T19:40:00Z",
    "url": "https://equipment.example.com/equipment/5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814#problem-0f7d2a9e-6b1c-4e58-8a3d-2c9e5b71d460",
    "item": {
      "id": "5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814",
      "assetTag": "TL-012",
      "name": "Pallet jack",
      "status": "maintenance",
      "availability": "maintenance",
      "url": "https://equipment.example.com/equipment/5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814"
    }
  }
}
```

- `id` is the report's UUID; `url` opens it on the item's page. `item.status` and `item.availability` are the
  item's state after the report. An app may add fields; callers ignore the ones they do not know.
- Handover Log offers the report on a handover's page, for a person who can open the handover: find the item,
  choose broken or missing, write a note and tick "Take out of use". It stores the problem first, then reports it,
  and keeps the report's address and the item's address with the handover, which links to both. When Equipment
  Checkout is not reachable or refuses, the problem stays in the handover with the reason and a "Try again" button,
  which sends the same `Idempotency-Key`. The suite export of both apps keeps the links (Handover Log's
  `equipmentProblems`, Equipment Checkout's `problems` with `sourceUrl`), and `urlRewrites` move the addresses.

## Document endpoints

Document Expiry Tracker takes documents that expire from other apps, so that their expiry dates are tracked and
reminded like any other document, and tells the other apps how the documents are doing: Contract Reminder adds the
insurance certificate or licence that a contract requires, Employee Onboarding a newcomer's hygiene passport,
occupational safety card, work permit or driving licence.

```
GET  /api/suite/documents/targets
POST /api/suite/documents
GET  /api/suite/documents?ids=12,13
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, the person, roles and headers as for the [summary endpoint](#summary-endpoint). As the requests
  carry only a bearer token, the app's CSRF check does not apply. Without single sign-on the endpoints answer 404;
  Document Expiry Tracker needs no setting of its own for them.
- Errors follow the JSP-IT interoperability standard 1.0.0: `{"error": "...", "message": "..."}` with `message` in
  the language of `Accept-Language`, and `issues` (`[{"path": "...", "message": "..."}]`) for `validation`. Codes:
  401 `unauthorized` or `invalid_token`, 403 `forbidden`, 400 `invalid_json` (not a JSON object, or not
  `application/json`) and `validation`, 404 `not_found`, 422 `idempotency_key_reused`, 503 `unavailable` (the sign-in
  provider cannot be reached).

`GET /api/suite/documents/targets` tells where the person can add a document (any role):

```json
{
  "contract": 1,
  "app": "document-expiry-tracker",
  "name": "Document Expiry Tracker",
  "targets": [
    { "id": "category:3", "title": "Insurance", "detail": "Reminders 90 and 30 days before expiry" },
    { "id": "none", "title": "No category", "detail": "Reminders 30 days before expiry" }
  ]
}
```

- The categories sorted by name (`category:<id>`, with the category's description or its reminders as `detail`) and
  last `none`, *No category*. `id` `^[A-Za-z0-9_.:-]{1,80}$`. Editors and administrators get the list; a viewer, who
  may not add documents, gets an empty one, and the caller tells the person so.

`POST /api/suite/documents` (`Content-Type: application/json`) adds a document:

```json
{
  "target": "category:3",
  "title": "Liability insurance certificate",
  "identifier": "POL-772001",
  "owner": "Example Properties Ltd",
  "issuer": null,
  "issueDate": null,
  "expiryDate": "2027-03-31",
  "responsible": "olli.owner@example.com",
  "notes": null,
  "source": { "app": "contract-reminder", "title": "Office lease", "url": "https://contracts.example.com/contracts/12" }
}
```

- Editors and administrators may post; others get 403 `forbidden`. An unknown target gives 404 `not_found`.
- `target` and `title` (1 to 200 characters, one line) are required. `identifier`, `owner` and `issuer` at most 200
  characters each; `issueDate` and `expiryDate` `YYYY-MM-DD` (1900 to 2199) or `null` (without `expiryDate` the
  document does not expire); `notes` at most 4000 characters. The values are checked as the document form checks them
  (400 `validation` with `issues`). Unknown fields are ignored.
- `responsible` (optional) is an email address: the active user with that address is the responsible person who gets
  the reminders, or else the caller. The answer tells who it is.
- `source` is optional, as in the [task endpoints](#task-endpoints): `app` (`^[a-z0-9-]{1,40}$`), `title` (1 to 200)
  and an `http` or `https` `url` (at most 500). The document's page shows it ("From Contract Reminder: Office lease",
  with the link).
- A document made this way is like any other: it gets the category's reminders and is not confidential; an
  administrator or its responsible editor can make it so in Document Expiry Tracker. Confidentiality is not part of
  the request.
- `Idempotency-Key` (optional, `^[A-Za-z0-9_.:-]{1,80}$`), per person, with a fingerprint of the request: the same
  key with the same body returns the document made earlier, as it is now, with 200 and `Idempotent-Replayed: true`;
  the same key with another body gives 422 `idempotency_key_reused` and makes nothing. A refused request does not use
  up the key. The key is kept with the document: once the document is deleted, the key makes a new one. Callers send
  a random key made when the form is shown and kept when it is sent again: Contract Reminder
  `contract-reminder:document:<contract id>:<form key>`, Employee Onboarding `employee-onboarding:plan:<plan
  id>:document:<form key>` (`<form key>` is 20 lowercase letters and digits). A key that would be longer than 80
  characters (a long client id) becomes the first 20 characters of the app id, `:document:` and 40 hexadecimal
  characters of the SHA-256 of the full key.

Response 201 (200 for a repeated key):

```json
{
  "contract": 1,
  "app": "document-expiry-tracker",
  "document": {
    "id": "57",
    "title": "Liability insurance certificate",
    "category": "Insurance",
    "identifier": "POL-772001",
    "owner": "Example Properties Ltd",
    "expiryDate": "2027-03-31",
    "status": "valid",
    "renewedOn": null,
    "responsible": "olli.owner@example.com",
    "url": "https://documents.example.com/documents/57"
  }
}
```

`GET /api/suite/documents?ids=57,58` tells how documents are doing (any role):

- `ids`: 1 to 50 positive whole numbers, comma-separated (a repeated id counts once); anything else gives 400
  `validation`.
- The answer has the documents that still exist and that the person may see, in the order of `ids`: a confidential
  document only to administrators and its responsible person. A document that is missing from the answer was deleted
  or is not visible to the person; callers keep what they knew.

```json
{
  "contract": 1,
  "app": "document-expiry-tracker",
  "documents": [
    {
      "id": "57",
      "title": "Liability insurance certificate",
      "category": "Insurance",
      "identifier": "POL-772001",
      "owner": "Example Properties Ltd",
      "expiryDate": "2028-03-31",
      "status": "valid",
      "renewedOn": "2027-03-10",
      "responsible": "olli.owner@example.com",
      "url": "https://documents.example.com/documents/57"
    }
  ]
}
```

- `id` is a string (`^[A-Za-z0-9_.:-]{1,80}$`). `category` is `null` without one; `expiryDate` is `null` for a
  document that does not expire. `status` is `valid`, `expiring` (within its warning period), `expired`, `no_expiry`
  or `archived`. A renewal shows as a later `expiryDate`, a `valid` status and `renewedOn`, the date of the latest
  renewal (or `null`). `responsible` is an email address or `null`; `url` opens the document. An app may add fields;
  callers ignore the ones they do not know.

What the callers do:

- **Contract Reminder** (`SUITE_DOCUMENTS_URL`) offers **Add a document to Document Expiry Tracker** on a contract
  that is not archived, to the people who may change it (`admin`, `editor`). The form asks the targets, the
  document's name, number, holder (the partner by default) and expiry date; the contract's owner is sent as the
  responsible person when they are an active user, and a confidential contract warns that the document will not be
  confidential there. The contract's page lists the documents with their link, expiry date and status.
- **Employee Onboarding** (`SUITE_DOCUMENTS_URL`) offers it on a plan that is not archived, to its supervisor and
  administrators, with the hygiene passport, occupational safety card, work permit and driving licence offered as
  names. The newcomer is the holder (`owner`) and, when they have an account, the responsible person; the form asks
  to mark a personal document such as a work permit confidential in Document Expiry Tracker. The newcomer sees the
  documents of their own plan.
- Both store the document's `id`, `title`, `url`, `status`, `expiryDate` and `renewedOn` with their record and link
  to the document in a new tab. They ask the status only for the people who may change the record, when its page is
  opened, at most once a minute for each document, 50 ids a request; as the status changes with time, they keep
  asking as long as the document is on the record. A document whose `expiryDate` has passed shows as expired at once,
  before the next answer. **Remove** takes a document off the record and leaves it in Document Expiry Tracker.
- When Document Expiry Tracker is not reachable or refuses the document, the form keeps what was typed and tells why
  (sign in again, no access, the category is gone, the version does not take documents, the problems it found), and
  sending it again uses the same key. 404 without `not_found` (an older version) means the endpoints are not offered.
- The suite export of both apps keeps the links and keys (Contract Reminder's `trackedDocuments`, Employee
  Onboarding's `planDocuments`), and `urlRewrites` move the documents' `url`. Document Expiry Tracker's export keeps
  each document's `sourceApp`, `sourceTitle`, `sourceUrl`, `suiteKey` and `suiteFingerprint`, and `urlRewrites` move
  `sourceUrl`. The example data of each app has a document from another app or in another app, without a link; its
  status is never asked.

## Cashflow endpoint

Any app may give the money it expects to come in or go out, so that Cashflow Planner (server mode) can show it in its
forecast: Quotation Calculator gives its sent and accepted quotations, Contract Reminder the payments of its
contracts and Invoicing its open invoices, with what they [replace](#the-same-money-once-additions-to-the-cashflow-endpoint).
Cashflow Planner is the caller.

```
GET /api/suite/cashflow?from=2027-01-01&to=2027-12-31
Authorization: Bearer <access token>
Accept-Language: fi
```

- Authentication, errors and headers as for the [summary endpoint](#summary-endpoint) (`Cache-Control: no-store`, 401
  `invalid_token`, 403 without a role, 404 without single sign-on). Errors follow the JSP-IT interoperability
  standard: `{"error": …, "message": …}`. Only people who may see the amounts in the app's own pages get items;
  others get 200 with an empty `items`.
- `from` and `to` are days (`YYYY-MM-DD`), both included; `to` is at most 731 days after `from` (`to − from ≤ 731`:
  2027-01-01 to 2029-01-01 is accepted, to 2029-01-02 is not). Missing, invalid, `to` before `from` or longer gives
  400 `invalid_range`.

```json
{
  "contract": 1,
  "app": "contract-reminder",
  "currency": "EUR",
  "items": [
    {
      "id": "contract:17:2027-01-01",
      "source": "contract:17",
      "direction": "out",
      "date": "2027-01-01",
      "amount": "1240.00",
      "vat": "240.00",
      "title": "Office lease",
      "counterparty": "Example Properties Oy",
      "status": "active",
      "probability": null,
      "url": "https://contracts.example.com/contracts/17"
    }
  ]
}
```

- One item per expected payment; the payments of a recurring record are expanded inside the range. `id`
  `^[A-Za-z0-9_.:-]{1,80}$`, stable: the same payment keeps its id (`<kind>:<record id>:<date>` for a recurring one,
  `<kind>:<record id>` for a single one). `source` is the record (`^[A-Za-z0-9_.:-]{1,80}$`), so that the caller can
  group the payments of a record and link it.
- `direction`: `in` (income to the business) or `out` (a cost). `date`: when the money is expected to move (the due
  date, not the invoice date), by the app's documented rule.
- `amount`: the gross amount that moves on the bank account, a decimal string with two decimals, more than zero.
  `vat`: the VAT included in it, in the same format, or `null` when unknown. `currency`: ISO 4217, at the top level;
  every item is in the app's currency, and records in other currencies are left out, not converted.
- `title` 1–160 and `counterparty` 0–160 characters of plain text, in the language of `Accept-Language` where the app
  translates. `status`: `draft`, `sent`, `accepted`, `active`, `ending` (notice given, or the record ends inside the
  range) or an app-specific value such as `ended`; callers show unknown values as text. `probability`: 0–100 when the
  app knows how likely the payment is, else `null`. Quotation Calculator gives 100 for an accepted quotation and
  `null` for a sent one: the person sets the win probability in Cashflow Planner.
- `url`: `http` or `https`, opens the record in the app.
- Optional `name` at the top level: the app's own name in the language of `Accept-Language`, as in the [directory
  endpoint](#directory-endpoint).
- At most 2000 items, sorted by `date`; when there are more, the nearest are kept. An app may add fields; callers
  ignore unknown ones.
- Confidential records: an app that has confidentiality rules applies them; a person who may not see a record gets
  nothing about it.
- An accepted quotation made into a contract draft in Contract Reminder is left out by Quotation Calculator once the
  draft exists, and Contract Reminder gives the draft (status `draft`) and later the contract, with the same ids, so
  the same income is not given twice.

**Quotation Calculator** gives sent quotations that have not expired and accepted ones as `in`, one item each, with
the id and source `quote:<id>`; the date is the day of acceptance (sent: the last day of validity) plus the payment
term read from the quotation's terms, 14 days by default. Drafts, rejected and expired quotations, and quotations
that have a contract draft, are left out.

**Contract Reminder** gives the payments of contracts with a value: `out` for a cost and `in` for income (the
contract's direction), the value plus VAT at the contract's VAT rate (`vat` `null` when the rate is not given). A
one-time value is one item (`contract:<id>`) on the start date; a monthly, quarterly or yearly value is paid on the
start date and then every 1, 3 or 12 months on the same day, or the last day of a shorter month
(`contract:<id>:<date>`). Payments stop at the end date of a fixed-term contract or one renewed by decision, at the
end of the term the notice ends for an automatically renewing contract with notice given (without notice, at the end
of the range), and on the archive day of an archived contract. Contract drafts made from another app, such as
Quotation Calculator's "Create a contract draft", are given with status `draft`; drafts made by hand, contracts
without a value and contracts in another currency than `APP_CURRENCY` are left out.

**Cashflow Planner** (server mode, setting `SUITE_CASHFLOW_URLS` with the apps' internal base addresses) asks every
app from its server with the person's own token (see [Calls between apps](#calls-between-apps)) for the days of its
forecast, at most once in 5 minutes per person and at once when the person refreshes. It checks the answer field by
field and leaves out items that do not fit, and keeps a link only at the app's own address. It shows every item as a
read-only line of the forecast ("From Contract Reminder: Office lease"), linked back. The person can leave a record
(`app` + `source`) out and give a sent quotation without a probability a win probability, which weights it; until
then a sent quotation is not counted. These choices are kept in the plan per `app` + `source`, so they survive new
answers, and go with its backups and the suite export and import; the items are never stored in the plan, and an item
that disappears from the answer disappears from the forecast. When an app cannot be reached, the last items it gave
the person stay with a note and their time. An app in another currency than the plan's is not counted. Cashflow
Planner's own summary, feed, agenda and notifications use only the plan's own items, so the dashboard does not show
these payments twice. No example data is needed: the lines come from the other apps' example data.

## Inventory counts from Stock Counter

Stock Counter (Android, 0.2.0 or later) counts the items of Equipment Checkout (0.5.0 or later) by the QR labels that
Equipment Checkout prints, and sends the result back as an inventory record. Items that were not found and are not on
loan are then marked missing in Equipment Checkout for follow-up. Both apps work fully on their own: Stock Counter's
counting from CSV files never uses the network, and Equipment Checkout's inventory counts can also be recorded with
an API token.

**Sign-in.** Stock Counter is the realm's **public** client `stock-counter`: authorization code flow with PKCE
(`S256`) in the system browser (a Custom Tab, RFC 8252), redirect URI `fi.jspit.stockcounter:/oauth2redirect`, scopes
`openid profile email`, no client secret and no `offline_access`. The client has `fullScopeAllowed: false`, a client
scope mapping to Equipment Checkout's roles `user` and `admin` and an audience mapper for `equipment-checkout`, so
its access tokens carry `aud: equipment-checkout` and `resource_access.equipment-checkout.roles` with the person's
own role. Equipment Checkout accepts them like its own tokens; the person's changes are recorded under their name.
`keycloak/upgrade.sh` adds the client to an existing installation.

In the app, the person enters once the Equipment Checkout address and the suite's sign-in address (the issuer,
`https://auth.example.com/realms/jsp-suite`); the app reads the discovery document and checks the issuer. Only https
addresses are used, redirects are not followed, and the redirect is accepted only with the `state` of a sign-in the
app started within ten minutes. The access and refresh tokens are encrypted with a key in the Android Keystore and
never logged; the access token is refreshed when it expires within 30 seconds. Instead of single sign-on, the app can
use an Equipment Checkout API token with write access. Both Equipment Checkout's and Keycloak's public addresses must
be reachable from the phones that count, as they are for the browser; nothing else is set in the suite.

**Endpoints.** These are Equipment Checkout's own API (`/api/v1`, OpenAPI 1.3.0 at `/api/v1/openapi.json`), not
`/api/suite` endpoints, so that the same calls work with an API token outside the suite. Errors follow the JSP-IT
interoperability standard 1.0.0 (`error`, `message`, and `errors` by field for 422 `validation`).

```
GET  /api/v1/inventory/items?limit=500&location=Storage%20room&cursor=...
POST /api/v1/inventory/counts
GET  /api/v1/inventory/counts/{id}
Authorization: Bearer <access token>
Accept-Language: fi
```

`GET /api/v1/inventory/items` (any role, or a read token) lists the items that are not retired, paged (`limit` 1 to
500, `cursor` from `nextCursor`, `null` on the last page), optionally of one `location` (without regard to case):

```json
{
  "items": [
    {
      "id": "5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814",
      "assetTag": "TL-012",
      "name": "Pallet jack",
      "category": { "id": "1c4e6a20-7b3d-4f1e-a9c8-2d5b7e9f0a13", "name": "Tools" },
      "location": "Storage room",
      "status": "active",
      "availability": "on_loan",
      "onLoan": true,
      "dueDate": "2026-12-20",
      "missing": false,
      "codes": ["https://equipment.example.com/equipment/5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814", "TL-012"]
    }
  ],
  "nextCursor": null,
  "nextAfter": null
}
```

- `codes` are what a scan can read: the address in the item's QR label and its asset tag. A scanned code matches an
  item when it equals one of them (the asset tag without regard to case) or is an address that ends in
  `/equipment/{id}`, so labels printed under another address of the register still match. `onLoan` says which items
  are expected to be away; `missing` which are marked missing already.

`POST /api/v1/inventory/counts` (`user` or `admin`, or a write token; `Content-Type: application/json`, at most 4
MiB) records a count:

```json
{
  "countedAt": "2026-12-13T10:00:00Z",
  "location": "Storage room",
  "app": "stock-counter",
  "found": ["5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814"],
  "missing": ["7c2d9e41-0a5b-4c8f-b316-e9d24a7f1b05"],
  "onLoan": [],
  "unknown": ["OLD-77"]
}
```

- `countedAt` RFC 3339, now by default, at most an hour ahead; `counter` by default the person; `location` the
  location counted (empty for all); `note` optional; `app` `^[a-z0-9-]{1,40}$`. `found`, `missing` and `onLoan` are
  item IDs, each item in one list only, 20 000 at most together; `unknown` are scanned codes that matched no item, 1
  000 at most, 500 characters each. At least one item or code is needed. Invalid input gives 422 `validation` with
  the fields.
- In one transaction, each **missing** item gets a missing report linked to the count (unless it is marked missing
  already; one that is on loan by now is recorded as on loan, a retired one is not marked), each item **found** has
  its open missing reports resolved, and an ID of no item is kept with the unknown codes. The mark also ends when the
  item is checked out or returned, or an administrator resolves it on the item's page.
- `Idempotency-Key` (1 to 200 characters): the same key with the same body returns the first answer (24 hours); the
  same key with another body gives 422 `idempotency_key_reused`. The count itself remembers the caller and key, so
  the same count is never recorded twice, even after the stored answer has expired. Stock Counter fixes the result
  and the key when it first sends, and a "Try again" after a network error sends exactly the same request.

Response 201:

```json
{
  "id": "0f7d2a9e-6b1c-4e58-8a3d-2c9e5b71d460",
  "countedAt": "2026-12-13T10:00:00Z",
  "counter": "Maija Example",
  "location": "Storage room",
  "note": "",
  "app": "stock-counter",
  "recordedBy": "Maija Example",
  "createdAt": "2026-12-13T10:02:11Z",
  "url": "https://equipment.example.com/inventory/0f7d2a9e-6b1c-4e58-8a3d-2c9e5b71d460",
  "totals": { "found": 1, "missing": 1, "onLoan": 0, "unknown": 1, "markedMissing": 1 },
  "items": [
    { "id": "5b0e8c52-3f4a-4c1e-9d2b-7a61f0c3e814", "assetTag": "TL-012", "name": "Pallet jack", "result": "found", "markedMissing": false },
    { "id": "7c2d9e41-0a5b-4c8f-b316-e9d24a7f1b05", "assetTag": "TL-013", "name": "Laser level", "result": "missing", "markedMissing": true }
  ],
  "unknown": ["OLD-77"]
}
```

- `url` opens the count on Equipment Checkout's pages (*Equipment → Inventory counts*), which link each item; the
  item's page links back to the count from its missing report. Stock Counter shows "Open in Equipment Checkout" with
  this address.
- Missing items are visible in Equipment Checkout: a filter on the equipment list (`/equipment?missing=1`), a badge
  on the list and the item's page, a section on the overview, the `missing` figure of its summary (in place of
  `on_loan`), and an `item_missing` notification for administrators.
- When Equipment Checkout or the sign-in cannot be reached, Stock Counter says so and keeps the count on the phone;
  nothing is lost. 401 means sign in again; 403 no role in Equipment Checkout.
- The suite export of Equipment Checkout includes `inventoryCounts` with their items and unknown codes, and the
  missing reports keep `countId`; import restores both. Equipment Checkout's example data has one count from Stock
  Counter with a missing item.

## Customers, projects and invoices

Customer Management owns the customers, Project Management the projects and Invoicing the invoices of the suite. This section has
the endpoints that join them with each other and with Quotation Calculator, Contract Reminder, Timesheet, Staff Manager, Meeting
Minutes, Cashflow Planner and Mileage Tracker. The contract version is still **1**: everything here is an addition to it, and an app
ignores fields and records that it does not know. An older version of an app answers 404, which is told to the person as "this version does
not offer it".

For every endpoint below, unless it says otherwise:

- Authentication, errors and headers are as for the [directory endpoint](#directory-endpoint): the person's own token, 401
  `unauthorized` or `invalid_token`, 403 `forbidden`, 400 `validation`, 503 `unavailable`, 404 without single sign-on and in isolated
  mode, `Cache-Control: no-store`. The rules of [calls between apps](#calls-between-apps) hold for the caller.
- Ids match `^[A-Za-z0-9_.:-]{1,80}$` and never change or move to another record. Amounts and hours are decimal strings with a dot,
  days are `YYYY-MM-DD`, `url` is `http` or `https` and at most 500 characters.
- `ids` is a comma-separated list of at most 50 ids. Records that do not exist any more, or that the person may not see, are left out of the
  answer without telling which of the two it was.
- An app that does not answer, or whose version has no such endpoint, is a normal state. The person's work continues with what they type.

### A reference to a record of another app

A record that was made or filled in from another app keeps where it came from:

| Field | Content |
| --- | --- |
| `app` | The app's id, `^[a-z0-9-]{1,40}$` |
| `id` | The record's id there, such as `customer:12` |
| `title` | Its name at that moment, at most 200 characters |
| `url` | Its page |

The reference is a link and a way to ask for the current details. The copied details stay as they were. The [export and
import](#export-and-import-endpoints) keep the reference and rewrite its `url`.

### Additions to the directory endpoint

Customer Management owns the customers when it is used, and gives them through the [directory endpoint](#directory-endpoint) with
ids `customer:<id>`. The endpoint gets optional parts:

- `ids`: the records with these ids, instead of a search. `limit` then defaults to 50. An older app ignores `ids`; the caller
  sees it from an answer with a record that was not asked for, and then does not use the lookup.
- In an item: `kind` `organization` (when missing) or `person`; `customerNumber`, at most 40 characters; `billingAddress`, at most
  500 characters, empty when it is the same as `address`; `billingEmail`, at most 255; `paymentTermDays`, a whole number from 0 to 365,
  or `null`.
- `SUITE_DIRECTORY_URL` of a calling app may have several addresses separated by commas. In Customer Management, which brings customers in with
  them, the setting is `SUITE_DIRECTORY_URLS`. The caller asks them in parallel and shows the
  results by app in that order, so Customer Management comes first where it is installed, and the others still work without it.
- Archived and merged customers are not given by a search. With `ids` an archived one is given with `"archived": true`. The id of a
  customer that was merged into another gives the remaining customer, with `"mergedFrom": ["customer:12"]`, so old references keep
  working.

### Changed details of a customer

Each app keeps its own copy of a customer, so a document that has been made does not change. Project Management, Quotation Calculator and Invoicing
compare the copy with the directory by its id (`ids`), and tell the person when the details are no longer the same.

- Only a copy that has the record's `app` and `id` is compared, and only with the answer of that app. Nothing is guessed from a name.
- Only the details that the app keeps are compared. Line breaks and spaces at the ends are not a difference.
- An empty detail cannot be told from one that the other app does not have. Project Management and Invoicing do not count it as a difference and keep
  their own; the comparison that a person starts in Quotation Calculator shows it too.
- The person sees the earlier and the current details and decides. Nothing changes without the person, and a record that was merged is told by
  `mergedFrom`.
- Invoicing compares drafts only. **An issued invoice never changes.** Project Management compares projects that are not archived.
- When the directory does not answer, the page works as before and says that the details could not be compared.

### Records of a customer

Customer Management shows what the other apps have about a customer: quotations, contracts, projects, invoices and meetings. It reads
them when the page is opened and stores nothing.

```
GET /api/suite/customer-records?customer=customer:12&businessId=1234567-8&refs=quotation-calculator/customer:3,contract-reminder/partner:5&limit=20
```

- `customer` is the id in Customer Management, required. `businessId` is optional, at most 50 characters. `limit` is from 1 to 50, by default 20.
- `refs` is optional: the other records that Customer Management knows to be the same customer, as `<app>/<id>` separated by commas, at
  most 50. They are the records that the customer was imported from or linked to, and with `customer-management` as the app the
  customers that were merged into this one. A caller with more leaves the oldest ones out. An app that does not know `refs` yet ignores it.
- A record belongs to the customer when it refers to `customer-management` and this id, when its customer has the same business ID,
  compared without spaces and case, or when `refs` tells its customer: the customer is the app's own record of that id, or was copied
  from that record of another app. A name alone is never enough: two customers may have the same one.
- Only what the person may open in the app's own pages. Newest first, and `total` tells how many there are.

```json
{
  "contract": 1,
  "app": "quotation-calculator",
  "name": "Quotation Calculator",
  "total": 7,
  "items": [
    {
      "id": "quote:42",
      "kind": "quotation",
      "title": "Q-2026-0042 Club room renovation",
      "status": "accepted",
      "statusText": "Accepted",
      "date": "2026-12-14",
      "url": "https://quotes.example.com/quotes/42"
    }
  ]
}
```

- `kind` is `quotation`, `contract`, `project`, `invoice` or `meeting`. `status` is the app's own value and `statusText` the same in the language of
  `Accept-Language`. No amounts: the person sees them in the app itself, by its rules.
- The addresses are in Customer Management's setting `SUITE_CUSTOMER_RECORDS_URLS`.

### People endpoint

Staff Manager gives the people of its staff directory, so that Project Management can choose the members of a project.

```
GET /api/suite/people?q=aino&limit=20
```

```json
{
  "contract": 1,
  "app": "staff-manager",
  "name": "Staff Manager",
  "items": [
    { "id": "employee:7", "name": "Aino Example", "email": "aino@example.com", "team": "Facilities", "url": "https://staff.example.com/employees/7" }
  ]
}
```

- `q`, `limit` and `ids` as in the directory. Any role, but only the people and details the person sees in Staff Manager's own
  directory. `email` and `team` may be empty. **Nothing else** is given: no employment, absences, phone numbers or personal details.
- People who no longer work are not given by a search. With `ids` they are given with `"active": false`.
- The caller keeps the reference, the name and the email address. The email address, when it is the same as a user's, links the member to
  their account. The setting is `SUITE_PEOPLE_URL`.

### Absences of a person

Staff Manager tells on which days one person is away, so that Timesheet can show them beside the person's week.

```
GET /api/suite/absences?from=2027-02-01&to=2027-02-07&email=aino@example.com
```

```json
{
  "contract": 1,
  "app": "staff-manager",
  "name": "Staff Manager",
  "from": "2027-02-01",
  "to": "2027-02-07",
  "person": "employee:7",
  "items": [
    { "id": "absence:12", "from": "2027-02-03", "to": "2027-02-07", "url": "https://staff.example.com/employees/7" }
  ]
}
```

- `from` and `to` are required, both included, at most 366 days. The days are cut to the period. `email` is the address of the person; without
  it the answer is about the one who asks.
- Only approved absences. **The type, the note and the length outside the period are never given**, so the caller cannot tell a holiday from a sick
  leave.
- Any role, but only the people whose days the person sees in Staff Manager's own calendar: oneself, the own team, one's reports, and everyone for an
  administrator. `person` is `null` when there is no such person or their days are not shown, and the answer does not tell which. The
  caller then says that the absences are not known, never that there are none.
- The person is found by the address of their account, and otherwise by a work email that only one person has.
- Timesheet shows the days and stores nothing of them. They do not become entries, and the hours of the week do not change. When hours have been
  recorded on a day of absence, the week tells it and a person decides what is right.
- The setting of Timesheet is `SUITE_ABSENCES_URL`. It needs Timesheet 0.5.0 and Staff Manager 0.4.0.

### New employees

Staff Manager tells whose work begins in a period, so that Employee Onboarding can make their onboarding plans.

```
GET /api/suite/newcomers?from=2027-01-01&to=2027-06-30
```

```json
{
  "contract": 1,
  "app": "staff-manager",
  "name": "Staff Manager",
  "from": "2027-01-01",
  "to": "2027-06-30",
  "more": false,
  "items": [
    {
      "id": "employee:7",
      "name": "Helmi Ojala",
      "email": "helmi@example.com",
      "title": "Installer",
      "team": "Installation",
      "start": "2027-02-01",
      "supervisor": { "name": "Mikko Nieminen", "email": "mikko@example.com" },
      "url": "https://staff.example.com/employees/7"
    }
  ]
}
```

- `from` and `to` are required, both included, at most 366 days. A new employee is a person whose **first** employment begins in the period and who is
  neither archived nor already gone. At most 200 people, by the first day; `more` tells that there are others.
- `supervisor` is `null` when the person has none. `email`, `title` and `team` can be empty.
- The caller must be a supervisor or an administrator in Staff Manager: a supervisor gets the own reports and an administrator everyone. Others get 403.
  Pay, the type of the employment, notes and absences are never given.
- Employee Onboarding shows the people who start within 180 days or started at most 30 days ago. Supervisors and administrators open
  the form for a plan from there, with the details filled in, and check them, choose the templates and save. Nothing is made by itself.
- The plan keeps the reference `employee:7` and the link. **Each person has one plan**: a second form opens the plan that there is, and the
  database refuses another. A plan that is deleted frees the person. A plan made by hand can be connected to the person once.
- After that the two are separate. A change in Staff Manager does not change the plan, and an archived person's plan stays until someone closes or deletes it.
- The setting of Employee Onboarding is `SUITE_NEWCOMERS_URL`. It needs Employee Onboarding 0.11.0 and Staff Manager 0.4.0.

### Projects endpoint

Project Management gives projects to Timesheet, Meeting Minutes and Invoicing.

```
GET /api/suite/projects?q=club&limit=20
```

```json
{
  "contract": 1,
  "app": "project-management",
  "name": "Project Management",
  "items": [
    {
      "id": "project:5",
      "code": "P-2027-005",
      "name": "Club room renovation",
      "status": "active",
      "startDate": "2027-01-04",
      "endDate": "2027-03-31",
      "billable": true,
      "hourlyRate": "62.00",
      "currency": "EUR",
      "customer": { "app": "customer-management", "id": "customer:12", "name": "Asunto Oy Koivurinne", "businessId": "1234567-8" },
      "origin": { "app": "quotation-calculator", "id": "quote:42" },
      "url": "https://projects.example.com/projects/5"
    }
  ]
}
```

- `q`, matched on the code, the name and the customer's name, `limit` and `ids` as in the directory. Only projects that the person may open. A
  search gives planned and active projects; `ids` gives also finished and archived ones, with their `status`: `planned`, `active`, `on_hold`,
  `completed` or `archived`.
- `code` at most 30 characters and unique. `name` 1 to 200. The dates may be `null`. `customer` is `null` for internal work; its `app` and `id` are
  missing when the customer was typed in Project Management. `origin` is the record the project was made from, or `null`.
- `hourlyRate` is without VAT, and `null` when it is not set or the person may not see the project's money.
- The setting of a caller is `SUITE_PROJECTS_URL`. Timesheet keeps its own projects. An administrator links one of them to a project here, or
  takes a new one from here, and entries stay on Timesheet's project.

### Hours of a project

Timesheet gives sums for the comparison of planned and actual hours. It never gives single entries or people here.

```
GET /api/suite/project-hours?ids=project:5,project:6
```

```json
{
  "contract": 1,
  "app": "timesheet",
  "scope": "all",
  "items": [
    { "project": "project:5", "minutes": 5430, "approvedMinutes": 4800, "billableMinutes": 5100, "lastDate": "2027-01-29" }
  ]
}
```

- `ids` are Project Management's ids; Timesheet knows them from the links of its projects. A project that is not linked is left out, and a linked
  one without hours has zeros and `lastDate` `null`.
- `scope` is `all` for administrators, `team` when a supervisor gets the hours of the teams they lead, and `own` for others. The caller tells the
  person when the sum is not of everybody.
- The setting is `SUITE_HOURS_URL`.

### Billable time

Timesheet gives approved billable entries, so that Invoicing can make rows of them.

```
GET /api/suite/billable-time?from=2027-01-01&to=2027-01-31&project=project:5
```

```json
{
  "contract": 1,
  "app": "timesheet",
  "name": "Timesheet",
  "more": false,
  "items": [
    {
      "id": "entry:9b0c1b1e-3d55-4a57-9a35-2f6a6a4f1f10",
      "version": 3,
      "date": "2027-01-11",
      "minutes": 450,
      "person": "Aino Example",
      "description": "Painting",
      "project": { "id": "project:5", "app": "project-management", "code": "P-2027-005", "name": "Club room renovation" },
      "customer": { "id": "customer:12", "app": "customer-management", "name": "Asunto Oy Koivurinne", "businessId": "1234567-8" }
    }
  ]
}
```

- `from` and `to` are required, both included, at most 366 days. `project` and `customer` are optional ids; an id of Timesheet's own project or
  customer is `timesheet-project:<id>` or `timesheet-customer:<id>`, and these are also in the answer, with `app` `timesheet`, when there is no link.
- A `customer:<id>` in the request means a customer of **Customer Management**. Other apps with a directory have ids that look the same, so the
  caller also compares `app` of the answer, never the id alone, before it makes a row for a customer.
- `code`, `name` and `businessId` are Timesheet's own, where the time was recorded; `id` and `app` tell the linked record. A missing `code` or
  `businessId` is an empty string. A supervisor who leads no team gets an empty list.
- Only entries that are billable and belong to a week that **is approved now**. At most 1000, by day; `more` tells when there were more.
- `ids`, at most 50 in one request, instead of the range gives the entries with these ids, for Invoicing to check before it issues the
  invoice. When `ids` is given, the other parameters are not used. An entry that is no longer approved is left out, and a changed one has a
  greater `version`.
- Only administrators, and supervisors for the teams they lead. Others get 403 `forbidden`.
- Timesheet has no prices. Invoicing uses the project's `hourlyRate`, or the rate that the person gives.
- **Billing the same hours once is Invoicing's responsibility.** It keeps the id and version of each entry on its row, and one entry can be on
  one invoice at a time. Deleting a draft frees its entries. A credit note frees them only when the person chooses it. Timesheet's
  entries are never changed.
- The setting is `SUITE_BILLABLE_TIME_URL`.

### Invoiced time

Invoicing tells which entries of Timesheet are on an invoice, so that Timesheet can show what has not been invoiced yet.

```
GET /api/suite/invoiced-time?from=2027-01-01&to=2027-01-31
```

```json
{
  "contract": 1,
  "app": "invoicing",
  "name": "Invoicing",
  "more": false,
  "items": [
    {
      "entry": "entry:9b0c1b1e-3d55-4a57-9a35-2f6a6a4f1f10",
      "version": 3,
      "status": "issued",
      "invoice": { "id": "invoice:31", "title": "2027-0031 Asunto Oy Koivurinne", "url": "https://invoices.example.com/invoices/31" }
    }
  ]
}
```

- `from` and `to` are required, both included, at most 366 days, and mean the day of the work. At most 5000 entries, by day; `more` tells when there
  were more. The caller then asks for a shorter period, and never shows the missing entries as not invoiced.
- `status` is `draft` when the entry is on a draft, and `issued` when the invoice has been issued. An entry that was freed, by deleting the draft or
  by a credit note, is left out. `version` is the entry's version when it was taken to the invoice.
- Any role that sees the invoices in Invoicing. Others get 403 `forbidden`. No amounts, names of people or descriptions.
- Timesheet stores nothing of the answer and changes no entry. When Invoicing does not answer, or the person has no role there, Timesheet says
  that it is not known what has been invoiced.
- The setting of Timesheet is `SUITE_INVOICED_TIME_URL`.

### Invoices of a record

Invoicing tells which rows of a record of another app are on an invoice now. Contract Reminder asks it about a contract, so that a person sees
which months are still to be invoiced.

```
GET /api/suite/source-invoices?app=contract-reminder&id=contract:17
```

```json
{
  "contract": 1,
  "app": "invoicing",
  "name": "Invoicing",
  "more": false,
  "items": [
    {
      "row": "contract:17:2027-02-01",
      "status": "issued",
      "invoice": { "id": "invoice:32", "title": "2027-0032 Asunto Oy Koivurinne", "url": "https://invoices.example.com/invoices/32" }
    }
  ]
}
```

- `app` and `id` are required, and the same as `source.app` and `source.id` in the [invoice draft endpoint](#invoice-draft-endpoint). `row` is the
  `rows[].id` that the other app gave there. The newest invoice comes first, and there are at most 2000 rows.
- `status` is `draft`, `issued`, `partially_paid`, `overdue` or `paid`. A row whose draft was deleted, or that has been credited in full, is left out
  and can be invoiced again.
- Any role that sees the invoices in Invoicing. Others get 403 `forbidden`. No amounts or customers.
- Contract Reminder stores nothing of the answer. When it is not known what has been invoiced, it offers nothing to invoice and says why. It also asks
  about the quotation that a contract was made from, and warns when that one has invoices of its own.

### Project draft endpoint

Project Management makes a planned project of an accepted quotation, in the same way as the [contract draft
endpoint](#contract-draft-endpoint): the same errors, the same rules for `Idempotency-Key`, and 201 or 200 as the answer.

```
POST /api/suite/project-drafts
Idempotency-Key: quotation-calculator:quote:42:project
```

```json
{
  "name": "Club room renovation",
  "customer": { "app": "customer-management", "id": "customer:12", "name": "Asunto Oy Koivurinne", "businessId": "1234567-8", "contactPerson": "Anna Laine", "email": "anna.laine@example.com", "phone": "040 123 4567", "address": "Koivukuja 3\n00100 Helsinki" },
  "startDate": "2027-01-04",
  "endDate": null,
  "budget": { "amount": "7460.00", "currency": "EUR" },
  "tasks": [ { "title": "Painting the walls", "estimatedHours": "24.00" } ],
  "notes": null,
  "source": { "app": "quotation-calculator", "id": "quote:42", "title": "Q-2026-0042 Club room renovation", "url": "https://quotes.example.com/quotes/42" }
}
```

- `name` (1 to 200 characters) and `source` with all of its fields are required. `customer` is optional and has the lengths of the directory.
  Its `app` and `id` are the record the customer was copied from, or the caller's own customer when it was typed there.
  `budget` is without VAT. `tasks` at most 100, `title` 1 to 200, `estimatedHours` from 0 to 100 000 or `null`. `notes` at most 10 000.
- The roles `manager` and `admin` may post. The person becomes the project's owner. The status is `planned`.
- When there already is a project with the same `source`, also one made by somebody else or with another key, the answer is 409
  `already_exists` with `existing`: `{"id", "title", "url"}`, or without the field when the person may not see that project. The person can then post again
  with `"repeat": true`.
- The answer has `draft`: `{"id": "project:5", "code": "P-2027-005", "title", "status": "planned", "url"}`. `code` is an addition: a caller must manage
  without it.
- The keys in these two examples are only examples. A caller that can post the same record again with other rows or with `repeat` makes the key different for
  each different request, for example with a hash of the body, and the same for a retry.

### Opening a project in Timesheet

Quotation Calculator can open the project that it just made also in Timesheet, when the person chose it. Hours can then be recorded at once.

```
POST /api/suite/time-projects
```

```json
{
  "project": { "app": "project-management", "id": "project:5", "code": "P-2027-005", "name": "Club room renovation", "url": "https://projects.example.com/projects/5" },
  "customer": { "app": "customer-management", "id": "customer:12", "name": "Asunto Oy Koivurinne", "businessId": "1234567-8", "url": "https://customers.example.com/customers/12" },
  "billable": true
}
```

- `project.app` is `project-management`, and `project.id` and `project.name` (1 to 200 characters) are required. `code` at most 30 characters, and may be
  missing. `customer` is optional, and has the lengths of the directory.
- `url` of the project and of the customer are the links back that Timesheet shows. They may be missing, and an address that is not `http` or `https`
  is left out without refusing the rest.
- Only administrators of Timesheet, as on its own page. Others get 403 `forbidden`, and the caller tells that an administrator can take the project from
  Project Management.
- One project there is linked to at most one in Timesheet. When it already is, nothing is made or changed, and the answer is 200 with that
  project. This makes trying again safe, so no `Idempotency-Key` is needed. A new one is answered with 201.
- The customer is the one that is linked to the same record. Otherwise it is the one with the same business ID, when there is exactly one and it is not
  linked to another record; its own details do not change. Otherwise a new customer is made. A customer is never chosen by name alone.
- When the code is missing or already in use, Timesheet gives a free one.
- The answer is `{"contract": 1, "app": "timesheet", "name": "Timesheet", "project": {"id": "timesheet-project:8", "title", "url"}}`.
- 400 when the request does not fit the contract. There is no 409: a project that is already linked is a success.
- The setting of Quotation Calculator is `SUITE_TIME_PROJECT_URL`.

### Invoice draft endpoint

Invoicing makes a draft of the rows that the person chose. It never issues or sends an invoice by itself.

```
POST /api/suite/invoice-drafts
Idempotency-Key: quotation-calculator:quote:42:invoice:1
```

```json
{
  "title": "Club room renovation",
  "reference": "Q-2026-0042",
  "customer": { "app": "customer-management", "id": "customer:12", "name": "Asunto Oy Koivurinne", "businessId": "1234567-8", "contactPerson": "Anna Laine", "email": "anna.laine@example.com", "phone": "040 123 4567", "address": "Koivukuja 3\n00100 Helsinki", "billingAddress": "" },
  "currency": "EUR",
  "pricesIncludeVat": false,
  "rows": [
    { "id": "row:7", "name": "Painting", "description": "Two coats", "quantity": "24", "unit": "h", "unitPrice": "62.00", "discountPercent": "0", "vatRate": "25.5" }
  ],
  "project": { "app": "project-management", "id": "project:5", "title": "Club room renovation" },
  "source": { "app": "quotation-calculator", "id": "quote:42", "title": "Q-2026-0042 Club room renovation", "url": "https://quotes.example.com/quotes/42" }
}
```

- `customer.name`, `currency`, 1 to 200 `rows` and `source` with all of its fields are required. A row has `name` (1 to 200),
  `description` (at most 2000), `quantity` and `unitPrice` (at most 4 decimals), `unit` (at most 30), `discountPercent` (0 to 100) and `vatRate`
  (0 to 100, or `null` for the sender not knowing it; the person then chooses it). A discount of the whole quotation is given as the discount of
  each row or as a row with a negative `unitPrice`, so that the VAT stays right.
- `rows[].id` is the row in the source, required on every row, also on a row for a discount, and always the same for the same row. Invoicing remembers which rows have been invoiced. When one already is on an invoice that has not been credited,
  the answer is 409 `already_invoiced` with `rows`, the ids, and `existing`, the invoices that the person may see. The person can choose other rows, or post
  again with `"repeat": true`, for example for the second instalment.
- The roles `editor` and `admin` may post. The answer has `draft`: `{"id": "invoice:31", "title", "status": "draft", "url"}`.
- **A contract's payments** come from Contract Reminder in the same way, one row for each payment that the person chose. `rows[].id` is the `id` of the
  payment in the [cashflow endpoint](#cashflow-endpoint), such as `contract:17:2027-02-01`, and `description` tells the period. Contract Reminder never posts with
  `repeat`: the answer `already_invoiced` is shown with the invoice that has the payment.
- The settings of the callers are `SUITE_PROJECT_DRAFT_URL` and `SUITE_INVOICE_DRAFT_URL`. The caller stores the links, and still offers the contract
  draft as before: one accepted quotation may have a contract, a project and invoices.

### Invoices of a project

```
GET /api/suite/project-invoices?ids=project:5
```

- Invoicing answers with `contract`, `app`, `name`, `currency` and `items`, which has for each project `{"project": "project:5", "count": 2,
  "invoiced": "3720.00", "outstanding": "1240.00", "drafts": 1}`; a project without invoices has zeros. `invoiced` is without VAT and `outstanding` with it. Credit notes are subtracted. Any role that sees the invoices in Invoicing.
- The setting of Project Management is `SUITE_PROJECT_INVOICES_URL`.

### The same money once: additions to the cashflow endpoint

One sale can be a quotation, then a contract, then one or more invoices. In the forecast it must be there once. Cashflow Planner never
guesses this from names or amounts: a payment gives way to another only when the later record tells, by id, what it is about.

- An item may have `origin`: `{"app": "quotation-calculator", "source": "quote:42"}`, the record that this one was made from. Contract Reminder
  gives it for a contract made from a quotation. The later record then takes the place of the whole earlier one, except when its app gives `covers`:
  an invoice can be for a part, so its covers tell how much.
- The answer may have `covers`, a list beside `items`, at most 2000:

```json
{
  "covers": [
    { "by": "invoice:31", "app": "quotation-calculator", "source": "quote:42", "amount": "1860.00", "date": "2027-02-14",
      "title": "2027-0031 Asunto Oy Koivurinne", "url": "https://invoices.example.com/invoices/31" },
    { "by": "invoice:32", "app": "contract-reminder", "source": "contract:17", "item": "contract:17:2027-02-01", "amount": "1240.00", "date": "2027-02-15",
      "title": "2027-0032 Asunto Oy Koivurinne", "url": "https://invoices.example.com/invoices/32" }
  ]
}
```

- A cover means: "`amount`, with VAT, of what that record promised is now on the invoice `by`". Invoicing gives one for every issued invoice that has a
  verified source, **also when the invoice has been paid**, and regardless of `from` and `to`: otherwise the quotation would come back to the forecast. A credit note makes
  the cover smaller, and a fully credited invoice has none. Drafts cover nothing.
- `date` is the due date of the invoice. `title` and `url` let the person see which invoice it is, also when it has been paid. The three are
  optional for the reader and always given by Invoicing.
- Cashflow Planner subtracts the covers from the expected payments of the record, first from `item` when it is given, otherwise from the earliest payment
  on. When the `item` is not in the answer, because it is outside the asked days, nothing else is subtracted for it. A cover without `item` whose `date`
  is before the asked days is not subtracted from a payment that **repeats** (its `id` is not the same as its `source`): last month's
  invoice was about last month, and next month is still expected. A cover also reaches a record whose `origin` is the covered one, when that record itself is not in the forecast: the invoice of a quotation
  then takes the place of the contract that was made from it. A payment never goes under zero, and what remains is still expected.
- The invoice itself is an ordinary item: `id` and `source` `invoice:<id>`, `direction` `in`, `date` the due date, or today when it has passed, and `amount`
  what is still open after payments and credits. A paid invoice is not given. `status` is `issued`, `partially_paid` or `overdue`.
- Invoicing gives `item` when the `rows[].id` of the invoice was the id of a payment: the same as `source`, or `source`, a colon and something more. An
  invoice for two months has two covers. A cover without `item` whose `date` is inside the asked days, for example of an invoice that was made with an
  older version, is subtracted from the earliest payment in them. The person can turn a cover off, as the next point tells.
- The person sees which payments were covered and by what, and can turn a cover off for a record. Plans, payments and records that the person
  made themselves are never changed or left out.
- When Invoicing does not answer, the last covers stay with the last items. **Take Invoicing to `SUITE_CASHFLOW_URLS` only with a Cashflow Planner
  that knows covers**: an older one ignores them and counts the same money twice.

### Recorded payments

Invoicing tells the payments that have been recorded on its invoices, so that a person can take them to the actual payments of Cashflow Planner. A
paid invoice is no longer an expected payment, so its money would otherwise be missing from the forecast.

```
GET /api/suite/recorded-payments?from=2027-02-01&to=2027-02-28
```

```json
{
  "contract": 1,
  "app": "invoicing",
  "name": "Invoicing",
  "currency": "EUR",
  "more": false,
  "items": [
    {
      "id": "payment:0c9f5f0e-6a53-4c0a-9f8b-1f2d3c4b5a69",
      "source": "invoice:31",
      "direction": "in",
      "date": "2027-02-12",
      "amount": "600.00",
      "title": "2027-0031 Club room renovation",
      "counterparty": "Asunto Oy Koivurinne",
      "url": "https://invoices.example.com/invoices/31"
    }
  ]
}
```

- `from` and `to` are required, both included, at most 731 days, and mean the day of the payment. At most 2000 payments, the newest first; `more` tells
  when there were more.
- The fields follow the rules of the [cashflow endpoint](#cashflow-endpoint). `source` is the invoice, with the same id as there, and `direction` is
  `out` for money that was paid back.
- **`id` never changes and is never given to another payment.** A payment does not change either: a wrong one is removed and the right one recorded,
  with a new id. A payment that was removed is left out.
- Any role that sees the invoices in Invoicing. Others get 403 `forbidden`. The note of a payment is not told.
- **A person decides.** The plan is shared, but Invoicing is asked with one person's rights, and a bank statement may already have brought the same
  money. Cashflow Planner therefore offers each payment to people who may change the plan: a new actual payment, the same money as an entry that is
  already there, not to be added, or to be decided later. It suggests an entry of the same amount and direction within seven days.
- **The same payment is in the plan at most once.** The entry keeps the app and the id of the payment. The server refuses a second one, also when two
  people save at the same time.
- A payment of the plan that is missing from the answer has been removed in Invoicing. A person then deletes the entry or keeps it. Nothing is told to
  have been removed when `more` is `true` or an item could not be read.
- When Invoicing does not answer, or the person has no role there, the page says so and offers nothing. Entries can still be made by hand and from a
  bank statement.
- The setting of Cashflow Planner is `SUITE_RECORDED_PAYMENTS_URL`. It needs Cashflow Planner 0.8.0 and Invoicing 0.3.0.

### Project reference file

Mileage Tracker works without a server, so it gets customers and projects as a file, which a person exports from Timesheet, Customer
Management or Project Management.

```json
{
  "format": "business-suite/project-references",
  "version": 1,
  "app": "project-management",
  "exportedAt": "2027-01-29T12:00:00Z",
  "customers": [ { "app": "customer-management", "id": "customer:12", "name": "Asunto Oy Koivurinne" } ],
  "projects": [
    { "app": "project-management", "id": "project:5", "code": "P-2027-005", "name": "Club room renovation", "customer": { "app": "customer-management", "id": "customer:12" } }
  ]
}
```

- UTF-8, at most 2 MB, 5000 customers and 5000 projects. The person chooses what goes to the file, and only names, codes and ids do: no addresses, contacts
  or money. `customer` may be `null`. An unknown `version` is refused as a whole; unknown fields are ignored.
- Importing again updates the names of the references with the same `app` and `id`, adds new ones and removes none. Journeys keep the name they were
  recorded with.

### Journeys for invoices

Mileage Tracker works without a server, so the journeys that are invoiced from a customer go to Invoicing as a file, which the driver
exports for a month or a year and gives to the one who invoices.

```json
{
  "format": "business-suite/customer-journeys",
  "version": 1,
  "app": "mileage-tracker",
  "exportedAt": "2027-02-19T12:00:00Z",
  "from": "2027-02-01",
  "to": "2027-02-28",
  "journeys": [
    {
      "id": "0f4c5f0e-6f0e-4b3c-9a51-2f6f0d5f7a10",
      "version": 1,
      "date": "2027-02-17",
      "origin": "Office",
      "destination": "Customer, Newport",
      "purpose": "Visit for a quote",
      "meters": 41000,
      "customer": { "app": "customer-management", "id": "customer:12", "name": "Asunto Oy Koivurinne" },
      "project": { "app": "project-management", "id": "project:5", "name": "Club room renovation", "code": "P-2027-005" }
    }
  ]
}
```

- UTF-8, at most 4 MB and 5000 journeys. `from` and `to` are the period, both included, and every `date` is in it. `id` has 1–80 of the
  characters `A–Z`, `a–z`, `0–9`, `_`, `.`, `:` and `-`, is in the file once and never changes. `version` grows with every change of the journey. `meters` is a
  whole number from 1 to 10,000,000.
- **Only business journeys that have a customer or a project.** One of `customer` and `project` may be `null`, but not both. They are the references
  that the journey got from a [project reference file](#project-reference-file), with the names it was recorded with.
- **Never in the file:** private journeys, the vehicle, the odometer, the notes, the rates and the driver's compensation. The price that the
  customer pays is another thing, and a person gives it in Invoicing.
- Invoicing checks the whole file. One mistake, or an unknown `version`, refuses all of it and is told with its place. Unknown fields are ignored.
- Invoicing shows first the journeys of the draft's project or customer, and a person chooses. Each becomes a row with its kilometres, or all of them
  one row. **A journey is on one live invoice at a time**, which the database keeps by `app` and `id`. Another file with the same journey tells on which invoice it is. A deleted
  draft frees the journey, and a full credit when the person chooses so.
- Nothing goes back to Mileage Tracker, and nobody can be asked whether a journey has changed since. Invoicing keeps the `version` that was invoiced.
- It needs Mileage Tracker 0.3.0 and Invoicing 0.3.0, and no setting.

## Industry app sets

The dashboard groups the apps into industry app sets, so that a small business sees the apps that fit its field.
The organisation's set is a dashboard setting; apps need nothing for it and must work the same whether they are in
the set or not.

| Id | Set | Apps (module ids) |
| --- | --- | --- |
| `office` | Office and professional services (consulting, accounting, IT, agencies) | `meetings`, `booking`, `contracts`, `documents`, `onboarding`, `staff`, `timesheet`, `mileage`, `customers`, `quotes`, `pricelists`, `projects`, `invoices`, `calendar`, `expenses`, `cashflow`, `csvtoolbox` |
| `trades` | Construction, installation and trades | `customers`, `quotes`, `pricelists`, `projects`, `invoices`, `contracts`, `checklists`, `documents`, `staff`, `timesheet`, `mileage`, `equipment`, `stock`, `calendar`, `expenses`, `cashflow` |
| `cleaning` | Cleaning and property maintenance (cleaning companies, property maintenance) | `checklists`, `handovers`, `customers`, `quotes`, `pricelists`, `invoices`, `contracts`, `equipment`, `documents`, `onboarding`, `staff`, `timesheet`, `mileage`, `calendar` |
| `retail` | Retail and shops | `stock`, `pricelists`, `checklists`, `handovers`, `calendar`, `contracts`, `onboarding`, `staff`, `timesheet`, `expenses`, `cashflow`, `csvtoolbox` |
| `hospitality` | Restaurants, cafés and accommodation | `handovers`, `checklists`, `stock`, `documents`, `onboarding`, `staff`, `timesheet`, `calendar`, `contracts`, `expenses`, `cashflow` |
| `care` | Care, health and wellbeing (clinics, care homes, beauty and therapy) | `handovers`, `checklists`, `documents`, `onboarding`, `staff`, `timesheet`, `mileage`, `equipment`, `meetings`, `calendar`, `contracts`, `expenses` |
| `education` | Education and training (training companies, courses, coaches) | `booking`, `calendar`, `meetings`, `equipment`, `documents`, `onboarding`, `staff`, `timesheet`, `customers`, `quotes`, `invoices`, `contracts` |
| `operations` | Maintenance, manufacturing and logistics | `handovers`, `checklists`, `equipment`, `stock`, `documents`, `onboarding`, `staff`, `timesheet`, `mileage`, `projects`, `meetings`, `calendar`, `contracts` |
| `events` | Events, media and rental | `equipment`, `customers`, `quotes`, `pricelists`, `projects`, `invoices`, `calendar`, `booking`, `checklists`, `contracts`, `staff`, `timesheet`, `mileage`, `expenses`, `cashflow` |
| `associations` | Associations and clubs (associations, sports clubs, volunteers) | `meetings`, `calendar`, `booking`, `equipment`, `checklists`, `contracts`, `documents`, `cashflow`, `mileage`, `csvtoolbox` |
| `all` | All apps | every app |

The table lives in [`internal/modules/sets.go`](../internal/modules/sets.go), with the Finnish and English names and
descriptions. An app that joins the suite is put into the sets of the fields it fits, or into a new set, in the same
change; it is always in `all`.

- **The setting.** The dashboard keeps the set's id as the organisation setting `app_set` in its database. No value
  means that no set was ever chosen and shows every app, so an upgraded installation looks as before. An id that the
  dashboard does not know (a set removed later) also shows every app.
- **Choosing it.** While `app_set` has never been chosen, a suite administrator who opens the dashboard goes once to
  the first-run step `GET /setup`, *What does your business do?*, a radio group of the sets. *Skip* stores `all`.
  Later, administrators change the set at the top of the layout editor (`/customize`), where everyone sees the set
  in use. Both forms post to `POST /settings/app-set`; `PUT /settings/app-set` does the same for scripts and answers
  204. The request needs the suite's `admin` role and the session's CSRF token (form field `csrf`, or the header
  `X-CSRF-Token` with `PUT`), like the layout actions, and has the fields `set` (the id) and, for *Skip*,
  `action=skip`.
- **What it does.** An app is *included* for a person when it is in the set or the person turned it on (the
  layout's `shown`). Its tile is on the dashboard when it is included and the person has not hidden it (`hidden`);
  its items are under Today when it is included and not left out of the feed (`feedOff`); its agenda is in the
  person's calendar subscription when it is included. People still see only the apps they have a role in.
- **A default, not a lock.** An app outside the set keeps running and keeps its data, the other apps keep calling
  its endpoints, the dashboard's summary endpoint for it and direct links to it keep working, and example data and
  the export and import cover it like any app. A change of the set keeps every person's `shown` and `hidden`.

## Operating modes

What the modes mean for those who install and use the apps, and what each app supports, is in
[Operating modes and deployment options](operating-modes.md). This section has the rules for the code of the three
modes that need them:

- **Local:** a browser app keeps everything in the person's own browser. There is no server and no account, and
  nothing leaves the browser.
- **Isolated:** an app with a server makes no outbound connections at all, for an installation without internet or
  one that is kept apart from every other system. One setting, `ISOLATED_MODE=true`, turns it on, and the app then
  works fully on its own with its own accounts.
- **Headless:** an app's calculation or conversion runs as a command-line tool without the user interface, where
  that saves the user a real step.

Of the others: **standalone** is required of every app, so nothing of this contract may be needed for an app's own work.
**Server** mode means that the app's server owns the records and checks every change; a client keeps no editable copy. **Offline** is for
desktop and phone apps whose data is on the device, and for the local mode of Business Calendar, Price List Builder and Cashflow
Planner: after the first visit over `https` or on `localhost` a service worker keeps a copy of the app's own files, so the page also
opens without a network. The rules of local mode hold for it too. It never stores answers of `/api/` or shared data, a new version is
taken into use only as a whole and never in the middle of work, and server mode does not work offline.

Local and isolated mode are guarantees, so each is backed by a test, not only by settings that happen to be empty.
Both are about connections; what people may see and do inside the app is decided by its roles as always.

### Local mode

Local mode is for the browser apps: Business Calendar, Price List Builder and Cashflow Planner.

- **Local is the default.** A plain static web server, or the app's own container without `OIDC_ISSUER`, gives
  local mode. Server mode is turned on only by configuration.
- **Only the app's own origin.** In local mode the page loads its own files and asks `api/config` for its mode
  (the build has a file of its own there), and nothing else. It sends no data anywhere: what the person enters stays
  in the browser's storage and leaves it only as a file that the person saves.
- **The Content Security Policy** limits `connect-src` to `'self'`, and the other fetch directives (`default-src`,
  `script-src`, `style-src`, `font-src`, `img-src`, `worker-src`, `manifest-src`) to `'self'`, plus `data:` and
  `blob:` for images where the app needs them. Every way the app is served sends the same policy: the container's
  web server configuration (`nginx.conf`), the app's own server, and a `<meta http-equiv="Content-Security-Policy">`
  element in `index.html`, so that the policy holds also on a static host that sends no headers. A meta element
  cannot carry `frame-ancestors`; the headers keep it.
- **Nothing from other sites:** no web fonts, CDNs, analytics, map tiles or update checks. A link to another site
  is opened only when the person follows it.

The tests:

- The policies in `nginx.conf`, in the server and in `index.html` are checked to be the same (apart from
  `frame-ancestors`), and `connect-src` is exactly `'self'`.
- A real-browser test (Playwright) serves the production build from a plain static web server and goes through the
  main work: the example data, adding and changing things, importing a file, exporting a PDF or CSV and a backup,
  the settings and both languages. It records every request of the page and fails on a request to another origin,
  on any method other than `GET`, and on any request to `/api/` other than the mode check. Requests to other origins
  are also blocked in the test, and the app must work the same.
- An app that says that its local mode works offline has a browser test that closes the network after the first visit, opens the page again
  and goes on with the saved data.

### Isolated mode

Isolated mode is for every app with a server: Business Checklists, Meeting Minutes, Office Booking, Contract
Reminder, Document Expiry Tracker, Employee Onboarding, Quotation Calculator, Equipment Checkout, Handover Log,
Staff Manager, Timesheet, Customer Management, Project Management and Invoicing. The servers of Business Calendar, Price List Builder and Cashflow Planner follow the same rules, with the exception
below.

**The setting.** `ISOLATED_MODE` is `true` or `false` (the default). Like the other [settings](#settings) of this
contract, the name is the same in every app, whatever its framework:

| Stack | Apps | Where the setting is read |
| --- | --- | --- |
| Node.js | Business Checklists, Meeting Minutes, Staff Manager, Project Management, and the servers of Business Calendar, Price List Builder and Cashflow Planner | `server/src/config.ts`, from the environment, with the same yes/no parsing as `TRUST_PROXY` |
| ASP.NET Core | Office Booking, Quotation Calculator, Handover Log, Timesheet, Invoicing | the configuration key `ISOLATED_MODE` (an environment variable or `appsettings.json`), read in `Suite/SuiteSettings.cs` beside `OIDC_ISSUER`; not a `Section__Key` name, so that it is the same as in the other apps |
| Laravel | Contract Reminder, Employee Onboarding, Customer Management | `env('ISOLATED_MODE', false)` once in a configuration file (beside `config/oidc.php`), and `config()` everywhere else, so that it works with a cached configuration |
| Go | Document Expiry Tracker, Equipment Checkout | the configuration loader in `cmd/<app>/main.go`, beside `OIDC_ISSUER` |
| Desktop and Android | Expense Calculator, CSV and Excel Toolbox, Stock Counter, Mileage Tracker | no setting: these apps make no connections, or only the one that the person sets up in the app (Stock Counter's connection to Equipment Checkout) |

A value that is not a yes or no stops the app at start with an error, so that a typing error never leaves an
installation connecting out.

**What is off.** With `ISOLATED_MODE=true` the app opens no outbound connection of any kind:

- **single sign-on:** no discovery, key set, token, refresh, user info or sign-out request to the provider. People
  sign in with the app's own accounts, as when `OIDC_ISSUER` is empty;
- **the suite:** no calls to the dashboard (the [suite bar](#suite-bar)) and no [calls to other
  apps](#calls-between-apps) (`SUITE_AGENDA_URLS`, `SUITE_CATALOG_URL`, `SUITE_CONTRACT_URL`, `SUITE_DIRECTORY_URL`,
  `SUITE_TASK_URLS`, `SUITE_BOOKING_URL`, `SUITE_EQUIPMENT_URL`, `SUITE_DOCUMENTS_URL`, `SUITE_CASHFLOW_URLS` and the others of that
  list);
- **email:** no connection to a mail server or a mail service. Reminders and notices are still shown in the app;
- **webhooks** and any other delivery to an address that an administrator has entered;
- **anything else:** update or release checks, telemetry, logging to another server (such as Laravel's Slack or
  Papertrail log channels), and pictures, fonts or files fetched from another server, also by a client that the
  app adds later.

**One switch wins.** `ISOLATED_MODE=true` overrides every setting that would make a connection: the `OIDC_*`
settings, `SUITE_URL`, `SUITE_INTERNAL_URL`, the `SUITE_*_URL` and `SUITE_*_URLS` settings, the email settings and
the webhook settings are ignored, and the app logs once at start which settings it ignores, by name and never by
value. `AUTH_LOCAL_LOGIN=false` is ignored too, as password sign-in is then the only way in. One change isolates an
installation, and setting it back to `false` brings back every configured connection without other changes.

The exception is the browser apps' server mode, which signs people in only with single sign-on and so cannot work
without the provider. There `ISOLATED_MODE=true` together with `OIDC_ISSUER` stops the server at start with an error
that points to local mode; quietly falling back to local mode would hide the organisation's shared data. Without
`OIDC_ISSUER` the server serves local mode, which is isolated already.

**What still works.**

- Everything the app does on its own, for the people with the app's own accounts. A person who has so far signed
  in only with single sign-on has no password in the app; an administrator gives one as to a new local user. When
  no administrator can sign in with a password, the app's own way to create the first administrator (its setup
  page, or settings such as `ADMIN_EMAIL` and `ADMIN_PASSWORD`) works for one.
- The app's own database, also a PostgreSQL or other database server set up for the app, the app's requests to
  itself (such as the container health check on `127.0.0.1`), and the requests that come to the app through its
  reverse proxy. They are not outbound connections of the app.
- Inbound requests that do not depend on the provider, such as an integration API with the app's own API keys.
- Records that link to another app (a task, a booking, a contract draft, a reported problem) stay with their links;
  their status is not refreshed while the mode is on.

**The suite endpoints.** The endpoints of this contract are inbound, but they accept only the provider's access
tokens, and checking a token needs the provider's keys: an outbound request. An isolated app therefore answers them
as an app without single sign-on does (`404`). The dashboard shows it as not reachable; the other apps, for which
a `404` means an app without that feature, leave it out or say that it is not reachable. The rule is
strict and simple: an isolated app neither calls the suite nor is called through it, and its data stays in it.

**Nothing waits for later.** An email or a webhook delivery that would be made while the mode is on is not queued,
so turning the mode off does not send a backlog of old reminders. Deliveries that were already waiting in an outbox
before the mode was turned on stay there and continue after it is turned off.

**One gate in the code.** Every outbound connection of the app goes through one place that knows the mode, so that
a client added later cannot forget it:

| Stack | The gate |
| --- | --- |
| Node.js | One `fetch` function that is given to `openid-client` (its `customFetch`) and to the suite calls, and that throws in isolated mode. No other code calls the global `fetch`. |
| ASP.NET Core | `ConfigureHttpClientDefaults` adds a handler that refuses every request of every `IHttpClientFactory` client. The OpenID Connect handler is not registered, and the `IEmailTransport` is one that refuses. |
| Laravel | A global request middleware of the `Http` client that refuses every request, a mailer that refuses (not `log`, which would write the messages into the log), and log channels only to files or `stderr`. |
| Go | One `http.RoundTripper` for every outbound `http.Client` and one mail sender, both returning an error in isolated mode. |

**In the user interface.**

- The administration or settings page shows a clear notice, such as *Isolated mode: this app makes no outbound
  connections. Single sign-on, the suite features and email are off.*, naming only what the app has. Administrators
  also see a small *Isolated* badge on every page, for example next to the app's name. Both are text, not only a
  colour or an icon, in Finnish and English, readable in the light and the dark theme and by a screen reader.
- Features that would connect out are hidden, or shown turned off with the reason where an administrator would look
  for them (an email test button, the webhook page). The sign-in page has no single sign-on button.

The tests:

- With `ISOLATED_MODE=true` and every outbound setting also given (provider, dashboard, other apps, email,
  webhooks): the app starts, a person signs in with a password, and the features that connect out are hidden.
- The gate refuses a request without opening a connection (a local test server receives nothing), and no OpenID
  Connect client, mail transport or webhook sender that could connect is created or called, also by scheduled work
  (reminders, webhook deliveries, refreshing the status of linked records).
- The suite endpoints answer `404`, and an inbound API of the app's own keeps working.
- The notice and the badge are shown in both languages, and the ignored settings are logged by name.
- An invalid value stops the start, and with `false` or without the setting the app behaves as before.

### The dashboard and Keycloak

The dashboard and Keycloak are the suite itself, so they have no isolated mode: the dashboard shows nothing without
Keycloak and the apps. A suite in a closed network without internet is a different thing from isolated apps: the
apps still sign in through the suite's Keycloak and call each other inside that network. For such an installation:

- `SUITE_RELEASE_CHECK=false` stops the dashboard's only request outside the suite (GitHub's API for the
  [download page](../README.md#desktop-and-mobile-apps)).
- With `https` addresses Caddy gets its certificates from Let's Encrypt, which needs the internet; a closed network
  gives the proxy certificates of its own, and the containers trust their authority
  ([how](operating-modes.md#certificates-of-your-own)).
- The apps' email, and Keycloak's, goes to a mail server inside the network, or is left unset.

Use `ISOLATED_MODE` for an app that must not talk to anything, not even to the rest of the suite.

### Headless

An app offers a command-line tool only where it saves the user a real step, never just to have one. That is where
the same work is done again and again on new files, for example running a saved preset of CSV and Excel Toolbox on next
month's files, or making Price List Builder's PDF price list from another system's CSV export. The rules:

- **One implementation.** The calculation or conversion lives in a module without the user interface, which the
  app itself uses. The tool never has rules of its own.
- **Files in, files out.** The tool reads and writes files only: no network, no account, no server and no
  telemetry. It reads and writes the app's own formats (presets, backups, CSV, Excel, PDF) with the same checks and
  limits as the app, and refuses what the app would refuse.
- **For scripts.** Exit code 0 when it worked, 1 for input that the checks refuse (with the file, line or field on
  standard error), 2 for wrong usage. Messages in Finnish and English like the app (`--lang`), `--help` with
  examples.
- **Part of the app.** It comes in the app's own release, with the same version and licence notices, and the app's
  README shows how to use it.
- **Tests** run the tool on the app's sample files and compare the result with what the app makes from the same
  input, and check the exit codes. The tool's project has no HTTP or mail dependency.

### Checklist for a new app

The whole checklist, with data ownership and integrations, is [its own page](new-app-checklist.md). For the modes:

- A browser app starts in local mode, sends the same Content Security Policy with `connect-src 'self'` in every way
  it is served (also as a meta element), and has the real-browser test of [local mode](#local-mode).
- An app with a server reads `ISOLATED_MODE`, sends every outbound connection through one gate, shows the notice and
  the badge, and has the tests of [isolated mode](#isolated-mode).
- A desktop or mobile app makes no connections until the person sets one up, and says so in its README.
- The README says whether a [headless](#headless) tool is worth it for the app, and why.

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
- the notifications endpoint, if the app has it (as the summary endpoint, plus 400 for a bad `since`, only the
  person's own notifications, nothing before `since` or in the future, stable `id`s, a later `time` when the same
  thing needs attention again, and every `kind` of the items listed in `kinds`),
- the suite bar, if the app has it: no bell or banner without `SUITE_URL` or single sign-on, the page works when the
  dashboard is down or slow, texts escaped, and the bell's count and the banners readable in both themes and with a
  screen reader,
- the example data endpoint (403 for `POST` and `DELETE` without `admin`, adding twice replaces the set,
  removing keeps the organization's own data, and nothing is sent about example data),
- the export and import endpoints: a round trip (fill the app with varied own data, export, import into an empty
  app, export again: the documents are equal apart from `exportedAt`), 403 without `admin`, example data left out
  of the export and removed by the import, 409 `not_empty`, 400 for a newer `formatVersion` and for a broken
  reference with nothing written, users matched by email without regard to case, `urlRewrites` applied,
  `importedFrom` set and new records working after the import,
- the catalog, directory, task, task status, booking, contract draft, equipment, document and cashflow endpoints, if
  the app has them (shapes, roles, validation, idempotency, the catalog lookup by `ids`, the document status by
  `ids`, the cashflow range and stable item ids, and the source shown with the task, booking, contract, customer,
  partner, problem report or document),
- calls to other apps, if the app makes them: tokens kept on the server and refreshed, sign in again when the
  refresh fails, each app's failure on its own, and untrusted answers checked; with fakes for the provider and the
  other apps, no network,
- that `AUTH_LOCAL_LOGIN=false` turns off password sign-in and the setup page,
- going straight to single sign-on: the redirect keeps the wanted page in `next`, and the sign-in page is shown
  with a message, after sign-out (with the notice) and with the loop-guard cookie,
- that the app behaves as before when `OIDC_ISSUER` is empty,
- local mode, if the app is a browser app: the policy check and the real-browser test of [local mode](#local-mode),
- isolated mode, if the app has a server: the tests of [isolated mode](#isolated-mode).

The suite's own check, `scripts/e2e_signin.py`, signs in to every app from the dashboard's link and by opening a
deep page of the app directly, and checks that every app answers the Today feed. It skips the administrator's first-run step if it is shown, and
checks that an app set leaves the apps outside it off the dashboard and that the earlier set brings them back. It
also checks the bell's count, the notification panel and that the suite bar endpoint asks for a token, and an
administrator's message is written, shown under the top bar, dismissed and deleted.
