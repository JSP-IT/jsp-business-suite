Four apps open files from two applications outside the suite. A quotation, the minutes of a meeting and the corrective actions of a security review start from a file that a person has approved, and a person checks them again before anything is made.

## Added

- **From a customer's request to a quotation.** AI Workflow Toolkit 0.4.0 writes a proposal of a customer's message, a person corrects and approves it there, and Quotation Calculator opens the file as a draft. It has no prices until a person gives them.
- **From the notes of a meeting to its minutes.** Meeting Minutes opens a draft from AI Workflow Toolkit in the same way: topics, decisions and action items. Names become people only when a person chooses them.
- **From a security review to corrections.** Security Audit Toolkit saves the corrective actions of a review to a file. Project Management makes a project of them, with a task for each that links to its risk, and Business Checklists makes a checklist for smaller corrections. The same action is not made twice.

Nothing is connected: there is no address, secret or setting, nothing is sent back, and the apps work the same without the other two applications. The [README](https://github.com/JSP-IT/jsp-business-suite#files-from-applications-outside-the-suite) tells where each file is opened.

## Changed

- Business Checklists 0.11, Meeting Minutes 0.13, Project Management 0.3, Quotation Calculator 0.15 and Keycloak 26.8.4-2.

## How it has been tried

- 71 journeys walk through most of the paths of every app and every connection in a real browser, as five people with different roles. Run them yourself in a test installation with `scripts/journeys.sh`.
- The files were also made in the two other applications themselves, in English and in Finnish, and opened in the suite. For the quotations and the minutes a small language model wrote the proposals. Such a model makes mistakes, which is why a person checks each proposal.

## Update

From 0.22, take a backup, download the new bundle below, copy your `.env` into its folder and run there:

```bash
docker compose pull
docker compose up -d
```

There are no new apps, addresses or settings. The apps update their own databases at the start. From 0.20 or 0.21, run also `docker compose exec keycloak bash /opt/keycloak/data/import/upgrade.sh`. From older versions, see the [README](https://github.com/JSP-IT/jsp-business-suite#backup-restore-and-upgrades).

## Install

Download `jsp-business-suite-v0.23.0.tar.gz` (or `.zip`) below, unpack it and run in its folder:

```bash
cd jsp-business-suite-v0.23.0
docker run --rm ghcr.io/jsp-it/jsp-business-suite:0.23 init > .env
docker compose up -d
```

Then open http://localhost:8480 and sign in as `admin@example.com` with the `SUITE_ADMIN_PASSWORD` from `.env`. Choose what your business does, or skip to see every app. To look around, choose **Example data** on the dashboard and add example data to the apps. See the README for a public installation with your own domain.

Container image: `ghcr.io/jsp-it/jsp-business-suite:0.23.0` (also `:0.23`), for `linux/amd64` and `linux/arm64`.

Check the download with `sha256sum -c SHA256SUMS --ignore-missing`.
