# Instructions for GitHub Copilot and other AI agents

JSP-IT Business Suite: the dashboard (Go, `cmd/`, `internal/`), the Docker Compose installation, Keycloak's realm and the common
rules of all the apps. Each app has its own repository under https://github.com/JSP-IT and works without this one.

## Before you start

- A new app, a new operating mode, or a new connection between apps: read [docs/new-app-checklist.md](../docs/new-app-checklist.md) and answer it **before**
  writing code. Then [operating modes](../docs/operating-modes.md), [data ownership](../docs/data-ownership.md),
  [how the apps work together](../docs/app-connections.md) and the [integration contract](../docs/integration.md).
- Look at what exists, and extend it. Do not make a second version of a document, list, issue or pull request.

## Architecture rules

1. **Every app works alone,** without the dashboard, Keycloak, the other apps or a cloud service. Working alone does not mean working offline.
2. **An app has only the operating modes that its work gives a reason for.** Do not add offline use, a server, a command-line tool, a service
   worker or a PWA only to make the apps alike. "Not supported", with the reason, is a good answer.
3. **A new shared business app** is a server app with isolated mode and an appropriate place in the suite, without offline editing.
4. **Every record has one owner.** The others keep an identifier and a link, or a deliberate snapshot. No common database, and no app reads
   another's tables.
5. **No synchronization by default:** no two-way copying, background replication, "the last one wins", CRDT, event sourcing or message broker. A
   documented need and a separate decision come first.
6. **Submissions between apps** are started by a person, checked by the receiver with that person's rights, carry an idempotency key, never
   overwrite a newer version, and show how they went. A missing app never loses anybody's work.
7. **`ISOLATED_MODE=true`** closes every outbound connection of a server app through one gate, and never weakens the sign-in. A closed network for the
   whole suite is a different thing: there the apps still talk to each other.
8. **Local mode** means that nothing leaves the browser: `connect-src 'self'` and a real-browser test. It does not promise offline.
9. **A desktop or phone app needs no server of its own to use another app's interface.** The connection is optional and off until the person sets it up;
   Stock Counter with Equipment Checkout is the model.
10. **Integrations are optional.** Do not invent one to fill a table: "none" is a good answer.
11. No telemetry, analytics, CDNs or web fonts.

## What is said in public must be true

- `internal/modules/modules.go` lists the apps, and `internal/modules/registry/` has their operating modes, data and connections. The tables of the README and
  `docs/` between `<!-- appdocs:… -->` comments are **generated**: change the registry and run `go run ./scripts/appdocs -write`. Never edit them by hand.
- "Supported" means that the **released** version does it and a named test shows it. Made but not released: `since` with the coming version. Not
  tested: `not_verified`. A goal in an issue is not evidence.
- Keep the two subjects apart: operating modes tell where an app runs and keeps its data, integrations tell what the apps exchange. The mode table has no column for
  interfaces.
- Do not register planned apps. They are in [data ownership](../docs/data-ownership.md#planned-apps) and among the
  [potential integrations](../docs/app-connections.md#potential-future-integrations).
- Never report a test as passed that was not run.

## Working in this repository

```bash
gofmt -l . && go vet ./... && go test ./...   # the tests also check the generated tables, the counts and the links
go run ./scripts/checklicenses                # after dependency changes; only permissive licences
docker compose config --quiet                 # after changes to compose.yaml (needs .env)
```

- Every text in `internal/i18n` in Finnish and English. Accessible, light and dark theme, works without JavaScript, no inline styles or scripts.
- Changes to the integration contract stay compatible with the released apps.
- No secrets, tokens or personal data in code, logs, tests, issues or pictures.
- Update `CHANGELOG.md` under *Unreleased*, in words that help the one who uses the suite.
- Work in a feature branch and open a pull request. Do not merge, tag or deploy. No `Co-authored-by` or AI attribution lines in commits.
- A change that needs several repositories gets a pull request in each; say which must be merged first.
