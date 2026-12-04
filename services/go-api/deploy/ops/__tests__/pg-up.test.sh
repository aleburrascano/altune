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
    mkdir -p "$WORK/api/deploy/postgres"
    cp "$HERE/deploy/postgres/tls-setup.sh" "$WORK/api/deploy/postgres/"
    cp "$HERE/deploy/prod_host.sh" "$HERE/deploy/compose.postgres.yml" "$WORK/api/deploy/"
    cp "$HERE/deploy/ops/pg-up.sh" "$HERE/deploy/ops/pg-lib.sh" "$HERE/deploy/ops/pg-backup.sh" "$WORK/api/deploy/ops/"
    cat >"$WORK/bin/docker" <<STUB
#!/usr/bin/env bash
[ "\$1" = compose ] && { echo "docker \$*" >>"$WORK/compose.log"; exit 0; }
if [ -f "$WORK/recreate" ] && [ "\$1" = inspect ] && [ "\$3" = '{{.Id}}' ]; then
    n=\$(cat "$WORK/id-calls" 2>/dev/null || echo 0)
    echo \$((n + 1)) >"$WORK/id-calls"
    [ "\$n" -lt 1 ] && echo id-before || echo id-after
    exit 0
fi
exec "$REAL_DOCKER" "\$@"
STUB
    chmod +x "$WORK/bin/docker"
    chmod 700 "$WORK/secrets"
    printf 'AWS_ACCESS_KEY_ID=access-id\nAWS_SECRET_ACCESS_KEY=secret-value\n' >"$WORK/secrets/oci.env"
    chmod 600 "$WORK/secrets/oci.env"
    : >"$WORK/compose.log"
}

pg_up() {
    (cd "$WORK/api" && PATH="$WORK/bin:$PATH" PG_CONTAINER="$CLUSTER" PG_SECRETS_DIR="$WORK/secrets" PG_HEALTH_TIMEOUT=30 \
        PG_IMAGE="$IMAGE" PG_TLS_VOLUME="$(tls_volume_of "$CLUSTER")" bash deploy/ops/pg-up.sh "$@") >"$WORK/out" 2>&1
}

mode() {
    stat -c %a "$1"
}

test_refusals() {
    pg_up bogus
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
        "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_staging_owner:[0-9a-f]\{48\}@172.30.0.2:5432/altune_staging?sslmode=require$' "$WORK/api/.env.migrate.staging.pg")"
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

base_backups() {
    docker exec "$CLUSTER" find /store/basebackups_005 -name '*_backup_stop_sentinel.json' 2>/dev/null | wc -l | tr -d ' '
}

simulate_recreate() {
    touch "$WORK/recreate"
    rm -f "$WORK/id-calls"
}

test_prod_gets_its_own_role_database_and_env() {
    pg_up prod
    check "a prod run succeeds" 0 "$?"
    check "the prod owner role is a login that cannot be superuser" "t|f|t|t" \
        "$(sql -c "SELECT rolcanlogin, rolsuper, rolcreaterole, rolbypassrls FROM pg_roles WHERE rolname = 'altune_prod_owner'")"
    check "the prod database exists and belongs to the prod owner" altune_prod_owner \
        "$(sql -c "SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = 'altune_prod'")"
    check "the owner may hand the health role to the prod app role" t \
        "$(sql -c "SELECT admin_option FROM pg_auth_members WHERE roleid = 'altune_pg_health'::regrole AND member = 'altune_prod_owner'::regrole")"
    check "the staged env carries the production env name and is mode 600" 600 "$(mode "$WORK/api/.env.migrate.production.pg")"
    check "no staged env is named after the short tier" 0 "$([ -f "$WORK/api/.env.migrate.prod.pg" ] && echo 1 || echo 0)"
    check "the staged env names the prod database, owner and app role" 1 \
        "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_prod_owner:[0-9a-f]\{48\}@172.30.0.2:5432/altune_prod?sslmode=require$' "$WORK/api/.env.migrate.production.pg")"
    check "the staged env names the prod app role" 1 "$(grep -c '^APP_ROLE=altune_prod_app$' "$WORK/api/.env.migrate.production.pg")"
    check "staging's database and staged env are untouched" "altune_staging_owner" "$(sql -c "SELECT pg_get_userbyid(datdba) FROM pg_database WHERE datname = 'altune_staging'")"
}

test_a_recreate_takes_a_fresh_base_backup() {
    local before
    before=$(base_backups)
    pg_up staging
    check "a run that leaves the container alone succeeds" 0 "$?"
    check "no base backup is taken when nothing was recreated" "$before" "$(base_backups)"
    simulate_recreate
    pg_up staging
    check "a run that recreates the container succeeds" 0 "$?"
    check_out "the recreate is reported" "the cluster container was recreated; taking a fresh base backup"
    check "a fresh base backup is in the bucket" $((before + 1)) "$(base_backups)"
    rm -f "$WORK/recreate"
}

test_a_failed_base_backup_fails_the_run() {
    cp "$WORK/api/deploy/ops/pg-backup.sh" "$WORK/pg-backup.real"
    printf '#!/usr/bin/env bash\nexit 1\n' >"$WORK/api/deploy/ops/pg-backup.sh"
    simulate_recreate
    pg_up staging
    check "a recreate whose base backup fails fails the run" 1 "$?"
    check_out "the failure says what to run" "bash deploy/ops/pg-backup.sh base"
    cp "$WORK/pg-backup.real" "$WORK/api/deploy/ops/pg-backup.sh"
    rm -f "$WORK/recreate"
}

tls_serial() {
    docker run --rm -v "$(tls_volume_of "$CLUSTER"):/tls:ro" --entrypoint openssl "$IMAGE" x509 -noout -serial -in /tls/server.crt
}

test_tls_is_on_and_kept() {
    pg_up staging
    check "a run on a TLS cluster succeeds" 0 "$?"
    check_out "TLS is reported on" "TLS is on"
    check "the server says ssl is on" on "$(sql -c 'SHOW ssl')"
    check "the key is mode 600 and owned by postgres" "600 postgres" \
        "$(docker run --rm -v "$(tls_volume_of "$CLUSTER"):/tls:ro" --entrypoint stat "$IMAGE" -c '%a %U' /tls/server.key)"
    local before
    before=$(tls_serial)
    pg_up staging
    check "a second run keeps the certificate" "$before" "$(tls_serial)"
}

test_a_nearly_expired_certificate_is_renewed() {
    local before
    before=$(tls_serial)
    PG_TLS_RENEW_BEFORE_DAYS=5000 pg_up staging
    check "a run with a short-lived certificate succeeds" 0 "$?"
    check_out "the renewal is reported" "the server certificate was renewed and the running server reloaded it"
    check "the certificate changed" 1 "$([ "$before" != "$(tls_serial)" ] && echo 1 || echo 0)"
    check "the running server still has TLS on" on "$(sql -c 'SHOW ssl')"
}

test_a_plaintext_staged_env_is_upgraded() {
    printf 'MIGRATE_DATABASE_URL=postgresql://altune_prod_owner:abc@172.30.0.2:5432/altune_prod?sslmode=disable\nAPP_ROLE=altune_prod_app\n' >"$WORK/api/.env.migrate.production.pg"
    pg_up prod
    check "a run over a plaintext staged env succeeds" 0 "$?"
    check "the staged URL now says require and keeps its password" 1 \
        "$(grep -c '^MIGRATE_DATABASE_URL=postgresql://altune_prod_owner:abc@172.30.0.2:5432/altune_prod?sslmode=require$' "$WORK/api/.env.migrate.production.pg")"
    check "the staged env keeps mode 600" 600 "$(mode "$WORK/api/.env.migrate.production.pg")"
}

build_image
PG_TEST_TLS=1 start_cluster "$CLUSTER" "$WORK/store"
setup_tree
test_refusals
test_first_run_creates_everything
test_second_run_changes_nothing
test_lost_staged_env_resets_the_password
test_a_moved_tier_needs_no_staged_env
test_prod_gets_its_own_role_database_and_env
test_tls_is_on_and_kept
test_a_nearly_expired_certificate_is_renewed
test_a_plaintext_staged_env_is_upgraded
test_a_recreate_takes_a_fresh_base_backup
test_a_failed_base_backup_fails_the_run

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "pg-up: all checks passed"
