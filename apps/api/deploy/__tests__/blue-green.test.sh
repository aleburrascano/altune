#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
parent=$(mktemp -d)
trap 'rm -rf "$parent"' EXIT
FAILURES=0

jwks_body() {
    case "${JWKS_MODE:-es256}" in
        rs256) echo '{"keys":[{"kty":"RSA","alg":"RS256","kid":"k"}]}' ;;
        empty) echo '{"keys":[]}' ;;
        private) echo '{"keys":[{"kty":"EC","alg":"ES256","kid":"k","d":"secret"}]}' ;;
        *) echo '{"keys":[{"kty":"EC","alg":"ES256","kid":"k","crv":"P-256"}]}' ;;
    esac
}

setup_case() {
    local seed=$1 health_ok=$2 public_ok=$3 legacy=$4 seed_at=${5:-deploy/caddy}
    local prod_env=${PROD_ENV-PUBLIC_HEALTH_URL=https://prod.example.test/health}
    WORK=$(mktemp -d -p "$parent")
    mkdir -p "$WORK/bin" "$WORK/api/deploy/caddy" "$WORK/api/caddy"
    cp "$HERE/prod_host.sh" "$HERE/blue-green.sh" "$WORK/api/deploy/"
    cp "$HERE/compose.prod.yml" "$HERE/Caddyfile" "$WORK/api/deploy/"
    if [ "${NO_AUTH_ROUTE:-no}" = yes ]; then
        grep -vF 'import /etc/caddy/upstream.conf' "$HERE/Caddyfile" >"$WORK/api/deploy/Caddyfile"
    fi
    if [ "${CADDY_DRIFT:-no}" = yes ]; then
        echo stale >"$WORK/container.hash"
    else
        sha256sum "$WORK/api/deploy/Caddyfile" | cut -d' ' -f1 >"$WORK/container.hash"
    fi
    sha256sum "$WORK/api/deploy/Caddyfile" | cut -d' ' -f1 >"$WORK/host.hash"

    if [ -n "$prod_env" ]; then
        printf '%s\n' "$prod_env" >"$WORK/api/.env.production"
    fi

    if [ -n "$seed" ]; then
        printf 'reverse_proxy altune-go-api-%s:8000\n' "$seed" >"$WORK/api/$seed_at/upstream.conf"
    fi

    cat >"$WORK/bin/docker" <<EOF
#!/usr/bin/env bash
echo "docker \$*" >> "$WORK/actions.log"
case "\$*" in
  "ps --format {{.Names}}") [ "$legacy" = yes ] && echo altune-go-api; exit 0 ;;
  "ps -a --format {{.Names}}") [ -n "${IDLE_CONTAINER:-}" ] && echo "${IDLE_CONTAINER:-}"; exit 0 ;;
  "logs altune-go-api-"*) [ "${LOGS_FAIL:-no}" = yes ] && exit 1; echo '{"msg":"candidate_evaluated","track_id":"t1"}'; exit 0 ;;
  *"exec -T caddy sha256sum"*) echo "\$(cat "$WORK/container.hash")  /etc/caddy/Caddyfile"; exit 0 ;;
  *"--force-recreate caddy"*) [ "${CADDY_STUCK:-no}" = yes ] || cp "$WORK/host.hash" "$WORK/container.hash"; exit 0 ;;
  *"wget"*"jwks.json"*) echo '$(jwks_body)'; exit $([ "${JWKS_MODE:-es256}" = down ] && echo 1 || echo 0) ;;
  *"wget"*"/health"*) exit $([ "$health_ok" = yes ] && echo 0 || echo 1) ;;
esac
exit 0
EOF
    cat >"$WORK/bin/curl" <<EOF
#!/usr/bin/env bash
echo "curl \${*: -1}" >> "$WORK/actions.log"
exit $([ "$public_ok" = yes ] && echo 0 || echo 1)
EOF
    printf '#!/usr/bin/env bash\nexit 0\n' >"$WORK/bin/sleep"
    chmod +x "$WORK/bin"/*
    : >"$WORK/actions.log"

    mkdir -p "$WORK/home"
    (cd "$WORK/api" && PATH="$WORK/bin:$PATH" HEALTH_TIMEOUT=4 HOME="${ARCHIVE_HOME:-$WORK/home}" \
        bash deploy/blue-green.sh >"$WORK/out.log" 2>&1)
    RC=$?
    UPSTREAM=$(cat "$WORK/api/deploy/caddy/upstream.conf" 2>/dev/null)
    unset PROD_ENV CADDY_DRIFT CADDY_STUCK IDLE_CONTAINER LOGS_FAIL ARCHIVE_HOME JWKS_MODE NO_AUTH_ROUTE
}

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    FAILURES=$((FAILURES + 1))
}

expect_rc() {
    [ "$RC" = "$1" ] || fail "expected exit $1, got $RC"
}

expect_upstream() {
    [ "$UPSTREAM" = "$1" ] || fail "expected upstream '$1', got '$UPSTREAM'"
}

expect_action() {
    grep -qF "$1" "$WORK/actions.log" || fail "expected action '$1'"
}

expect_no_action() {
    grep -qF "$1" "$WORK/actions.log" && fail "unexpected action '$1'"
}

CASE="happy path swaps blue to green"
setup_case blue yes yes no
expect_rc 0
expect_upstream "reverse_proxy altune-go-api-green:8000"
expect_action "build go-api-green"
expect_action "stop go-api-blue"

CASE="the token provider starts with redis and caddy"
expect_action "up -d redis caddy pot"

CASE="the public check hits PUBLIC_HEALTH_URL from .env.production"
expect_action "curl https://prod.example.test/health"

CASE="an unset PUBLIC_HEALTH_URL fails before building or flipping"
PROD_ENV="CORS_ORIGINS=https://prod.example.test" setup_case blue yes yes no
expect_rc 1
grep -qF "PUBLIC_HEALTH_URL is unset" "$WORK/out.log" || fail "expected a clear missing-URL error"
expect_no_action "build"
expect_upstream "reverse_proxy altune-go-api-blue:8000"

CASE="happy path swaps green back to blue"
setup_case green yes yes no
expect_rc 0
expect_upstream "reverse_proxy altune-go-api-blue:8000"
expect_action "stop go-api-green"

CASE="an unhealthy candidate never touches production"
setup_case blue no yes no
expect_rc 1
expect_upstream "reverse_proxy altune-go-api-blue:8000"
expect_no_action "caddy reload"
expect_action "stop go-api-green"
expect_no_action "stop go-api-blue"

CASE="a failed public check rolls the upstream back"
setup_case blue yes no no
expect_rc 1
expect_upstream "reverse_proxy altune-go-api-blue:8000"
expect_action "stop go-api-green"
expect_no_action "stop go-api-blue"

CASE="the release guard reads the candidate's JWKS before the flip"
setup_case blue yes yes no
expect_rc 0
expect_action "http://altune-go-api-green:8000/auth/v1/.well-known/jwks.json"
jwks_line=$(grep -nF "jwks.json" "$WORK/actions.log" | head -1 | cut -d: -f1)
reload_line=$(grep -nF "caddy reload" "$WORK/actions.log" | head -1 | cut -d: -f1)
{ [ -n "$jwks_line" ] && [ "$jwks_line" -lt "$reload_line" ]; } || fail "the JWKS was not read before the flip"

for mode in rs256 empty private down; do
    CASE="the release guard stops a release whose JWKS is '$mode', before the flip"
    JWKS_MODE=$mode setup_case blue yes yes no
    expect_rc 1
    expect_upstream "reverse_proxy altune-go-api-blue:8000"
    expect_no_action "caddy reload"
    expect_action "stop go-api-green"
    expect_no_action "stop go-api-blue"
    grep -qF "FAILED" "$WORK/out.log" || fail "expected a FAILED line naming the JWKS"
done

CASE="the release guard is skipped when the Caddyfile does not route /auth/v1 to go-api"
NO_AUTH_ROUTE=yes JWKS_MODE=rs256 setup_case blue yes yes no
expect_rc 0
expect_no_action "jwks.json"

CASE="first run holds the legacy container until the candidate is healthy"
setup_case "" yes yes yes
expect_rc 0
expect_upstream "reverse_proxy altune-go-api-green:8000"
expect_action "build go-api-green"

CASE="first run rolls back to the legacy container, not to a colour"
setup_case "" yes no yes
expect_rc 1
expect_upstream "reverse_proxy altune-go-api:8000"

CASE="a pre-move upstream file is adopted instead of reseeded to blue"
setup_case green yes yes no caddy
expect_rc 0
expect_upstream "reverse_proxy altune-go-api-blue:8000"
expect_action "build go-api-blue"
[ -f "$WORK/api/caddy/upstream.conf" ] && fail "legacy upstream file was left behind"

CASE="a stale container Caddyfile is recreated before the reload"
CADDY_DRIFT=yes setup_case blue yes yes no
expect_rc 0
expect_action "up -d --no-deps --force-recreate caddy"
recreate_line=$(grep -nF "force-recreate caddy" "$WORK/actions.log" | head -1 | cut -d: -f1)
reload_line=$(grep -nF "caddy reload" "$WORK/actions.log" | head -1 | cut -d: -f1)
[ "$recreate_line" -lt "$reload_line" ] || fail "caddy was reloaded before it was recreated"

CASE="a matching container Caddyfile is not recreated"
setup_case blue yes yes no
expect_rc 0
expect_no_action "force-recreate"
expect_action "caddy reload"

CASE="a recreate that still serves a different Caddyfile fails naming both hashes"
CADDY_DRIFT=yes CADDY_STUCK=yes setup_case blue yes yes no
expect_rc 1
grep -qF "host=$(cat "$WORK/host.hash") container=stale" "$WORK/out.log" || fail "expected both hashes in the log"
expect_no_action "caddy reload"

CASE="the idle colour's logs are archived to ~/altune-logs before it is recreated"
IDLE_CONTAINER=altune-go-api-green setup_case blue yes yes no
expect_rc 0
archives=("$WORK"/home/altune-logs/go-api-green-*.log.gz)
[ -f "${archives[0]}" ] || fail "no go-api-green archive under ~/altune-logs"
archived=$(zcat "${archives[0]}" 2>/dev/null)
grep -qF '"msg":"candidate_evaluated"' <<<"$archived" || fail "the archive does not hold the container's log"
logs_line=$(grep -nF "docker logs altune-go-api-green" "$WORK/actions.log" | head -1 | cut -d: -f1)
up_line=$(grep -nF "up -d --no-deps go-api-green" "$WORK/actions.log" | head -1 | cut -d: -f1)
{ [ -n "$logs_line" ] && [ "$logs_line" -lt "$up_line" ]; } || fail "the logs were not read before the colour was recreated"

CASE="no archive is attempted when the idle colour has no container"
setup_case blue yes yes no
expect_rc 0
expect_no_action "docker logs"
[ -e "$WORK/home/altune-logs" ] && fail "the altune-logs directory was created with nothing to archive"

CASE="a failing docker logs only warns, leaves no partial file, and the deploy still succeeds"
IDLE_CONTAINER=altune-go-api-green LOGS_FAIL=yes setup_case blue yes yes no
expect_rc 0
expect_upstream "reverse_proxy altune-go-api-green:8000"
grep -qF "WARNING: could not archive the logs of go-api-green" "$WORK/out.log" || fail "expected an archive warning"
[ -z "$(ls -A "$WORK/home/altune-logs" 2>/dev/null)" ] || fail "a failed archive left a file behind"

CASE="an unwritable log directory only warns and the deploy still succeeds"
: >"$parent/not-a-dir"
ARCHIVE_HOME="$parent/not-a-dir" IDLE_CONTAINER=altune-go-api-green setup_case blue yes yes no
expect_rc 0
expect_upstream "reverse_proxy altune-go-api-green:8000"
grep -qF "WARNING: could not archive" "$WORK/out.log" || fail "expected an archive warning"

CASE="archives older than 30 days are pruned and newer ones kept"
mkdir -p "$parent/prune-home/altune-logs"
touch -d '40 days ago' "$parent/prune-home/altune-logs/go-api-blue-old.log.gz"
touch -d '5 days ago' "$parent/prune-home/altune-logs/go-api-blue-recent.log.gz"
ARCHIVE_HOME="$parent/prune-home" IDLE_CONTAINER=altune-go-api-green setup_case blue yes yes no
expect_rc 0
[ -e "$parent/prune-home/altune-logs/go-api-blue-old.log.gz" ] && fail "the 40-day-old archive was kept"
[ -e "$parent/prune-home/altune-logs/go-api-blue-recent.log.gz" ] || fail "the 5-day-old archive was pruned"

site_imports() {
    awk -v site="$1" '
        ($1 == site || $1 == site ",") && $NF == "{" { inside = 1; next }
        inside && /^}/ { inside = 0 }
        inside && $1 == "import" && $2 ~ /\.conf$/ { print $2 }
    ' "$HERE/Caddyfile" | sort -u
}

mounted_host_path() {
    sed -n "s|^ *- \./\([^:]*\):$1:ro\$|\1|p" "$HERE/compose.prod.yml"
}

expect_internal_listener_serves() {
    local host_path
    host_path=$(mounted_host_path "$(site_imports "http://:8081")")
    [ -n "$host_path" ] || fail "the :8081 listener imports no file compose mounts into caddy"
    [ "$(cat "$WORK/api/deploy/$host_path" 2>/dev/null)" = "$1" ] ||
        fail "the :8081 listener's upstream is not '$1'"
}

CASE="a flip moves the internal overseer listener with the public site"
setup_case blue yes yes no
expect_rc 0
expect_internal_listener_serves "reverse_proxy altune-go-api-green:8000"

CASE="a rollback moves the internal overseer listener back with the public site"
setup_case blue yes no no
expect_rc 1
expect_internal_listener_serves "reverse_proxy altune-go-api-blue:8000"

CASE="each internal listener imports exactly its public site's upstream"
[ "$(site_imports "http://:8081")" = "$(site_imports altune.duckdns.org)" ] ||
    fail ":8081 does not import the prod site's upstream file"
[ "$(site_imports "http://:8082")" = "$(site_imports altune-staging.duckdns.org)" ] ||
    fail ":8082 does not import the staging site's upstream file"
[ -n "$(site_imports "http://:8081")" ] || fail "no :8081 internal listener in the Caddyfile"
[ -n "$(site_imports "http://:8082")" ] || fail "no :8082 internal listener in the Caddyfile"

CASE="the internal listeners are never published to the host"
grep -Eq '^ *- "?([0-9.]+:)?808[12]:' "$HERE/compose.prod.yml" &&
    fail "compose.prod.yml publishes an internal overseer listener port"

if [ "$FAILURES" -gt 0 ]; then
    printf '\n%s check(s) failed\n' "$FAILURES"
    exit 1
fi

printf 'all blue-green deploy checks passed\n'
