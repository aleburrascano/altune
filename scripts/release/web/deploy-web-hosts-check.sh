#!/usr/bin/env bash

set -euo pipefail

root=$(cd "$(dirname "$0")/../../.." && pwd)
caddyfile=${CADDYFILE:-$root/services/go-api/deploy/Caddyfile}
workflow=${WORKFLOW:-$root/.gitea/workflows/deploy-web.yml}
proxy_only_hosts="anisette.altune.app sidestore.altune.app"
non_web_hosts="$proxy_only_hosts ${NON_WEB_HOSTS:-}"

errors=0
err() { echo "::error::$1"; errors=$((errors + 1)); }

site_hosts() {
  awk '
    /^[^[:space:]#{}(][^{]*\{[[:space:]]*$/ && $0 !~ /^http:\/\// {
      line = $0
      sub(/[[:space:]]*\{[[:space:]]*$/, "", line)
      gsub(/,/, " ", line)
      n = split(line, parts, /[[:space:]]+/)
      body = ""
      collecting = 1
      next
    }
    collecting && /^\}/ {
      tier = "redirect"
      if (body ~ /\/srv\/web\/staging\//) tier = "staging"
      else if (body ~ /\/srv\/web\/prod\//) tier = "prod"
      for (i = 1; i <= n; i++) print tier, parts[i]
      collecting = 0
      next
    }
    collecting { body = body "\n" $0 }
  ' "$caddyfile"
}

tier_hosts() {
  sed -nE "s/^  $1_HOSTS: *//p" "$workflow"
}

declare -A caddy_tier listed_in
web_count=0
while read -r tier host; do
  case " $non_web_hosts " in *" $host "*) continue ;; esac
  caddy_tier[$host]=$tier
  web_count=$((web_count + 1))
done < <(site_hosts)

[ "$web_count" -gt 0 ] || { err "no web hosts found in $caddyfile: the parser or the file is broken"; exit 1; }

for tier in STAGING PROD; do
  list=$(tier_hosts "$tier")
  [ -n "$list" ] || { err "$tier""_HOSTS is empty or missing in $workflow"; exit 1; }
  for host in $list; do
    listed_in[$host]=$tier
    [ -n "${caddy_tier[$host]:-}" ] || err "$host is in $tier""_HOSTS but $caddyfile does not serve it"
  done
done

for host in "${!caddy_tier[@]}"; do
  want=${caddy_tier[$host]}
  got=${listed_in[$host]:-}
  [ -n "$got" ] || { err "$host is served by $caddyfile but is in no smoke host list: add it to STAGING_HOSTS or PROD_HOSTS in $workflow, or to proxy_only_hosts in $0 if it is not a web host"; continue; }
  case "$want" in
    staging) [ "$got" = STAGING ] || err "$host is a staging site in $caddyfile but is listed in $got""_HOSTS" ;;
    prod) [ "$got" = PROD ] || err "$host is a prod site in $caddyfile but is listed in $got""_HOSTS" ;;
  esac
done

[ "$errors" = 0 ] || exit 1
echo "deploy-web smoke host lists match the $web_count web hosts in the Caddyfile"
