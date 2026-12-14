# Web app

`deploy-web.yml`, started by hand (`workflow_dispatch`), builds `apps/web`, releases it to staging with `scripts/release/web/web-release.sh` (through `scripts/release/web/web-ship.sh`), smoke-tests it, then does the same for prod straight after, and rolls prod back to the previous release if the prod smoke fails. Caddy serves a file from `$WEB_ROOT/<tier>/current` when the path matches one, `/index.html` for any other path that is not an API path (`/v1`, `/auth/v1`, `/health`, `/observe`, `/updates`), and go-api otherwise. `<tier>` is `staging` or `prod`. Caddy mounts `~/altune-web` read-only, the default `WEB_ROOT`.

```bash
ls -t "$WEB_ROOT/<tier>/releases"
bash ~/altune/scripts/release/web/web-release.sh <tier> <previous-sha>
bash ~/altune/scripts/release/web/web-release.sh <tier> <sha> /path/to/web.tgz
rm "$WEB_ROOT/<tier>/current"
```

In order: list releases newest first, roll back, release a tarball by hand, and turn web off so every path goes to go-api. Five releases are kept; a pruned sha needs its workflow re-run.

The `apps/web` build has no inline script, so it needs no hash. A build that fails on an inline script hash names a `sha256`: add it to that tier's `script-src` in `deploy/Caddyfile`.

On a new VM, run `mkdir -p "$WEB_ROOT"` as the deploy user before `docker compose -f deploy/compose.prod.yml up -d caddy`.

A rollback can land on an Expo release from before the cutover: `WEB_ANY_ENTRY_ERE` in `scripts/release/web/web-app.sh` still matches its entry bundle, and the smoke test reads it from `index.html`.
