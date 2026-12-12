# Staging

Staging is its own Compose project (`staging`, `deploy/compose.staging.yml`) on the prod VM, with no host ports and CPU and memory caps so it can't starve prod. It reaches the world through a second site block on the prod Caddy, with its own upstream file (`deploy/caddy/staging-upstream.conf`), so prod's flips never touch it. Its sign-in is go-api's own auth module (own users and refresh-token chain, see "Sign-in: go-api's own auth module" below), and its database is the in-house Postgres `altune-pg` (see SKILL.md, "In-house Postgres"). `staging-sync.sh` and every other tool reach it through `.env.migrate.staging` and `.env.staging` and need nothing else.

## A fresh staging auth schema

1. Create the owner with the prod owner's email and password. Its UUID goes in `OVERSEER_OWNER_USER_ID`.
2. Set up overseer's read-only principal on this tier.

## Env that must stay staging-scoped

Keep these `.env.staging` keys pointed away from prod, so staging never writes there:

- `FEEDBACK_ENABLED=false`, or `GITEA_ISSUE_REPO=aleburrascano/altune-staging-feedback` (private scratch Gitea repo) with its own token.
- `OCI_S3_*` with `AUDIO_KEY_PREFIX=staging/`: a key whose IAM policy only allows writes under `staging/` in prod's bucket (policy `altune-staging-s3-prefix`).
- `MUSICBRAINZ_USER_AGENT`: a real staging contact.

`compose.staging.yml` mounts prod's cookie folder (`~/altune/cookies`) read-write: staging renews the same jar prod uses and can record the jar's first bot check in `cookies.txt.session.json`. After an env change, recreate the containers it feeds:

```bash
docker compose -f deploy/compose.staging.yml up -d --force-recreate
```

## Staging is disposable

Nothing done on staging is kept. Every night prod's data replaces the matched accounts' staging data, so treat any staging row, playlist or download as temporary. There is no staging to prod path. To keep a song, download it on prod.

## Data from prod

`staging-sync.yml` (Gitea, 08:00 UTC nightly, or on demand from Actions: staging-sync, Run workflow) runs `deploy/staging-sync.sh` on the VM under the same lock as the deploys. It replaces matched accounts' staging data with prod's, one way, in one transaction. The event tables (`client_events`, `search_events`) are the exception: only rows a sync copied (`synced_from_prod`) are replaced, and staging's own events are kept so the SLO numbers count what staging received itself. Accounts are matched by email. Synced tracks play from prod's keys.

Staging downloads land at `staging/<staging user uuid>/...` and are temporary. After a successful replace, `sweep-staging-audio --execute` runs in the staging container (`docker ps --filter name=^altune-staging-go-api-`). It deletes `staging/` objects that no staging track references and that are over an hour old. A sweep failure only warns.

### Table rules

Every public table has a line in `apps/api/deploy/staging-sync.tables`: `user`, `child <parent> <fk-col>`, `global`, `reset`, or `skip <reason>`. A new table needs a line, or the sync fails with `FAILED: public.<table> has no rule in staging-sync.tables`, and so does CI. A line for a table that exists on neither tier also fails.

### Schema gate

Before copying, the sync compares the two schemas:

- `SKIPPED: staging is ahead by <versions>`: a deploy is in flight (staging migrated, prod not yet). No action; the next night's run syncs.
- `FAILED: prod has migration <v> that staging lacks`, or `FAILED: staging has migration <v> with no file`: the migration is named in the line.
- `FAILED: <table>.<column> differs: prod <type>, staging <type>`: a column differs between tiers. Fix the schema, not the sync.

## Sign-in: go-api's own auth module

Staging signs in through go-api's own auth module (`apps/api/auth`) at `https://staging.altune.app/auth/v1`, writing the `auth` schema of `altune_staging` on `altune-pg` over its own pool and role (`altune_staging_auth`). It runs inside the staging go-api container, so `staging.sh` restarts it with every release. Caddy routes `/auth/v1/*` on the staging site block to go-api, keeps the prefix, and answers 404 for `/auth/v1/admin` and below. Its settings are the `AUTH_*` lines of `.env.staging` (`deploy/auth/staging.env.example` is the template and lists every one). Sessions end only after 90 days with no use. Sign-up is locked; mail goes through Resend SMTP.

go-api reads `AUTH_URL`, `AUTH_JWKS_URL` and `AUTH_JWT_AUD`, and overseer reads `OVERSEER_AUTH_URL` and `OVERSEER_AUTH_JWKS_URL`, from `.env.staging` (`deploy/.env.staging.example`); the URLs are `https://staging.altune.app` (the issuer is that plus `/auth/v1`). Both services refuse to start while a retired hosted-sign-in key is still set in their environment, and the message names the new key.

To change a setting, edit `.env.staging` on the VM, run `check-config` (SKILL.md, "In-house Postgres"), then release go-api. Check the live routes:

```bash
bash deploy/ops/auth-check.sh staging
```

`AUTH_JWT_KEYS` is a JSON array of JWKs. The first private ES256 key signs; every entry's public key is served on the JWKS. Rotate the signing key: tokens signed with the old key stay valid for up to an hour, and go-api re-reads the JWKS on a signature it does not know.

1. Make a new private ES256 JWK with a `kid`.
2. Set `AUTH_JWT_KEYS` to a two-entry array: the new private JWK first, then the old key with its `"d"` removed.
3. Release go-api, then run `auth-check.sh staging`.
4. After an hour, drop the old public entry and release again.

A lost env file logs everyone out and loses no data: the users and sessions are in the database.

There is no hosted auth to fall back to: the hosted projects were deleted on 2026-12-04. To undo a bad release, use `release.sh` and `web-release.sh` with the previous sha.

After a restore of `altune_staging` from a dump (`--no-owner` hands every object to the restorer), re-apply `deploy/auth/auth-role.sql` so `altune_staging_auth` owns `auth` again (see SKILL.md, "Sign-in").

## Sign-up lock

Staging has `AUTH_SIGNUP_ENABLED=false`, so nobody can register on their own, and Caddy answers 404 on `/auth/v1/admin`, so there is no public way to add a user. Use the tool below.

## Adding a tester or a proof account

`create-staging-user` is a go-api subcommand. It runs the auth module's own sign-up code (password strength rules, bcrypt, the one writer of the `auth` tables) with sign-up and mail left out, and confirms the user. It refuses unless `ENV` is `staging` and `AUTH_DATABASE_URL` (and `DATABASE_URL`, when set) name the database `altune_staging`. It generates the password, never prints it, and writes `<email-var>=<email>` and `<password-var>=<password>` to a new mode-600 file you name. It will not overwrite a file, and removes it if the create fails. The container's `/tmp` is a tmpfs, so the file is gone after a recreate.

It needs the release that carries it. On the VM:

```bash
api=$(docker ps --filter name=^altune-staging-go-api- --format '{{.Names}}' | head -1)
docker exec "$api" /app create-staging-user --email proof@altune.invalid --out /tmp/new-user.env --email-var PROOF_EMAIL --password-var PROOF_PASSWORD
docker exec "$api" cat /tmp/new-user.env >> ~/the-secret-env-file
docker exec "$api" rm /tmp/new-user.env
```

Read the file straight into its destination, never to a terminal. A real tester's email must equal their prod email, so the sync matches and fills it; a proof account uses the reserved `.invalid` domain, which no prod account can have.

### What the nightly sync does to a staging user with no prod match

It keeps it. `staging-sync.sh` only reads `auth.users` (to match by email) and never writes the `auth` schema, so the user, its sessions and its password survive. Its rows in the `user` and `child` tables are not in the account map, so the swap neither deletes nor overwrites them; `staging-sync.test.sh` checks the auth row and the data of such an account. Two limits: `global` tables are replaced wholesale on every sync, and the sync fails with "no prod account has a staging twin" only when no account at all matches. A restore of `altune_staging` from a dump drops accounts added after the dump.

## Auth settings as code

A tier's auth settings are the `AUTH_*` lines of its env file (`deploy/auth/staging.env.example` and `prod.env.example` are the templates). Secrets (provider secrets, SMTP key, signing keys) live only in the env file, never in the repo. Every release runs the release guard, which refuses to flip when `/auth/v1/.well-known/jwks.json` does not serve ES256 keys. Nothing else checks the live settings nightly; `staging-sync.yml` only syncs data.

## Rollback

Rolling staging back alone to a script version that still runs the staging-to-prod copy step turns the sync red with "unknown command". No data is lost.
