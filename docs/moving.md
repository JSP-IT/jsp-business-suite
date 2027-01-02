# Moving a suite by copying its volumes

The usual way to move a suite is [Export and import](../README.md#no-lock-in-moving-to-another-server) on the dashboard: one file,
a check before anything changes, and links that follow to the new addresses. Use the ways of this page when

- the export is not possible, for example because Invoicing has more than 100 MB of data, or the dashboard does not start;
- the whole installation moves as it is, with its passwords and settings, to a new computer and **keeps its addresses**;
- what you have is a **copy of volumes and databases** from an installation that somebody else ran.

| | Export and import | [Copy everything](#the-same-suite-on-another-computer) | [Only the apps' data](#the-data-of-the-apps-into-another-installation) |
|---|---|---|---|
| The addresses | May change | Stay the same | May change |
| Passwords and Keycloak's settings | Not included | Included | Not included |
| The dashboard's layouts and messages | Included | Included | Not included |
| Links between the records of the apps | Follow to the new addresses | Work | Keep the old addresses |
| People | Made by the import | Included | Made by you, with the same email addresses |
| The version | The same or newer | The same | The same or newer |

The commands are for a Linux shell, in the folder where `compose.yaml` and `.env` are. Keep the old installation until you have tried
the new one, but do not let people use both.

**The copy opens everything:** it has all the records, and `.env` has the secrets. Move it over an encrypted connection, and delete it
when you no longer need it.

## The same suite on another computer

On the old computer, stop the suite and copy every volume and the settings:

```bash
docker compose stop
mkdir -m 700 copy && cp .env copy/env
for v in $(docker volume ls -q --filter label=com.docker.compose.project=jsp-business-suite); do
  docker run --rm -v "$v:/data:ro" alpine:3 tar -C /data -cf - . > "copy/${v#jsp-business-suite_}.tar"
done
ls -l copy
```

Move the folder `copy` to the new computer, into the folder of the **same version** of the installation bundle. The volumes `keycloak-db`,
`staff-db` and `projects-db` have the files of PostgreSQL, which need the same kind of processor (x64 or ARM64). Between two kinds, move these three as
dumps in the way of step 4 below; the service, database and user of Keycloak are `keycloak-db`, `keycloak` and `keycloak`. Then:

```bash
cp copy/env .env && chmod 600 .env
docker compose create
for f in copy/*.tar; do
  v=jsp-business-suite_$(basename "$f" .tar)
  docker run --rm -i -v "$v:/data" alpine:3 sh -c 'find /data -mindepth 1 -delete; tar -C /data -xpf -' < "$f"
done
docker compose up -d
```

Point the names in your DNS to the new computer. People sign in with the same passwords.

## The data of the apps into another installation

The new installation has its own addresses, secrets, Keycloak and people. Only the contents of the apps move. Each app remembers who a person
is in the old Keycloak, and refuses the same email address from another one. The steps below remove that mark, so that the first sign-in
joins the person to their earlier account by the verified email address.

1. Install the suite as in [Running it for your organization](../README.md#running-it-for-your-organization), with the same version or a newer
   one. Sign in once as the administrator to see that it works. **What is in the apps of the new installation is replaced.**
2. Stop the apps, but leave the proxy, Keycloak and the databases running:

   ```bash
   docker compose stop
   docker compose up -d --wait keycloak staff-db projects-db
   ```

3. Fill the volumes of the apps that you move. An archive has the files of the volume at its root, as the ones made above. Leave out
   `keycloak-db`, `portal-data`, `proxy-data` and `proxy-config`: they belong to the installation itself. `staff-db` and `projects-db` are databases
   and come in the next step.

   ```bash
   for name in documents-data contracts-data invoices-data; do      # the ones that you have
     docker run --rm -i -v "jsp-business-suite_$name:/data" alpine:3 \
       sh -c 'find /data -mindepth 1 -delete; tar -C /data -xpf -' < "copy/$name.tar"
     # Forget who the people were in the old Keycloak. The output tells the file, the table and the number of people.
     docker run --rm -i -v "jsp-business-suite_$name:/data" node:26-alpine node --no-warnings - <<'E'
       const { DatabaseSync } = require('node:sqlite'), { readdirSync, readFileSync, statSync } = require('node:fs');
       for (const name of readdirSync('/data', { recursive: true })) {
         const file = `/data/${name}`;
         if (!statSync(file).isFile() || !readFileSync(file).subarray(0, 15).equals(Buffer.from('SQLite format 3'))) continue;
         const db = new DatabaseSync(file);
         for (const t of db.prepare("SELECT name FROM sqlite_master WHERE type = 'table'").all())
           for (const c of db.prepare(`PRAGMA table_info("${t.name}")`).all())
             if (/^oidc_?subject$/i.test(c.name)) console.log(name, t.name, db.prepare(`UPDATE "${t.name}" SET "${c.name}" = NULL`).run().changes);
         db.close();
       }
   E
   done
   ```

4. Staff Manager and Project Management use PostgreSQL. Bring them as dumps. From an old installation that still runs you get them with:

   ```bash
   docker compose exec -T staff-db pg_dump -U staffmanager -Fc staffmanager > copy/staff.dump
   docker compose exec -T projects-db pg_dump -U projectmanagement -Fc projectmanagement > copy/projects.dump
   ```

   In the new installation:

   ```bash
   restore() {  # the service, the name of the database and its user, the file
     docker compose exec -T "$1" dropdb -U "$2" --maintenance-db=postgres --force --if-exists "$2"
     docker compose exec -T "$1" createdb -U "$2" --maintenance-db=postgres "$2"
     docker compose exec -T "$1" pg_restore -U "$2" -d "$2" --no-owner --no-privileges --exit-on-error < "$3"
     docker compose exec -T "$1" psql -U "$2" -d "$2" -c 'UPDATE users SET oidc_subject = NULL'
   }
   restore staff-db staffmanager copy/staff.dump
   restore projects-db projectmanagement copy/projects.dump
   ```

5. Start everything with `docker compose up -d`. Each app brings its database to its own version.
6. Add the people in Keycloak with **the same email addresses** as before, mark the addresses as verified, and choose their
   [groups](../README.md#people-groups-and-roles), before they sign in. A person with another address gets a new, empty account.
7. Check the counts, a few records and files, and that an ordinary person sees only what they should.

Links that the apps have saved to each other's records have the old addresses, and only Export and import can change them.
