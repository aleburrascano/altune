#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
CLUSTER="gotrue-up-test-$$"
WORK=$(mktemp -d)
REAL_DOCKER=$(command -v docker)
AUTH_ROLE=altune_staging_auth
OWNER_ROLE=altune_staging_owner
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    remove_cluster "$CLUSTER" "$WORK"
}
trap cleanup EXIT

setup_tree() {
    mkdir -p "$WORK/api/deploy/ops" "$WORK/api/deploy/gotrue" "$WORK/bin"
    cp "$HERE/deploy/prod_host.sh" "$HERE/deploy/compose.gotrue.yml" "$WORK/api/deploy/"
    cp "$HERE/deploy/ops/gotrue-up.sh" "$HERE/deploy/ops/pg-lib.sh" "$WORK/api/deploy/ops/"
    cp "$HERE/deploy/gotrue/staging.env.example" "$HERE/deploy/gotrue/prod.env.example" "$HERE/deploy/gotrue/auth-role.sql" "$WORK/api/deploy/gotrue/"
    cat >"$WORK/bin/docker" <<STUB
#!/usr/bin/env bash
if [ "\$1" = compose ]; then
    echo "docker \$* secrets=\$GOTRUE_SECRETS_DIR project=\$COMPOSE_PROJECT_NAME container=\$GOTRUE_CONTAINER tier=\$GOTRUE_TIER" >>"$WORK/compose.log"
    exit 0
fi
if [ "\$1" = inspect ] && [[ "\${@: -1}" == altune-*-gotrue ]]; then
    echo healthy
    exit 0
fi
exec "$REAL_DOCKER" "\$@"
STUB
    chmod +x "$WORK/bin/docker"
    : >"$WORK/compose.log"
}

seed_restored_tier() {
    sql -c "CREATE ROLE $OWNER_ROLE LOGIN CREATEROLE NOSUPERUSER"
    sql -c "CREATE DATABASE altune_staging OWNER $OWNER_ROLE"
    sql -d altune_staging <<SQL
CREATE SCHEMA auth AUTHORIZATION $OWNER_ROLE;
CREATE TYPE auth.aal_level AS ENUM ('aal1', 'aal2');
CREATE TABLE auth.users (id uuid PRIMARY KEY, email text, level auth.aal_level);
CREATE TABLE auth.refresh_tokens (id bigserial PRIMARY KEY, token text);
CREATE TABLE auth.audit_log_entries (id uuid PRIMARY KEY, seq int GENERATED ALWAYS AS IDENTITY);
CREATE VIEW auth.user_emails AS SELECT id, email FROM auth.users;
CREATE FUNCTION auth.uid() RETURNS uuid LANGUAGE sql AS 'SELECT NULL::uuid';
CREATE VIEW public.auth_user_ids AS SELECT id FROM auth.users;
INSERT INTO auth.users VALUES ('11111111-1111-1111-1111-111111111111', 'a@example.com', 'aal1');
ALTER SCHEMA auth OWNER TO $OWNER_ROLE;
ALTER TYPE auth.aal_level OWNER TO $OWNER_ROLE;
ALTER TABLE auth.users OWNER TO $OWNER_ROLE;
ALTER TABLE auth.refresh_tokens OWNER TO $OWNER_ROLE;
ALTER TABLE auth.audit_log_entries OWNER TO $OWNER_ROLE;
ALTER VIEW auth.user_emails OWNER TO $OWNER_ROLE;
ALTER FUNCTION auth.uid() OWNER TO $OWNER_ROLE;
ALTER VIEW public.auth_user_ids OWNER TO $OWNER_ROLE;
SQL
}

gotrue_up() {
    (cd "$WORK/api" && PATH="$WORK/bin:$PATH" PG_CONTAINER="${PG_CONTAINER_OVERRIDE:-$CLUSTER}" GOTRUE_SECRETS_DIR="$WORK/secrets" \
        GOTRUE_HEALTH_TIMEOUT=10 bash deploy/ops/gotrue-up.sh "$@") >"$WORK/out" 2>&1
}

mode() {
    stat -c %a "$1"
}

env_file() {
    printf '%s' "$WORK/secrets/${ENV_TIER:-staging}.env"
}

fill_google_secret() {
    sed -i 's/^GOTRUE_EXTERNAL_GOOGLE_SECRET=.*/GOTRUE_EXTERNAL_GOOGLE_SECRET=test-google-secret/' "$(env_file)"
}

fill_smtp_password() {
    sed -i 's/^GOTRUE_SMTP_PASS=.*/GOTRUE_SMTP_PASS=test-smtp-key/' "$(env_file)"
}

test_smtp_is_optional() {
    local original
    original=$(cat "$(env_file)")
    sed -i 's/^GOTRUE_SMTP_PASS=.*/GOTRUE_SMTP_PASS=/' "$(env_file)"
    gotrue_up staging
    check "a set SMTP host with an empty password fails" 1 "$?"
    check_out "the failure names the empty password" "GOTRUE_SMTP_PASS is empty"
    sed -i 's/^\(GOTRUE_SMTP_[A-Z_]*=\)/#\1/' "$(env_file)"
    gotrue_up staging
    check "a run with the SMTP block commented out succeeds" 0 "$?"
    printf '%s\n' "$original" >"$(env_file)"
}

count_foreign_owners() {
    sql -d altune_staging -c "SELECT
        (SELECT count(*) FROM pg_class c WHERE c.relnamespace = 'auth'::regnamespace AND c.relkind IN ('r', 'v', 'S') AND pg_get_userbyid(c.relowner) <> '$AUTH_ROLE')
      + (SELECT count(*) FROM pg_proc p WHERE p.pronamespace = 'auth'::regnamespace AND pg_get_userbyid(p.proowner) <> '$AUTH_ROLE')
      + (SELECT count(*) FROM pg_type t WHERE t.typnamespace = 'auth'::regnamespace AND t.typtype = 'e' AND pg_get_userbyid(t.typowner) <> '$AUTH_ROLE')
      + (SELECT count(*) FROM pg_namespace n WHERE n.nspname = 'auth' AND pg_get_userbyid(n.nspowner) <> '$AUTH_ROLE')"
}

test_prod_hba_lines() {
    local hba="$HERE/deploy/postgres/pg_hba.conf" role
    for role in owner app auth; do
        check "pg_hba opens altune_prod_$role to altune_prod over TLS only, and nothing else" 1 \
            "$(grep -cE "^hostssl +altune_prod +altune_prod_$role +172\.30\.0\.0/24 +scram-sha-256$" "$hba")"
    done
    check "pg_hba never names a prod role for another database or without TLS" 0 "$(grep -E 'altune_prod_' "$hba" | grep -vcE '^hostssl +altune_prod +')"
    check "every prod line comes before the first reject" yes \
        "$([ "$(grep -n 'altune_prod_' "$hba" | tail -1 | cut -d: -f1)" -lt "$(grep -n ' reject$' "$hba" | head -1 | cut -d: -f1)" ] && echo yes || echo no)"
}

test_hba_line() {
    local hba="$HERE/deploy/postgres/pg_hba.conf" line_auth line_reject
    check "pg_hba opens the auth role to the tier database and nothing else" 1 \
        "$(grep -cE "^host +altune_staging +$AUTH_ROLE +172\.30\.0\.0/24 +scram-sha-256$" "$hba")"
    check "pg_hba never names the auth role for another database" 0 \
        "$(grep -E "$AUTH_ROLE" "$hba" | grep -vcE "^host +altune_staging +")"
    line_auth=$(grep -n "$AUTH_ROLE" "$hba" | head -1 | cut -d: -f1)
    line_reject=$(grep -n ' reject$' "$hba" | head -1 | cut -d: -f1)
    check "the auth role line comes before the first reject" yes "$([ "$line_auth" -lt "$line_reject" ] && echo yes || echo no)"
}

test_refusals() {
    gotrue_up bogus
    check "an unknown tier exits 2" 2 "$?"
    mkdir -p "$WORK/secrets"
    chmod 755 "$WORK/secrets"
    gotrue_up staging
    check "a loose secrets dir fails" 1 "$?"
    check_out "the refusal names the mode" "must be a directory with mode 700"
    chmod 700 "$WORK/secrets"
    PG_CONTAINER_OVERRIDE=no-such-cluster gotrue_up staging
    check "a stopped cluster fails" 1 "$?"
    check_out "the refusal names the cluster" "no-such-cluster is 'missing'"
    rm -f "$(env_file)"
    check "nothing was started by a refused run" 0 "$(grep -c . "$WORK/compose.log" || true)"
}

test_keygen_prints_a_key_and_changes_nothing() {
    local before
    before=$(grep -c . "$WORK/compose.log")
    gotrue_up keygen
    check "keygen succeeds" 0 "$?"
    check "keygen prints one private ES256 JWK array" "1 ES256 true" \
        "$(jq -r '"\(length) \(.[0].alg) \(.[0] | has("d"))"' "$WORK/out")"
    check "keygen starts nothing" "$before" "$(grep -c . "$WORK/compose.log")"
    check "keygen makes no env file" 0 "$([ -e "$(env_file)" ] && echo 1 || echo 0)"
}

test_first_run_stops_at_placeholders() {
    gotrue_up staging
    check "a first run with the Google secret unset fails" 1 "$?"
    check_out "the failure names the unset secret" "GOTRUE_EXTERNAL_GOOGLE_SECRET in $(env_file) still holds a placeholder"
    check "the env file is mode 600" 600 "$(mode "$(env_file)")"
    check "the database URL names the auth role and the docker-network address" 1 \
        "$(grep -c "^DATABASE_URL=postgresql://$AUTH_ROLE:[0-9a-f]\{48\}@172.30.0.2:5432/altune_staging?sslmode=require$" "$(env_file)")"
    check "the signing key is one private ES256 JWK" "1 EC P-256 ES256 true true true" \
        "$(sed -n 's/^GOTRUE_JWT_KEYS=//p' "$(env_file)" | jq -r '"\(length) \(.[0].kty) \(.[0].crv) \(.[0].alg) \(.[0] | has("d")) \(.[0] | has("x")) \(.[0] | has("kid"))"')"
    check "the key parts decode to 32 bytes each" "32 32 32" \
        "$(sed -n 's/^GOTRUE_JWT_KEYS=//p' "$(env_file)" | jq -r '.[0] | [.d, .x, .y][] | gsub("-"; "+") | gsub("_"; "/")' | while read -r part; do printf '%s=' "$part" | base64 -d 2>/dev/null | wc -c; done | paste -sd' ')"
    check "the JWT secret was generated" 1 "$(grep -c '^GOTRUE_JWT_SECRET=[0-9a-f]\{64\}$' "$(env_file)")"
    check_out "the failure names the unset SMTP password" "GOTRUE_SMTP_PASS in $(env_file) still holds a placeholder"
    check "no placeholder is left but the Google secret and the SMTP password" 2 "$(grep -cE '^[A-Z_]+=__(SET_ON_VM|GENERATED)__' "$(env_file)")"
    check "the template sends mail through Resend from a no-reply address" "smtp.resend.com 465 resend noreply@altune.app altune" \
        "$(sed -n 's/^GOTRUE_SMTP_HOST=//p;s/^GOTRUE_SMTP_PORT=//p;s/^GOTRUE_SMTP_USER=//p;s/^GOTRUE_SMTP_ADMIN_EMAIL=//p;s/^GOTRUE_SMTP_SENDER_NAME=//p' "$(env_file)" | paste -sd' ')"
    check "the auth role was not created by a refused run" f \
        "$(sql -c "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$AUTH_ROLE')")"
    check "nothing was started by a refused run" 0 "$(grep -c . "$WORK/compose.log" || true)"
    local password d
    password=$(sed -nE 's#^DATABASE_URL=[a-z]+://[^:]+:([^@]+)@.*#\1#p' "$(env_file)")
    d=$(sed -n 's/^GOTRUE_JWT_KEYS=//p' "$(env_file)" | jq -r '.[0].d')
    check "the database password never reaches the output" 0 "$(grep -cF -- "$password" "$WORK/out")"
    check "the private key never reaches the output" 0 "$(grep -cF -- "$d" "$WORK/out")"
}

test_start_applies_role_and_ownership() {
    fill_google_secret
    fill_smtp_password
    gotrue_up staging
    check "a run with every secret set succeeds" 0 "$?"
    check "compose recreated the project's container with the secrets dir" 1 \
        "$(grep -c "compose -f deploy/compose.gotrue.yml up -d --force-recreate secrets=$WORK/secrets" "$WORK/compose.log")"
    check "the auth role is a plain login" "t|f|f|f|f" \
        "$(sql -c "SELECT rolcanlogin, rolsuper, rolcreatedb, rolcreaterole, rolreplication FROM pg_roles WHERE rolname = '$AUTH_ROLE'")"
    check "the auth role has a scram password" t \
        "$(sql -c "SELECT rolpassword LIKE 'SCRAM-SHA-256\$%' FROM pg_authid WHERE rolname = '$AUTH_ROLE'")"
    check "the auth role's search_path is auth" "search_path=auth" \
        "$(sql -c "SELECT setconfig[1] FROM pg_db_role_setting WHERE setrole = '$AUTH_ROLE'::regrole")"
    check "the auth role owns the schema and every table, view, sequence, function and enum in it" 0 "$(count_foreign_owners)"
    check "the owner role keeps USAGE on auth" t "$(sql -d altune_staging -c "SELECT has_schema_privilege('$OWNER_ROLE', 'auth', 'USAGE')")"
    check "the owner role can read every auth table" "t|t|t" \
        "$(sql -d altune_staging -c "SELECT has_table_privilege('$OWNER_ROLE', 'auth.users', 'SELECT'), has_table_privilege('$OWNER_ROLE', 'auth.refresh_tokens', 'SELECT'), has_table_privilege('$OWNER_ROLE', 'auth.audit_log_entries', 'SELECT')")"
    check "the owner role cannot write auth.users" f \
        "$(sql -d altune_staging -c "SELECT has_table_privilege('$OWNER_ROLE', 'auth.users', 'INSERT')")"
    check "the owner role can read a sequence" t "$(sql -d altune_staging -c "SELECT has_sequence_privilege('$OWNER_ROLE', 'auth.refresh_tokens_id_seq', 'SELECT')")"
    check "the app's view over auth.users still answers as its owner" 1 \
        "$(sql -d altune_staging -c "SET ROLE $OWNER_ROLE; SELECT count(*) FROM public.auth_user_ids" | tail -1)"
    sql -d altune_staging -c "SET ROLE $AUTH_ROLE; CREATE TABLE auth.created_by_gotrue (id int)" >/dev/null
    check "a table GoTrue creates later is readable by the owner role" t \
        "$(sql -d altune_staging -c "SELECT has_table_privilege('$OWNER_ROLE', 'auth.created_by_gotrue', 'SELECT')")"
    check "the auth role can write auth.users" t "$(sql -d altune_staging -c "SELECT has_table_privilege('$AUTH_ROLE', 'auth.users', 'INSERT')")"
    check "the auth role cannot touch public" f "$(sql -d altune_staging -c "SELECT has_schema_privilege('$AUTH_ROLE', 'public', 'CREATE')")"
}

test_rerun_changes_nothing() {
    local before after calls
    before=$(cksum <"$(env_file)")
    calls=$(grep -c 'up -d --force-recreate' "$WORK/compose.log")
    gotrue_up staging
    check "a second run succeeds" 0 "$?"
    after=$(cksum <"$(env_file)")
    check "a second run keeps the env file as it is" "$before" "$after"
    check "a second run recreates the container again" $((calls + 1)) "$(grep -c 'up -d --force-recreate' "$WORK/compose.log")"
}

test_rerun_repairs_ownership_after_a_restore() {
    sql -d altune_staging -c "ALTER TABLE auth.users OWNER TO $OWNER_ROLE; ALTER FUNCTION auth.uid() OWNER TO $OWNER_ROLE; ALTER SCHEMA auth OWNER TO $OWNER_ROLE"
    check "a restore leaves auth objects with the restorer" 3 "$(count_foreign_owners)"
    gotrue_up staging
    check "a run after the restore succeeds" 0 "$?"
    check "ownership is back with the auth role" 0 "$(count_foreign_owners)"
}

test_a_failing_sql_step_starts_nothing() {
    local calls
    calls=$(grep -c . "$WORK/compose.log")
    sql -c "ALTER ROLE $OWNER_ROLE RENAME TO owner_renamed"
    gotrue_up staging
    local status=$?
    check "a run whose owner role is missing fails" yes "$([ "$status" -ne 0 ] && echo yes || echo no)"
    check_out "the failure names the missing role" "altune_staging_owner"
    sql -c "ALTER ROLE owner_renamed RENAME TO $OWNER_ROLE"
    check "the container is not recreated after a failed role step" "$calls" "$(grep -c . "$WORK/compose.log")"
}

test_prod_has_its_own_container_env_key_and_role() {
    local staging_env_before staging_key prod_key
    staging_env_before=$(cksum <"$WORK/secrets/staging.env")
    staging_key=$(sed -n 's/^GOTRUE_JWT_KEYS=//p' "$WORK/secrets/staging.env" | jq -r '.[0].kid')
    sql -c "CREATE ROLE altune_prod_owner LOGIN CREATEROLE NOSUPERUSER" -c "CREATE DATABASE altune_prod OWNER altune_prod_owner"
    sql -d altune_prod -c "CREATE SCHEMA auth AUTHORIZATION altune_prod_owner; CREATE TABLE auth.users (id uuid PRIMARY KEY); ALTER TABLE auth.users OWNER TO altune_prod_owner"
    ENV_TIER=prod
    gotrue_up prod
    check "a first prod run with the secrets unset fails" 1 "$?"
    check_out "the failure names the unset prod secret" "GOTRUE_EXTERNAL_GOOGLE_SECRET in $(env_file) still holds a placeholder"
    check "prod has its own env file, mode 600" 600 "$(mode "$(env_file)")"
    check "prod's database URL names its own role and database" 1 \
        "$(grep -c "^DATABASE_URL=postgresql://altune_prod_auth:[0-9a-f]\{48\}@172.30.0.2:5432/altune_prod?sslmode=require$" "$(env_file)")"
    prod_key=$(sed -n 's/^GOTRUE_JWT_KEYS=//p' "$(env_file)" | jq -r '.[0].kid')
    check "prod's signing key is its own" yes "$([ -n "$prod_key" ] && [ "$prod_key" != "$staging_key" ] && echo yes || echo no)"
    check "the external URL is the app's own host" "https://altune.app" "$(sed -n 's/^API_EXTERNAL_URL=//p' "$(env_file)")"
    check "the issuer is the app's auth path" "https://altune.app/auth/v1" "$(sed -n 's/^GOTRUE_JWT_ISSUER=//p' "$(env_file)")"
    check "the Google redirect is the app's callback" "https://altune.app/auth/v1/callback" "$(sed -n 's/^GOTRUE_EXTERNAL_GOOGLE_REDIRECT_URI=//p' "$(env_file)")"
    check "the redirect allow-list holds the app scheme, apex and www" "altune://**,https://altune.duckdns.org/auth/**,https://altune.app/auth/**,https://www.altune.app/auth/**" \
        "$(sed -n 's/^GOTRUE_URI_ALLOW_LIST=//p' "$(env_file)")"
    check "the session policy is the staging one" "2160h" "$(sed -n 's/^GOTRUE_SESSIONS_INACTIVITY_TIMEOUT=//p' "$(env_file)")"
    check "there is no total session cap" 0 "$(grep -c '^GOTRUE_SESSIONS_TIMEBOX=' "$(env_file)")"
    check "sign-up is locked" true "$(sed -n 's/^GOTRUE_DISABLE_SIGNUP=//p' "$(env_file)")"
    check "no prod setting names staging" 0 "$(grep -v '^#' "$(env_file)" | grep -c 'staging')"
    check "the prod auth role was not created by a refused run" f "$(sql -c "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'altune_prod_auth')")"
    fill_google_secret
    fill_smtp_password
    gotrue_up prod
    check "a prod run with every secret set succeeds" 0 "$?"
    check "compose ran with prod's project, container and tier" 1 \
        "$(grep -c "up -d --force-recreate secrets=$WORK/secrets project=auth-prod container=altune-prod-gotrue tier=prod$" "$WORK/compose.log")"
    sed -i '/^DATABASE_URL=/ s/sslmode=require/sslmode=disable/' "$(env_file)"
    gotrue_up prod
    check "a prod run over a plaintext env file succeeds" 0 "$?"
    check_out "the upgrade is reported" "now says sslmode=require"
    check "the prod database URL says require again" 1 "$(grep -c '^DATABASE_URL=.*sslmode=require$' "$(env_file)")"
    check "the prod env file keeps mode 600" 600 "$(mode "$(env_file)")"
    check "the prod auth role owns the prod auth schema" altune_prod_auth "$(sql -d altune_prod -c "SELECT pg_get_userbyid(nspowner) FROM pg_namespace WHERE nspname = 'auth'")"
    check "the prod owner role can read auth.users" t "$(sql -d altune_prod -c "SELECT has_table_privilege('altune_prod_owner', 'auth.users', 'SELECT')")"
    check "staging's env file was not touched" "$staging_env_before" "$(cksum <"$WORK/secrets/staging.env")"
    check "staging's auth role does not own anything in prod" 0 "$(sql -d altune_prod -c "SELECT count(*) FROM pg_class WHERE pg_get_userbyid(relowner) = 'altune_staging_auth'")"
    ENV_TIER=staging gotrue_up staging
    check "a staging run after prod still uses staging's project and container" 1 \
        "$(tail -1 "$WORK/compose.log" | grep -c "project=auth container=altune-staging-gotrue tier=staging$")"
    check "compose resolves prod's container and project" "altune-prod-gotrue|auth-prod" \
        "$(cd "$WORK/api" && GOTRUE_SECRETS_DIR="$WORK/secrets" GOTRUE_CONTAINER=altune-prod-gotrue GOTRUE_TIER=prod COMPOSE_PROJECT_NAME=auth-prod \
            "$REAL_DOCKER" compose -f deploy/compose.gotrue.yml config --format json | jq -r '[.services.gotrue.container_name, .name] | join("|")')"
    (cd "$WORK/api" && GOTRUE_SECRETS_DIR="$WORK/secrets" GOTRUE_CONTAINER=altune-prod-gotrue GOTRUE_TIER=nosuch \
        "$REAL_DOCKER" compose -f deploy/compose.gotrue.yml config) >/dev/null 2>&1
    check "compose reads the tier's own env file, so a tier with none fails" 1 "$?"
    ENV_TIER=staging
}

test_an_unhealthy_container_fails() {
    cat >"$WORK/bin/docker" <<STUB
#!/usr/bin/env bash
if [ "\$1" = compose ]; then exit 0; fi
if [ "\$1" = inspect ] && [ "\${@: -1}" = altune-staging-gotrue ]; then echo starting; exit 0; fi
if [ "\$1" = logs ]; then echo "stub gotrue log"; exit 0; fi
exec "$REAL_DOCKER" "\$@"
STUB
    gotrue_up staging
    check "a container that never turns healthy fails the run" 1 "$?"
    check_out "the failure names the container" "altune-staging-gotrue not healthy after 10s"
    check_out "the failure shows the container's log" "stub gotrue log"
}

build_image
PG_TEST_TLS=1 start_cluster "$CLUSTER" "$WORK/store"
setup_tree
seed_restored_tier
test_hba_line
test_prod_hba_lines
test_refusals
test_keygen_prints_a_key_and_changes_nothing
test_first_run_stops_at_placeholders
test_start_applies_role_and_ownership
test_smtp_is_optional
test_rerun_changes_nothing
test_rerun_repairs_ownership_after_a_restore
test_a_failing_sql_step_starts_nothing
test_prod_has_its_own_container_env_key_and_role
test_an_unhealthy_container_fails

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "gotrue-up: all checks passed"
