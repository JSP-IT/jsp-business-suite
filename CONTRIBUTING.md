# Contributing

Thank you for helping to improve JSP-IT Business Suite. Bug reports, translations, documentation and code are all
welcome.

This repository holds the suite: the Docker Compose setup, the Keycloak realm, the proxy configuration and the
dashboard. Each app has its own repository; problems inside an app belong there.

## Reporting issues

- Search the existing issues first.
- For bugs, describe what you did, what you expected and what happened, and include the version, the domain setup
  (local `*.localhost` or your own domain, HTTP or HTTPS) and the browser. `docker compose logs <service>` often
  shows the cause.
- Never include `.env`, secrets, tokens or real people's information in issues or screenshots.
- Report security problems privately as described in [SECURITY.md](SECURITY.md), not in public issues.

## Development setup

Requirements: [Go 1.27](https://go.dev/dl/), Docker with Compose and Python 3 (for the end-to-end script).

```bash
go run ./cmd/suite-portal init --port 8480 > .env
docker build -t ghcr.io/jsp-it/jsp-business-suite:0.18 .
docker compose up -d --wait proxy keycloak portal
```

Open http://localhost:8480 and sign in with `SUITE_ADMIN_EMAIL` and `SUITE_ADMIN_PASSWORD` from `.env`. Start the
apps you need too, for example `docker compose up -d documents`. `docker compose down -v` starts over from nothing.

## Before you open a pull request

```bash
gofmt -l .                          # prints nothing
go vet ./...
go test -race ./...
go run ./scripts/checklicenses      # after dependency changes: go run ./scripts/checklicenses -write
python3 scripts/e2e_signin.py --app documents -- http://localhost:8480 admin@example.com '<password>' '<new password>'
```

## Screenshots

The README pictures are in `docs/screenshots/`, and their Finnish versions with the same file names in
`docs/screenshots/fi/`. After changes to the dashboard, take them again from a test installation with every app
running (`docker compose up -d --wait`), signed in once as the administrator. One run takes both languages:

```bash
npm install --no-save playwright-core
set -a; . ./.env; set +a
node scripts/screenshots.mjs http://localhost:8480
```

`--lang fi` takes only one language and `--only dashboard.png,bell-panel.png` only some pictures. The script adds the
example data again in each language and changes the installation for a moment (the app set, a message to everyone, a
calendar subscription); its header comment tells what it puts back. Keep only the pictures that really changed.

## Guidelines

- **The integration contract** ([docs/integration.md](docs/integration.md)) is shared with every app. Changes to it
  need a new contract version and must stay compatible with the released apps.
- **The realm** in `keycloak/jsp-suite-realm.json` is imported only on the first start. Changes to it reach new
  installations only. A new app's client goes into `keycloak/upgrade.sh` too, which adds it to existing
  installations, with its roles and the roles of the default groups; describe in the changelog anything else they
  must change by hand.
- **Industry app sets:** when an app joins the suite, rebuild the industry app sets in the same change. Decide which
  sets the new app belongs to, or add a new industry, in `internal/modules/sets.go`; update `TestSetsTable` in
  `internal/modules/sets_test.go` (`TestEveryAppIsInAnIndustrySet` fails until the app is in a set), and the sets
  tables in the README and in [docs/integration.md](docs/integration.md#industry-app-sets). The set of all apps
  includes every app by itself.
- **A new app, operating mode or connection between apps** starts from the [checklist](docs/new-app-checklist.md): how the app works
  alone, which [modes](docs/operating-modes.md) it has and why, [which records it owns](docs/data-ownership.md), and
  [which connections](docs/app-connections.md) it needs. The [registry](internal/modules/registry) has the answers for every app.
- **The tables about the apps** in the README and `docs/` are made from the registry. Change it and run
  `go run ./scripts/appdocs -write`; the tests fail when they differ, when a link leads nowhere or when an app has not been assessed.
- **AI agents** find the same rules in [AGENTS.md](AGENTS.md) and [.github/copilot-instructions.md](.github/copilot-instructions.md).
- **Texts:** add every new text to both languages in `internal/i18n`. Tests check that the keys match.
- **No inline styles or scripts:** the Content Security Policy blocks them. Use classes in
  `internal/web/static/app.css` and `app.js`. The dashboard must keep working without JavaScript.
- **Privacy:** do not log tokens or personal data, and do not add external services, fonts or analytics.
- **Dependencies:** only permissively licensed modules; `scripts/checklicenses` runs in CI and keeps
  `THIRD_PARTY_LICENSES.txt` up to date. Pin image versions in `compose.yaml`.
- Update [CHANGELOG.md](CHANGELOG.md) under *Unreleased*.

## Releases

Maintainers release by updating `VERSION`, `CHANGELOG.md`, `.github/release-notes-vX.Y.Z.md` and the dashboard image
version in `compose.yaml`, merging, and pushing an annotated tag `vX.Y.Z` on `main`. The release workflow builds the
installation bundle, `SHA256SUMS`, the GitHub release and the container image.
