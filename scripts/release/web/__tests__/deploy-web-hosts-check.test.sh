#!/usr/bin/env bash
cd "$(dirname "$0")/../../../.." || exit 1
script=scripts/release/web/deploy-web-hosts-check.sh
caddyfile=services/go-api/deploy/Caddyfile
workflow=.gitea/workflows/deploy-web.yml
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

expect_pass() {
  local name=$1
  shift
  if out=$(env "$@" bash "$script" 2>&1); then echo "ok   $name"; else fail "$name: $out"; fi
}

expect_error() {
  local name=$1 needle=$2
  shift 2
  if out=$(env "$@" bash "$script" 2>&1); then
    fail "$name: passed, expected an error"
  elif printf '%s' "$out" | grep -qF "$needle"; then
    echo "ok   $name"
  else
    fail "$name: no error naming '$needle': $out"
  fi
}

expect_pass "the repo's Caddyfile and host lists agree"

{ cat "$caddyfile"; printf '\nextra.altune.app {\n\trespond "x"\n}\n'; } >"$work/extra-site.Caddyfile"
expect_error "a site added to the Caddyfile alone fails" "extra.altune.app is served" "CADDYFILE=$work/extra-site.Caddyfile"
expect_pass "a non-web site named in NON_WEB_HOSTS is skipped" "CADDYFILE=$work/extra-site.Caddyfile" "NON_WEB_HOSTS=extra.altune.app"

awk '{ sub(/^altune.duckdns.org, altune.app, api.altune.app \{/, "altune.duckdns.org, altune.app, api.altune.app, new.altune.app {") } 1' "$caddyfile" >"$work/extra-name.Caddyfile"
expect_error "a name added to an existing site fails" "new.altune.app is served" "CADDYFILE=$work/extra-name.Caddyfile"

sed -E 's/^(  STAGING_HOSTS: .*)$/\1 ghost.altune.app/' "$workflow" >"$work/ghost.yml"
expect_error "a listed host the Caddyfile does not serve fails" "ghost.altune.app is in STAGING_HOSTS" "WORKFLOW=$work/ghost.yml"

sed -E 's/^(  PROD_HOSTS: .*) www.altune.app$/\1/' "$workflow" >"$work/no-www.yml"
expect_error "a host dropped from the lists fails" "www.altune.app is served" "WORKFLOW=$work/no-www.yml"

sed -E 's/^(  PROD_HOSTS: .*)$/\1 staging.altune.app/' "$workflow" >"$work/wrong-tier.yml"
expect_error "a staging host listed under prod fails" "staging.altune.app is a staging site" "WORKFLOW=$work/wrong-tier.yml"

: >"$work/empty.Caddyfile"
expect_error "a Caddyfile with no sites fails instead of passing at zero" "no web hosts found" "CADDYFILE=$work/empty.Caddyfile"

[ "$failures" = 0 ] || { echo "$failures check(s) failed"; exit 1; }
echo "deploy-web-hosts-check tests ok"
