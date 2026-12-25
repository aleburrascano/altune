#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT
FAILURES=0

mkdir -p "$WORK/bin" "$WORK/api/deploy/ops" "$WORK/api/deploy/caddy"
cp "$HERE/search-catalog-load.sh" "$WORK/api/deploy/ops/"
cp "$HERE/../prod_host.sh" "$WORK/api/deploy/"
printf 'reverse_proxy altune-go-api-green:8000\n' >"$WORK/api/deploy/caddy/upstream.conf"
printf 'YTDLP_COOKIE_FILE=/data/cookies.txt\nDATABASE_URL=postgresql://app-role@db/altune\n' >"$WORK/api/.env.production"
write_migrate_env() {
    printf 'MIGRATE_DATABASE_URL=postgresql://owner-role@db/altune\n' >"$WORK/api/.env.migrate.production"
    chmod 600 "$WORK/api/.env.migrate.production"
}
write_migrate_env
cat >"$WORK/bin/docker" <<'EOF'
#!/usr/bin/env bash
echo "docker $*" >>"$STUB_LOG"
[ "$1" != ps ] || { [ -z "${STUB_RUNNING:-}" ] || echo 4f2a9c1d; exit 0; }
[ "$1" != run ] || echo "container DATABASE_URL=${DATABASE_URL:-}" >>"$STUB_LOG"
[ "$1" != run ] || exit "${STUB_RUN_RC:-0}"
EOF
cat >"$WORK/bin/psql" <<'EOF'
#!/usr/bin/env bash
sql="${*: -1}"
case "$sql" in
    *count*) echo "psql count shadows" >>"$STUB_LOG"; [ "${STUB_PSQL_RC:-0}" = 0 ] || exit "$STUB_PSQL_RC"; echo "${STUB_SHADOWS:-0}" ;;
    *DROP*) echo "psql drop shadows" >>"$STUB_LOG" ;;
    *) echo "psql other" >>"$STUB_LOG" ;;
esac
EOF
cat >"$WORK/bin/df" <<'EOF'
#!/usr/bin/env bash
echo "df $*" >>"$STUB_LOG"
printf 'Filesystem 1024-blocks Used Available Capacity Mounted on\n/dev/sda1 100000000 1 %s 1%% /\n' "$STUB_FREE_KB"
EOF
chmod +x "$WORK/bin/docker" "$WORK/bin/df" "$WORK/bin/psql"

NEED_KB=$((2 * 3500 * 1024 + 2000 * 1024))

run_script() {
    : >"$WORK/actions.log"
    STUB_FREE_KB="${STUB_FREE_KB:-$((NEED_KB + 1))}" STUB_LOG="$WORK/actions.log" PATH="$WORK/bin:$PATH" bash "$WORK/api/deploy/ops/search-catalog-load.sh" >"$WORK/out.log" 2>&1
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

expect_no_run() {
    ! grep -q '^docker run ' "$WORK/actions.log" || fail "a container started"
}

CASE="the load runs the active colour at the lowest CPU weight with the cookie path blanked"
run_script
expect_rc 0
expect_run "--cpu-shares 2 "
expect_run "--env YTDLP_COOKIE_FILE= "
expect_run "altune-go-api:green search-catalog-load"

CASE="the load connects as the migrator, which owns the mirror's tables, and the URL stays off the command line"
expect_run "--env-file .env.production --env DATABASE_URL --env YTDLP_COOKIE_FILE= "
grep -q '^container DATABASE_URL=postgresql://owner-role@db/altune$' "$WORK/actions.log" || fail "want the migrator URL in the container's DATABASE_URL"
! grep -q '^docker run .*owner-role' "$WORK/actions.log" || fail "the migrator URL is on the docker command line"

CASE="the free disk is read where Docker keeps the database"
grep -q '^df -Pk /var/lib/docker$' "$WORK/actions.log" || fail "want df -Pk /var/lib/docker"

CASE="exactly twice the mirror plus 2 GB free is enough"
STUB_FREE_KB=$NEED_KB run_script
expect_rc 0

CASE="less than twice the mirror plus 2 GB free fails before any container starts"
STUB_FREE_KB=$((NEED_KB - 1)) run_script
expect_rc 1
expect_no_run
grep -q 'the load needs 9000 MB' "$WORK/out.log" || fail "want the needed space named"

CASE="a free disk that does not read as a number fails before any container starts"
STUB_FREE_KB=unknown run_script
expect_rc 1
expect_no_run

CASE="shadow tables an earlier load left are dropped before the free disk is read"
STUB_SHADOWS=3 run_script
expect_rc 0
drop_at=$(grep -n '^psql drop shadows$' "$WORK/actions.log" | cut -d: -f1)
df_at=$(grep -n '^df ' "$WORK/actions.log" | cut -d: -f1)
[ -n "$drop_at" ] && [ -n "$df_at" ] && [ "$drop_at" -lt "$df_at" ] || fail "want the leftover shadows dropped before df reads the free disk"
grep -q 'dropping 3 shadow tables' "$WORK/out.log" || fail "want the dropped shadows counted in the log"

CASE="with no shadow tables left nothing is dropped"
STUB_SHADOWS=0 run_script
expect_rc 0
! grep -q '^psql drop shadows$' "$WORK/actions.log" || fail "a drop ran with no shadow tables"

CASE="a shadow count that fails stops the script before any container starts"
STUB_PSQL_RC=1 run_script
expect_rc 1
expect_no_run

CASE="a load already running stops the script before it drops any shadow"
STUB_RUNNING=1 STUB_SHADOWS=3 run_script
expect_rc 1
expect_no_run
! grep -q '^psql ' "$WORK/actions.log" || fail "the running load's shadows were touched"

CASE="a failed load fails the script"
STUB_RUN_RC=1 run_script
expect_rc 1

CASE="a missing migrator env file fails before any container starts"
rm "$WORK/api/.env.migrate.production"
run_script
expect_rc 1
expect_no_run
write_migrate_env

CASE="a migrator env file others can read fails before any container starts"
chmod 644 "$WORK/api/.env.migrate.production"
run_script
expect_rc 1
expect_no_run
write_migrate_env

CASE="a missing env file fails before any container starts"
rm "$WORK/api/.env.production"
run_script
expect_rc 1
expect_no_run

if [ "$FAILURES" -gt 0 ]; then
    printf '%d failure(s)\n' "$FAILURES"
    exit 1
fi
echo "search-catalog-load: all cases passed"
