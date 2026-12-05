# Overseer

`deploy/overseer.sh` ships overseer with go-api: it recreates the one container (a short `/overseer` blip), fixes a root-owned data volume, and fails the release on a missing `OVERSEER_*` var, an unhealthy container or a token failure in its logs. Caddy routes `/overseer/*` to it.

The image is `services/go-api/deploy/Dockerfile.overseer`, built from the repo root: it builds `apps/dashboard`, embeds it in `cmd/overseer` of the go-api module and ships the one binary. A dashboard-only change redeploys through the same script.

## The read-only principal

Overseer reads go-api's `/observe/*` as one auth user. go-api answers 403 to every other subject, and to everyone while `OVERSEER_PRINCIPAL_ID` is unset. Once per tier (sign-up is locked, so create the user in the tier's `auth` schema by hand):

1. Create a dedicated user. It must not be the owner.
2. Put its UUID in go-api's `OVERSEER_PRINCIPAL_ID`.
3. Put its email and password in `OVERSEER_GOAPI_READONLY_EMAIL` and `OVERSEER_GOAPI_READONLY_PASSWORD`.

`OVERSEER_AUTH_URL` is the tier's base URL (`https://altune.app`, `https://staging.altune.app`); overseer expects the token `iss` to be that URL plus `/auth/v1`, and any other value rejects every login with 401. `OVERSEER_AUTH_JWKS_URL` points at the keys. There is no anon key: the auth API ignores the `apikey` header.

Rotate the password: change it in the tier's `auth` schema, update `OVERSEER_GOAPI_READONLY_PASSWORD`, run `bash deploy/overseer.sh`.

## Token log lines

Overseer persists the rotating refresh token on its data volume and signs in again with the password when a refresh fails, so it needs no manual reseed.

| Log line | Meaning |
|---|---|
| `read-only account signed in again with the password grant` | The chain healed. |
| `read-only token refresh failed at password_grant` | The email or password is wrong, or rate-limited. Fix the pair. Fails the release and smoke. |
| `persisting rotated refresh token failed` | The volume is not writable. Fix the volume. |
| `refresh token file unusable, continuing unpersisted` | The token file is unreadable or unlockable; overseer runs from the password grant. |

## `source_down` buckets

Overseer reaches go-api through Caddy listeners internal to the Docker network, which follow every flip: `altune-caddy:8081` for prod and `altune-caddy:8082` for staging (`OVERSEER_GOAPI_URL`).

```bash
docker exec altune-overseer wget -q -O - http://altune-caddy:8081/health
docker exec altune-staging-overseer wget -q -O - http://altune-caddy:8082/health
docker compose -f deploy/compose.prod.yml up -d --force-recreate caddy
docker compose -f deploy/compose.staging.yml up -d --force-recreate overseer
```

Recreate Caddy when a listener refuses (a short 80/443 blip), and staging overseer after a `.env.staging` change. If a listener stays down, set `OVERSEER_GOAPI_URL` to the tier's public URL and recreate overseer.

## VM storage bucket

The `vmstorage` bucket shows VM disk free, newest base backup age and newest dump age. Overseer cannot see the VM disk or the WAL-G bucket, so a timer on the VM writes them with `pg-monitor.sh facts staging ~/altune-vm-facts/vm-facts.json` and the staging overseer reads that file through a read-only bind mount of `~/altune-vm-facts` (the folder, not the file: the writer replaces the file by rename). `OVERSEER_VM_FACTS_FILE` set means the monitor is on; unset (prod overseer) it reads "monitor off", live and OK.

Alerts are `overseer.vmstorage.alert` log lines (ERROR, once when a breach starts) and `overseer.vmstorage.alert_cleared`, plus the bucket severity: disk under 3 GB and stale or unreadable facts are critical, base backup over 8 days and dump over 26 h are warn. The limits come from the file, so they are `pg-monitor.sh`'s own. An unknown fact (`null`: the bucket listing failed) is a breach, never healthy.

Install the timer once on the VM, as a user with sudo, after the release that carries it is in `~/altune`:

```bash
cd ~/altune/services/go-api/deploy/ops/systemd
sudo install -m 0644 altune-vm-facts.service altune-vm-facts.timer /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now altune-vm-facts.timer
sudo systemctl start altune-vm-facts.service
cat ~/altune-vm-facts/vm-facts.json
```

The units run as `ubuntu` from `/home/ubuntu/altune` and write `/home/ubuntu/altune-vm-facts/vm-facts.json`. Uninstall: `sudo systemctl disable --now altune-vm-facts.timer`, then remove the two units and `daemon-reload`. The timer shares `~/.altune-staging.lock` with deploys and the Sunday base backup and drill, waiting up to 10 minutes; a longer hold skips a run, and the 90 minute budget absorbs two skips.

| Reading | Meaning |
|---|---|
| `vm storage facts unreadable` (critical, `source_down`) | The file is missing, not valid JSON or has no limits. Check `systemctl status altune-vm-facts.timer` and `journalctl -u altune-vm-facts.service` on the VM, and that the timer is installed (below). `staging.sh` creates the folder before it recreates the stack, so an empty folder reads as this critical state until the first timer run. |
| `facts_stale` | The file is older than `OVERSEER_VM_FACTS_MAX_AGE` (default 90m, three timer runs). The timer stopped or a deploy held `~/.altune-staging.lock` over 10 minutes. |
| `unknown` age | `walg` could not list the bucket from the VM; run `pg-monitor.sh check staging` by hand. |

## `STALE` cost

The spend figure reads OCI's usage API as the instance principal. Without a grant, overseer logs `usage-api denied access (HTTP 404 NotAuthorizedOrNotFound)` hourly. The operator grants it once in the OCI console:

1. A dynamic group matching the prod instance, e.g. `instance.compartment.id = '<compartment-ocid>'`.
2. A root-compartment policy: `Allow dynamic-group <dynamic-group> to read usage-report in tenancy`.

After the next hourly refresh or an overseer restart, the Cost panel shows a live figure.

## Proof

Sign in at `/overseer/` and see live buckets. Only a real browser login proves owner auth. Without a session, `https://altune.app/overseer/api/buckets` answers 401.
