# Auth cutover

Moves `/auth/v1` from the separate sign-in container to go-api's own `auth` module (`internal/auth`). Nothing here runs by itself: merging the module changes no behaviour, because `AUTH_ENABLED` defaults to false and the Caddy route still points at the old container. Do staging first, then prod, one tier at a time.

The module reads and writes the same `auth` schema, accepts the same bcrypt hashes and 12-character refresh tokens, and signs with the same key, so nobody is signed out at the switch.

## Before

1. The tier's `auth` role and schema exist: `altune_<tier>_auth` owns `auth` (`deploy/gotrue/auth-role.sql`, applied by `gotrue-up.sh`). The module uses that role on its own pool, not the app role.
2. Append the lines of `deploy/auth/<tier>.env.example` to `.env.production` or `.env.staging`, keeping `AUTH_ENABLED=false`. Fill every `__COPY_FROM_...__` value from `~/altune-gotrue/<tier>.env`: `DATABASE_URL` becomes `AUTH_DATABASE_URL`, `GOTRUE_JWT_KEYS` becomes `AUTH_JWT_KEYS` unchanged (same key material, so tokens already issued still verify), and the Google and SMTP values map name for name. Never print them.
3. Release go-api with that env. Nothing changes while `AUTH_ENABLED=false`.

## Switch

1. Set `AUTH_ENABLED=true`, release go-api. It refuses to start and names the setting when one is missing or malformed, and pings the auth database at startup.
2. Switch the tier's route in the `Caddyfile` through a merged change, one tier per change. A `git apply` on the VM does not last, because `release.sh` resets the checkout to the released sha. The change replaces the tier's `handle_path /auth/v1/* { reverse_proxy <old container>:9999 }` with `handle /auth/v1/* { import <the tier's upstream.conf> }`. The prefix is kept, because go-api serves the paths under `/auth/v1`. The `/auth/v1/admin` 404 above it stays. `deploy/__tests__/caddy-routing.test.sh` pins where each tier's route goes.
3. Release that sha to the tier, then reload the edge. A prod release reloads it itself. A staging release does not (`deploy/staging.sh` never touches Caddy), so after `release.sh staging <sha>` run, from `~/altune/services/go-api`:

   ```bash
   bash -c '. deploy/prod_host.sh && reload_caddy'
   ```

   It validates the Caddyfile first. Both tiers share one Caddyfile and one edge, so any prod release or reload also applies every tier's route at that sha: a prod rollback to a sha from before the change moves the staging route back too.
4. `bash deploy/ops/auth-check.sh <tier>`, then sign in on the web client, refresh, and send a password reset to a test account.
5. Leave the old container running for a day: it is the rollback.

## Roll back

Revert the tier's route block in the VM checkout by hand, then reload the edge with `bash -c '. deploy/prod_host.sh && reload_caddy'`. The next release resets the checkout, so merge the revert before it. Sign-in returns to the old container at once. Both serve the same tables, so sessions made on either work on both, and set `AUTH_ENABLED=false` at the next release.

## After a day on the new module

Stop the old container (`docker compose -f deploy/compose.gotrue.yml stop`), then retire `deploy/gotrue/`, `gotrue-up.sh`, `gotrue-check.sh` and `deploy/compose.gotrue.yml` in a separate change. The `auth` role and schema stay.

## What the module does not serve

Multi-factor verify, email change, phone, invites, magic links, admin routes, argon2 and scrypt password hashes, and HMAC refresh tokens. The clients use none of them. A user whose hash is not bcrypt cannot sign in until they reset the password.

## Settings

`AUTH_RATE_SIGN_IN`, `AUTH_RATE_SIGN_UP`, `AUTH_RATE_RESET` and `AUTH_RATE_VERIFY` are `count/window` limits per client address and per account email. `AUTH_RATE_VERIFY` caps guesses at the emailed code, per client address and per account email (a link opened with only its token is limited per address alone). Users behind one shared address share the 10 per hour: raise it if that bites. Hits are counted in memory per go-api process, so a blue-green overlap counts twice.

The sign-in limit is also a soft lockout: someone who spams failed attempts for a known email blocks that account's password sign-in until the window passes. Accepted, because the alternative is unlimited guessing.

Refresh tokens that are not the 12-character form get "Refresh token is not valid". The 90-day inactivity timeout makes that harmless.
