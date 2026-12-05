---
name: deploy
description: Operate altune's backend and web deploys on the shared VM - unstick a deploy, check that prod follows a green staging, release or roll back a commit by hand, clear a failed migration, and keep staging, overseer and the web app wired right. Use for a deploy that is red, pending or wrong, a rollback, a staging env change, overseer showing source_down or token errors, or a web release. Not for why a track failed to download (acquisition-debug) or for OCI resources outside the cost grant (oci).
---

# Deploy

Prod and staging share one VM. The deploy workflows run on the self-hosted `host` runner and ssh in as `ubuntu@altune.duckdns.org` with a key file on the runner, so they need no SSH or `DEPLOY_*` Actions secrets; by hand, reach it with the same login. The checkout is `~/altune`; every command below runs from `~/altune/services/go-api` unless it says otherwise. Env files live only on the VM: `.env.production` and `.env.staging`, templated by `../.env.example` (the settings a person must set, generated from `config.go`) and `deploy/.env.staging.example`; `PUBLIC_HEALTH_URL` is read by the deploy scripts and is listed only in the latter, so add it to `.env.production` by hand.

| Tier | URL | Containers |
|---|---|---|
| prod | `https://altune.duckdns.org` | `altune-go-api-{blue,green}`, `altune-overseer`, `altune-redis`, `altune-caddy` |
| staging | `https://altune-staging.duckdns.org` | `altune-staging-go-api-{blue,green}`, `altune-staging-overseer`, `altune-staging-redis`; its database is in `altune-pg` (below) |
| in-house Postgres | none (no host port) | `altune-pg`, project `pg`, own network `altune-pg` at 172.30.0.2 |

Prod acts (a prod `release.sh`, `rollback.sh`) run without a human yes (operator decision, 2026-09-27): release to prod only after the same sha is green on staging, and roll back on a failed prod smoke.

Read the sibling for its branch:
- [staging.md](staging.md) when creating or changing the staging tier, its env, or its one-way data copy from prod, and the nightly auth drift check.
- [overseer.md](overseer.md) when overseer shows `source_down`, `STALE` cost, a token log line, or needs its principal set up.
- [web.md](web.md) when releasing, rolling back or turning off the web app.

## 1. Read where the release stands

The repo is on the self-hosted Gitea now (remote `gitea`, CLI `forge`, the gh-shaped wrapper). Gitea Actions reads `.gitea/workflows/` and ignores `.github/workflows/` once that folder exists, and it holds `precheck.yml`, `deploy.yml`, `deploy-web.yml` and `staging-sync.yml`, among others. `.github/workflows/` holds only the iOS release, which needs GitHub's macOS runner. GitHub is otherwise a read mirror of `main`, pushed by `github-mirror.yml`; Gitea holds the source and the issues. Every script a workflow runs lives in a job folder under `scripts/` (`check`, `release`, `runner`, `ops`). `deploy.yml` releases staging, smokes it, then releases prod. It runs only when started by hand (`workflow_dispatch`), so a merge to `main` never releases. The by-hand path in section 2, `deploy/release.sh <tier> <sha>` on the VM, stays for reruns and rollbacks.

Where `main` stands, and what the VM runs:

```bash
git fetch gitea main && git log -1 --format='%h %s' gitea/main
forge run list --branch main -L 5          # precheck and deploy runs
ssh ubuntu@altune.duckdns.org 'cd ~/altune && git log -1 --format=%h'
```

Done when: you can name the sha on `main` and the sha each tier runs.

## 2. Move it forward

- **The staging proof**, with nothing after it, is the only gate: `deploy.yml` and `deploy-web.yml` go on to prod only after the staging smoke passes, and by hand run the prod line below only once staging passed its smoke for the same sha.
- **Red staging smoke**: prod is untouched; fix forward.
- **A rerun or a re-check**, by hand on the VM:

  ```bash
  bash deploy/release.sh staging <sha>
  bash deploy/smoke.sh https://altune-staging.duckdns.org altune-staging-overseer <sha>
  bash deploy/release.sh prod <sha> https://altune.duckdns.org
  ```

Done when: `curl -s https://<tier-host>/health` reports the sha you meant to ship.

## 3. Roll back

- Prod go-api: `bash deploy/rollback.sh` flips Caddy to the previous colour, health-gates it and stops the bad one. `blue-green.sh` already reverts on a post-flip health failure.
- Overseer, either tier: release the prior sha. It holds no schema.
- Staging: `bash deploy/release.sh staging <prior-sha>`.
- A migration: no automatic schema rollback. Restore the pre-migration snapshot with `bash deploy/ops/restore-snapshot.sh <staging|prod> <dump file>`, or undo it by hand with `psql`. A release of a sha from before `deploy/ops/` existed leaves the VM checkout without that folder, so release a newer sha, or `git -C ~/altune checkout` one, before you run an ops tool.

Done when: `/health` reports the prior sha and `bash deploy/smoke.sh` passes for that tier.

## 4. Clear a failed migration

Both tiers apply `migrations/*.sql` once each, tracked in `schema_migrations`. A failure stops the release with the live colour still serving. A `CONCURRENTLY` index build that fails leaves an INVALID index that `IF NOT EXISTS` skips on the retry. Drop it first:

```bash
U=$(grep -E '^MIGRATE_DATABASE_URL=' .env.migrate.production | head -1 | sed -E 's/^MIGRATE_DATABASE_URL=//')
psql "$U" -c "SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid;"
psql "$U" -c "DROP INDEX CONCURRENTLY <invalid index>;"
```

Done when: the query returns no rows and the release is re-run green.

## Database roles

The database is hosted Supabase, so two logins reach it:

| Login | Held in | Used by | Can |
|---|---|---|---|
| `postgres.<ref>` (the migrator, owns every table) | `MIGRATE_DATABASE_URL` in `.env.migrate.production` / `.env.migrate.staging` (mode 600, outside every compose `env_file`) | `prod-migrate.sh`, `staging.sh`, `restore-snapshot.sh`, `staging-sync.sh`, snapshots | DDL |
| `altune_app.<ref>` (BYPASSRLS, owns nothing) | `DATABASE_URL` in `.env.production` / `.env.staging`; the same URL waits in `.env.migrate.<tier>` as `APP_DATABASE_URL` until switched | go-api and its cmd tools | SELECT, INSERT, UPDATE, DELETE; no DDL, no TRUNCATE, no `schema_migrations` |

Migration `052_app_role_grants.sql` gives the app role its rights and default privileges for future tables, turns RLS on, and takes every right from `anon` and `authenticated`. A migration that creates a table needs nothing extra: default privileges cover the app role, and RLS has no policy for the web roles.

```bash
bash deploy/ops/db-role.sh create <staging|production>    # once per tier: role, password from openssl rand, URL stored in .env.migrate.<tier>
bash deploy/ops/db-role.sh switch <staging|production>    # DATABASE_URL -> app role; backup .env.<tier>.bak-approle-<stamp> keeps the old line commented out; then release the running sha
bash deploy/ops/db-role.sh check <staging|production>     # after every deploy: app URL is not the migrator, DDL and TRUNCATE are refused, no web role holds a table privilege
bash deploy/ops/db-role.sh unswitch <staging|production>  # roll back: restore the old DATABASE_URL from the newest backup, then release
bash deploy/ops/db-role.sh drop <staging|production>      # roll back further: revoke and drop the role (refused while the app env uses it)
```

Order on a tier: `create` first (it also applies the grants file, which turns RLS on and revokes the web roles, so it changes the tier's security state as well as adding the role, and is safe before or after the deploy that records 052), then release; `switch` only after a release that carries the `auth_user_ids` queries, then release again. `staging.sh` and `prod-migrate.sh` stop with "not found" until `.env.migrate.<tier>` exists, so run `create` on both tiers before the first deploy that carries them. A snapshot restore brings back the grants and RLS state of its day: run `db-role.sh create <tier>` and `check <tier>` after it.

Rotate the app password with `ALTER ROLE` as the migrator, then update `APP_DATABASE_URL` and the app env together and release. Delete stale `.env.*.bak-*` copies once the new role has run a day.

## In-house Postgres (staging only, #4088 phase 1)

One Postgres 17 container, `altune-pg`, in its own compose project (`deploy/compose.postgres.yml`, image built from `deploy/postgres/`: a pinned `postgres:17.6` plus a pinned WAL-G). A release never recreates it. It publishes no port: only containers on the docker network `altune-pg` and the VM itself (the bridge address 172.30.0.2) reach it, and `pg_hba.conf` lets only the tier roles in, each into its own database. The superuser has no TCP login; it works through `docker exec` only. Memory is capped at 512 MB, 0.5 CPU.

One database and owner/app role pair per tier: `altune_staging`, `altune_staging_owner` (the migrator, in `.env.migrate.staging`), `altune_staging_app` (go-api, `db-role.sh` makes it from `APP_ROLE=` in the migrator file). Secrets live in `~/altune-pg/` (mode 700): `pg.env` (superuser) and `oci.env` (the bucket key of the IAM user `altune-pg-backups`, whose policy reaches only the bucket `altune-pg-backups`).

| Tool (`bash deploy/ops/<tool>` from `~/altune/services/go-api`) | Does |
|---|---|
| `pg-up.sh <staging\|prod>` | builds and starts the cluster, creates the tier's owner role and database (`altune_prod`, `altune_prod_owner` for prod), writes `.env.migrate.<staging\|production>.pg`; after a recreate of the container (new image or config) it takes a fresh base backup, because the restore drill fails until one exists (#4103); safe to rerun |
| `pg-move.sh check prod` | read-only rehearsal of the prod move, before anything stops: runs go-api's own config validation (`api check-config`, in the image built from this checkout) on the would-be prod env (`.env.production` with the app role's URL and the auth URLs of `~/altune-gotrue/prod.env`), opens a TLS connection to `altune_prod` and checks a plaintext one is refused, opens and rolls back the real exported snapshot of the old database, says what the move would do and which go-api colours still run |
| TLS on `altune-pg` | `pg-up.sh` creates a self-signed key and certificate (EC P-256, CN `altune-pg`, 10 years) once in the docker volume `altune-pg-tls` (key mode 600, owner postgres; outside the repo and the data directory) with an `ssl.conf` the image's `postgresql.conf` includes. The prod roles are `hostssl` in `pg_hba.conf`; staging roles take either. URLs written for the tiers say `sslmode=require` (encrypts; it does not authenticate the server, which is what go-api's rule asks for). Renewal: `pg-up.sh` regenerates the certificate when under 60 days remain and reloads the server; a lapse breaks no client, since `require` ignores expiry. Rerun `pg-up.sh prod` at least yearly |
| `pg-move.sh move prod` | the prod move (#4206). Over a copy left by an earlier attempt it drops and recreates `altune_prod` (and drops the app role whose URL the rollback lost) after the new dump succeeds, only when neither env file points at the cluster, no go-api colour runs and GoTrue is stopped (`restarting` counts as running); otherwise it refuses. Refuses unless no prod go-api colour runs, holds `~/.altune-staging.lock` so no release starts, dumps `public` and `auth` from one read-only snapshot, restores into `altune_prod`, compares every table count and a digest of users, identities, sessions and refresh tokens, then runs `db-role.sh create/switch/check production`; prints the timing. It drops an empty `auth` schema a dark GoTrue run left, only with GoTrue stopped and no users, sessions or refresh tokens in it. Nothing is written to Supabase. `pg-move.sh rollback prod` restores the env files |
| `gotrue-up.sh <staging\|prod>` | prod uses `deploy/gotrue/prod.env.example`, container `altune-prod-gotrue`, Compose project `auth-prod`, role `altune_prod_auth`, its own signing key, `https://altune.app/auth/v1`. Staging sign-in: creates `~/altune-gotrue/staging.env` from `deploy/gotrue/staging.env.example` with a new signing key (first run), applies `deploy/gotrue/auth-role.sql` (the `altune_staging_auth` role, `auth` ownership, SELECT for the owner role), recreates the `altune-staging-gotrue` container and waits for healthy; safe to rerun, and rerun it after any restore. Details in `staging.md`, "Sign-in: self-hosted GoTrue" |
| `gotrue-check.sh <staging\|prod> [url]` | read-only, also asks that `/auth/v1/admin/users` answers 404: `/auth/v1/health`, `/settings` (sign-up off, Google on, autoconfirm off), the JWKS (ES256 keys only, no private part), a CORS preflight that must allow the `apikey` header, and, on the VM, the session limit read from the container; exit 1 names each wrong setting |
| `auth-check.sh <staging\|prod> [url]` | read-only check of the sign-in routes go-api serves itself once `/auth/v1` is switched to it: JWKS (ES256 only, no private part), the client error shape, a bearer required on `/user`, a CORS preflight that allows `apikey`, `/auth/v1/admin/users` answering 404. Steps and rollback in `auth-cutover.md` |
| `pg-probe.sh` | before the first `pg-up.sh`, or after any change of bucket, key or WAL-G version: puts, lists, gets and removes a 40 MiB object and round-trips one WAL segment under `probe/<stamp>/`, with `WALG_BIN=<wal-g binary>`. A failure means this tool does not work against the bucket; switch to pgBackRest (#4088) |
| `pg-move.sh move staging` | one time: copies `public` and `auth` from the old Supabase staging database (read-only dump in a mode-600 temp file, deleted after), checks row counts, swaps the env files (old ones kept as `*.bak-pg-<stamp>`), then `db-role.sh create/switch/check`. `pg-move.sh rollback staging` puts the old env files back; release afterwards. A rerun after a late failure finds the tables already restored, checks them against the source and resumes from the env swap; if the counts differ it stops and names them. The source must not be a newer Postgres minor than the cluster image (a 17.12 source failed to restore into 17.6 with `unrecognized parameter "pg_attver"`); the move then stops loudly and leaves the env files alone |
| `pg-backup.sh dump <staging\|prod>` / `pg-backup.sh base` (the nightly workflow runs both tiers; the base backup is cluster-wide) | nightly `pg_dump` with a row-count manifest (2 kept) / weekly WAL-G base backup (2 kept). WAL is archived continuously by the server itself |
| `pg-restore-drill.sh <staging\|prod>` | restores the newest dump and the newest base backup plus WAL into throwaway containers (archiving off) and compares row counts; fails by name on a missing dump, base backup or WAL segment |
| `pg-monitor.sh check staging` | disk free, `pg_wal` size, WAL archive backlog and failure, base backup age, dump age; exit 1 names each |
| `pg-monitor.sh facts staging <file>` | the same three disk and backup readings as one JSON file, written atomically (temp file, then rename) with the same limits; an unreadable fact is `null`, never a date. Run every 30 minutes by `ops/systemd/altune-vm-facts.timer`, with the `~/.altune-staging.lock` flock the workflow uses |

`pg-backup.yml` (03:30 UTC nightly, plus the base backup and the drill on Sundays) and `pg-monitor.yml` (hourly) run them over ssh. **They only go red: nobody is emailed or paged.** A red `pg-monitor` run is the alert, so look at the Actions tab.

go-api also reads `pg_wal` size, the `.ready` backlog and the archiver's last result itself when `POSTGRES_HEALTH_ENABLED=true` (off by default; set it only where the database is the in-house cluster). Overseer shows them as the `postgres` bucket (`GET /observe/postgres`; with the flag off the route answers `enabled: false` and the bucket reads "monitor off", live and OK), and go-api's alert monitor raises `postgres_wal_size` (over 512 MiB), `postgres_archive_backlog` (over 3 segments), `postgres_archiver_failing` and `postgres_unreadable` (3 failed reads in a row). The alerts use the existing notifier, so with no `RESEND_API_KEY` or `ALERT_WEBHOOK_URL` they are an `alert.signal` log line. Disk free, base backup age and dump age are not readable from SQL: the timer above writes them to `~/altune-vm-facts/vm-facts.json`, the staging overseer mounts that folder read-only and shows them as the `vmstorage` bucket. See "VM storage bucket" in `overseer.md`; `pg-monitor.yml` stays as the red-run check.

The app role reads the WAL directory through `altune_pg_health`, a login-less role that `pg-up.sh` creates with `EXECUTE` on `pg_ls_waldir()` and `pg_ls_archive_statusdir()` only; `db-role.sh create` makes the app role a member. A cluster provisioned before this change needs `pg-up.sh staging` and `db-role.sh create staging` run once more, otherwise the health read is refused and `postgres_unreadable` fires.

When `pg-monitor` goes red:
- `WAL archive lag` or `pg_wal holds`: archiving is stuck, and WAL piles up on the VM disk. `docker logs altune-pg --tail 50` shows the failing `wal-g wal-push`. Fix the cause (bucket key, network), and the backlog drains. Do not delete anything in `pg_wal`.
- `disk`: free space is under 3 GB; find out why before the cluster stops.
- `base backup` or `dump` too old: run the tool by hand and read its error.

Things the move and the image handle that are easy to forget: `pg_dump` of two schemas carries no extensions, so `pg-move.sh` installs `pg_trgm`, `uuid-ossp` and `pgcrypto` in the schema each has on the old database before restoring; the dump's `CREATE SCHEMA public` fails once on a new database, which is expected and filtered out; the roles are cluster-wide, so each tier names its own app role with `APP_ROLE=` in its migrator env file (`pg-up.sh` writes it), and `db-role.sh` falls back to `altune_app` without that line; the stock postgres image has no CA bundle, so the Dockerfile copies one in (without it WAL-G retries every S3 call silently and hangs); the WAL-G build needs `WALG_S3_ENABLE_VERSIONING=disabled` because OCI answers its bucket-versioning probe with an error it retries on.

Known limits of phase 1:
- `auth` is a frozen copy of Supabase staging's `auth` schema, taken at the move. Staging still signs in through the Supabase staging project, so an account created there after the move is missing from `public.auth_user_ids`; the hourly deleted-identity erasure job then removes that account's playback queue, search history, favourites and client events, and `staging-sync.sh` cannot map it. Create no new staging accounts until phase 2 moves sign-in too, or reload by hand (re-run the move on a fresh database), which replaces everything staging wrote to the in-house database since the move with a copy of the Supabase staging project.
- Stop staging writes while moving: the count check compares the copy with the live old database, so any write on Supabase staging during a move makes it stop with "row counts differ". If a move stops after a failed restore, it refuses to resume and prints the `ALTER DATABASE ... RENAME TO` step that keeps the half-restored copy aside; run `pg-up.sh staging` to get an empty database and move again. Dropping an aside copy needs a person's yes.
- `db-role.sh` rewrites the role name only in migration 052's grants. Migrations that grant to `altune_app` by name (054, 064) do nothing on a cluster where the app role has another name; default privileges cover new tables the owner creates.
- `pg-up.sh staging` must have run before a staging release of this change, or `staging.sh` stops on the missing `altune-pg` network.

Backup layout in the bucket `altune-pg-backups` (OCI Object Storage, ca-montreal-1, S3 compatibility API, path style): `wal-g/cluster/{wal_005,basebackups_005}` and `wal-g/cluster/dumps/<tier>/<stamp>.{dump,counts}`. The key never needs a prod path: prod's dumps sit under `dumps/prod/` and its WAL and base backups are the cluster's, once the prod move (#4206) has run.

Restoring by hand: `pg-restore-drill.sh` shows the steps, and the one-liner for a dump is `docker exec -u postgres altune-pg bash -c 'wal-g st cat dumps/staging/<stamp>.dump | pg_restore --no-owner -d <db>'`.

Roll staging back to Supabase: `bash deploy/ops/pg-move.sh rollback staging`, then `bash deploy/release.sh staging <sha>`. Leave `altune-pg` running: `compose.staging.yml` still joins its network, and `staging.sh` fails with "docker network altune-pg is missing" when it is gone.

## Switches

Set in the tier's env file, then release the running sha again so go-api picks it up.

- `ACQUISITION_PAUSED=true` pauses acquisition.
- `DISABLED_JOBS=acquisition prune,stream recovery` turns jobs off. An unknown name fails startup.

## Cookie jar folder

go-api and staging bind-mount the folder `~/altune/cookies`, not a file, so yt-dlp's renewed cookies can replace `cookies.txt` in place. The mount has `create_host_path: false`, so a missing folder fails `compose up` and the deploy script stops there under `set -e`. Run this once on the VM before the first deploy that mounts it, and again if the folder's modes drift:

```bash
cd ~/altune/services/go-api && bash deploy/ops/cookie-jar-dir.sh
```

It moves an old `~/altune/cookies.txt` into the folder. The VM user (uid 1001) is not in go-api's group (gid 1000), so it hands the folder over as root in a go-api image already on the VM (`--pull never --network none -u 0`, no sudo): the folder becomes yours with go-api's group at 2770, so setgid keeps every file go-api writes in that group, and the jar becomes 0660. It then checks as go-api's own user that it can read the jar and replace files in the folder. With no go-api image on the VM it fails rather than pull one. It never prints the jar. Every check runs before anything is touched. `bash deploy/ops/cookie-jar-dir.sh <export>` also drops in a new jar and `--rollback` undoes it; the acquisition-debug skill says how, and why that is the only way to do it.

## VM tools

- `supabase`: logged in, for staging Supabase project ops.
- `scripts/ops/duckdns` (from the repo root, `~/altune`): A and TXT records for `*.duckdns.org`, which serve the whole VM, not go-api; `scripts/ops/duckdns help` lists commands. New subdomains are made on the duckdns.org site.
- Script self-tests: `bash deploy/__tests__/<script>.test.sh` or `bash deploy/ops/__tests__/<script>.test.sh` from `services/go-api`, or `bash client/deploy/__tests__/<script>.test.sh` for the web and OTA releases.
