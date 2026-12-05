#!/usr/bin/env bash

set -uo pipefail

HERE=$(cd "$(dirname "$0")/../../.." && pwd)
WORK=$(mktemp -d)
. "$HERE/deploy/ops/__tests__/pg-test-lib.sh"

cleanup() {
    rm -rf "$WORK"
}
trap cleanup EXIT

make_stub() {
    mkdir -p "$WORK/secrets" "$WORK/objects"
    chmod 700 "$WORK/secrets"
    printf 'AWS_ACCESS_KEY_ID=access-id\nAWS_SECRET_ACCESS_KEY=secret-value\n' >"$WORK/secrets/oci.env"
    cat >"$WORK/wal-g" <<'STUB'
#!/usr/bin/env bash
set -eu
store=$STUB_STORE
verb=$1
[ "$1" != st ] || verb=$2
[ "${STUB_BREAK:-}" != "$verb" ] || { echo "boom from $verb AWS_SECRET_ACCESS_KEY=$AWS_SECRET_ACCESS_KEY" >&2; exit 1; }
case "$1" in
    --version) echo "wal-g stub" ;;
    st)
        case "$2" in
            put) cp "$5" "$store/$6" ;;
            ls) for f in "$store"/*; do [ -e "$f" ] && echo "obj $(stat -c %s "$f") $(basename "$f")"; done; true ;;
            get) if [ "${STUB_BREAK:-}" = corrupt ]; then echo bad >"$4"; else cp "$store/$3" "$4"; fi ;;
            rm) rm -f "$store/$3" ;;
        esac ;;
    wal-push) mkdir -p "$store/wal_005"; cp "$2" "$store/wal_005/$(basename "$2").zst" ;;
    wal-fetch) cp "$store/wal_005/$2.zst" "$3" ;;
esac
STUB
    chmod +x "$WORK/wal-g"
}

probe() {
    (cd "$HERE" && WALG_BIN="$WORK/wal-g" STUB_STORE="$WORK/objects" PG_SECRETS_DIR="$WORK/secrets" \
        WALG_S3_PREFIX=ignored PG_PROBE_MIB=1 bash deploy/ops/pg-probe.sh "$@") >"$WORK/out" 2>&1
}

test_passes_against_a_working_store() {
    probe
    check "a working store passes" 0 "$?"
    check_out "says so" "probe passed"
    check "the probe leaves no objects behind" 0 "$(find "$WORK/objects" -type f | wc -l)"
}

test_usage() {
    probe extra
    check "arguments exit 2" 2 "$?"
}

test_failures_are_loud_and_hide_secrets() {
    local verb
    for verb in put get wal-push wal-fetch; do
        STUB_BREAK=$verb probe
        check "a broken $verb fails" 1 "$?"
    done
    check_out "the failed step is named" "FAILED: wal-fetch it back"
    check "a failed run leaves no objects behind" 0 "$(find "$WORK/objects" -type f | wc -l)"
    if grep -q secret-value "$WORK/out"; then
        printf 'FAIL: the secret value leaked into the output\n'
        FAILURES=$((FAILURES + 1))
    fi
    STUB_BREAK=corrupt probe
    check "a corrupted download fails" 1 "$?"
    check_out "the mismatch is named" "downloaded object differs"
}

test_missing_key_fails() {
    printf 'AWS_ACCESS_KEY_ID=access-id\n' >"$WORK/secrets/oci.env"
    probe
    check "a missing secret key fails" 1 "$?"
    check_out "the key is named" "AWS_SECRET_ACCESS_KEY is unset"
}

make_stub
test_usage
test_passes_against_a_working_store
test_failures_are_loud_and_hide_secrets
test_missing_key_fails
[ "$FAILURES" -eq 0 ] || { printf '%s failure(s)\n' "$FAILURES"; exit 1; }
echo "pg-probe: all checks passed"
