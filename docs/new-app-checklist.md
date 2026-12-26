# Checklist for a new app

Every new app of the suite, and every new connection between apps, goes through this **before** it is registered. The result is
written in the [registry](../internal/modules/registry), from which the tables of the README and `docs/` are made. The
tests fail for an app in `internal/modules/modules.go` that has not been assessed.

Read first: [operating modes](operating-modes.md), [data ownership](data-ownership.md),
[how the apps work together](app-connections.md) and the [integration contract](integration.md).

**The default for a shared business app:** a server app that works alone, owns its records on the server, has isolated mode and an
appropriate place in the suite. No offline editing and no synchronization. Everything else needs a reason. "Not supported" with
a reason is a complete answer.

## Operating modes

- [ ] Independent operation verified: the main work is done without the dashboard, Keycloak and the other apps
- [ ] Deployment model documented
- [ ] Supported operating modes declared, each with its reason
- [ ] Default operating mode documented
- [ ] Network requirements documented, the internet and the local network separately
- [ ] Authentication requirements documented
- [ ] Data ownership documented: which records the app owns, and nobody else does
- [ ] Offline requirements assessed
- [ ] Synchronization requirements justified, or none
- [ ] Isolated Mode assessed: every outbound connection goes through one gate
- [ ] Headless Mode assessed
- [ ] Backup and recovery documented, and tried
- [ ] Suite integration level documented
- [ ] Application README updated: `## Operating Modes and Deployment Options`
- [ ] Compatibility matrix updated: `go run ./scripts/appdocs -write`
- [ ] Applicable automated tests implemented
- [ ] Registry validation passed: `go test ./...`

## Integrations

- [ ] Existing integration opportunities reviewed. None is a good answer: do not invent one
- [ ] Incoming integrations documented
- [ ] Outgoing integrations documented
- [ ] Data ownership defined for every record that moves
- [ ] API requirements documented in the integration contract
- [ ] File-based integrations documented
- [ ] Authentication requirements documented
- [ ] Network requirements documented
- [ ] The link back is first in the header and always `← Business Suite`, also on a phone
- [ ] The app follows the language of the dashboard, and its own switch changes the whole suite: [Language](integration.md#language)
- [ ] The app has a Finnish and an English name, and the other apps know both: [Names](integration.md#names)
- [ ] Signing out signs the person out everywhere: [Sign-out from Keycloak](integration.md#sign-out-from-keycloak)
- [ ] Offline behavior assessed
- [ ] Isolated Mode behavior assessed
- [ ] Synchronization requirements justified, or none
- [ ] Integration matrix updated: `registry/integrations.json`, then `go run ./scripts/appdocs -write`
- [ ] Application README updated: `## Integrations with other JSP-IT applications`
- [ ] Applicable integration tests implemented at both ends, with duplicates, refusals and a missing app
- [ ] Documentation validation passed: `go test ./...`

## How to register

1. Add the app to `All` in `internal/modules/modules.go`.
2. Copy the entry of a similar app in `internal/modules/registry/apps/` and answer every field for the **released** version. Something that is
   made but not released has `since` with the coming version; it is then shown as 🔜 and not as supported.
3. Name the tests that prove it. Without a test, the status is `not_verified` or `partial`.
4. Add the connections to `internal/modules/registry/integrations.json`, or say in `no_integrations` why there are none.
5. Run `go run ./scripts/appdocs -write` and read what it wrote.
6. Follow the rest of [Adding an app to the suite](../README.md#adding-an-app-to-the-suite).

A planned app is not registered. It belongs to [planned apps](data-ownership.md#planned-apps) or
[potential future integrations](app-connections.md#potential-future-integrations).
