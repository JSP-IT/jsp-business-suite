## What changes, and for whom

## How it was tested

Tell apart what was run, what CI runs, and what has not been tried.

## Checks

- [ ] `go test ./...` passes
- [ ] New texts are in Finnish and English
- [ ] `CHANGELOG.md` has an entry, if people notice the change
- [ ] Released apps keep working with the changed contract

**For a new app, operating mode or connection between apps:**

- [ ] The [checklist](https://github.com/JSP-IT/jsp-business-suite/blob/main/docs/new-app-checklist.md) has been gone through, for both operating modes and integrations
- [ ] The registry has been updated, and `go run ./scripts/appdocs -write` has been run
- [ ] The app's own README has the same information, and its pull request is linked here
