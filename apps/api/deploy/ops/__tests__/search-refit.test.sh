#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
FAILURES=0

mkdir -p "$WORK/bin" "$WORK/api/deploy/ops" "$WORK/api/deploy/caddy"
cp "$HERE/search-refit.sh" "$WORK/api/deploy/ops/"
cp "$HERE/../prod_host.sh" "$WORK/api/deploy/"
printf 'reverse_proxy altune-go-api-green:8000\n' >"$WORK/api/deploy/caddy/upstream.conf"
printf 'YTDLP_COOKIE_FILE=/data/cookies.txt\n' >"$WORK/api/.env.production"
cat >"$WORK/bin/docker" <<'EOF'
#!/usr/bin/env bash
echo "docker $*" >>"$STUB_LOG"
[ "$1" != run ] || exit "${STUB_RUN_RC:-0}"
EOF
chmod +x "$WORK/bin/docker"

run_script() {
    : >"$WORK/actions.log"
    STUB_LOG="$WORK/actions.log" PATH="$WORK/bin:$PATH" bash "$WORK/api/deploy/ops/search-refit.sh" >"$WORK/out.log" 2>&1
    RC=$?
}

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    sed 's/^/      /' "$WORK/out.log" "$WORK/actions.log"
    FAILURES=$((FAILURES + 1))
}

expect_rc() {
    [ "$RC" -eq "$1" ] || fail "want exit $1, got $RC"
}

expect_run() {
    local ran
    ran=$(grep '^docker run ' "$WORK/actions.log")
    [[ "$ran" == *"$1"* ]] || fail "want a docker run with: $1"
}

CASE="the cookie path is blanked after the env file, since the container mounts no jar"
run_script
expect_rc 0
expect_run "--env-file .env.production --env YTDLP_COOKIE_FILE= "

CASE="the refit runs the active colour at the lowest CPU weight"
expect_run "--cpu-shares 2 "
expect_run "altune-go-api:green search-refit"

CASE="a failed refit fails the script"
STUB_RUN_RC=1 run_script
expect_rc 1

CASE="a missing env file fails before any container starts"
rm "$WORK/api/.env.production"
run_script
expect_rc 1
! grep -q '^docker run ' "$WORK/actions.log" || fail "a container started"

if [ "$FAILURES" -gt 0 ]; then
    printf '%d failure(s)\n' "$FAILURES"
    exit 1
fi
echo "search-refit: all cases passed"
