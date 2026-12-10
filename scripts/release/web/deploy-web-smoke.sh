#!/usr/bin/env bash

set -euo pipefail

: "${HOSTS:?HOSTS is required: space-separated hostnames of one tier}"
: "${ENTRY:?ENTRY is required: the entry bundle path of this release}"
: "${SHA:?SHA is required: the commit this release was built from}"

work=$(mktemp -d)
trap 'cd / && rm -rf "$work"' EXIT
cd "$work"
fetch() { curl -sS --max-time 20 --retry 5 --retry-delay 3 --retry-all-errors "$@"; }
fail() { echo "::error::$1: $2"; exit 1; }

check_redirect_host() {
  local host=$1 want status location
  want="https://${host#www.}/"
  status=$(fetch -D redirect.headers -o /dev/null -w '%{http_code}' "https://$host/") || fail "$host" "GET / could not connect"
  [ "$status" = 301 ] || fail "$host" "GET / answered $status, expected a 301 to $want"
  location=$(grep -i '^location:' redirect.headers | tr -d '\r' | sed -E 's/^[Ll]ocation: *//')
  [ "$location" = "$want" ] || fail "$host" "GET / redirects to ${location:-<none>}, expected $want"
  echo "$host redirects to $want"
}

check_web_host() {
  local host=$1 base="https://$1" status location csp script_src connect_src overseer
  status=$(fetch -D index.headers -o index.html -w '%{http_code}' "$base/") || fail "$host" "GET / could not connect"
  if [ "$status" != 200 ]; then
    location=$(grep -i '^location:' index.headers | tr -d '\r' || true)
    fail "$host" "GET / answered $status, expected 200 on the same host ${location:+($location)}"
  fi
  grep -qi '^content-type: text/html' index.headers || fail "$host" "GET / is not HTML"
  csp=$(grep -i '^content-security-policy:' index.headers | tr -d '\r' || true)
  [ -n "$csp" ] || fail "$host" "GET / carries no Content-Security-Policy"
  script_src=$(printf '%s' "$csp" | tr ';' '\n' | grep -i 'script-src' || true)
  case "$script_src" in
    *unsafe-inline* | *unsafe-eval* | "") fail "$host" "script-src is missing or unsafe: $script_src" ;;
  esac
  connect_src=$(printf '%s' "$csp" | tr ';' '\n' | grep -i 'connect-src' || true)
  case "$connect_src" in
    *"'self'"*) ;;
    *) fail "$host" "connect-src does not allow 'self', so the app cannot reach its API here: ${connect_src:-<missing>}" ;;
  esac
  grep -qF "$ENTRY" index.html || fail "$host" "GET / does not serve the release built from $SHA ($ENTRY)"
  for route in /library/playlists/x /auth/callback; do
    status=$(fetch -o route.html -w '%{http_code}' "$base$route") || fail "$host" "GET $route could not connect"
    [ "$status" = 200 ] || fail "$host" "GET $route answered $status, expected 200 with the app shell"
    grep -qi '<html' route.html || fail "$host" "GET $route is not HTML: $(head -c 200 route.html)"
    if [ "${APP:-expo}" = web ]; then
      cmp -s index.html route.html || fail "$host" "GET $route is not the same index.html as GET /: $(head -c 200 route.html)"
    else
      grep -qF "$ENTRY" route.html || fail "$host" "GET $route does not load the release's entry bundle ($ENTRY)"
    fi
  done
  status=$(fetch -o tracks.json -w '%{http_code}' "$base/v1/tracks") || fail "$host" "GET /v1/tracks could not connect"
  { [ "$status" = 401 ] && jq -e '.status == 401 and has("code")' tracks.json >/dev/null 2>&1; } ||
    fail "$host" "GET /v1/tracks answered $status, expected go-api's 401 JSON: $(head -c 200 tracks.json)"
  fetch -o health.json "$base/health" || fail "$host" "GET /health could not connect"
  jq -e '.status == "ok"' health.json >/dev/null 2>&1 || fail "$host" "/health is not go-api's JSON: $(head -c 200 health.json)"
  overseer=$(fetch -o /dev/null -w '%{http_code}' "$base/overseer/") || fail "$host" "GET /overseer/ could not connect"
  [ "$overseer" = 200 ] || fail "$host" "/overseer/ answered $overseer, expected 200"
  echo "$host serves $ENTRY with a strict CSP that allows 'self'; client routes get index.html; /v1/tracks, /health and /overseer/ route"
}

for host in $HOSTS; do
  case "$host" in
    www.*) check_redirect_host "$host" ;;
    *) check_web_host "$host" ;;
  esac
done
