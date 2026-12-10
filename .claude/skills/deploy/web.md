# Web app

`deploy-web.yml`, started by hand (`workflow_dispatch`), builds `apps/expo` for web, releases it to staging with `apps/expo/deploy/web-release.sh` (through `scripts/release/web/web-ship.sh`), smoke-tests it, then does the same for prod straight after, and rolls prod back to the previous release if the prod smoke fails. Caddy serves a file from `$WEB_ROOT/<tier>/current` when the path matches one, and go-api otherwise. `<tier>` is `staging` or `prod`. Caddy mounts `~/altune-web` read-only, the default `WEB_ROOT`.

```bash
ls -t "$WEB_ROOT/<tier>/releases"
bash ~/altune/apps/expo/deploy/web-release.sh <tier> <previous-sha>
bash ~/altune/apps/expo/deploy/web-release.sh <tier> <sha> /path/to/web.tgz
rm "$WEB_ROOT/<tier>/current"
```

In order: list releases newest first, roll back, release a tarball by hand, and turn web off so every path goes to go-api. Five releases are kept; a pruned sha needs its workflow re-run.

A build that fails on an inline script hash names a `sha256`: add it to that tier's `script-src` in `deploy/Caddyfile`.

On a new VM, run `mkdir -p "$WEB_ROOT"` as the deploy user before `docker compose -f deploy/compose.prod.yml up -d caddy`.

To run `npx expo export -p web` locally, copy `apps/expo/.env.example` to the git-ignored `.env` beside it and fill it in. `EXPO_PUBLIC_AUTH_URL` is the base URL of the auth API to sign in against: `https://staging.altune.app` for a staging-like build (the auth SDK adds `/auth/v1`). There is no key to set. A web release carries no API URL: the app calls the origin that served the page, so `deploy-web.yml` sets no `EXPO_PUBLIC_API_URL` and the bundle names no API host. Leave it unset for an export; set it only for a development build or a native one. The export fails at start-up when `EXPO_PUBLIC_AUTH_URL` is unset.
