#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
FAILURES=0
SKIPS=0
RUN_ID="caddy-routing-$$"
STAGING=altune-staging.duckdns.org
PROD=altune.duckdns.org
PROD_NAMES="altune.app api.altune.app"
STAGING_NAMES="staging.altune.app api-staging.altune.app"
WWW=www.altune.app
API_PATHS="/v1/library /v1/ /v1/tracks /auth/v1/user /health /observe/health /updates/other"
WORK=$(mktemp -d)
CURL_IMAGE=curlimages/curl:8.17.0

caddy_image() {
    sed -n '/^  caddy:/,/^  [a-z]/ s/^ *image: *//p' "$HERE/compose.prod.yml" | head -1
}

cleanup() {
    docker rm -fv "$RUN_ID-edge" "$RUN_ID-stub" "$RUN_ID-client" >/dev/null 2>&1
    docker network rm "$RUN_ID" >/dev/null 2>&1
    rm -rf "$WORK"
}
trap cleanup EXIT

write_stub_config() {
    cat >"$WORK/stub.Caddyfile" <<'EOF'
{
	admin off
}
:8000 {
	respond "go-api {method} {uri}" 200
}
:8090 {
	respond "overseer {method} {uri}" 200
}
:6969 {
	respond "anisette {method} {uri}" 200
}
:8080 {
	respond "sidestore {method} {uri}" 200
}
EOF
    cat >"$WORK/edge.Caddyfile" <<'EOF'
{
	local_certs
	skip_install_trust
}
import /etc/caddy/Caddyfile.sites
EOF
    printf 'reverse_proxy altune-go-api-blue:8000\n' >"$WORK/upstream.conf"
}

start_containers() {
    local image
    image=$(caddy_image)
    [ -n "$image" ] || { printf 'FAIL: no caddy image in compose.prod.yml\n'; exit 1; }
    mkdir -p "$WORK/web"
    docker network create --label altune-ci=1 "$RUN_ID" >/dev/null || exit 1
    docker run -d --rm --label altune-ci=1 --name "$RUN_ID-stub" --network "$RUN_ID" \
        --network-alias altune-go-api-blue --network-alias altune-staging-go-api-blue \
        --network-alias altune-overseer --network-alias altune-staging-overseer \
        --network-alias sidestore-anisette --network-alias sidestore-web \
        -v "$WORK/stub.Caddyfile:/etc/caddy/Caddyfile:ro" "$image" >/dev/null || exit 1
    docker run -d --rm --label altune-ci=1 --name "$RUN_ID-edge" --network "$RUN_ID" \
        -v "$WORK/edge.Caddyfile:/etc/caddy/Caddyfile:ro" \
        -v "$HERE/Caddyfile:/etc/caddy/Caddyfile.sites:ro" \
        -v "$WORK/upstream.conf:/etc/caddy/upstream.conf:ro" \
        -v "$HERE/caddy/staging-upstream.conf:/etc/caddy/staging-upstream.conf:ro" \
        -v "$WORK/web:/srv/web:ro" "$image" >/dev/null || exit 1
    docker run -d --rm --label altune-ci=1 --name "$RUN_ID-client" --network "$RUN_ID" \
        --user "$(id -u):$(id -g)" -v "$WORK:$WORK" --entrypoint sleep "$CURL_IMAGE" infinity >/dev/null || exit 1
}

wait_for_edge() {
    local attempt
    for attempt in $(seq 1 40); do
        [ "$(fetch_status "$STAGING" /health)" != 000 ] && return 0
        sleep 0.5
    done
    printf 'FAIL: the edge Caddy never answered (%s tries)\n' "$attempt"
    docker logs "$RUN_ID-edge" 2>&1 | tail -20
    exit 1
}

edge_curl() {
    docker exec "$RUN_ID-client" curl --connect-to "::$RUN_ID-edge:443" "$@"
}

fetch() {
    local host=$1 path=$2 method=${3:-GET}
    edge_curl -sk --max-time 10 -X "$method" -D "$WORK/headers" "https://$host$path"
}

fetch_status() {
    edge_curl -sk --max-time 5 -o /dev/null -w '%{http_code}' "https://$1$2"
}

header_of() {
    grep -i "^$1:" "$WORK/headers" | head -1 | sed 's/^[^:]*: *//' | tr -d '\r'
}

publish_export() {
    local release="$WORK/web/staging/releases/abc1234"
    rm -rf "$WORK/web/staging"
    mkdir -p "$release/library" "$release/_expo/static/js/web"
    printf '<html>web index</html>' >"$release/index.html"
    printf '<html>web sign-in</html>' >"$release/sign-in.html"
    printf '<html>web library</html>' >"$release/library/index.html"
    printf 'web bundle' >"$release/_expo/static/js/web/entry.js"
    ln -sfn releases/abc1234 "$WORK/web/staging/current"
}

web_dir_missing() {
    rm -rf "$WORK/web/staging"
}

web_dir_empty() {
    rm -rf "$WORK/web/staging"
    mkdir -p "$WORK/web/staging/releases"
}

web_current_dangling() {
    rm -rf "$WORK/web/staging"
    mkdir -p "$WORK/web/staging/releases"
    ln -sfn releases/deadbee "$WORK/web/staging/current"
}

publish_export_prod() {
    local release="$WORK/web/prod/releases/def5678"
    rm -rf "$WORK/web/prod"
    mkdir -p "$release/library" "$release/_expo/static/js/web"
    printf '<html>prod web index</html>' >"$release/index.html"
    printf '<html>prod web sign-in</html>' >"$release/sign-in.html"
    printf '<html>prod web library</html>' >"$release/library/index.html"
    printf 'prod web bundle' >"$release/_expo/static/js/web/entry.js"
    ln -sfn releases/def5678 "$WORK/web/prod/current"
}

publish_spa_export() {
    local tier=$1 release="$WORK/web/$1/releases/fed9876"
    rm -rf "$WORK/web/$tier"
    mkdir -p "$release/assets"
    printf '<html>spa index</html>' >"$release/index.html"
    printf 'spa bundle' >"$release/assets/index-AbC_123-x.js"
    ln -sfn releases/fed9876 "$WORK/web/$tier/current"
}

web_dir_missing_prod() {
    rm -rf "$WORK/web/prod"
}

publish_export_with_inline_script() {
    local release="$WORK/web/staging/releases/abc1234"
    rm -rf "$WORK/web/staging"
    mkdir -p "$release/library" "$release/_expo/static/js/web"
    printf '<html><head></head><body><div id="root"></div><script>%s</script></body></html>' \
        "$1" >"$release/index.html"
    printf '<html>web sign-in</html>' >"$release/sign-in.html"
    printf 'web bundle' >"$release/_expo/static/js/web/entry.js"
    ln -sfn releases/abc1234 "$WORK/web/staging/current"
}

publish_export_with_inline_script_prod() {
    local release="$WORK/web/prod/releases/def5678"
    rm -rf "$WORK/web/prod"
    mkdir -p "$release/library" "$release/_expo/static/js/web"
    printf '<html><head></head><body><div id="root"></div><script>%s</script></body></html>' \
        "$1" >"$release/index.html"
    printf 'prod web bundle' >"$release/_expo/static/js/web/entry.js"
    ln -sfn releases/def5678 "$WORK/web/prod/current"
}

publish_update() {
    rm -rf "$WORK/web/updates"
    mkdir -p "$WORK/web/updates/prod/manifests/$1" "$WORK/web/updates/prod/assets"
    printf '%s' "$3" >"$WORK/web/updates/prod/manifests/$1/$2"
}

fetch_update() {
    edge_curl -sk --max-time 10 -o "$WORK/body" -D "$WORK/headers" -w '%{http_code}' \
        -H 'expo-protocol-version: 1' -H "expo-runtime-version: $1" -H "expo-platform: $2" \
        "https://$PROD/updates/manifest"
}

inline_script_digest() {
    printf '%s' "$1" | openssl dgst -sha256 -binary | base64
}

expect_today_routing_on() {
    expect_api_paths_reach_go_api "$1"
    expect_body "$1" / "go-api GET /"
    expect_body "$1" /sign-in "go-api GET /sign-in"
}

expect_today_routing_on_prod() {
    expect_today_routing_on "$PROD"
}

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    FAILURES=$((FAILURES + 1))
}

skip() {
    printf 'SKIP: %s (un-skipped by "%s")\n' "$1" "$2"
    SKIPS=$((SKIPS + 1))
}

expect_body() {
    local host=$1 path=$2 want=$3 method=${4:-GET} body
    body=$(fetch "$host" "$path" "$method")
    [ "$body" = "$want" ] || fail "$method $host$path answered '$body', expected '$want'"
}

expect_api_paths_reach_go_api() {
    local host=$1 path
    for path in $API_PATHS; do
        expect_body "$host" "$path" "go-api GET $path"
    done
    expect_body "$host" /v1/library "go-api POST /v1/library" POST
    expect_body "$host" /overseer/ "overseer GET /"
}

expect_today_routing_on_staging() {
    expect_api_paths_reach_go_api "$STAGING"
    expect_body "$STAGING" / "go-api GET /"
    expect_body "$STAGING" /sign-in "go-api GET /sign-in"
}

command -v docker >/dev/null 2>&1 || { printf 'FAIL: docker is required for the routing test\n'; exit 1; }
write_stub_config
start_containers
wait_for_edge

CASE="mh01: with the export published, go-api paths reach go-api and /overseer reaches Overseer"
publish_export
expect_api_paths_reach_go_api "$STAGING"
expect_api_paths_reach_go_api "$PROD"

CASE="the published export serves its files, clean URLs, and directory indexes"
publish_export
expect_body "$STAGING" / "<html>web index</html>"
expect_body "$STAGING" /sign-in "<html>web sign-in</html>"
expect_body "$STAGING" /library "<html>web library</html>"
expect_body "$STAGING" /_expo/static/js/web/entry.js "web bundle"

CASE="a path the export does not hold gets the SPA shell, not go-api"
publish_export
expect_body "$STAGING" /no-such-page "<html>web index</html>"
expect_body "$STAGING" /sign-in.json "<html>web index</html>"

CASE="spa: client routes answer the shell, and API paths never fall into it"
for TIER_HOST in "$STAGING:staging" "$PROD:prod"; do
    HOST=${TIER_HOST%%:*}
    publish_spa_export "${TIER_HOST##*:}"
    expect_body "$HOST" / "<html>spa index</html>"
    expect_body "$HOST" /library/playlists/x "<html>spa index</html>"
    expect_body "$HOST" /auth/callback "<html>spa index</html>"
    expect_body "$HOST" "/auth/callback?code=abc&state=xyz" "<html>spa index</html>"
    expect_api_paths_reach_go_api "$HOST"
    for API_PATH in /v1 /v1/tracks/abc /auth/v1/token /health/deep /observe /updates /updates/manifest/x /updates/assets; do
        expect_body "$HOST" "$API_PATH" "go-api GET $API_PATH"
    done
    if [ "$HOST" = "$PROD" ]; then
        [ "$(fetch_status "$HOST" /updates/manifest)" = 400 ] || fail "$HOST/updates/manifest lost its own handler to the SPA"
    fi
    [ "$(fetch_status "$HOST" /auth/v1/admin/users)" = 404 ] || fail "$HOST/auth/v1/admin/users is no longer refused"
    expect_body "$HOST" /assets/index-AbC_123-x.js "spa bundle"
done

CASE="spa: the shell is no-cache, hashed /assets are immutable and a missing asset never gets immutable"
publish_spa_export staging
fetch "$STAGING" /library/playlists/x >/dev/null
[ "$(header_of Cache-Control)" = no-cache ] || fail "the SPA shell carried Cache-Control '$(header_of Cache-Control)', expected no-cache"
fetch "$STAGING" /assets/index-AbC_123-x.js >/dev/null
[ "$(header_of Cache-Control)" = "public, max-age=31536000, immutable" ] ||
    fail "GET /assets/index-*.js carried Cache-Control '$(header_of Cache-Control)', expected immutable"
fetch "$STAGING" /assets/index-missing.js >/dev/null
[ "$(header_of Cache-Control)" = no-cache ] || fail "a missing asset carried Cache-Control '$(header_of Cache-Control)', so the shell would be cached forever"

CASE="spa: an Expo release rolled back to still serves, with the same CSP"
publish_export
expect_body "$STAGING" /sign-in "<html>web sign-in</html>"
expect_body "$STAGING" /_expo/static/js/web/entry.js "web bundle"
fetch "$STAGING" /_expo/static/js/web/entry.js >/dev/null
[ "$(header_of Cache-Control)" = "public, max-age=31536000, immutable" ] || fail "an Expo bundle lost its immutable cache"

CASE="mh02: with the web dir missing, staging routes exactly as before the web tier"
web_dir_missing
expect_today_routing_on_staging

CASE="mh02: with the web dir empty, staging routes exactly as before the web tier"
web_dir_empty
expect_today_routing_on_staging

CASE="mh02: with current pointing at a deleted release, staging routes exactly as before"
web_current_dangling
expect_today_routing_on_staging

CASE="mh06: web HTML carries a CSP whose script-src allows no inline or eval"
publish_export
fetch "$STAGING" / >/dev/null
CSP=$(header_of Content-Security-Policy)
SCRIPT_SRC=$(printf '%s' "$CSP" | tr ';' '\n' | sed -n 's/^ *script-src//p')
[ -n "$SCRIPT_SRC" ] || fail "no script-src directive in CSP '$CSP'"
case "$SCRIPT_SRC" in
    *"'unsafe-inline'"* | *"'unsafe-eval'"*) fail "script-src allows inline or eval: '$SCRIPT_SRC'" ;;
esac
grep -q "frame-ancestors 'none'" <<<"$CSP" || fail "CSP lacks frame-ancestors 'none'"
[ "$(header_of X-Content-Type-Options)" = nosniff ] || fail "web response lacks X-Content-Type-Options: nosniff"
[ "$(header_of Referrer-Policy)" = strict-origin-when-cross-origin ] || fail "web response lacks the Referrer-Policy"

CASE="the web security headers stay off go-api responses"
publish_export
fetch "$STAGING" /health >/dev/null
[ -z "$(header_of Content-Security-Policy)" ] || fail "go-api /health gained the web CSP"

CASE="connect-src never opens raw.githubusercontent.com, on prod or staging"
publish_export
publish_export_prod
for HOST in "$PROD" "$STAGING"; do
    fetch "$HOST" / >/dev/null
    CONNECT_SRC=$(header_of Content-Security-Policy | tr ';' '\n' | sed -n 's/^ *connect-src//p')
    [ -n "$CONNECT_SRC" ] || fail "$HOST: no connect-src directive in the web CSP"
    case "$CONNECT_SRC" in
        *raw.githubusercontent.com*) fail "$HOST: connect-src '$CONNECT_SRC' opens raw.githubusercontent.com" ;;
    esac
done

CASE="the internal :8082 listener still reaches staging go-api with the export published"
publish_export
INTERNAL=$(docker exec "$RUN_ID-edge" wget -qO- http://127.0.0.1:8082/)
[ "$INTERNAL" = "go-api GET /" ] || fail ":8082 answered '$INTERNAL'"

CASE="mh05: a hard reload on a dynamic deep link renders that screen"
publish_export
mkdir -p "$WORK/web/staging/releases/abc1234/library/playlist"
printf '<html>web playlist [id]</html>' >"$WORK/web/staging/releases/abc1234/library/playlist/[id].html"
expect_body "$STAGING" /library/playlist/11111111-1111-1111-1111-111111111111 "<html>web playlist [id]</html>"
expect_body "$STAGING" "/library/playlist/11111111-1111-1111-1111-111111111111?from=discover" "<html>web playlist [id]</html>"

CASE="mh05: an unknown path under the dynamic segment's parent gets the SPA shell"
publish_export
mkdir -p "$WORK/web/staging/releases/abc1234/library/playlist"
printf '<html>web playlist [id]</html>' >"$WORK/web/staging/releases/abc1234/library/playlist/[id].html"
expect_body "$STAGING" "/library/playlist/11111111-1111-1111-1111-111111111111/extra" "<html>web index</html>"

CASE="mh05: a dynamic deep link without a published [id].html gets the SPA shell"
publish_export
expect_body "$STAGING" /library/playlist/11111111-1111-1111-1111-111111111111 "<html>web index</html>"

CASE="mh05: HTML responses carry no-cache, hashed bundles carry immutable"
publish_export
fetch "$STAGING" / >/dev/null
[ "$(header_of Cache-Control)" = no-cache ] || fail "GET / carried Cache-Control '$(header_of Cache-Control)', expected no-cache"
fetch "$STAGING" /library >/dev/null
[ "$(header_of Cache-Control)" = no-cache ] || fail "GET /library carried Cache-Control '$(header_of Cache-Control)', expected no-cache"
fetch "$STAGING" /_expo/static/js/web/entry.js >/dev/null
[ "$(header_of Cache-Control)" = "public, max-age=31536000, immutable" ] ||
    fail "GET /_expo/static/js/web/entry.js carried Cache-Control '$(header_of Cache-Control)', expected immutable"

CASE="prod: the published export serves its files, clean URLs, and directory indexes"
publish_export_prod
expect_body "$PROD" / "<html>prod web index</html>"
expect_body "$PROD" /sign-in "<html>prod web sign-in</html>"
expect_body "$PROD" /library "<html>prod web library</html>"
expect_body "$PROD" /_expo/static/js/web/entry.js "prod web bundle"

CASE="prod: a path the export does not hold gets the SPA shell"
publish_export_prod
expect_body "$PROD" /no-such-page "<html>prod web index</html>"

CASE="mh02: prod, with the web dir missing, routes exactly as before the web tier"
web_dir_missing_prod
expect_today_routing_on_prod

CASE="mh06: prod web HTML carries a CSP whose script-src allows no inline or eval"
publish_export_prod
fetch "$PROD" / >/dev/null
CSP=$(header_of Content-Security-Policy)
SCRIPT_SRC=$(printf '%s' "$CSP" | tr ';' '\n' | sed -n 's/^ *script-src//p')
[ -n "$SCRIPT_SRC" ] || fail "no script-src directive in prod CSP '$CSP'"
case "$SCRIPT_SRC" in
    *"'unsafe-inline'"* | *"'unsafe-eval'"*) fail "prod script-src allows inline or eval: '$SCRIPT_SRC'" ;;
esac
grep -q "frame-ancestors 'none'" <<<"$CSP" || fail "prod CSP lacks frame-ancestors 'none'"

CASE="prod CSP names no outside auth host and connect-src opens the prod origin, not staging's"
publish_export_prod
fetch "$PROD" / >/dev/null
CSP=$(header_of Content-Security-Policy)
CONNECT_SRC=$(printf '%s' "$CSP" | tr ';' '\n' | sed -n 's/^ *connect-src//p')
OUTSIDE=$(tr ' ' '\n' <<<"$CONNECT_SRC" | grep -v '^$' | grep -vxF -e "'self'" -e "https://altune.app" || true)
[ -z "$OUTSIDE" ] || fail "prod connect-src '$CONNECT_SRC' names a host beyond 'self' and the prod origin: $OUTSIDE"
grep -qxF "https://altune.app" < <(tr ' ' '\n' <<<"$CONNECT_SRC") ||
    fail "prod connect-src '$CONNECT_SRC' lacks the prod origin"
grep -qF "staging.altune.app" <<<"$CONNECT_SRC" &&
    fail "prod connect-src '$CONNECT_SRC' leaks the staging origin"

CASE="mh05: a hard reload on a dynamic deep link renders that screen on prod"
publish_export_prod
mkdir -p "$WORK/web/prod/releases/def5678/library/playlist"
printf '<html>prod web playlist [id]</html>' >"$WORK/web/prod/releases/def5678/library/playlist/[id].html"
expect_body "$PROD" /library/playlist/11111111-1111-1111-1111-111111111111 "<html>prod web playlist [id]</html>"

CASE="mh05: prod HTML responses carry no-cache, hashed bundles carry immutable"
publish_export_prod
fetch "$PROD" / >/dev/null
[ "$(header_of Cache-Control)" = no-cache ] || fail "prod GET / carried Cache-Control '$(header_of Cache-Control)', expected no-cache"
fetch "$PROD" /_expo/static/js/web/entry.js >/dev/null
[ "$(header_of Cache-Control)" = "public, max-age=31536000, immutable" ] ||
    fail "prod GET /_expo/static/js/web/entry.js carried Cache-Control '$(header_of Cache-Control)', expected immutable"

CASE="the served export's inline-script hash sits in both blocks' CSP alike"
INLINE_SCRIPT='globalThis.__EXPO_ROUTER_HYDRATE__=true;'
DIGEST=$(inline_script_digest "$INLINE_SCRIPT")
publish_export_with_inline_script "$INLINE_SCRIPT"
fetch "$STAGING" / >/dev/null
STAGING_SCRIPT_SRC=$(header_of Content-Security-Policy | tr ';' '\n' | sed -n 's/^ *script-src//p')
publish_export_with_inline_script_prod "$INLINE_SCRIPT"
fetch "$PROD" / >/dev/null
PROD_SCRIPT_SRC=$(header_of Content-Security-Policy | tr ';' '\n' | sed -n 's/^ *script-src//p')
grep -qF "'sha256-$DIGEST'" <<<"$STAGING_SCRIPT_SRC" ||
    fail "staging script-src '$STAGING_SCRIPT_SRC' lacks the served export's inline-script hash 'sha256-$DIGEST' (script: $INLINE_SCRIPT)"
grep -qF "'sha256-$DIGEST'" <<<"$PROD_SCRIPT_SRC" ||
    fail "prod script-src '$PROD_SCRIPT_SRC' lacks the served export's inline-script hash 'sha256-$DIGEST' (script: $INLINE_SCRIPT)"

CASE="ota: a published update is served to the shell of its runtime and platform"
publish_update 1.0.0 ios 'signed manifest'
[ "$(fetch_update 1.0.0 ios)" = 200 ] || fail "manifest for 1.0.0/ios answered $(cat "$WORK/body")"
[ "$(cat "$WORK/body")" = 'signed manifest' ] || fail "manifest body was '$(cat "$WORK/body")'"
[ "$(header_of Content-Type)" = 'multipart/mixed; boundary=altune-ota' ] ||
    fail "manifest Content-Type was '$(header_of Content-Type)'"
[ "$(header_of expo-protocol-version)" = 1 ] || fail "expo-protocol-version was '$(header_of expo-protocol-version)'"
[ "$(header_of expo-sfv-version)" = 0 ] || fail "expo-sfv-version was '$(header_of expo-sfv-version)'"
[ "$(header_of Cache-Control)" = 'private, max-age=0' ] || fail "manifest Cache-Control was '$(header_of Cache-Control)'"

CASE="ota: a shell of another runtime gets no update"
publish_update 1.0.0 ios 'signed manifest'
[ "$(fetch_update 2.0.0 ios)" = 204 ] || fail "runtime 2.0.0 answered '$(cat "$WORK/body")', expected 204"
[ "$(fetch_update 1.0.0 android)" = 204 ] || fail "android answered '$(cat "$WORK/body")', expected 204"

CASE="ota: a runtime or platform header that is not a plain name is refused"
publish_update 1.0.0 ios 'signed manifest'
[ "$(fetch_update ../manifests/1.0.0 ios)" = 400 ] || fail "a path in the runtime header was not refused"
[ "$(fetch_update 1.0.0 web)" = 400 ] || fail "platform web was not refused"
[ "$(fetch_update '' ios)" = 400 ] || fail "a missing runtime header was not refused"

CASE="ota: update assets are served immutable"
publish_update 1.0.0 ios 'signed manifest'
printf 'bundle bytes' >"$WORK/web/updates/prod/assets/abc_-123.js"
expect_body "$PROD" /updates/assets/abc_-123.js 'bundle bytes'
[ "$(header_of Cache-Control)" = "public, max-age=31536000, immutable" ] ||
    fail "asset Cache-Control was '$(header_of Cache-Control)'"
[ "$(fetch_status "$PROD" /updates/assets/missing.js)" = 404 ] || fail "a missing asset did not answer 404"

CASE="altune.app: each prod name routes like its duckdns twin"
publish_export_prod
publish_update 1.0.0 ios 'signed manifest'
printf 'bundle bytes' >"$WORK/web/updates/prod/assets/abc_-123.js"
for HOST in $PROD_NAMES; do
    expect_api_paths_reach_go_api "$HOST"
    expect_body "$HOST" / "<html>prod web index</html>"
    expect_body "$HOST" /sign-in "<html>prod web sign-in</html>"
    expect_body "$HOST" /no-such-page "<html>prod web index</html>"
    expect_body "$HOST" /updates/assets/abc_-123.js 'bundle bytes'
    [ "$(fetch_status "$HOST" /updates/manifest)" = 400 ] || fail "$HOST: /updates/manifest without headers did not answer 400"
    fetch "$HOST" / >/dev/null
    [ "$(header_of Content-Security-Policy)" = "$(fetch "$PROD" / >/dev/null; header_of Content-Security-Policy)" ] ||
        fail "$HOST: the web CSP differs from $PROD's"
done

CASE="altune.app: each staging name routes like its duckdns twin"
publish_export
for HOST in $STAGING_NAMES; do
    expect_api_paths_reach_go_api "$HOST"
    expect_body "$HOST" / "<html>web index</html>"
    expect_body "$HOST" /sign-in "<html>web sign-in</html>"
    expect_body "$HOST" /no-such-page "<html>web index</html>"
    fetch "$HOST" / >/dev/null
    [ "$(header_of Content-Security-Policy)" = "$(fetch "$STAGING" / >/dev/null; header_of Content-Security-Policy)" ] ||
        fail "$HOST: the web CSP differs from $STAGING's"
done

CASE="auth: /auth/v1 on each staging name reaches staging go-api's own auth module with the prefix kept"
publish_export
for HOST in $STAGING $STAGING_NAMES; do
    expect_body "$HOST" /auth/v1/user "go-api GET /auth/v1/user"
    expect_body "$HOST" /auth/v1/logout "go-api POST /auth/v1/logout" POST
    expect_body "$HOST" /auth/v1/.well-known/jwks.json "go-api GET /auth/v1/.well-known/jwks.json"
    expect_body "$HOST" /auth/v1/token "go-api POST /auth/v1/token" POST
    expect_body "$HOST" "/auth/v1/authorize?provider=google" "go-api GET /auth/v1/authorize?provider=google"
    expect_body "$HOST" "/auth/v1/verify?token=abc&type=recovery" "go-api GET /auth/v1/verify?token=abc&type=recovery"
    expect_body "$HOST" "/auth/v1/callback?code=abc&state=xyz" "go-api GET /auth/v1/callback?code=abc&state=xyz"
done

CASE="auth: the staging web bundle may call the staging auth API from every staging name, and prod's CSP never opens it"
publish_export
publish_export_prod
for HOST in $STAGING $STAGING_NAMES; do
    fetch "$HOST" / >/dev/null
    CONNECT_SRC=$(header_of Content-Security-Policy | tr ';' '\n' | sed -n 's/^ *connect-src//p')
    grep -qxF "https://staging.altune.app" < <(tr ' ' '\n' <<<"$CONNECT_SRC") ||
        fail "$HOST: connect-src '$CONNECT_SRC' lacks https://staging.altune.app, so sign-in is blocked on this name"
    grep -qxF "https://altune.app" < <(tr ' ' '\n' <<<"$CONNECT_SRC") &&
        fail "$HOST: staging connect-src '$CONNECT_SRC' leaks the prod origin"
    OUTSIDE=$(tr ' ' '\n' <<<"$CONNECT_SRC" | grep -v '^$' | grep -vxF -e "'self'" -e "https://staging.altune.app" || true)
    [ -z "$OUTSIDE" ] || fail "$HOST: staging connect-src '$CONNECT_SRC' names a host beyond 'self' and the staging origin: $OUTSIDE"
done
fetch "$PROD" / >/dev/null
grep -qF "staging.altune.app" < <(header_of Content-Security-Policy) && fail "prod CSP opens the staging auth host"

CASE="auth: the admin API answers 404 on every staging name, whatever the spelling"
publish_export
for HOST in $STAGING $STAGING_NAMES; do
    for ADMIN_PATH in /auth/v1/admin /auth/v1/admin/ /auth/v1/admin/users /auth/v1/ADMIN/users /auth/v1/%61dmin/users /auth/v1//admin/users; do
        [ "$(fetch_status "$HOST" "$ADMIN_PATH")" = 404 ] || fail "$HOST$ADMIN_PATH answered $(fetch_status "$HOST" "$ADMIN_PATH"), expected 404"
    done
done

CASE="auth: the staging web app's own /auth pages get the SPA shell, not the auth API"
publish_export
expect_body "$STAGING" /auth/callback "<html>web index</html>"

CASE="auth: /auth/v1 on each prod name reaches prod go-api's own auth module with the prefix kept"
publish_export_prod
for HOST in $PROD $PROD_NAMES; do
    expect_body "$HOST" /auth/v1/user "go-api GET /auth/v1/user"
    expect_body "$HOST" /auth/v1/logout "go-api POST /auth/v1/logout" POST
    expect_body "$HOST" /auth/v1/.well-known/jwks.json "go-api GET /auth/v1/.well-known/jwks.json"
    expect_body "$HOST" /auth/v1/token "go-api POST /auth/v1/token" POST
    expect_body "$HOST" "/auth/v1/authorize?provider=google" "go-api GET /auth/v1/authorize?provider=google"
    expect_body "$HOST" "/auth/v1/verify?token=abc&type=recovery" "go-api GET /auth/v1/verify?token=abc&type=recovery"
    expect_body "$HOST" "/auth/v1/callback?code=abc&state=xyz" "go-api GET /auth/v1/callback?code=abc&state=xyz"
done

CASE="auth: the admin API answers 404 on every prod name, whatever the spelling"
publish_export_prod
for HOST in $PROD $PROD_NAMES; do
    for ADMIN_PATH in /auth/v1/admin /auth/v1/admin/ /auth/v1/admin/users /auth/v1/ADMIN/users /auth/v1/%61dmin/users /auth/v1//admin/users; do
        [ "$(fetch_status "$HOST" "$ADMIN_PATH")" = 404 ] || fail "$HOST$ADMIN_PATH answered $(fetch_status "$HOST" "$ADMIN_PATH"), expected 404"
    done
done

CASE="auth: the prod auth route reaches go-api with or without the web export"
web_dir_missing_prod
expect_body "$PROD" /auth/v1/user "go-api GET /auth/v1/user"
publish_export_prod
expect_body "$PROD" /auth/v1/user "go-api GET /auth/v1/user"

CASE="auth: the prod web CSP lets the bundle call altune.app from every prod name and keeps self"
publish_export_prod
for HOST in $PROD $PROD_NAMES; do
    fetch "$HOST" / >/dev/null
    CONNECT_SRC=$(header_of Content-Security-Policy | tr ';' '\n' | sed -n 's/^ *connect-src//p')
    grep -qxF "'self'" < <(tr ' ' '\n' <<<"$CONNECT_SRC") || fail "$HOST: connect-src '$CONNECT_SRC' lacks 'self'"
    grep -qxF "https://altune.app" < <(tr ' ' '\n' <<<"$CONNECT_SRC") ||
        fail "$HOST: connect-src '$CONNECT_SRC' lacks https://altune.app, so sign-in is blocked on this name (self covers only altune.app itself)"
done

CASE="auth: the prod web app's own /auth pages get the SPA shell, not the auth API"
publish_export_prod
expect_body "$PROD" /auth/callback "<html>prod web index</html>"

CASE="auth: www redirects /auth/v1 paths to the apex, keeping path and query, and routes nothing itself"
[ "$(fetch_status "$WWW" "/auth/v1/health?x=1")" = 301 ] || fail "$WWW/auth/v1/health answered $(fetch_status "$WWW" "/auth/v1/health?x=1"), expected 301"
fetch "$WWW" "/auth/v1/health?x=1" >/dev/null
[ "$(header_of Location)" = "https://altune.app/auth/v1/health?x=1" ] || fail "$WWW/auth/v1/health redirected to '$(header_of Location)'"

CASE="altune.app: with the web dir missing, the new names route exactly as before the web tier"
web_dir_missing_prod
web_dir_missing
for HOST in $PROD_NAMES; do
    expect_today_routing_on "$HOST"
done
for HOST in $STAGING_NAMES; do
    expect_today_routing_on "$HOST"
done

CASE="altune.app: www permanently redirects to the apex, keeping path and query"
[ "$(fetch_status "$WWW" "/library?x=1")" = 301 ] || fail "$WWW answered $(fetch_status "$WWW" "/library?x=1"), expected 301"
fetch "$WWW" "/library?x=1" >/dev/null
[ "$(header_of Location)" = "https://altune.app/library?x=1" ] || fail "$WWW redirected to '$(header_of Location)'"

CASE="anisette.altune.app: every path reaches the SideStore anisette server and nothing else"
expect_body anisette.altune.app /v3/client_info "anisette GET /v3/client_info"
expect_body anisette.altune.app /v3/get_headers "anisette POST /v3/get_headers" POST
expect_body anisette.altune.app /health "anisette GET /health"

CASE="sidestore.altune.app: every path reaches the SideStore web service and nothing else"
expect_body sidestore.altune.app /servers.json "sidestore GET /servers.json"
expect_body sidestore.altune.app /api/refresh "sidestore POST /api/refresh" POST
expect_body sidestore.altune.app /status "sidestore GET /status"

CASE="sidestore.altune.app: a report body over 64KB is refused at the edge"
head -c 70000 /dev/zero | tr '\0' 'a' >"$WORK/oversize-body"
oversize_status=$(edge_curl -sk --max-time 10 -o /dev/null -w '%{http_code}' \
    --data-binary "@$WORK/oversize-body" https://sidestore.altune.app/api/refresh)
[ "$oversize_status" = 413 ] || fail "a 70000-byte POST answered $oversize_status, expected 413"

CASE="access log: prod and staging record host, user agent family and status, never path, query, ip or headers"
access_log() { docker exec "$RUN_ID-edge" cat /var/log/caddy/access.log; }
edge_curl -sk --max-time 10 -o /dev/null -A "Altune/2.2.6 CFNetwork/1 Darwin" \
    -H "Authorization: Bearer leak-canary" "https://$PROD/v1/library?q=leak-canary"
edge_curl -sk --max-time 10 -o /dev/null -A "Mozilla/5.0 Chrome/120 Safari/537" "https://$STAGING/leak-canary-path"
log=$(access_log 2>&1) || fail "no access log on the caddy-logs path: $log"
grep -q '"host":"'"$PROD"'"' <<<"$log" ||
    fail "no log line for the prod host"
grep -q '"host":"'"$STAGING"'"' <<<"$log" || fail "no log line for the staging host"
grep -q '"ua_family":"altune"' <<<"$log" || fail "the Altune app user agent was not reduced to its family"
grep -q '"ua_family":"chrome"' <<<"$log" || fail "a Chrome user agent was not reduced to its family"
grep -q '"route":"api"' <<<"$log" || fail "a /v1 request was not given the api route class"
grep -q '"status":' <<<"$log" || fail "log lines carry no status"
if grep -qiE 'leak-canary|Darwin|remote_ip|client_ip|/v1/library|Authorization' <<<"$log"; then
    fail "the access log holds a path, query, header value or address"
fi

skip "mh11: the sign-in redirect allow-list after the change is a superset of before" \
    "web sign-in redirects"

if [ "$FAILURES" -gt 0 ]; then
    printf '\n%s check(s) failed\n' "$FAILURES"
    exit 1
fi

printf 'all caddy routing checks passed (%s skipped)\n' "$SKIPS"
