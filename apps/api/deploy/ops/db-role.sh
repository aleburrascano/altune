#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh

APP_ROLE=altune_app
GRANTS_FILE=migrations/052_app_role_grants.sql
HEALTH_ROLE=altune_pg_health
LOCK_FILE="${LOCK_FILE:-$HOME/.altune-staging.lock}"
LOCK_TIMEOUT="${LOCK_TIMEOUT:-600}"
USAGE="usage: db-role.sh <create|switch|unswitch|check|drop> <staging|production>"

[ $# -eq 2 ] || { echo "$USAGE" >&2; exit 2; }
ACTION=$1
TIER=$2
case "$TIER" in
    staging | production) ;;
    *) echo "$USAGE" >&2; exit 2 ;;
esac

APP_ENV_FILE=".env.$TIER"
MIGRATE_ENV_FILE=".env.migrate.$TIER"
BACKUP_GLOB="$APP_ENV_FILE.bak-approle-*"

if [ -f "$MIGRATE_ENV_FILE" ]; then
    configured_role=$(ENV_FILE=$MIGRATE_ENV_FILE read_env_var APP_ROLE || true)
    APP_ROLE=${configured_role:-$APP_ROLE}
fi
[[ $APP_ROLE =~ ^[a-z_][a-z0-9_]*$ ]] || { echo "db-role.sh: bad APP_ROLE '$APP_ROLE'" >&2; exit 2; }

url_user() {
    local rest=${1#*://}
    printf '%s' "${rest%%[:@]*}"
}

url_tail() {
    printf '%s' "${1#*@}"
}

url_scheme() {
    printf '%s' "${1%%://*}"
}

app_user_for() {
    local migrator_user suffix=""
    migrator_user=$(url_user "$1")
    case "$migrator_user" in
        *.*) suffix=".${migrator_user#*.}" ;;
    esac
    printf '%s%s' "$APP_ROLE" "$suffix"
}

migrator_psql() {
    psql -X -q -At -v ON_ERROR_STOP=1 "$MIGRATE_DATABASE_URL" "$@"
}

app_psql() {
    psql -X -q -At -v ON_ERROR_STOP=1 "$APP_URL" "$@"
}

ensure_migrate_env_file() {
    [ -f "$MIGRATE_ENV_FILE" ] && return 0
    if [ ! -f "$APP_ENV_FILE" ]; then
        log "FAILED: neither $MIGRATE_ENV_FILE nor $APP_ENV_FILE exists"
        exit 1
    fi
    local current
    current=$(ENV_FILE=$APP_ENV_FILE read_env_var DATABASE_URL)
    if [ -z "$current" ]; then
        log "FAILED: $MIGRATE_ENV_FILE is missing and $APP_ENV_FILE has no DATABASE_URL to seed it from"
        exit 1
    fi
    (umask 077 && printf 'MIGRATE_DATABASE_URL=%s\n' "$current" >"$MIGRATE_ENV_FILE")
    log "created $MIGRATE_ENV_FILE (mode 600) from the current $APP_ENV_FILE DATABASE_URL"
}

role_exists() {
    [ "$(migrator_psql -c "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$APP_ROLE')")" = t ]
}

stored_app_url() {
    ENV_FILE=$MIGRATE_ENV_FILE read_env_var APP_DATABASE_URL
}

do_create() {
    ensure_migrate_env_file
    MIGRATE_DATABASE_URL=$(migrate_database_url "$MIGRATE_ENV_FILE") || exit 1
    require_psql
    command -v openssl >/dev/null || { log "FAILED: openssl not found on PATH"; exit 1; }
    APP_USER=$(app_user_for "$MIGRATE_DATABASE_URL")
    if role_exists; then
        if [ -z "$(stored_app_url)" ]; then
            log "FAILED: $APP_USER exists but $MIGRATE_ENV_FILE has no APP_DATABASE_URL; set its password with ALTER ROLE and store the URL by hand"
            exit 1
        fi
        log "$APP_USER already exists and $MIGRATE_ENV_FILE holds its URL"
    else
        create_role
    fi
    sed "s/\\<altune_app\\>/$APP_ROLE/g" "$GRANTS_FILE" | migrator_psql >/dev/null
    log "applied $GRANTS_FILE (idempotent); the deploy applies it again when it records the migration"
    grant_health_role
}

grant_health_role() {
    if [ "$(migrator_psql -c "SELECT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$HEALTH_ROLE')")" != t ]; then
        log "$HEALTH_ROLE does not exist on this cluster, so the postgres health monitor cannot read it; on the in-house cluster run pg-up.sh and then this again"
        return 0
    fi
    if [ "$(migrator_psql -c "SELECT pg_has_role(current_user, '$HEALTH_ROLE', 'MEMBER WITH ADMIN OPTION')")" != t ]; then
        log "the migrator cannot grant $HEALTH_ROLE; as a superuser run: GRANT $HEALTH_ROLE TO \"$APP_ROLE\" (until then the postgres health monitor reads nothing)"
        return 0
    fi
    migrator_psql -c "GRANT \"$HEALTH_ROLE\" TO \"$APP_ROLE\"" >/dev/null
    log "$APP_ROLE may read the WAL directory and archive status through $HEALTH_ROLE (the postgres health monitor)"
}

scram_verifier() {
    local salt
    salt=$(openssl rand -base64 16)
    printf '%s\n%s\n' "$1" "$salt" | perl -MDigest::SHA=hmac_sha256,sha256 -MMIME::Base64=encode_base64,decode_base64 -e '
        my $iterations = 4096;
        chomp(my $password = <STDIN>);
        chomp(my $salt_b64 = <STDIN>);
        my $salt = decode_base64($salt_b64);
        my $u = hmac_sha256($salt . pack("N", 1), $password);
        my $salted = $u;
        for (2 .. $iterations) {
            $u = hmac_sha256($u, $password);
            $salted ^= $u;
        }
        my $stored_key = sha256(hmac_sha256("Client Key", $salted));
        my $server_key = hmac_sha256("Server Key", $salted);
        printf "SCRAM-SHA-256\$%d:%s\$%s:%s", $iterations, $salt_b64,
            encode_base64($stored_key, ""), encode_base64($server_key, "");
    '
}

create_role() {
    local password verifier
    command -v perl >/dev/null || { log "FAILED: perl not found on PATH"; exit 1; }
    password=$(openssl rand -hex 24)
    verifier=$(scram_verifier "$password")
    case "$verifier" in
        SCRAM-SHA-256\$4096:*) ;;
        *) log "FAILED: could not compute the SCRAM-SHA-256 verifier"; exit 1 ;;
    esac
    {
        printf "\\\\set verifier '%s'\n" "$verifier"
        cat <<SQL
CREATE ROLE "$APP_ROLE" LOGIN NOSUPERUSER NOCREATEROLE NOCREATEDB NOREPLICATION BYPASSRLS PASSWORD :'verifier';
SQL
    } | migrator_psql
    local entry
    entry=$(printf 'APP_DATABASE_URL=%s://%s:%s@%s' "$(url_scheme "$MIGRATE_DATABASE_URL")" "$APP_USER" "$password" \
        "$(url_tail "$MIGRATE_DATABASE_URL")")
    [ -z "$(tail -c1 "$MIGRATE_ENV_FILE")" ] || printf '\n' >>"$MIGRATE_ENV_FILE"
    printf '%s\n' "$entry" >>"$MIGRATE_ENV_FILE"
    log "created role $APP_USER; its URL is in $MIGRATE_ENV_FILE as APP_DATABASE_URL"
}

take_release_lock() {
    exec 9>"$LOCK_FILE"
    flock -w "$LOCK_TIMEOUT" 9 || { log "FAILED: timed out waiting for $LOCK_FILE; a release holds it"; exit 1; }
}

do_switch() {
    take_release_lock
    MIGRATE_DATABASE_URL=$(migrate_database_url "$MIGRATE_ENV_FILE") || exit 1
    local new_url backup tmp
    new_url=$(stored_app_url)
    if [ -z "$new_url" ]; then
        log "FAILED: $MIGRATE_ENV_FILE has no APP_DATABASE_URL; run 'db-role.sh create $TIER' first"
        exit 1
    fi
    [ -f "$APP_ENV_FILE" ] || { log "FAILED: $APP_ENV_FILE not found"; exit 1; }
    if [ "$(ENV_FILE=$APP_ENV_FILE read_env_var DATABASE_URL)" = "$new_url" ]; then
        log "$APP_ENV_FILE already uses the app role; nothing to do"
        return 0
    fi
    backup="$APP_ENV_FILE.bak-approle-$(date -u +%Y%m%dT%H%M%SZ)"
    (umask 077 && sed -E 's/^([[:space:]]*)DATABASE_URL=/\1#DATABASE_URL(pre-altune_app)=/' "$APP_ENV_FILE" >"$backup")
    tmp=$(umask 077 && mktemp "$APP_ENV_FILE.XXXXXX")
    NEW_URL=$new_url awk '
        /^[[:space:]]*DATABASE_URL=/ && !done { print "DATABASE_URL=" ENVIRON["NEW_URL"]; done = 1; next }
        { print }
        END { if (!done) exit 3 }
    ' "$APP_ENV_FILE" >"$tmp" || { rm -f "$tmp"; log "FAILED: no DATABASE_URL line in $APP_ENV_FILE"; exit 1; }
    chmod --reference="$APP_ENV_FILE" "$tmp"
    mv "$tmp" "$APP_ENV_FILE"
    log "$APP_ENV_FILE now uses the app role; the old line is commented out in $backup; release the running sha to pick it up"
}

do_unswitch() {
    local backup old backups
    backups=("$APP_ENV_FILE".bak-approle-*)
    backup=${backups[${#backups[@]} - 1]}
    if [ ! -f "$backup" ]; then
        log "FAILED: no $BACKUP_GLOB to restore"
        exit 1
    fi
    old=$(sed -nE 's/^[[:space:]]*#DATABASE_URL\(pre-altune_app\)=//p' "$backup" | head -1)
    if [ -z "$old" ]; then
        log "FAILED: $backup holds no pre-altune_app DATABASE_URL"
        exit 1
    fi
    local tmp
    tmp=$(umask 077 && mktemp "$APP_ENV_FILE.XXXXXX")
    NEW_URL=$old awk '
        /^[[:space:]]*DATABASE_URL=/ && !done { print "DATABASE_URL=" ENVIRON["NEW_URL"]; done = 1; next }
        { print }
        END { if (!done) exit 3 }
    ' "$APP_ENV_FILE" >"$tmp" || { rm -f "$tmp"; log "FAILED: no DATABASE_URL line in $APP_ENV_FILE"; exit 1; }
    chmod --reference="$APP_ENV_FILE" "$tmp"
    mv "$tmp" "$APP_ENV_FILE"
    log "$APP_ENV_FILE restored to the pre-altune_app DATABASE_URL from $backup; release the running sha to pick it up"
}

expect_fail() {
    local label=$1 sql=$2
    if app_psql -c "BEGIN; $sql; ROLLBACK;" >/dev/null 2>&1; then
        log "FAILED: $APP_ROLE could run: $label"
        FAILED=1
    else
        log "ok: $APP_ROLE cannot $label"
    fi
}

expect_ok() {
    local label=$1 sql=$2
    if app_psql -c "BEGIN; $sql; ROLLBACK;" >/dev/null 2>&1; then
        log "ok: $APP_ROLE can $label"
    else
        log "FAILED: $APP_ROLE could not: $label"
        FAILED=1
    fi
}

expect_value() {
    local label=$1 want=$2 got=$3
    if [ "$got" = "$want" ]; then
        log "ok: $label"
    else
        log "FAILED: $label (got '$got', want '$want')"
        FAILED=1
    fi
}

do_check() {
    MIGRATE_DATABASE_URL=$(migrate_database_url "$MIGRATE_ENV_FILE") || exit 1
    APP_URL=$(ENV_FILE=$APP_ENV_FILE read_env_var DATABASE_URL)
    [ -n "$APP_URL" ] || { log "FAILED: DATABASE_URL is unset in $APP_ENV_FILE"; exit 1; }
    require_psql
    FAILED=0
    APP_USER=$(app_user_for "$MIGRATE_DATABASE_URL")
    expect_value "$APP_ENV_FILE DATABASE_URL user is the app role" "$APP_USER" "$(url_user "$APP_URL")"
    if [ "$TIER" = production ]; then
        expect_value "the app connection is encrypted (prod must use TLS)" t \
            "$(app_psql -c 'SELECT ssl FROM pg_stat_ssl WHERE pid = pg_backend_pid()')"
    fi
    expect_value "the app URL and the migrator URL differ" yes "$([ "$APP_URL" != "$MIGRATE_DATABASE_URL" ] && echo yes || echo no)"
    expect_value "the connection runs as the app role" "$APP_ROLE" "$(app_psql -c 'SELECT current_user')"
    expect_value "the app role can read tracks" t "$(app_psql -c 'SELECT count(*) >= 0 FROM public.tracks')"
    expect_ok "INSERT into tracks (rolled back)" \
        "INSERT INTO public.tracks (user_id, title, artist, dedup_key) VALUES (gen_random_uuid(), 'altune-role-probe', 'altune-role-probe', 'altune-role-probe')"
    expect_value "the app role can use pg_trgm" t "$(app_psql -c "SELECT similarity('altune', 'altune') = 1")"
    expect_fail "CREATE TABLE in public" "CREATE TABLE public.altune_ddl_probe (id int)"
    expect_fail "DROP TABLE tracks" "DROP TABLE public.tracks"
    expect_fail "ALTER TABLE tracks" "ALTER TABLE public.tracks ADD COLUMN altune_ddl_probe int"
    expect_fail "TRUNCATE tracks" "TRUNCATE public.tracks"
    expect_fail "write schema_migrations" "DELETE FROM public.schema_migrations"
    if [ "$(migrator_psql -c "SELECT to_regclass('auth.users') IS NOT NULL")" = t ]; then
        expect_value "the app role can read the auth_user_ids view" t "$(app_psql -c 'SELECT count(*) >= 0 FROM public.auth_user_ids')"
        expect_fail "read auth.users directly" "SELECT id FROM auth.users"
        expect_fail "write through auth_user_ids" "DELETE FROM public.auth_user_ids"
        expect_value "the app role holds only SELECT on auth_user_ids" SELECT \
            "$(migrator_psql -c "SELECT string_agg(privilege_type, ',' ORDER BY privilege_type) FROM information_schema.role_table_grants WHERE table_schema = 'public' AND table_name = 'auth_user_ids' AND grantee = '$APP_ROLE'")"
    fi
    expect_value "the app role is a member of no role but $HEALTH_ROLE" 0 \
        "$(migrator_psql -c "SELECT count(*) FROM pg_auth_members m JOIN pg_roles r ON r.oid = m.member JOIN pg_roles g ON g.oid = m.roleid WHERE r.rolname = '$APP_ROLE' AND g.rolname <> '$HEALTH_ROLE'")"
    expect_value "the app role holds $HEALTH_ROLE wherever that role exists" t \
        "$(migrator_psql -c "SELECT NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$HEALTH_ROLE') OR pg_has_role('$APP_ROLE', '$HEALTH_ROLE', 'USAGE')")"
    expect_value "the app role does not replicate" f \
        "$(migrator_psql -c "SELECT rolreplication FROM pg_roles WHERE rolname = '$APP_ROLE'")"
    expect_value "the app role bypasses row level security" t \
        "$(migrator_psql -c "SELECT rolbypassrls FROM pg_roles WHERE rolname = '$APP_ROLE'")"
    expect_value "no web role or service role can write through any view in public" 0 \
        "$(migrator_psql -c "SELECT count(*) FROM pg_class c, (SELECT rolname AS w FROM pg_roles WHERE rolname IN ('anon', 'authenticated', 'service_role')) r WHERE c.relnamespace = 'public'::regnamespace AND c.relkind = 'v' AND (has_table_privilege(w, c.oid, 'INSERT') OR has_table_privilege(w, c.oid, 'UPDATE') OR has_table_privilege(w, c.oid, 'DELETE'))")"
    expect_value "the app role has no superuser, createrole, createdb" "f|f|f" \
        "$(migrator_psql -c "SELECT rolsuper, rolcreaterole, rolcreatedb FROM pg_roles WHERE rolname = '$APP_ROLE'")"
    expect_value "the app role owns no table, sequence or function" 0 \
        "$(migrator_psql -c "SELECT (SELECT count(*) FROM pg_class WHERE relowner = r.oid) + (SELECT count(*) FROM pg_proc WHERE proowner = r.oid) FROM pg_roles r WHERE r.rolname = '$APP_ROLE'")"
    expect_value "anon and authenticated hold no table or sequence privilege in public" 0 \
        "$(migrator_psql -c "SELECT count(*) FROM pg_class c, (SELECT rolname AS w FROM pg_roles WHERE rolname IN ('anon', 'authenticated')) r WHERE c.relnamespace = 'public'::regnamespace AND c.relkind IN ('r', 'v', 'S') AND (CASE c.relkind WHEN 'S' THEN has_sequence_privilege(w, c.oid, 'USAGE, SELECT, UPDATE') ELSE has_any_column_privilege(w, c.oid, 'SELECT, INSERT, UPDATE, REFERENCES') OR has_table_privilege(w, c.oid, 'DELETE, TRUNCATE, TRIGGER') END)")"
    expect_value "row level security is on for every public table" 0 \
        "$(migrator_psql -c "SELECT count(*) FROM pg_tables WHERE schemaname = 'public' AND NOT rowsecurity")"
    [ "$FAILED" = 0 ] || { log "FAILED: db role check on $TIER"; exit 1; }
    log "db role check passed on $TIER"
}

do_drop() {
    MIGRATE_DATABASE_URL=$(migrate_database_url "$MIGRATE_ENV_FILE") || exit 1
    require_psql
    APP_USER=$(app_user_for "$MIGRATE_DATABASE_URL")
    if [ "$(ENV_FILE=$APP_ENV_FILE read_env_var DATABASE_URL | sed -E 's#^[a-z]+://([^:@]*).*#\1#')" = "$APP_USER" ]; then
        log "FAILED: $APP_ENV_FILE still uses $APP_USER; run 'db-role.sh unswitch $TIER' and release first"
        exit 1
    fi
    if ! role_exists; then
        log "$APP_USER does not exist; nothing to drop"
        return 0
    fi
    migrator_psql <<SQL
REVOKE ALL ON ALL TABLES IN SCHEMA public FROM "$APP_ROLE";
REVOKE ALL ON ALL SEQUENCES IN SCHEMA public FROM "$APP_ROLE";
REVOKE USAGE ON SCHEMA public FROM "$APP_ROLE";
ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE ALL ON TABLES FROM "$APP_ROLE";
ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE ALL ON SEQUENCES FROM "$APP_ROLE";
DROP ROLE "$APP_ROLE";
SQL
    local tmp
    tmp=$(umask 077 && mktemp "$MIGRATE_ENV_FILE.XXXXXX")
    grep -v '^APP_DATABASE_URL=' "$MIGRATE_ENV_FILE" >"$tmp" || true
    mv "$tmp" "$MIGRATE_ENV_FILE"
    log "dropped role $APP_USER on $TIER"
}

case "$ACTION" in
    create) do_create ;;
    switch) do_switch ;;
    unswitch) do_unswitch ;;
    check) do_check ;;
    drop) do_drop ;;
    *) echo "$USAGE" >&2; exit 2 ;;
esac
