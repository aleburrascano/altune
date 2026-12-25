---
name: deploy
description: Operate altune's backend and web deploys on the shared VM - unstick a deploy, check that prod follows a green staging, release or roll back a commit by hand, clear a failed migration, and keep staging, overseer and the web app wired right. Use for a deploy that is red, pending or wrong, a rollback, a staging env change, overseer showing source_down or token errors, or a web release. Not for OCI resources outside the cost grant (oci).
---

# Deploy

Prod and staging share one VM. The deploy workflows run on the self-hosted `host` runner and ssh in as `ubuntu@altune.app` with a key file on the runner, so they need no SSH or `DEPLOY_*` Actions secrets; by hand, reach it with the same login. The checkout is `~/altune`; every command below runs from `~/altune/apps/api` unless it says otherwise. Env files live only on the VM: `.env.production` and `.env.staging`, templated by `../.env.example` (the settings a person must set, generated from `config.go`) and `deploy/.env.staging.example`; `PUBLIC_HEALTH_URL` is read by the deploy scripts and is listed only in the latter, so add it to `.env.production` by hand.

| Tier | URL | Containers |
|---|---|---|
| prod | `https://altune.app` | `altune-go-api-{blue,green}`, `altune-overseer`, `altune-redis`, `altune-caddy` |
| staging | `https://staging.altune.app` | `altune-staging-go-api-{blue,green}`, `altune-staging-overseer`, `altune-staging-redis`; its database is in `altune-pg` (below) |
| in-house Postgres | none (no host port) | `altune-pg`, project `pg`, own network `altune-pg` at 172.30.0.2 |

`altune-caddy` writes one line per request to `/var/log/caddy/access.log` (volume `caddy-logs`, rolls at 10 MiB): time, status, `host`, `ua_family` and a coarse `route` (updates, auth, api, web) only, no path, query, address or header. Caddy gzips rolled files, so count over all of them: `docker exec altune-caddy sh -c 'cat /var/log/caddy/access.log; zcat /var/log/caddy/access-*.log.gz'  | jq -r .host | sort | uniq -c`. Ten 10 MiB files must cover the 14 day gate at the real volume; check the oldest line's `ts` before trusting a zero. It is the evidence for cutting a duckdns name.

A host cron runs `scripts/ops/uptime/check.sh` every 5 minutes: the health check and the sign-in journey (see its README).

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
ssh ubuntu@altune.app 'cd ~/altune && git log -1 --format=%h'
```

Done when: you can name the sha on `main` and the sha each tier runs.

## 2. Move it forward

- **The staging proof**, with nothing after it, is the only gate: `deploy.yml` and `deploy-web.yml` go on to prod only after the staging smoke passes, and by hand run the prod line below only once staging passed its smoke for the same sha.
- **Red staging smoke**: prod is untouched; fix forward.
- **A rerun or a re-check**, by hand on the VM:

  ```bash
  git -C ~/altune fetch --prune origin
  git -C ~/altune show <sha>:apps/api/deploy/release.sh >~/.altune-release
  bash ~/.altune-release staging <sha>
  bash deploy/smoke.sh https://staging.altune.app altune-staging-overseer <sha>
  bash ~/.altune-release prod <sha> https://altune.app
  ```

  Run `release.sh` from the copy, as the workflow does: it resets the checkout to the sha, so the folder it started in can move or vanish under it. The first release of a sha from #4058 on, started from a copy made at the old path, moves the untracked VM state (`.env.*`, `.env.migrate.*`, `deploy/caddy/upstream.conf`) from the old `services/` folder into `apps/api` itself, inside the lock, and stops if both copies exist and differ. Release prod straight after staging: until prod recreates caddy, caddy still mounts files from the old folder, so a docker or caddy restart in that window takes the site down; and the hourly pg-monitor, staging-sync and pg-backup workflows call the new path, so they fail until the first release is done. After prod is green, delete the old `services/` folder's leftovers. A prod release refuses to run when a colour is up and `deploy/caddy/upstream.conf` is missing, or names a colour that is not running, since blue-green would guess or flip to the wrong one. Rolling back across the move with an older release script does not move the state back: `mv` the files to the old folder first.

Done when: `curl -s https://<tier-host>/health` reports the sha you meant to ship.

## 3. Roll back

- Prod go-api: `bash deploy/rollback.sh` flips Caddy to the previous colour, health-gates it and stops the bad one. `blue-green.sh` already reverts on a post-flip health failure.
- Overseer, either tier: release the prior sha. It holds no schema.
- Staging: `bash deploy/release.sh staging <prior-sha>`.
- Never release a go-api sha older than bffb8913e to a tier that ran migration `101_download_drop_text_track_id`: older shas write the text `track_id` it drops and read the upgrade progress from the JSON that 102 stops filling.
- A migration: no automatic schema rollback. Restore the pre-migration snapshot with `bash deploy/ops/restore-snapshot.sh <staging|prod> <dump file>`, or undo it by hand with `psql`. A release of a sha from before `deploy/ops/` existed leaves the VM checkout without that folder, so release a newer sha, or `git -C ~/altune checkout` one, before you run an ops tool.

Done when: `/health` reports the prior sha and `bash deploy/smoke.sh` passes for that tier.

## 4. Clear a failed migration

Both tiers apply `migrations/*.sql` once each, tracked in `schema_migrations`, each file under `search_path` `"$user", public, extensions` (`MIGRATION_SEARCH_PATH` in `deploy/prod_host.sh`) because `uuid-ossp` lives in `extensions` while the roles' own path stops at `public`; CI's test Postgres gets the same layout from `scripts/runner/tier-extensions.sh` (the `pr-checks.yml` backend shards and `scripts/runner/postgres.sh`). A failure stops the release with the live colour still serving. A `CONCURRENTLY` index build that fails leaves an INVALID index that `IF NOT EXISTS` skips on the retry. Drop it first:

```bash
U=$(grep -E '^MIGRATE_DATABASE_URL=' .env.migrate.production | head -1 | sed -E 's/^MIGRATE_DATABASE_URL=//')
psql "$U" -c "SELECT indexrelid::regclass FROM pg_index WHERE NOT indisvalid;"
psql "$U" -c "DROP INDEX CONCURRENTLY <invalid index>;"
```

Done when: the query returns no rows and the release is re-run green.

## Database roles

The database is the in-house Postgres (`altune-pg`, below), so two logins reach each tier's database:

| Login | Held in | Used by | Can |
|---|---|---|---|
| `altune_<tier>_owner` (the migrator, owns every table) | `MIGRATE_DATABASE_URL` in `.env.migrate.production` / `.env.migrate.staging` (mode 600, outside every compose `env_file`) | `prod-migrate.sh`, `staging.sh`, `restore-snapshot.sh`, `staging-sync.sh`, snapshots | DDL |
| `altune_<tier>_app` (owns nothing; `altune_app` on a cluster whose migrator file has no `APP_ROLE=`) | `DATABASE_URL` in `.env.production` / `.env.staging`; the same URL waits in `.env.migrate.<tier>` as `APP_DATABASE_URL` until switched | go-api and its cmd tools | SELECT, INSERT, UPDATE, DELETE; no DDL, no TRUNCATE, no `schema_migrations` |

Migration `052_app_role_grants.sql` gives the app role its rights and default privileges for future tables, turns RLS on, and takes every right from `anon` and `authenticated`. A migration that creates a table needs nothing extra: default privileges cover the app role, and RLS has no policy for the web roles.

```bash
bash deploy/ops/db-role.sh create <staging|production>    # once per tier: role, password from openssl rand, URL stored in .env.migrate.<tier>
bash deploy/ops/db-role.sh switch <staging|production>    # DATABASE_URL -> app role; backup .env.<tier>.bak-approle-<stamp> keeps the old line commented out; then release the running sha
bash deploy/ops/db-role.sh check <staging|production>     # after every deploy: app URL is not the migrator, DDL and TRUNCATE are refused, no anon, authenticated or service_role role exists (prod has none)
bash deploy/ops/db-role.sh unswitch <staging|production>  # roll back: restore the old DATABASE_URL from the newest backup, then release
bash deploy/ops/db-role.sh drop <staging|production>      # roll back further: revoke and drop the role (refused while the app env uses it)
```

Order on a tier: `create` first (it also applies the grants file, which turns RLS on and revokes the web roles, so it changes the tier's security state as well as adding the role, and is safe before or after the deploy that records 052), then release; `switch` only after a release that carries the `auth_user_ids` queries, then release again. `staging.sh` and `prod-migrate.sh` stop with "not found" until `.env.migrate.<tier>` exists, so run `create` on both tiers before the first deploy that carries them. A snapshot restore brings back the grants and RLS state of its day: run `db-role.sh create <tier>` and `check <tier>` after it.

Rotate the app password with `ALTER ROLE` as the migrator, then update `APP_DATABASE_URL` and the app env together and release. Delete stale `.env.*.bak-*` copies once the new role has run a day.

## In-house Postgres (staging and prod)

One Postgres 17 container, `altune-pg`, in its own compose project (`deploy/compose.postgres.yml`, image built from `deploy/postgres/`: a pinned `postgres:17.6` plus a pinned WAL-G). A release never recreates it. It publishes no port: only containers on the docker network `altune-pg` and the VM itself (the bridge address 172.30.0.2) reach it, and `pg_hba.conf` lets only the tier roles in, each into its own database. The superuser has no TCP login; it works through `docker exec` only. Memory is capped at 512 MB, 0.5 CPU.

One database and owner/app role pair per tier: `altune_staging`, `altune_staging_owner` (the migrator, in `.env.migrate.staging`), `altune_staging_app` (go-api, `db-role.sh` makes it from `APP_ROLE=` in the migrator file). Secrets live in `~/altune-pg/` (mode 700): `pg.env` (superuser) and `oci.env` (the bucket key of the IAM user `altune-pg-backups`, whose policy reaches only the bucket `altune-pg-backups`).

| Tool (`bash deploy/ops/<tool>` from `~/altune/apps/api`) | Does |
|---|---|
| `pg-up.sh <staging\|prod>` | builds and starts the cluster, creates the tier's owner role and database (`altune_prod`, `altune_prod_owner` for prod), writes `.env.migrate.<staging\|production>.pg`; after a recreate of the container (new image or config) it takes a fresh base backup, because the restore drill fails until one exists (#4103); safe to rerun |
| `docker run --rm --env-file <env file> <go-api image> check-config` | the check to run before any change to `.env.production` or `.env.staging`: go-api's own startup validation, including the retired hosted-sign-in keys (the message names the `AUTH_*` key that replaces each). Prints `config ok: ENV=<tier>` or the first error. The file's `ENV` must name the tier being checked: `ENV=development` is refused, and the TLS rule on `DATABASE_URL` runs for production only. Build the image from the checkout with `docker build -f deploy/Dockerfile -t altune-go-api:preflight .` |
| TLS on `altune-pg` | `pg-up.sh` creates a self-signed key and certificate (EC P-256, CN `altune-pg`, 10 years) once in the docker volume `altune-pg-tls` (key mode 600, owner postgres; outside the repo and the data directory) with an `ssl.conf` the image's `postgresql.conf` includes. The prod roles are `hostssl` in `pg_hba.conf`; staging roles take either. URLs written for the tiers say `sslmode=require` (encrypts; it does not authenticate the server, which is what go-api's rule asks for). Renewal: `pg-up.sh` regenerates the certificate when under 60 days remain and reloads the server; a lapse breaks no client, since `require` ignores expiry. Rerun `pg-up.sh prod` at least yearly |
| `auth-check.sh <staging\|prod> [url]` | read-only check of the sign-in routes go-api serves: JWKS (ES256 only, no private part), the client error shape, a bearer required on `/user`, a CORS preflight that allows `apikey`, `/auth/v1/admin/users` answering 404; exit 1 names each wrong setting. Run it after any change to the `AUTH_*` settings or the `/auth/v1` route. See "Sign-in" below |
| `pg-probe.sh` | before the first `pg-up.sh`, or after any change of bucket, key or WAL-G version: puts, lists, gets and removes a 40 MiB object and round-trips one WAL segment under `probe/<stamp>/`, with `WALG_BIN=<wal-g binary>`. A failure means this tool does not work against the bucket; switch to pgBackRest (#4088) |
| `pg-backup.sh dump <staging\|prod>` / `pg-backup.sh base` (the nightly workflow runs both tiers; the base backup is cluster-wide) | nightly `pg_dump` with a row-count manifest (2 kept) / weekly WAL-G base backup (2 kept). WAL is archived continuously by the server itself |
| `pg-restore-drill.sh <staging\|prod>` | restores the newest dump and the newest base backup plus WAL into throwaway containers (archiving off) and compares row counts; fails by name on a missing dump, base backup or WAL segment |
| `undeclared-event-fields.sh <staging\|prod> [days]` | read-only: the payload keys that stored events carry but `spec/events/catalog.json` does not declare, as tab-separated `store`, `event_type`, `field` and `n` rows with a header, over the last 1 to 30 days (default 7). Legacy events are left out. The query is generated by `node scripts/spec/genspec.mjs`; an empty result for 14 days is the signal that undeclared fields can be refused |
| `play-start-report.sh <staging\|prod> [days]` | read-only (one `BEGIN READ ONLY` transaction): p50, p90 and p99 in ms of each `play_start` step (`tap_to_audible`, `tap_to_urls`, `urls_to_ready`, `ready_to_audible`, `audible_to_progress`, `acquire`) from `client_events` over the last 1 to 30 days (default 7; events are kept 30 days), as tab-separated rows with a header, per platform and split four ways: `version` (app version), `path` (cached or acquired, prefetched or local or cold), `launch` (first play since launch or warm) and `route` (audio output). Only plays with outcome `playing` count; `n` is on every row, so read a percentile only where `n` is large |
| `search-refit.sh` | runs `api search-refit` (no provider calls) in a one-off container of the active go-api image at `--cpu-shares 2` and a memory cap, with `YTDLP_COOKIE_FILE` blank because it never downloads and mounts no cookies, so a refit never takes CPU from live searches on the 1-core VM; run daily by `search-refit.yml` |
| `search-catalog-load.sh` | runs `api search-catalog-load` in a one-off container of the active go-api image at `--cpu-shares 2` and a memory cap, the same way: it streams the latest MusicBrainz full dump (about 7.5 GB, over 2 hours) into shadow tables and swaps the search catalog mirror only when both archives are read, so a failed load leaves the live mirror as it was. It connects as the migrator (`MIGRATE_DATABASE_URL` from `.env.migrate.production`, handed in through the environment, never on the command line), since the swap creates, drops and renames the `mb_*` tables and only tables the migrator creates get the app role's grants. It refuses to start with less than 9000 MB free under `/var/lib/docker` (twice the mirror's 3500 MB plus 2000 MB). Run once by hand from `search-catalog-load.yml` before the hourly `search catalog feed` job can apply packets, and again only if the feed stops on another schema. While a load runs, keep that job off: add `search catalog feed` to the tier's current `DISABLED_JOBS` list (below), keeping every job already in it, and take only that name out again after: the swap waits at most 5 s for its locks, and a packet the feed is applying then fails a 2-hour load at its last step |
| `pg-monitor.sh check staging` | disk free, `pg_wal` size, WAL archive backlog and failure, base backup age, dump age; exit 1 names each |
| `pg-monitor.sh facts staging <file>` | the same three disk and backup readings as one JSON file, written atomically (temp file, then rename) with the same limits; an unreadable fact is `null`, never a date. Run every 30 minutes by `ops/systemd/altune-vm-facts.timer`, with the `~/.altune-staging.lock` flock the workflow uses |

`pg-backup.yml` (03:30 UTC nightly, plus the base backup and the drill on Sundays) and `pg-monitor.yml` (hourly) run them over ssh. **They only go red: nobody is emailed or paged.** A red `pg-monitor` run is the alert, so look at the Actions tab.

go-api also reads `pg_wal` size, the `.ready` backlog and the archiver's last result itself when `POSTGRES_HEALTH_ENABLED=true` (off by default; set it only where the database is the in-house cluster). Overseer shows them as the `postgres` bucket (`GET /observe/postgres`; with the flag off the route answers `enabled: false` and the bucket reads "monitor off", live and OK), and go-api's alert monitor raises `postgres_wal_size` (over 512 MiB), `postgres_archive_backlog` (over 3 segments), `postgres_archiver_failing` and `postgres_unreadable` (3 failed reads in a row). The alerts use the existing notifier, so with no `RESEND_API_KEY` or `ALERT_WEBHOOK_URL` they are an `alert.signal` log line. Disk free, base backup age and dump age are not readable from SQL: the timer above writes them to `~/altune-vm-facts/vm-facts.json`, the staging overseer mounts that folder read-only and shows them as the `vmstorage` bucket. See "VM storage bucket" in `overseer.md`; `pg-monitor.yml` stays as the red-run check.

The app role reads the WAL directory through `altune_pg_health`, a login-less role that `pg-up.sh` creates with `EXECUTE` on `pg_ls_waldir()` and `pg_ls_archive_statusdir()` only; `db-role.sh create` makes the app role a member. A cluster provisioned before this change needs `pg-up.sh staging` and `db-role.sh create staging` run once more, otherwise the health read is refused and `postgres_unreadable` fires.

When `pg-monitor` goes red:
- `WAL archive lag` or `pg_wal holds`: archiving is stuck, and WAL piles up on the VM disk. `docker logs altune-pg --tail 50` shows the failing `wal-g wal-push`. Fix the cause (bucket key, network), and the backlog drains. Do not delete anything in `pg_wal`.
- `disk`: free space is under 3 GB; find out why before the cluster stops.
- `base backup` or `dump` too old: run the tool by hand and read its error.

Things the image and the roles handle that are easy to forget: the roles are cluster-wide, so each tier names its own app role with `APP_ROLE=` in its migrator env file (`pg-up.sh` writes it), and `db-role.sh` falls back to `altune_app` without that line; the stock postgres image has no CA bundle, so the Dockerfile copies one in (without it WAL-G retries every S3 call silently and hangs); the WAL-G build needs `WALG_S3_ENABLE_VERSIONING=disabled` because OCI answers its bucket-versioning probe with an error it retries on.

Known limits:
- `db-role.sh` rewrites the role name only in migration 052's grants. Migrations that grant to `altune_app` by name (054, 064) do nothing on a cluster where the app role has another name; default privileges cover new tables the owner creates.
- `pg-up.sh staging` must have run before a staging release of this change, or `staging.sh` stops on the missing `altune-pg` network.

Backup layout in the bucket `altune-pg-backups` (OCI Object Storage, ca-montreal-1, S3 compatibility API, path style): `wal-g/cluster/{wal_005,basebackups_005}` and `wal-g/cluster/dumps/<tier>/<stamp>.{dump,counts}`. The key never needs a prod path: prod's dumps sit under `dumps/prod/` and its WAL and base backups are the cluster's.

Restoring by hand: `pg-restore-drill.sh` shows the steps, and the one-liner for a dump is `docker exec -u postgres altune-pg bash -c 'wal-g st cat dumps/staging/<stamp>.dump | pg_restore --no-owner -d <db>'`.

There is no hosted database to roll back to. Leave `altune-pg` running: `compose.staging.yml` joins its network, and `staging.sh` fails with "docker network altune-pg is missing" when it is gone. Recover data from the backups above.

## Sign-in

go-api's own auth module (`apps/api/auth`) serves `/auth/v1` on both tiers, on its own database pool with its own role (`altune_<tier>_auth`, owner of the `auth` schema; the app role and `auth` module never share a pool). Caddy sends `/auth/v1/*` to go-api with the prefix kept and answers 404 on `/auth/v1/admin`. Its settings are the `AUTH_*` lines of `.env.production` and `.env.staging` (`deploy/auth/<tier>.env.example` lists them); go-api refuses to start and names the setting when one is missing or malformed. The pool role and schema ownership come from `deploy/auth/auth-role.sql`. Nothing applies it any more; re-apply it by hand after a restore from a dump (`--no-owner` hands every object to the restorer), as the `altune-pg` superuser from `~/altune/apps/api`:

```bash
{ printf "SELECT set_config('altune.auth_role','altune_<tier>_auth',false), set_config('altune.owner_role','altune_<tier>_owner',false), set_config('altune.auth_password','<the role password from AUTH_DATABASE_URL>',false);\n"; cat deploy/auth/auth-role.sql; } | docker exec -i altune-pg psql -X -q -v ON_ERROR_STOP=1 -U postgres -d altune_<tier>
```

Release guard: `blue-green.sh` (prod) and `staging.sh` (staging) fetch `/auth/v1/.well-known/jwks.json` from the new colour before the flip, whenever the Caddyfile routes `/auth/v1` to go-api, and stop the release unless the keys are ES256.

Roll back a bad `/auth/v1` route or a bad `AUTH_*` change: merge the revert (the next release resets the VM checkout, so a hand edit does not last), release that sha, and for the route reload the edge with `bash -c '. deploy/prod_host.sh && reload_caddy'` (a staging release does not touch Caddy; a prod release reloads it and so applies every tier's route at that sha). The old separate sign-in server is gone and there is no hosted auth: undo a bad module release with `rollback.sh` or `release.sh` at the previous sha. Users and sessions are in the database, so nobody is signed out by a rollback, with one exception: the web app keeps its refresh token in the `__Secure-refresh` cookie that go-api sets (`cookie.go`, commit 7e753246b). Release go-api before the web app that needs it, and never roll go-api back to a sha without that cookie while the web app is live: a cookie-mode web client drops a refresh token that arrives in a body, so every web user is signed out on the next reload.

Rate limits: `AUTH_RATE_SIGN_IN`, `AUTH_RATE_SIGN_UP`, `AUTH_RATE_RESET` and `AUTH_RATE_VERIFY` are `count/window` limits per client address and per account email. `AUTH_RATE_VERIFY` caps guesses at the emailed code, per client address and per account email (a link opened with only its token is limited per address alone). Users behind one shared address share the 10 per hour: raise it if that bites. Hits are counted in memory per go-api process, so a blue-green overlap counts twice. The sign-in limit is also a soft lockout: someone who spams failed attempts for a known email blocks that account's password sign-in until the window passes. Accepted, because the alternative is unlimited guessing.

Not served: multi-factor verify, email change, phone, invites, magic links, admin routes, argon2 and scrypt password hashes, and HMAC refresh tokens. The clients use none of them. A user whose hash is not bcrypt cannot sign in until they reset the password, and a refresh token that is not the 12-character form gets "Refresh token is not valid"; the 90-day inactivity timeout makes that harmless.

## Switches

Set in the tier's env file, then release the running sha again so go-api picks it up.

- `ACQUISITION_PAUSED=true` pauses acquisition.
- `DISABLED_JOBS=acquisition prune,stream recovery` turns jobs off. An unknown name fails startup.

## Cookie jar folder

go-api and staging bind-mount the folder `~/altune/cookies`, not a file, so yt-dlp's renewed cookies can replace `cookies.txt` in place. The mount has `create_host_path: false`, so a missing folder fails `compose up` and the deploy script stops there under `set -e`. Run this once on the VM before the first deploy that mounts it, and again if the folder's modes drift:

```bash
cd ~/altune/apps/api && bash deploy/ops/cookie-jar-dir.sh
```

It moves an old `~/altune/cookies.txt` into the folder. The VM user (uid 1001) is not in go-api's group (gid 1000), so it hands the folder over as root in a go-api image already on the VM (`--pull never --network none -u 0`, no sudo): the folder becomes yours with go-api's group at 2770, so setgid keeps every file go-api writes in that group, and the jar becomes 0660. It then checks as go-api's own user that it can read the jar and replace files in the folder. With no go-api image on the VM it fails rather than pull one. It never prints the jar. Every check runs before anything is touched. `bash deploy/ops/cookie-jar-dir.sh <export>` also drops in a new jar and `--rollback` undoes it, as below.

A YouTube bot check ("Sign in to confirm you're not a bot" or "The page needs to be reloaded") means the jar has gone stale, or the pinned yt-dlp (`apps/api/deploy/Dockerfile`) is too old. Both need the user: cookies come from their browser, and a bump ships through the deploy pipeline.

How long a jar lasted is on record in `~/altune/cookies/cookies.txt.session.json`. Prod and staging share it, so it survives whichever one met the bot check first, and a recreated container. `first_signin_failure` holds `at`, `session_age_hours` (since the jar was dropped in), `run`, `write_backs` and `environment`. It is written once per dropped-in jar. `signed_out_since` is set by any bot check and cleared by the next YouTube run that succeeds on the same jar, and while it is set the `youtube_cookies_signed_out` alert emails the drop-in command. A new export resets both. The first-failure fields (plus `installed_at`) are logged at `acquisition.cookie_session_first_signin_failure` by whichever environment hit it. Reading the session file is fine: it holds a hash of the jar, never cookies. Never print `cookies.txt` itself.

To drop in a new jar, copy the browser export anywhere on the VM, then from `~/altune/apps/api` run `bash deploy/ops/cookie-jar-dir.sh <export>`, and delete the copied export once it succeeds. It refuses an export that is empty, lacks the `# Netscape HTTP Cookie File` header, or has no youtube.com `LOGIN_INFO` cookie (signed out), and touches nothing when it refuses. Otherwise it copies the export to `~/altune/cookies/cookies.txt.new` at 0660 in go-api's group, and, as go-api's user under go-api's own `cookies.txt.lock`, keeps the live jar as `cookies.txt.prev` and renames the new one over `cookies.txt`. The rename is atomic and a renewal can't land on top of it, and the new contents start a new session on record. To undo the last drop-in, run `bash deploy/ops/cookie-jar-dir.sh --rollback`: it swaps `cookies.txt.prev` and `cookies.txt` the same way, so a second rollback redoes it. Never copy a jar in by hand: under a 0077 umask, or from a 0600 export, the copy lands without group read, go-api (uid 1000, which reads it through group 1000) cannot open it, and every yt-dlp run fails with `copy cookie jar: permission denied` until the script is rerun. Never write to the old `~/altune/cookies.txt`: go-api doesn't read it, and rsync or an editor would replace any symlink there with a stale copy that is silently ignored. If a jar is already sitting there, install it with `bash deploy/ops/cookie-jar-dir.sh ~/altune/cookies.txt`, which removes it afterwards.

A renewal yt-dlp hands back without a session cookie the live jar had is not kept, and logs INFO `acquisition.cookie_renewal_refused` with `run` and `missing_cookies`. Replacing the jar on prod needs the user's yes first.

## VM tools

- `scripts/ops/duckdns` (from the repo root, `~/altune`): A and TXT records for `*.duckdns.org`, which serve the whole VM, not go-api; `scripts/ops/duckdns help` lists commands. New subdomains are made on the duckdns.org site.
- Script self-tests: `bash deploy/__tests__/<script>.test.sh` or `bash deploy/ops/__tests__/<script>.test.sh` from `apps/api`, `bash scripts/release/web/__tests__/<script>.test.sh` for the web release.
