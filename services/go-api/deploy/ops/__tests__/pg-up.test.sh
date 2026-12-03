#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="pg-up-test-$$"
WORK=$(mktemp -d)
REAL_DOCKER=$(command -v docker)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

setup_tree() {
    mkdir -p "$WORK/api/deploy/ops" "$WORK/bin" "$WORK/secrets"
    cp "$HERE/deploy/prod_host.sh" "$HERE/deploy/compose.postgres.yml" "$WORK/api/deploy/"
    cp "$HERE/deploy/ops/pg-up.sh" "$HERE/deploy/ops/pg-lib.sh" "$WORK/api/deploy/ops/"
    printf '#!/usr/bin/env bash\n[ "$1" = compose ] && { echo "docker $*" >>"%s/compose.log"; exit 0; }\nexec "%s" "$@"\n' \
        "$WORK" "$REAL_DOCKER" >"$WORK/bin/docker"
    chmod +x "$WORK/bin/docker"
    chmod 700 "$WORK/secrets"
    printf 'AWS_ACCESS_KEY_ID=access-id\nAWS_SECRET_ACCESS_KEY=secret-value\n' >"$WORK/secrets/oci.env"
    chmod 600 "$WORK/secrets/oci.env"
    : >"$WORK/compose.log"
}

pg_up() {
    (cd "$WORK/api" && PATH="$WORK/bin:$PATH" PG_CONTAINER="$CLUSTER" PG_SECRETS_DIR="$WORK/secrets" PG_HEALTH_TIMEOUT=30 \
        bash deploy/ops/pg-up.sh "$@") >"$WORK/out" 2>&1
}

mode() {
    stat -c %a "$1"
}

test_refusals() {
    pg_up prod
    check "an unknown tier exits 2" 2 "$?"
    chmod 755 "$WORK/secrets"
    pg_up staging
    check "a loose secrets dir fails" 1 "$?"
    check_out "the refusal names the mode" "must be a directory with mode 700"
    chmod 700 "$WORK/secrets"
    chmod 644 "$WORK/secrets/oci.env"
    pg_up staging
    check "a loose bucket key file fails" 1 "$?"
    chmod 600 "$WORK/secrets/oci.env"
    printf 'AWS_ACCESS_KEY_ID=access-id\n' >"$WORK/secrets/oci.env"
    pg_up staging
    check "a key file without the secret fails" 1 "$?"
    check_out "the refusal names the key" "AWS_SECRET_ACCESS_KEY is unset"
    check "nothing was brought up by a refused run" 0 "$(grep -c . "$WORK/compose.log" || true)"
    printf 'AWS_ACCESS_KEY_ID=access-id\nAWS_SECRET_ACCESS_KEY=secret-value\n' >"$WORK/secrets/oci.env"
}

test_first_run_creates_everything() {
    pg_up staging
    check "the first run succeeds" 0 "$?"
    check "compose brought the cluster up" 1 "$(grep -c 'compose -f deploy/compose.postgres.yml up -d --build' "$WORK/compose.log")"
    check "the superuser env is mode 600" 600 "$(mode "$WORK/secrets/pg.env")"
    check "the owner role is a login that cannot be superuser" "t|f|t|t" \
        "$(sql -c "SELECT rolcanlogin, rolsuper, rolcreaterole, rolbypassrls FROM pg_roles WHERE rolname = 'altune_staging_owner'")"
    check "the health role is a login-less role" "f|f" \
        "$(sql -c "SELECT rolcanlogin, rolsuper FROM pg_roles WHERE rolname = 'altune_pg_health'")"
    check "the health role runs the two WAL reads" "t|t" \
        "$(sql -c "SELECT has_function_privilege('altune_pg_health', 'pg_ls_waldir()', 'EXECUTE'), has_function_privilege('altune_pg_health', 'pg_ls_archive_statusdir()', 'EXECUTE')")"
    check "the health role cannot list arbitrary directories" f \
        "$(sql -c "SELECT has_function_privilege('altune_pg_health', 'pg_ls_dir(text)', 'EXECUTE')")"
    check "the owner cannot run the WAL reads itself" f \
        "$(sql -c "SELECT has_function_privilege('altune_staging_owner', 'pg_ls_waldir()', 'EXECUTE')")"
    check "the owner may hand the health role to the app role" t \
        "$(sql -c "SELECT admin_option FROM pg_auth_members WHERE roleid = 'altune_pg_health'::regrole AND member = 'altune_staging_owner'::regrole")"
    check "the tier database exists and belongs to the owner" altune_staging_owner \
        "$(sql -c "SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = 'altune_staging'")"
    check "the staged env is mode 600" 600 "$(mode "$WORK/api/.env.migrate.staging.pg")"
    check "the staged env names the docker-network address" 1 \
        "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:[0-9a-f]\{48\}@172.30.0.2:5432/altune_staging?sslmode=disable$' "$WORK/api/.env.migrate.staging.pg")"
    check "the staged env names the tier's app role" 1 "$(grep -c '^APP_ROLE=altune_staging_app$' "$WORK/api/.env.migrate.staging.pg")"
    local password
    password=$(sed -nE 's#^MIGRATE_DATABASE_URL=[a-z]+://[^:]+:([^@]+)@.*#\1#p' "$WORK/api/.env.migrate.staging.pg")
    check "the owner password never reaches the output" 0 "$(grep -cF -- "$password" "$WORK/out")"
    check "the superuser password never reaches the output" 0 "$(grep -cF -- "$(sed 's/^POSTGRES_PASSWORD=//' "$WORK/secrets/pg.env")" "$WORK/out")"
}

test_second_run_changes_nothing() {
    local before after
    before=$(cat "$WORK/api/.env.migrate.staging.pg")
    pg_up staging
    check "a second run succeeds" 0 "$?"
    after=$(cat "$WORK/api/.env.migrate.staging.pg")
    check "a second run keeps the owner password" "$before" "$after"
}

test_lost_staged_env_resets_the_password() {
    local before
    before=$(cat "$WORK/api/.env.migrate.staging.pg")
    rm -f "$WORK/api/.env.migrate.staging.pg"
    pg_up staging
    check "a run after losing the staged env succeeds" 0 "$?"
    check "the staged env is back" 1 "$([ -f "$WORK/api/.env.migrate.staging.pg" ] && echo 1 || echo 0)"
    check "the password changed" 0 "$([ "$before" = "$(cat "$WORK/api/.env.migrate.staging.pg")" ] && echo 1 || echo 0)"
}

test_a_moved_tier_needs_no_staged_env() {
    rm -f "$WORK/api/.env.migrate.staging.pg"
    printf 'MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:x@172.30.0.2:5432/altune_staging\n' >"$WORK/api/.env.migrate.staging"
    pg_up staging
    check "a moved tier reruns cleanly" 0 "$?"
    check "no staged env is written once the tier is moved" 0 "$([ -f "$WORK/api/.env.migrate.staging.pg" ] && echo 1 || echo 0)"
}

build_image
start_cluster "$CLUSTER" "$WORK/store"
setup_tree
test_refusals
test_first_run_creates_everything
test_second_run_changes_nothing
test_lost_staged_env_resets_the_password
test_a_moved_tier_needs_no_staged_env

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "pg-up: all checks passed"
