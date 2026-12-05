#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
parent=$(mktemp -d)
trap 'rm -rf "$parent"' EXIT
FAILURES=0
SHA=0123456789abcdef0123456789abcdef01234567

setup_case() {
    local failing=${STUB_FAIL:-none}
    WORK=$(mktemp -d -p "$parent")
    mkdir -p "$WORK/bin" "$WORK/altune/apps/api/deploy"
    for step in staging prod-migrate blue-green overseer smoke; do
        cat >"$WORK/altune/apps/api/deploy/$step.sh" <<EOF
printf '%s %s container=%s\n' "$step" "\$*" "\${SMOKE_GOAPI_CONTAINER:-}" >> "$WORK/steps.log"
[ "$step" != "$failing" ]
EOF
    done
    printf 'active_color() { printf green; }\n' >"$WORK/altune/apps/api/deploy/prod_host.sh"
    mkdir -p "$WORK/altune/apps/api/deploy/caddy"
    printf 'reverse_proxy altune-go-api-green:8000\n' >"$WORK/altune/apps/api/deploy/caddy/upstream.conf"
    for tool in git docker; do
        cat >"$WORK/bin/$tool" <<EOF
#!/usr/bin/env bash
printf '%s %s\n' "$tool" "\$*" >> "$WORK/steps.log"
if [ "$tool" = docker ] && [ "\${1:-}" = ps ]; then printf '%s\n' "\${STUB_PS:-}"; fi
if [ "$tool" = git ] && [ -d "$WORK/next" ] && [[ "\$*" == *"reset --hard"* ]]; then
    rm -rf "$WORK/altune/services"
    cp -r "$WORK/next/." "$WORK/altune/"
fi
EOF
    done
    chmod +x "$WORK/bin"/*
    : >"$WORK/steps.log"
    unset STUB_FAIL
}

release() {
    (PATH="$WORK/bin:$PATH" ALTUNE_DIR="$WORK/altune" LOCK_FILE="$WORK/lock" LOCK_TIMEOUT=2 \
        bash "$HERE/release.sh" "$@" >"$WORK/out.log" 2>&1)
    RC=$?
}

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    FAILURES=$((FAILURES + 1))
}

expect_rc() {
    [ "$RC" = "$1" ] || fail "expected exit $1, got $RC ($(tail -1 "$WORK/out.log"))"
}

expect_steps() {
    local got
    got=$(cut -d' ' -f1 "$WORK/steps.log" | tr '\n' ' ')
    [ "$got" = "$1" ] || fail "expected steps '$1', got '$got'"
}

expect_step() {
    grep -qxF "$1" "$WORK/steps.log" || fail "expected step '$1' in: $(tr '\n' '|' <"$WORK/steps.log")"
}

CASE="staging resets the checkout to the sha and deploys only staging"
setup_case
release staging "$SHA"
expect_rc 0
expect_steps "git git git staging docker "
expect_step "git -C $WORK/altune reset --hard $SHA"
expect_step "docker image prune -f"

CASE="prod migrates, flips, deploys the overseer, then smokes the live colour at the sha"
setup_case
release prod "$SHA" https://prod.example.test
expect_rc 0
expect_steps "git git git docker prod-migrate blue-green overseer smoke docker "
expect_step "smoke https://prod.example.test altune-overseer $SHA container=altune-go-api-green"

CASE="a failed migration stops prod before the flip"
STUB_FAIL=prod-migrate setup_case
release prod "$SHA" https://prod.example.test
expect_rc 1
expect_steps "git git git docker prod-migrate "

CASE="a failed prod smoke fails the release"
STUB_FAIL=smoke setup_case
release prod "$SHA" https://prod.example.test
expect_rc 1

CASE="prod without a public url fails before touching the checkout"
setup_case
release prod "$SHA"
expect_rc 1
expect_steps ""

CASE="an unknown tier fails before touching the checkout"
setup_case
release canary "$SHA"
expect_rc 1
expect_steps ""

CASE="a short or moving ref fails before touching the checkout"
for bad in main 0123456 "$SHA "; do
    setup_case
    release staging "$bad"
    expect_rc 1
    expect_steps ""
done

CASE="a held lock times the release out before touching the checkout"
setup_case
exec 8>"$WORK/lock"
flock 8
(PATH="$WORK/bin:$PATH" ALTUNE_DIR="$WORK/altune" LOCK_FILE="$WORK/lock" LOCK_TIMEOUT=1 \
    bash "$HERE/release.sh" staging "$SHA" 8>&- >"$WORK/out.log" 2>&1)
RC=$?
exec 8>&-
expect_rc 1
expect_steps ""

CASE="prod smokes the colour the real prod_host.sh reads from the live upstream"
setup_case
cp "$HERE/prod_host.sh" "$WORK/altune/apps/api/deploy/prod_host.sh"
mkdir -p "$WORK/altune/apps/api/deploy/caddy"
printf 'reverse_proxy altune-go-api-green:8000\n' >"$WORK/altune/apps/api/deploy/caddy/upstream.conf"
release prod "$SHA" https://prod.example.test
expect_rc 0
expect_step "smoke https://prod.example.test altune-overseer $SHA container=altune-go-api-green"

CASE="prod smokes the colour of a pre-move upstream file without the adoption notice in the name"
setup_case
cp "$HERE/prod_host.sh" "$WORK/altune/apps/api/deploy/prod_host.sh"
mkdir -p "$WORK/altune/apps/api/caddy"
printf 'reverse_proxy altune-go-api-green:8000\n' >"$WORK/altune/apps/api/caddy/upstream.conf"
rm "$WORK/altune/apps/api/deploy/caddy/upstream.conf"
STUB_PS=altune-go-api-green release prod "$SHA" https://prod.example.test
expect_rc 0
expect_step "smoke https://prod.example.test altune-overseer $SHA container=altune-go-api-green"

CASE="prod refuses a stale upstream file that names a colour that is not running"
setup_case
STUB_PS=altune-go-api-blue release prod "$SHA" https://prod.example.test
expect_rc 1
expect_steps "git git git docker "
grep -q 'file is stale' "$WORK/out.log" || fail "the refusal should say the file is stale: $(tail -1 "$WORK/out.log")"

CASE="prod accepts an upstream file whose colour is running"
setup_case
STUB_PS=altune-go-api-green release prod "$SHA" https://prod.example.test
expect_rc 0

CASE="prod refuses to guess the live colour when a colour runs but its upstream file is missing"
setup_case
rm "$WORK/altune/apps/api/deploy/caddy/upstream.conf"
STUB_PS=altune-go-api-blue release prod "$SHA" https://prod.example.test
expect_rc 1
expect_steps "git git git docker "
grep -q 'upstream.conf is missing' "$WORK/out.log" || fail "the refusal should name the missing file: $(tail -1 "$WORK/out.log")"

CASE="prod with no colour running and no upstream file still releases, for the first deploy"
setup_case
rm "$WORK/altune/apps/api/deploy/caddy/upstream.conf"
release prod "$SHA" https://prod.example.test
expect_rc 0

old_name=go-api
old_dir=services/$old_name

CASE="a release started from the old checkout folder runs from a copy and finishes in apps/api after the folder moves"
setup_case
mkdir -p "$WORK/next" "$WORK/altune/$old_dir/deploy"
cp -r "$WORK/altune/apps" "$WORK/next/apps"
rm -rf "$WORK/altune/apps"
printf 'old layout\n' >"$WORK/altune/$old_dir/deploy/marker"
cp "$HERE/release.sh" "$WORK/copy-of-release.sh"
(cd "$WORK/altune/$old_dir" && PATH="$WORK/bin:$PATH" ALTUNE_DIR="$WORK/altune" LOCK_FILE="$WORK/lock" LOCK_TIMEOUT=2 \
    bash "$WORK/copy-of-release.sh" prod "$SHA" https://prod.example.test >"$WORK/out.log" 2>&1)
RC=$?
expect_rc 0
expect_steps "git git git docker prod-migrate blue-green overseer smoke docker "
[ ! -e "$WORK/altune/services" ] || fail "the old folder should be gone after the reset"

CASE="untracked VM state left in the old folder moves into apps/api during the release"
setup_case
mkdir -p "$WORK/altune/$old_dir/deploy/caddy"
printf 'secret\n' >"$WORK/altune/$old_dir/.env.production"
printf 'reverse_proxy altune-go-api-blue:8000\n' >"$WORK/altune/$old_dir/deploy/caddy/upstream.conf"
rm "$WORK/altune/apps/api/deploy/caddy/upstream.conf"
STUB_PS=altune-go-api-blue release prod "$SHA" https://prod.example.test
expect_rc 0
[ "$(cat "$WORK/altune/apps/api/.env.production")" = secret ] || fail ".env.production should arrive in apps/api"
grep -q blue "$WORK/altune/apps/api/deploy/caddy/upstream.conf" || fail "the live colour file should arrive in apps/api"
[ ! -e "$WORK/altune/$old_dir/.env.production" ] || fail "the old copy should be moved, not left behind"

CASE="a state file that differs between the old and new folder stops the release"
setup_case
mkdir -p "$WORK/altune/$old_dir"
printf 'one\n' >"$WORK/altune/$old_dir/.env.staging"
printf 'two\n' >"$WORK/altune/apps/api/.env.staging"
release staging "$SHA"
expect_rc 1
grep -q 'differ' "$WORK/out.log" || fail "the message should say the copies differ: $(tail -1 "$WORK/out.log")"

CASE="a sha that has no apps/api fails loudly instead of releasing from a stale folder"
setup_case
rm -rf "$WORK/altune/apps"
release staging "$SHA"
expect_rc 1
grep -q 'has no apps/api' "$WORK/out.log" || fail "the message should say there is no apps/api: $(tail -1 "$WORK/out.log")"

if [ "$FAILURES" -gt 0 ]; then
    printf '\n%s check(s) failed\n' "$FAILURES"
    exit 1
fi

printf 'all release checks passed\n'
