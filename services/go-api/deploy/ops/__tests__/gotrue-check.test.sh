#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
SERVER="gotrue-check-test-$$"
WORK=$(mktemp -d)
FAILURES=0

cleanup() {
    docker rm -fv "$SERVER" >/dev/null 2>&1
    rm -rf "$WORK"
}
trap cleanup EXIT

check() {
    local label=$1 want=$2 got=$3
    if [ "$got" != "$want" ]; then
        printf 'FAIL: %s\n      want [%s], got [%s]\n' "$label" "$want" "$got"
        FAILURES=$((FAILURES + 1))
    fi
}

check_out() {
    grep -qF -- "$2" "$WORK/out" || {
        printf 'FAIL: %s\n      expected output to mention [%s]; output:\n' "$1" "$2"
        sed 's/^/        /' "$WORK/out"
        FAILURES=$((FAILURES + 1))
    }
}

caddy_image() {
    sed -n '/^  caddy:/,/^  [a-z]/ s/^ *image: *//p' "$HERE/deploy/compose.prod.yml" | head -1
}

write_site() {
    local site="$WORK/site/auth/v1"
    mkdir -p "$site/.well-known"
    printf '{"version":"v2.199.0","name":"GoTrue","description":"GoTrue is a user registration and authentication API"}' >"$site/health"
    write_settings true true false false
    printf '{"keys":[{"kty":"EC","crv":"P-256","alg":"ES256","kid":"k1","x":"x","y":"y"}]}' >"$site/.well-known/jwks.json"
}

write_settings() {
    printf '{"external":{"email":true,"google":%s,"phone":false,"anonymous_users":false},"disable_signup":%s,"mailer_autoconfirm":%s,"phone_autoconfirm":false}' \
        "$2" "$1" "$3" >"$WORK/site/auth/v1/settings"
}

start_server() {
    local image
    image=$(caddy_image)
    [ -n "$image" ] || { printf 'FAIL: no caddy image in compose.prod.yml\n'; exit 1; }
    printf ':8080 {\n\t@pre method OPTIONS\n\thandle @pre {\n\t\theader Access-Control-Allow-Headers "{http.request.header.Access-Control-Request-Headers}"\n\t\trespond 204\n\t}\n\troot * /srv\n\tfile_server\n}\n' >"$WORK/Caddyfile"
    printf ':8081 {\n\t@pre method OPTIONS\n\thandle @pre {\n\t\theader Access-Control-Allow-Headers "authorization,content-type"\n\t\trespond 204\n\t}\n\troot * /srv\n\tfile_server\n}\n' >>"$WORK/Caddyfile"
    docker run -d --rm --label altune-ci=1 --name "$SERVER" -p 127.0.0.1::8080 -p 127.0.0.1::8081 \
        -v "$WORK/Caddyfile:/etc/caddy/Caddyfile:ro" -v "$WORK/site:/srv:ro" "$image" >/dev/null || exit 1
    PORT=$(docker port "$SERVER" 8080/tcp | head -1 | sed 's/.*://')
    PORT_NO_APIKEY=$(docker port "$SERVER" 8081/tcp | head -1 | sed 's/.*://')
    for _ in $(seq 1 40); do
        curl -fs -o /dev/null "http://127.0.0.1:$PORT/auth/v1/health" && return 0
        sleep 0.5
    done
    printf 'FAIL: the stub GoTrue never answered\n'
    exit 1
}

write_docker_stub() {
    mkdir -p "$WORK/bin"
    cat >"$WORK/bin/docker" <<STUB
#!/usr/bin/env bash
case "\$1" in
    inspect) cat "$WORK/state" ;;
    exec) var=\${@: -1}; cat "$WORK/env-\$var" 2>/dev/null; [ -f "$WORK/env-\$var" ] ;;
esac
STUB
    chmod +x "$WORK/bin/docker"
    printf 'running\n' >"$WORK/state"
    printf '2160h\n' >"$WORK/env-GOTRUE_SESSIONS_INACTIVITY_TIMEOUT"
}

run_check() {
    (cd "$HERE" && PATH="$WORK/bin:$PATH" bash deploy/ops/gotrue-check.sh "$@") >"$WORK/out" 2>&1
}

url() {
    printf 'http://127.0.0.1:%s' "$PORT"
}

test_refusals() {
    run_check bogus
    check "an unknown tier exits 2" 2 "$?"
    run_check
    check "no tier exits 2" 2 "$?"
}

test_a_healthy_gotrue_passes() {
    run_check staging "$(url)"
    check "a correctly set GoTrue passes" 0 "$?"
    check_out "the run says it passed" "gotrue check passed on staging"
    check_out "sign-up is reported disabled" "ok: sign-up is disabled"
    check_out "the session limit is read back" "ok: sessions end after 2160h idle"
    check_out "the missing total cap is read back" "ok: no total session cap is set"
}

test_the_base_url_can_come_from_the_environment() {
    (cd "$HERE" && PATH="$WORK/bin:$PATH" GOTRUE_CHECK_URL="$(url)/" bash deploy/ops/gotrue-check.sh staging) >"$WORK/out" 2>&1
    check "GOTRUE_CHECK_URL is honoured with a trailing slash" 0 "$?"
}

test_each_wrong_setting_fails_by_name() {
    write_settings false true false
    run_check staging "$(url)"
    check "open sign-up fails" 1 "$?"
    check_out "the failure names sign-up" "FAILED: sign-up is disabled (got 'false', want 'true')"
    write_settings true false false
    run_check staging "$(url)"
    check "Google off fails" 1 "$?"
    check_out "the failure names Google" "FAILED: Google sign-in is on"
    write_settings true true true
    run_check staging "$(url)"
    check "autoconfirm on fails" 1 "$?"
    check_out "the failure names autoconfirm" "FAILED: autoconfirm is off"
    write_settings true true false
}

test_a_private_key_in_the_jwks_fails() {
    printf '{"keys":[{"kty":"EC","crv":"P-256","alg":"ES256","kid":"k1","x":"x","y":"y","d":"secret"}]}' >"$WORK/site/auth/v1/.well-known/jwks.json"
    run_check staging "$(url)"
    check "a private key in the JWKS fails" 1 "$?"
    check_out "the failure names the private material" "FAILED: JWKS carries no private key material"
    printf '{"keys":[]}' >"$WORK/site/auth/v1/.well-known/jwks.json"
    run_check staging "$(url)"
    check "an empty JWKS fails" 1 "$?"
    rm -f "$WORK/site/auth/v1/.well-known/jwks.json"
    run_check staging "$(url)"
    check "a missing JWKS fails" 1 "$?"
    check_out "the failure names the JWKS route" "jwks.json did not answer 200"
    printf '{"keys":[{"kty":"EC","crv":"P-256","alg":"ES256","kid":"k1","x":"x","y":"y"}]}' >"$WORK/site/auth/v1/.well-known/jwks.json"
}

test_session_settings_are_read_where_readable() {
    printf '720h\n' >"$WORK/env-GOTRUE_SESSIONS_INACTIVITY_TIMEOUT"
    run_check staging "$(url)"
    check "a 30 day idle limit fails" 1 "$?"
    check_out "the failure shows the value read" "FAILED: sessions end after 2160h idle (got '720h', want '2160h')"
    printf '2160h\n' >"$WORK/env-GOTRUE_SESSIONS_INACTIVITY_TIMEOUT"
    printf '2160h\n' >"$WORK/env-GOTRUE_SESSIONS_TIMEBOX"
    run_check staging "$(url)"
    check "a total cap fails" 1 "$?"
    check_out "the failure names the cap" "FAILED: no total session cap is set"
    rm -f "$WORK/env-GOTRUE_SESSIONS_TIMEBOX"
    printf 'exited\n' >"$WORK/state"
    run_check staging "$(url)"
    check "a host without the container still passes the readable checks" 0 "$?"
    check_out "the unread limits are reported as skipped" "skipped: altune-staging-gotrue is not running on this host"
    printf 'running\n' >"$WORK/state"
}

test_cors_must_allow_the_apikey_header() {
    run_check staging "$(url)"
    check_out "a GoTrue that allows apikey is reported ok" "ok: a preflight from https://altune-staging.duckdns.org may send the apikey header"
    run_check staging "http://127.0.0.1:$PORT_NO_APIKEY"
    check "a GoTrue whose CORS list lacks apikey fails" 1 "$?"
    check_out "the failure names the apikey header" "FAILED: a preflight from https://altune-staging.duckdns.org may send the apikey header (got '0', want '1')"
}

test_prod_is_checked_like_staging_with_its_own_names() {
    run_check prod "$(url)"
    check "a correctly set prod GoTrue passes" 0 "$?"
    check_out "the run names prod" "gotrue check passed on prod"
    check_out "the CORS origin is prod's own web host" "ok: a preflight from https://altune.duckdns.org may send the apikey header"
    printf 'exited\n' >"$WORK/state"
    run_check prod "$(url)"
    check_out "the container looked up is prod's" "skipped: altune-prod-gotrue is not running on this host"
    printf 'running\n' >"$WORK/state"
    write_settings false true false
    run_check prod "$(url)"
    check "open sign-up fails on prod" 1 "$?"
    check_out "the failure names prod" "FAILED: gotrue check on prod"
    write_settings true true false
}

test_an_exposed_admin_api_fails() {
    mkdir -p "$WORK/site/auth/v1/admin"
    printf '{"users":[]}' >"$WORK/site/auth/v1/admin/users"
    run_check prod "$(url)"
    check "an admin API that answers fails" 1 "$?"
    check_out "the failure names the admin API" "FAILED: the admin API answers 404 at the edge (got '200', want '404')"
    rm -rf "$WORK/site/auth/v1/admin"
    run_check prod "$(url)"
    check "a hidden admin API passes" 0 "$?"
    check_out "the hidden admin API is reported" "ok: the admin API answers 404 at the edge"
}

test_an_unreachable_gotrue_fails() {
    run_check staging "http://127.0.0.1:1"
    check "an unreachable GoTrue fails" 1 "$?"
    check_out "the failure names the health route" "/auth/v1/health did not answer 200"
}

command -v docker >/dev/null 2>&1 || { printf 'FAIL: docker is required\n'; exit 1; }
write_site
write_docker_stub
start_server
test_refusals
test_a_healthy_gotrue_passes
test_the_base_url_can_come_from_the_environment
test_each_wrong_setting_fails_by_name
test_a_private_key_in_the_jwks_fails
test_session_settings_are_read_where_readable
test_cors_must_allow_the_apikey_header
test_prod_is_checked_like_staging_with_its_own_names
test_an_exposed_admin_api_fails
test_an_unreachable_gotrue_fails

if [ "$FAILURES" -gt 0 ]; then
    printf '%s failure(s)\n' "$FAILURES"
    exit 1
fi
echo "gotrue-check: all checks passed"
