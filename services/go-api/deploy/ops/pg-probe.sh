#!/usr/bin/env bash

set -euo pipefail

cd "$(dirname "$0")/../.." || exit
. deploy/prod_host.sh
. deploy/ops/pg-lib.sh

USAGE="usage: pg-probe.sh"
[ $# -eq 0 ] || { echo "$USAGE" >&2; exit 2; }
WALG_BIN="${WALG_BIN:-wal-g}"
COMPOSE_FILE="${PG_COMPOSE_FILE:-deploy/compose.postgres.yml}"
PROBE_MIB="${PG_PROBE_MIB:-40}"
STAMP=$(date -u +%Y%m%dT%H%M%SZ)
SEGMENT=000000010000000000000001
WORK=$(mktemp -d)

cleanup() {
    if [ -n "${AWS_ENDPOINT:-}" ]; then
        "$WALG_BIN" st rm big >/dev/null 2>&1 || true
        "$WALG_BIN" st rm "wal_005/$SEGMENT.zst" >/dev/null 2>&1 || true
    fi
    rm -rf "$WORK"
}
trap cleanup EXIT

listed() {
    "$WALG_BIN" st ls | awk -v n="$1" '$1 == "obj" && $NF == n { found = 1 } END { exit !found }'
}

load_storage_env() {
    local file=$PG_SECRETS_DIR/oci.env key line
    [ -f "$file" ] || { log "FAILED: $file is missing"; exit 1; }
    for key in AWS_ACCESS_KEY_ID AWS_SECRET_ACCESS_KEY; do
        line=$(grep -E "^$key=.+" "$file" || true)
        [ -n "$line" ] || { log "FAILED: $key is unset in $file"; exit 1; }
        export "$key=${line#*=}"
    done
    while IFS= read -r line; do
        export "${line?}"
    done < <(sed -nE 's/^[[:space:]]+- ((AWS|WALG)_[A-Z0-9_]+=.*)$/\1/p' "$COMPOSE_FILE")
    [ -n "${AWS_ENDPOINT:-}" ] || { log "FAILED: no AWS_ENDPOINT in $COMPOSE_FILE"; exit 1; }
    local bucket_prefix=${WALG_S3_PREFIX%%/wal-g/*}
    export WALG_S3_PREFIX="$bucket_prefix/probe/$STAMP"
}

step() {
    local what=$1
    shift
    if ! "$@" >"$WORK/step.out" 2>&1; then
        log "FAILED: $what"
        sed -E 's/(AWS_[A-Z_]+=)[^ ]+/\1***/g' "$WORK/step.out" | tail -15 >&2
        exit 1
    fi
    log "ok: $what"
}

object_roundtrip() {
    head -c "$((PROBE_MIB * 1024 * 1024))" /dev/urandom >"$WORK/big"
    local want got
    want=$(sha256sum <"$WORK/big")
    step "put ${PROBE_MIB} MiB object (multipart)" "$WALG_BIN" st put --no-compress --no-encrypt "$WORK/big" big
    step "list shows it" listed big
    step "get it back" "$WALG_BIN" st get big "$WORK/back" --no-decompress
    got=$(sha256sum <"$WORK/back")
    [ "$want" = "$got" ] || { log "FAILED: the downloaded object differs from the uploaded one"; exit 1; }
    log "ok: downloaded bytes match"
    step "remove it" "$WALG_BIN" st rm big
}

wal_roundtrip() {
    mkdir -p "$WORK/pg_wal/archive_status"
    head -c 16777216 /dev/urandom >"$WORK/pg_wal/$SEGMENT"
    step "wal-push a 16 MiB segment" "$WALG_BIN" wal-push "$WORK/pg_wal/$SEGMENT"
    step "wal-fetch it back" "$WALG_BIN" wal-fetch "$SEGMENT" "$WORK/fetched"
    cmp -s "$WORK/pg_wal/$SEGMENT" "$WORK/fetched" || { log "FAILED: the fetched segment differs from the pushed one"; exit 1; }
    log "ok: fetched segment matches"
    step "remove the segment" "$WALG_BIN" st rm "wal_005/$SEGMENT.zst"
}

command -v "$WALG_BIN" >/dev/null || [ -x "$WALG_BIN" ] || { log "FAILED: $WALG_BIN not found"; exit 1; }
load_storage_env
object_roundtrip
wal_roundtrip
log "probe passed: $("$WALG_BIN" --version | head -1)"
