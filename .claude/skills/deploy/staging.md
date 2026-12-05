# Staging

Staging is its own Compose project (`staging`, `deploy/compose.staging.yml`) on the prod VM, with no host ports and CPU and memory caps so it can't starve prod. It reaches the world through a second site block on the prod Caddy, with its own upstream file (`deploy/caddy/staging-upstream.conf`), so prod's flips never touch it. Its sign-in is its own GoTrue (own users and refresh-token chain, see "Sign-in: self-hosted GoTrue" below), and its database is the in-house Postgres `altune-pg` (see SKILL.md, "In-house Postgres"). `staging-sync.sh` and every other tool reach it through `.env.migrate.staging` and `.env.staging` and need nothing else.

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

`staging-sync.yml` (Gitea, 08:00 UTC nightly, or on demand from Actions: staging-sync, Run workflow) runs `deploy/staging-sync.sh` on the VM under the same lock as the deploys. It replaces matched accounts' staging data with prod's, one way, in one transaction. Accounts are matched by email. Synced tracks play from prod's keys.

Staging downloads land at `staging/<staging user uuid>/...` and are temporary. After a successful replace, `sweep-staging-audio --execute` runs in the staging container (`docker ps --filter name=^altune-staging-go-api-`). It deletes `staging/` objects that no staging track references and that are over an hour old. A sweep failure only warns.

### Table rules

Every public table has a line in `services/go-api/deploy/staging-sync.tables`: `user`, `child <parent> <fk-col>`, `global`, `reset`, or `skip <reason>`. A new table needs a line, or the sync fails with `FAILED: public.<table> has no rule in staging-sync.tables`, and so does CI. A line for a table that exists on neither tier also fails.

### Schema gate

Before copying, the sync compares the two schemas:

- `SKIPPED: staging is ahead by <versions>`: a deploy is in flight (staging migrated, prod not yet). No action; the next night's run syncs.
- `FAILED: prod has migration <v> that staging lacks`, or `FAILED: staging has migration <v> with no file`: the migration is named in the line.
- `FAILED: <table>.<column> differs: prod <type>, staging <type>`: a column differs between tiers. Fix the schema, not the sync.

## Sign-in: self-hosted GoTrue

After the cut-over (#4103), staging signs in through GoTrue (the image's version and digest are pinned in `deploy/compose.gotrue.yml`) at `https://staging.altune.app/auth/v1`, writing the `auth` schema of `altune_staging` on `altune-pg`. It is its own Compose project (`auth`, container `altune-staging-gotrue`, 128 MB, 0.25 CPU), so `release.sh` and `staging.sh` never restart it. Caddy routes `/auth/v1/*` on the staging site block to it, answers 404 for `/auth/v1/admin` and below, and strips the prefix. Its settings are the env file `~/altune-gotrue/staging.env` (mode 600), made from `deploy/gotrue/staging.env.example`, which says what each variable does. Sessions end only after 90 days with no use. Sign-up is locked; mail goes through Resend SMTP.

go-api reads `AUTH_URL`, `AUTH_JWKS_URL` and `AUTH_JWT_AUD`, and overseer reads `OVERSEER_AUTH_URL` and `OVERSEER_AUTH_JWKS_URL`, from `.env.staging` (`deploy/.env.staging.example`); the URLs are `https://staging.altune.app` (the issuer is that plus `/auth/v1`). Both services refuse to start while an old `SUPABASE_*` or `OVERSEER_SUPABASE_*` key is still set in their environment, and the message names the new key.

Start or restart, after any change to the env file:

```bash
bash deploy/ops/gotrue-up.sh staging
```

It refuses to start while the env file holds a `__SET_ON_VM__` value (the Google secret, the Resend key). It recreates the container every time, so a rerun (including after a restore) is a few seconds without sign-in. Check:

```bash
bash deploy/ops/gotrue-check.sh staging
```

Rotate the signing key. Tokens signed with the old key stay valid for up to an hour, and go-api re-reads the JWKS on a signature it does not know.

1. `bash deploy/ops/gotrue-up.sh keygen` prints a new private ES256 JWK array and changes nothing.
2. Edit `GOTRUE_JWT_KEYS` to a two-entry array: the new private JWK, then the old key with its `"d"` removed and `"key_ops":["verify"]`. GoTrue's decoder takes exactly one entry whose `key_ops` holds `sign` (a second one fails validation with "multiple signing keys") and serves every entry's public key.
3. `bash deploy/ops/gotrue-up.sh staging`, then `gotrue-check.sh staging`.
4. After an hour, drop the old public entry from `GOTRUE_JWT_KEYS` and run `gotrue-up.sh staging` again.

A lost env file logs everyone out and loses no data: delete nothing in the database, remove the file and run `gotrue-up.sh staging`, which makes a new key and resets the role's password to the new one.

There is no hosted auth to fall back to: the hosted projects were deleted on 2026-12-04. To undo a bad GoTrue setting, restore `~/altune-gotrue/staging.env` and run `gotrue-up.sh staging`; to undo a bad release, use `release.sh` and `web-release.sh` with the previous sha.

After a restore of `altune_staging` from a dump (`--no-owner` hands every object to the restorer), run `gotrue-up.sh staging` again so `altune_staging_auth` owns `auth`.

## Sign-up lock

Staging has `GOTRUE_DISABLE_SIGNUP=true`, so nobody can register on their own, and Caddy answers 404 on `/auth/v1/admin`, so there is no public way to add a user. No tester tool exists yet (#4103, owner decision 2026-12-04): all testers already exist in the copied `auth` schema. Before the first new tester is needed, add a `gotrue-admin.sh create-user` tool; the new user's email must match their prod account so the sync matches it.

## Auth settings as code

A tier's auth settings are its GoTrue env file (`deploy/gotrue/staging.env.example` and `prod.env.example` are the templates, and say what each variable does). To change one, edit the env file on the VM, run `gotrue-up.sh <tier>`, then `gotrue-check.sh <tier>`, which exits 1 naming each wrong setting. Secrets (provider secrets, SMTP key) live only in the env file, never in the repo. Nothing checks the live settings nightly; `staging-sync.yml` only syncs data.

## Rollback

Rolling staging back alone to a script version that still runs the staging-to-prod copy step turns the sync red with "unknown command". No data is lost.
