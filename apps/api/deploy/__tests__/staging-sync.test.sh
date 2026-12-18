#!/usr/bin/env bash


set -uo pipefail

HERE=$(cd "$(dirname "$0")/.." && pwd)
FAILURES=0
RUN_ID="staging-sync-test-$$"
IMAGE=postgres:17
WORK=$(mktemp -d)
. "$(dirname "$0")/postgres-ready-lib.sh"
MANIFEST_BASE="$WORK/staging-sync.tables.base"

P1=11111111-1111-1111-1111-111111111111
P2=22222222-2222-2222-2222-222222222222
S1=aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa
S2=bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb
T1=10000000-0000-0000-0000-000000000001
T2=20000000-0000-0000-0000-000000000002
T_STALE=30000000-0000-0000-0000-000000000003
T_SMOKE=40000000-0000-0000-0000-000000000004
PL1=50000000-0000-0000-0000-000000000005
FA1=60000000-0000-0000-0000-000000000006

cleanup() {
    docker rm -fv "$RUN_ID" >/dev/null 2>&1
    rm -rf "$WORK"
}
trap cleanup EXIT

sql() {
    docker exec -i "$RUN_ID" psql -X -q -At -v ON_ERROR_STOP=1 -U postgres -d "$1" "${@:2}"
}

install_docker_stub() {
    cat >"$WORK/docker-stub" <<'STUB'
#!/usr/bin/env bash
case "$1" in
  ps)
    if grep -q "altune-staging-go-api-" <<<"$*"; then
        echo altune-staging-go-api-blue
    else
        echo altune-go-api-blue
    fi
    ;;
  exec)
    exit 0
    ;;
  *)
    exit 0
    ;;
esac
STUB
    chmod +x "$WORK/docker-stub"
    docker cp "$WORK/docker-stub" "$RUN_ID:/usr/local/bin/docker"
}

start_postgres() {
    mkdir -p "$WORK/api/deploy"
    { cat "$HERE/staging-sync.tables"; printf 'global_probe global\n'; } >"$MANIFEST_BASE"
    cp "$HERE/prod_host.sh" "$HERE/staging-sync.sh" "$WORK/api/deploy/"
    cp "$MANIFEST_BASE" "$WORK/api/deploy/staging-sync.tables"
    cp -r "$HERE/../migrations" "$WORK/api/migrations"
    docker run -d --label altune-ci=1 --name "$RUN_ID" -e POSTGRES_PASSWORD=pw \
        -v "$WORK/api:/api" "$IMAGE" >/dev/null || exit 1
    wait_for_postgres "$RUN_ID"
}

build_schema_template() {
    local file
    local applied_versions=()
    sql postgres -c "CREATE DATABASE schema_template"
    sql schema_template -c "CREATE SCHEMA auth" -c "CREATE TABLE auth.users (id uuid PRIMARY KEY, email text)" \
        -c "CREATE TABLE schema_migrations (version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"
    for file in $(cd "$WORK/api" && printf '%s\n' migrations/*.sql | sort -V); do
        sql schema_template -f "/api/$file" >/dev/null || { printf 'FAIL: %s did not apply\n' "$file"; exit 1; }
        applied_versions+=("$(basename "$file" .sql)")
    done
    printf "INSERT INTO schema_migrations (version) VALUES ('%s');\n" "${applied_versions[@]}" | sql schema_template
    sql schema_template -c "CREATE TABLE global_probe (id text PRIMARY KEY, value text NOT NULL)"
}

reset_databases() {
    local db
    for db in prod staging; do
        sql postgres -c "DROP DATABASE IF EXISTS $db" -c "CREATE DATABASE $db TEMPLATE schema_template"
    done
    sql prod <<SQL
INSERT INTO auth.users VALUES ('$P1', 'Op@Example.com'), ('$P2', 'other@example.com');
INSERT INTO tracks (id, user_id, title, artist, dedup_key, audio_ref) VALUES
    ('$T1', '$P1', 'Mine', 'A', 'k1', 'a/mine.mp3'),
    ('$T2', '$P2', 'Theirs', 'B', 'k2', 'b/theirs.mp3');
INSERT INTO playlists (id, user_id, name) VALUES ('$PL1', '$P1', 'Main');
INSERT INTO playlist_tracks VALUES ('$PL1', '$T1', 0);
INSERT INTO featured_artists (id, user_id, name, norm_name) VALUES ('$FA1', '$P1', 'F', 'f');
INSERT INTO track_featured_artists VALUES ('$T1', '$FA1', 0);
INSERT INTO download_cooldowns VALUES ('$T1', 'retry', now());
INSERT INTO search_history (id, user_id, query, query_norm) VALUES
    (gen_random_uuid(), '$P1', 'q', 'q'), (gen_random_uuid(), '$P2', 'secret', 'secret');
INSERT INTO playback_queue_state (user_id, track_ids, current_idx, position_ms, shuffled, repeat_mode)
    VALUES ('$P1', ARRAY['$T1'], 0, 0, false, 'off');
INSERT INTO global_probe (id, value) VALUES ('1', 'mb-1');
INSERT INTO orphaned_audio (audio_ref, user_id, track_id) VALUES ('a/gone.mp3', '$P1', '$T1');
SQL
    sql staging <<SQL
INSERT INTO auth.users VALUES ('$S1', 'op@example.com'), ('$S2', 'smoke@example.com');
INSERT INTO tracks (id, user_id, title, artist, dedup_key) VALUES
    ('$T_STALE', '$S1', 'Stale', 'S', 'ks'),
    ('$T_SMOKE', '$S2', 'Smoke', 'S', 'km');
INSERT INTO global_probe (id, value) VALUES ('stale', 'mb-stale');
SQL
}

write_env() {
    local prod_db=${1:-prod} staging_db=${2:-staging}
    printf 'DATABASE_URL=postgresql://app:pw@127.0.0.1:5432/%s\nAUTH_URL=https://prod.auth.test\n' \
        "$prod_db" >"$WORK/api/.env.production"
    printf 'DATABASE_URL=postgresql://app:pw@127.0.0.1:5432/%s\nAUTH_URL=https://staging.auth.test\n' \
        "$staging_db" >"$WORK/api/.env.staging"
    printf 'MIGRATE_DATABASE_URL=postgresql://postgres:pw@127.0.0.1:5432/%s\n' \
        "$prod_db" >"$WORK/api/.env.migrate.production"
    printf 'MIGRATE_DATABASE_URL=postgresql://postgres:pw@127.0.0.1:5432/%s\n' \
        "$staging_db" >"$WORK/api/.env.migrate.staging"
    chmod 600 "$WORK/api/.env.migrate.production" "$WORK/api/.env.migrate.staging"
}

run_sync() {
    docker exec "$RUN_ID" bash /api/deploy/staging-sync.sh >"$WORK/out" 2>&1
}

sync_refused() {
    if run_sync; then echo 0; else echo 1; fi
}

manifest_tables() {
    awk '$1 != "" && $1 !~ /^#/ { print $1 }' "$MANIFEST_BASE"
}

prod_fingerprint() {
    local table out=""
    for table in $(manifest_tables); do
        out="$out $table=$(sql prod -c "SELECT md5(coalesce(string_agg(t::text, '' ORDER BY t::text), '')) FROM $table t")"
    done
    printf '%s' "$out"
}

check() {
    local name=$1 want=$2 got=$3
    if [ "$got" = "$want" ]; then
        printf 'ok   %s\n' "$name"
    else
        printf 'FAIL %s: want %q, got %q\n' "$name" "$want" "$got"
        FAILURES=$((FAILURES + 1))
    fi
}

staging_value() {
    sql staging -c "$1"
}

test_sync_copies_matched_account() {
    reset_databases
    write_env
    local before
    before=$(prod_fingerprint)
    run_sync
    check "sync exits 0" 0 "$?"
    check "matched track lands under the staging UUID" "$S1" "$(staging_value "SELECT user_id FROM tracks WHERE id = '$T1'")"
    check "unmatched prod account's track never crosses" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T2'")"
    check "no prod UUID left anywhere in staging" 0 "$(staging_value "SELECT count(*) FROM (SELECT user_id FROM tracks UNION ALL SELECT user_id FROM playlists UNION ALL SELECT user_id FROM search_history UNION ALL SELECT user_id FROM playback_queue_state UNION ALL SELECT user_id FROM featured_artists) u WHERE user_id IN ('$P1', '$P2')")"
    check "unmatched account's search history never crosses" 0 "$(staging_value "SELECT count(*) FROM search_history WHERE query = 'secret'")"
    check "matched account's stale staging track is replaced" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "staging-only account keeps its track" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_SMOKE'")"
    check "staging-only account keeps its auth row" 1 "$(staging_value "SELECT count(*) FROM auth.users WHERE id = '$S2' AND email = 'smoke@example.com'")"
    check "playlist tracks come across" 1 "$(staging_value "SELECT count(*) FROM playlist_tracks WHERE playlist_id = '$PL1' AND track_id = '$T1'")"
    check "featured artists come across" 1 "$(staging_value "SELECT count(*) FROM track_featured_artists WHERE track_id = '$T1'")"
    check "acquisition cooldowns come across" 1 "$(staging_value "SELECT count(*) FROM download_cooldowns WHERE track_id = '$T1'")"
    check "playback queue lands under the staging UUID" 1 "$(staging_value "SELECT count(*) FROM playback_queue_state WHERE user_id = '$S1'")"
    check "a global table is replaced by prod's" "mb-1" "$(staging_value "SELECT string_agg(value, ',') FROM global_probe")"
    check "orphaned audio is never copied" 0 "$(staging_value "SELECT count(*) FROM orphaned_audio")"
    check "the import schema is dropped" 0 "$(staging_value "SELECT count(*) FROM pg_namespace WHERE nspname = 'prod_import'")"
    check "prod is unchanged" "$before" "$(prod_fingerprint)"

    run_sync
    check "a second sync is idempotent" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE user_id = '$S1'")"
}

test_failed_swap_rolls_back() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE tracks ADD COLUMN required_later text"
    sql staging -c "ALTER TABLE tracks ADD COLUMN required_later text NOT NULL DEFAULT 'x'" \
        -c "ALTER TABLE tracks ALTER COLUMN required_later DROP DEFAULT"
    check "a failing swap exits non-zero" 1 "$(sync_refused)"
    check "the failure comes from the swap" 1 "$(grep -c 'null value in column "required_later"' "$WORK/out")"
    check "a failing swap keeps the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "a failing swap drops the import schema" 0 "$(staging_value "SELECT count(*) FROM pg_namespace WHERE nspname = 'prod_import'")"
}

test_env_gates() {
    reset_databases
    write_env prod prod
    check "staging pointing at prod is refused" 1 "$(sync_refused)"
    check "the refusal names the problem" 1 "$(grep -c 'points at the prod database' "$WORK/out")"

    write_env
    rm "$WORK/api/.env.staging"
    check "a missing staging env file is refused" 1 "$(sync_refused)"
    check "a refused run leaves staging untouched" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"

    write_env
    rm "$WORK/api/.env.migrate.staging"
    check "a missing staging migrator file is refused" 1 "$(sync_refused)"
    check "the refusal names the migrator file" 1 "$(grep -c 'env.migrate.staging not found' "$WORK/out")"

    write_env
    sql staging -c "DELETE FROM auth.users WHERE id = '$S1'"
    check "no matched account is refused" 1 "$(sync_refused)"
}

test_table_without_a_rule_aborts_sync() {
    reset_databases
    write_env
    sql prod -c "CREATE TABLE foo (id int)"
    check "a prod table with no rule aborts the sync" 1 "$(sync_refused)"
    check "the abort names the table" 1 "$(grep -c 'FAILED: public.foo has no rule in staging-sync.tables' "$WORK/out")"
    check "an unruled table leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "an unruled table leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

restore_manifest() {
    cp "$MANIFEST_BASE" "$WORK/api/deploy/staging-sync.tables"
}

test_staging_only_table_without_a_rule_aborts_sync() {
    reset_databases
    write_env
    sql staging -c "CREATE TABLE bar (id int)"
    check "a staging-only table with no rule aborts the sync" 1 "$(sync_refused)"
    check "the abort names the staging-only table" 1 "$(grep -c 'FAILED: public.bar has no rule in staging-sync.tables' "$WORK/out")"
    check "a staging-only unruled table leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "a staging-only unruled table leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

test_manifest_line_for_a_table_on_neither_tier_aborts_sync() {
    reset_databases
    write_env
    printf 'ghost_table global\n' >>"$WORK/api/deploy/staging-sync.tables"
    check "a manifest line naming no table aborts the sync" 1 "$(sync_refused)"
    check "the abort names the stale line's table" 1 "$(grep -c 'ghost_table' "$WORK/out")"
    check "a stale manifest line leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "a stale manifest line leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    restore_manifest
}

test_commented_out_line_is_not_a_rule() {
    reset_databases
    write_env
    printf '# foo user\n#foo global\n' >>"$WORK/api/deploy/staging-sync.tables"
    sql prod -c "CREATE TABLE foo (id int)"
    check "a table named only in a comment aborts the sync" 1 "$(sync_refused)"
    check "the abort names the commented-out table" 1 "$(grep -c 'FAILED: public.foo has no rule in staging-sync.tables' "$WORK/out")"
    check "a commented-out rule leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    restore_manifest
}

test_manifest_with_comments_blank_lines_and_tabs_syncs() {
    reset_databases
    write_env
    {
        printf '# staging sync rules\n\n'
        sed 's/ /\t/' "$MANIFEST_BASE" | sed 's/^\(tracks\)\t/\1   /'
        printf '\n   \n# trailing comment\n'
    } >"$WORK/api/deploy/staging-sync.tables"
    run_sync
    check "a manifest with comments, blank lines and tabs syncs" 0 "$?"
    check "a reformatted manifest still re-keys the matched track" "$S1" "$(staging_value "SELECT user_id FROM tracks WHERE id = '$T1'")"
    check "a reformatted manifest still copies playlist tracks" 1 "$(staging_value "SELECT count(*) FROM playlist_tracks WHERE playlist_id = '$PL1' AND track_id = '$T1'")"
    restore_manifest
}

test_skip_tables_are_never_touched() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO download_outcomes (track_id, outcome, reason, elapsed_ms) VALUES ('$T1', 'succeeded', 'from-prod', 1)"
    sql staging -c "INSERT INTO download_outcomes (track_id, outcome, reason, elapsed_ms) VALUES ('$T_STALE', 'failed', 'from-staging', 2)"
    run_sync
    check "a sync with skip tables exits 0" 0 "$?"
    check "skipped outcomes keep only staging's rows" "from-staging" "$(staging_value "SELECT string_agg(reason, ',') FROM download_outcomes")"
}

test_a_skipped_outcome_linked_to_a_track_goes_only_with_that_track() {
    reset_databases
    write_env
    sql staging -c "INSERT INTO download_outcomes (track_id, track_uuid, outcome, reason, elapsed_ms) VALUES ('$T_STALE', '$T_STALE', 'failed', 'matched-account', 1), ('$T_SMOKE', '$T_SMOKE', 'failed', 'staging-only-account', 1)"
    run_sync
    check "a sync with linked outcomes exits 0" 0 "$?"
    check "only the outcome of a replaced track is gone" "staging-only-account" "$(staging_value "SELECT string_agg(reason, ',') FROM download_outcomes")"
}

test_copied_events_are_flagged_and_staging_own_events_are_not() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO client_events (user_id, event_type, occurred_at) VALUES ('$P1', 'from_prod', now())" \
        -c "INSERT INTO search_events (user_id, event_type, occurred_at) VALUES ('$P1', 'from_prod', now())"
    sql staging -c "INSERT INTO client_events (user_id, event_type, occurred_at) VALUES ('$S2', 'staging_own', now())" \
        -c "INSERT INTO search_events (user_id, event_type, occurred_at) VALUES ('$S2', 'staging_own', now())"
    run_sync
    check "a sync with event tables exits 0" 0 "$?"
    check "client events copied from prod are flagged" "t" "$(staging_value "SELECT synced_from_prod FROM client_events WHERE event_type = 'from_prod'")"
    check "search events copied from prod are flagged" "t" "$(staging_value "SELECT synced_from_prod FROM search_events WHERE event_type = 'from_prod'")"
    check "a client event staging received itself stays unflagged" "f" "$(staging_value "SELECT synced_from_prod FROM client_events WHERE event_type = 'staging_own'")"
    check "a search event staging received itself stays unflagged" "f" "$(staging_value "SELECT synced_from_prod FROM search_events WHERE event_type = 'staging_own'")"
    check "prod's own rows are never flagged" "0" "$(sql prod -c "SELECT count(*) FROM client_events WHERE synced_from_prod")"
    check "prod's own search rows are never flagged" "0" "$(sql prod -c "SELECT count(*) FROM search_events WHERE synced_from_prod")"
}

test_a_matched_account_keeps_its_own_events_across_syncs() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO client_events (user_id, event_type, occurred_at) VALUES ('$P1', 'from_prod', now())" \
        -c "INSERT INTO search_events (user_id, event_type, occurred_at) VALUES ('$P1', 'from_prod', now())"
    sql staging -c "INSERT INTO client_events (user_id, event_type, occurred_at) VALUES ('$S1', 'staging_own', now())" \
        -c "INSERT INTO search_events (user_id, event_type, occurred_at) VALUES ('$S1', 'staging_own', now())"
    run_sync
    check "a first sync exits 0" 0 "$?"
    run_sync
    check "a second sync exits 0" 0 "$?"
    check "a matched account keeps its own client event" "1" "$(staging_value "SELECT count(*) FROM client_events WHERE event_type = 'staging_own' AND NOT synced_from_prod")"
    check "a matched account keeps its own search event" "1" "$(staging_value "SELECT count(*) FROM search_events WHERE event_type = 'staging_own' AND NOT synced_from_prod")"
    check "the prod client event is copied exactly once" "1" "$(staging_value "SELECT count(*) FROM client_events WHERE event_type = 'from_prod' AND synced_from_prod")"
    check "the prod search event is copied exactly once" "1" "$(staging_value "SELECT count(*) FROM search_events WHERE event_type = 'from_prod' AND synced_from_prod")"
}

test_a_copy_made_before_the_flag_existed_is_replaced_not_duplicated() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO client_events (id, user_id, event_id, event_type, occurred_at) VALUES ('91000000-0000-4000-8000-000000000001', '$P1', '90000000-0000-4000-8000-000000000001', 'from_prod', now())" \
        -c "INSERT INTO search_events (id, user_id, event_id, event_type, occurred_at) VALUES ('91000000-0000-4000-8000-000000000002', '$P1', '90000000-0000-4000-8000-000000000002', 'from_prod', now())"
    sql staging -c "INSERT INTO client_events (id, user_id, event_id, event_type, occurred_at) VALUES ('91000000-0000-4000-8000-000000000001', '$S1', '90000000-0000-4000-8000-000000000001', 'from_prod', now())" \
        -c "INSERT INTO search_events (id, user_id, event_id, event_type, occurred_at) VALUES ('91000000-0000-4000-8000-000000000002', '$S1', '90000000-0000-4000-8000-000000000002', 'from_prod', now())"
    run_sync
    check "a sync over pre-flag copies exits 0" 0 "$?"
    check "a pre-flag client event copy ends up once and flagged" "1 true" "$(staging_value "SELECT count(*) || ' ' || bool_and(synced_from_prod) FROM client_events WHERE event_type = 'from_prod'")"
    check "a pre-flag search event copy ends up once and flagged" "1 true" "$(staging_value "SELECT count(*) || ' ' || bool_and(synced_from_prod) FROM search_events WHERE event_type = 'from_prod'")"
}

test_sync_copies_rejections_of_synced_tracks() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES ('$T1', 'prod-src', 'from-prod'), ('$T2', 'unmatched-src', 'unmatched')"
    sql staging -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES ('$T_STALE', 'stale-src', 'from-staging'), ('$T_SMOKE', 'smoke-src', 'smoke')"
    run_sync
    check "a sync with rejections exits 0" 0 "$?"
    check "prod's rejections for the synced track come across" "prod-src" "$(staging_value "SELECT string_agg(source_key, ',') FROM download_rejections WHERE track_id = '$T1'")"
    check "staging's stale rejections for synced users are cleared" 0 "$(staging_value "SELECT count(*) FROM download_rejections WHERE track_id = '$T_STALE'")"
    check "an unmatched account's rejections never cross" 0 "$(staging_value "SELECT count(*) FROM download_rejections WHERE track_id = '$T2'")"
    check "a staging-only account keeps its rejections" 1 "$(staging_value "SELECT count(*) FROM download_rejections WHERE track_id = '$T_SMOKE'")"

    sql prod -c "UPDATE download_rejections SET source_key = 'prod-src-2' WHERE track_id = '$T1'"
    run_sync
    check "a second sync exits 0" 0 "$?"
    check "a second sync replaces the rows instead of colliding" "prod-src-2" "$(staging_value "SELECT string_agg(source_key, ',') FROM download_rejections WHERE track_id = '$T1'")"
}

test_reset_clears_only_matched_users_orphaned_audio() {
    reset_databases
    write_env
    sql staging -c "INSERT INTO orphaned_audio (audio_ref, user_id, track_id) VALUES ('s/matched.mp3', '$S1', '$T_STALE'), ('s/smoke.mp3', '$S2', '$T_SMOKE')"
    run_sync
    check "a sync with staging orphaned audio exits 0" 0 "$?"
    check "reset keeps only the unmatched account's orphaned audio" "s/smoke.mp3" "$(staging_value "SELECT string_agg(audio_ref, ',') FROM orphaned_audio")"
}

test_manifest_rule_for_a_table_on_one_tier_only_syncs() {
    reset_databases
    write_env
    sql staging -c "CREATE TABLE staging_scratch (id int)" -c "INSERT INTO staging_scratch VALUES (7)"
    printf 'staging_scratch skip staging-only scratch table\n' >>"$WORK/api/deploy/staging-sync.tables"
    run_sync
    check "a ruled table present on one tier only does not abort the sync" 0 "$?"
    check "a ruled one-tier table still lets the matched track cross" "$S1" "$(staging_value "SELECT user_id FROM tracks WHERE id = '$T1'")"
    check "a skipped one-tier table keeps its rows" 7 "$(staging_value "SELECT string_agg(id::text, ',') FROM staging_scratch")"
    restore_manifest
}

test_missing_manifest_aborts_sync() {
    reset_databases
    write_env
    rm "$WORK/api/deploy/staging-sync.tables"
    check "a missing manifest aborts the sync" 1 "$(sync_refused)"
    check "a missing manifest leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "a missing manifest leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    restore_manifest
}

test_table_with_two_rules_aborts_sync() {
    reset_databases
    write_env
    printf 'tracks global\n' >>"$WORK/api/deploy/staging-sync.tables"
    check "a table with two rules aborts the sync" 1 "$(sync_refused)"
    check "a doubly-ruled table leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "a doubly-ruled table never copies the unmatched account's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T2'")"
    restore_manifest
}

test_unknown_rule_aborts_sync() {
    reset_databases
    write_env
    sed 's/^global_probe global$/global_probe mirror/' "$MANIFEST_BASE" >"$WORK/api/deploy/staging-sync.tables"
    check "an unknown rule aborts the sync" 1 "$(sync_refused)"
    check "an unknown rule leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "an unknown rule leaves the stale global row" "mb-stale" "$(staging_value "SELECT string_agg(value, ',') FROM global_probe")"
    restore_manifest
}

test_prod_only_column_aborts_sync() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE tracks ADD COLUMN bar text"
    check "a prod-only column aborts the sync" 1 "$(sync_refused)"
    check "the abort names the drifted column" 1 "$(grep -c 'FAILED: tracks.bar differs: prod text, staging missing' "$WORK/out")"
    check "a prod-only column leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "a prod-only column leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

test_staging_only_column_aborts_sync() {
    reset_databases
    write_env
    sql staging -c "ALTER TABLE tracks ADD COLUMN staging_only text"
    check "a staging-only column aborts the sync" 1 "$(sync_refused)"
    check "the abort names the staging-only column" 1 "$(grep -c 'FAILED: tracks.staging_only differs: prod missing, staging text' "$WORK/out")"
    check "a staging-only column leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

test_array_element_type_drift_aborts_sync() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE tracks ADD COLUMN tags text[]"
    sql staging -c "ALTER TABLE tracks ADD COLUMN tags integer[]"
    check "an array element type drift aborts the sync" 1 "$(sync_refused)"
    check "the abort names both array types" 1 "$(grep -c 'FAILED: tracks.tags differs: prod text\[\], staging integer\[\]' "$WORK/out")"
    check "an array type drift leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

test_generated_column_drift_aborts_sync() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE tracks ADD COLUMN title_upper text GENERATED ALWAYS AS (upper(title)) STORED"
    sql staging -c "ALTER TABLE tracks ADD COLUMN title_upper text"
    check "a column generated on one tier only aborts the sync" 1 "$(sync_refused)"
    check "the abort names the generated column" 1 "$(grep -c 'FAILED: tracks.title_upper differs: prod text generated, staging text' "$WORK/out")"
}

test_generated_column_on_both_tiers_syncs() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE tracks ADD COLUMN title_upper text GENERATED ALWAYS AS (upper(title)) STORED"
    sql staging -c "ALTER TABLE tracks ADD COLUMN title_upper text GENERATED ALWAYS AS (upper(title)) STORED"
    run_sync
    check "a column generated on both tiers syncs" 0 "$?"
    check "a generated column is recomputed on staging" "MINE" "$(staging_value "SELECT title_upper FROM tracks WHERE id = '$T1'")"
}

test_staging_ahead_with_a_migration_file_skips_sync() {
    reset_databases
    write_env
    touch "$WORK/api/migrations/033_x.sql"
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('033_x')"
    run_sync
    check "staging ahead of prod skips the sync with exit 0" 0 "$?"
    check "the skip names the pending version" 1 "$(grep -c 'SKIPPED: staging is ahead by 033_x$' "$WORK/out")"
    check "a skipped sync leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    check "a skipped sync leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    check "a skipped sync never creates the import schema" 0 "$(staging_value "SELECT count(*) FROM pg_namespace WHERE nspname = 'prod_import'")"
    rm "$WORK/api/migrations/033_x.sql"
}

test_staging_ahead_skips_even_when_prod_still_has_a_table_the_manifest_dropped() {
    reset_databases
    write_env
    touch "$WORK/api/migrations/033_x.sql"
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('033_x')"
    sql prod -c "CREATE TABLE retired (id int)"
    run_sync
    check "a split release with a table prod has not dropped yet skips with exit 0" 0 "$?"
    check "the split release is reported as a skip" 1 "$(grep -c 'SKIPPED: staging is ahead by 033_x$' "$WORK/out")"
    check "the split release is not reported as a missing rule" 0 "$(grep -c 'has no rule' "$WORK/out")"
    check "a split release leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    rm "$WORK/api/migrations/033_x.sql"
}

test_staging_ahead_without_a_migration_file_aborts_sync() {
    reset_databases
    write_env
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('033_gone')"
    check "a staging version with no file aborts the sync" 1 "$(sync_refused)"
    check "the abort names the fileless version" 1 "$(grep -c 'FAILED: staging has migration 033_gone with no file' "$WORK/out")"
    check "a fileless staging version leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

test_staging_version_shaped_like_a_path_aborts_sync() {
    reset_databases
    write_env
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('../migrations/001_baseline')"
    check "a staging version shaped like a path aborts the sync" 1 "$(sync_refused)"
    check "the abort names the path-shaped version" 1 "$(grep -c 'FAILED: staging has migration ../migrations/001_baseline with no file' "$WORK/out")"
}

test_prod_ahead_of_staging_aborts_sync() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO schema_migrations (version) VALUES ('033_prod_first')"
    check "a prod version staging lacks aborts the sync" 1 "$(sync_refused)"
    check "the abort names the version staging lacks" 1 "$(grep -c 'FAILED: prod has migration 033_prod_first that staging lacks' "$WORK/out")"
    check "prod ahead leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

test_prod_fingerprint_covers_every_manifest_table() {
    local before
    reset_databases
    before=$(prod_fingerprint)
    check "prod fingerprint names every manifest table" "$(manifest_tables | paste -sd' ')" \
        "$(printf '%s' "$before" | tr ' ' '\n' | sed -n 's/=.*//p' | paste -sd' ')"
}

test_staging_ahead_by_a_fileless_and_a_filed_version_aborts_sync() {
    reset_databases
    write_env
    touch "$WORK/api/migrations/033_x.sql"
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('033_x'), ('034_gone')"
    check "a fileless version among filed extras aborts the sync" 1 "$(sync_refused)"
    check "the abort names the fileless version among filed extras" 1 "$(grep -c 'FAILED: staging has migration 034_gone with no file' "$WORK/out")"
    check "a fileless version among filed extras is not reported as a skip" 0 "$(grep -c 'SKIPPED:' "$WORK/out")"
    check "a fileless version among filed extras leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    rm "$WORK/api/migrations/033_x.sql"
}

test_staging_ahead_by_two_filed_versions_skips_naming_both() {
    reset_databases
    write_env
    touch "$WORK/api/migrations/033_x.sql" "$WORK/api/migrations/034_y.sql"
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('033_x'), ('034_y')"
    run_sync
    check "staging ahead by two filed versions exits 0" 0 "$?"
    check "the skip names both pending versions" 1 "$(grep -c 'SKIPPED: staging is ahead by 033_x 034_y$' "$WORK/out")"
    check "staging ahead by two versions leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    rm "$WORK/api/migrations/033_x.sql" "$WORK/api/migrations/034_y.sql"
}

test_staging_ahead_mid_contract_skips_despite_column_drift() {
    reset_databases
    write_env
    touch "$WORK/api/migrations/033_contract_x.sql"
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('033_contract_x')" \
        -c "ALTER TABLE tracks ADD COLUMN mid_deploy text"
    run_sync
    check "staging ahead with drifted columns skips with exit 0" 0 "$?"
    check "a mid-deploy column drift is reported as a skip" 1 "$(grep -c 'SKIPPED: staging is ahead by 033_contract_x$' "$WORK/out")"
    check "a mid-deploy column drift is not reported as a failure" 0 "$(grep -c 'FAILED:' "$WORK/out")"
    check "a mid-deploy skip leaves the old staging rows" 1 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T_STALE'")"
    rm "$WORK/api/migrations/033_contract_x.sql"
}

test_prod_ahead_while_staging_ahead_aborts_sync() {
    reset_databases
    write_env
    touch "$WORK/api/migrations/033_x.sql"
    sql staging -c "INSERT INTO schema_migrations (version) VALUES ('033_x')"
    sql prod -c "INSERT INTO schema_migrations (version) VALUES ('033_prod_first')"
    check "prod ahead while staging is also ahead aborts the sync" 1 "$(sync_refused)"
    check "the abort names the prod version staging lacks, not a skip" 1 "$(grep -c 'FAILED: prod has migration 033_prod_first that staging lacks' "$WORK/out")"
    check "diverged tiers leave staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    rm "$WORK/api/migrations/033_x.sql"
}

test_column_drift_on_a_child_table_aborts_sync() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE playlist_tracks ADD COLUMN note text"
    check "a prod-only column on a child table aborts the sync" 1 "$(sync_refused)"
    check "the abort names the child table's column" 1 "$(grep -c 'FAILED: playlist_tracks.note differs: prod text, staging missing' "$WORK/out")"
    check "a child-table drift leaves staging without prod's track" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
}

test_type_modifier_drift_on_a_global_table_aborts_sync() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE global_probe ADD COLUMN label varchar(10)"
    sql staging -c "ALTER TABLE global_probe ADD COLUMN label varchar(20)"
    check "a varchar length drift aborts the sync" 1 "$(sync_refused)"
    check "the abort names both varchar lengths" 1 "$(grep -c 'FAILED: global_probe.label differs: prod character varying(10), staging character varying(20)' "$WORK/out")"
    check "a varchar length drift leaves the stale global row" "mb-stale" "$(staging_value "SELECT string_agg(value, ',') FROM global_probe")"
}

test_column_drift_on_a_skip_table_still_syncs() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE download_outcomes ADD COLUMN prod_extra text"
    run_sync
    check "column drift on a skip table does not abort the sync" 0 "$?"
    check "a skip-table drift still lets the matched track cross" "$S1" "$(staging_value "SELECT user_id FROM tracks WHERE id = '$T1'")"
}

test_a_dropped_column_on_one_tier_is_not_drift() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE tracks ADD COLUMN gone text" -c "ALTER TABLE tracks DROP COLUMN gone"
    run_sync
    check "a column dropped on prod and never on staging does not abort the sync" 0 "$?"
    check "a dropped-column tier still lets the matched track cross" "$S1" "$(staging_value "SELECT user_id FROM tracks WHERE id = '$T1'")"
}

test_same_columns_in_a_different_order_copy_by_name() {
    reset_databases
    write_env
    sql prod -c "ALTER TABLE tracks ADD COLUMN first_col text" -c "ALTER TABLE tracks ADD COLUMN second_col text" \
        -c "UPDATE tracks SET first_col = 'one', second_col = 'two' WHERE id = '$T1'"
    sql staging -c "ALTER TABLE tracks ADD COLUMN second_col text" -c "ALTER TABLE tracks ADD COLUMN first_col text"
    run_sync
    check "the same columns in a different order sync" 0 "$?"
    check "reordered columns land by name" "one,two" "$(staging_value "SELECT first_col || ',' || second_col FROM tracks WHERE id = '$T1'")"
}

test_a_long_table_list_does_not_abort_a_ruled_table() {
    reset_databases
    write_env
    sql prod -c "DO \$\$ BEGIN FOR i IN 1..1200 LOOP EXECUTE format('CREATE TABLE %I (id int)', 'pad_' || lpad(i::text, 59, '0')); END LOOP; END \$\$"
    awk 'BEGIN { for (i = 1; i <= 1200; i++) printf "pad_%059d skip bulk padding table\n", i }' >>"$WORK/api/deploy/staging-sync.tables"
    run_sync
    check "a long live table list does not abort the sync" 0 "$?"
    check "a long live table list still lets the matched track cross" "$S1" "$(staging_value "SELECT user_id FROM tracks WHERE id = '$T1'")"
    restore_manifest
}

test_sync_keeps_rejection_timestamps_and_detail_from_prod() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO download_rejections (track_id, source_key, reason, detail, rejected_at, expected_seconds, reference_mbid) VALUES ('$T1', 'old-src', 'duration', 'too long', '2026-09-20 12:00:00+00', 201.5, 'mb-ref')"
    run_sync
    check "a sync with a dated rejection exits 0" 0 "$?"
    check "a copied rejection keeps prod's rejected_at so the 30-day window matches" "2026-09-20 12:00:00" "$(staging_value "SELECT to_char(rejected_at AT TIME ZONE 'UTC', 'YYYY-MM-DD HH24:MI:SS') FROM download_rejections WHERE track_id = '$T1'")"
    check "a copied rejection keeps reason, detail and basis" "duration|too long|201.5|mb-ref" "$(staging_value "SELECT reason || '|' || detail || '|' || expected_seconds || '|' || reference_mbid FROM download_rejections WHERE track_id = '$T1'")"
}

test_rejections_with_non_uuid_track_ids_do_not_abort_sync() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES ('not-a-uuid', 'junk-src', 'junk'), ('$T1', 'prod-src', 'from-prod')"
    sql staging -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES ('also-not-a-uuid', 'junk-src', 'staging-junk')"
    run_sync
    check "a non-uuid rejection track_id does not abort the sync" 0 "$?"
    check "a non-uuid prod rejection never crosses" 0 "$(staging_value "SELECT count(*) FROM download_rejections WHERE track_id = 'not-a-uuid'")"
    check "a non-uuid staging rejection is left alone" "staging-junk" "$(staging_value "SELECT string_agg(reason, ',') FROM download_rejections WHERE track_id = 'also-not-a-uuid'")"
    check "a synced track's rejection still crosses beside non-uuid rows" "prod-src" "$(staging_value "SELECT string_agg(source_key, ',') FROM download_rejections WHERE track_id = '$T1'")"
}

test_rejections_with_uppercase_track_ids_do_not_abort_sync() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES (upper('$T1'), 'upper-src', 'upper')"
    sql staging -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES (upper('$T_SMOKE'), 'upper-src', 'smoke-upper')"
    run_sync
    check "an uppercase rejection track_id does not abort the sync" 0 "$?"
    check "an uppercase rejection of a staging-only account's track is left alone" "smoke-upper" "$(staging_value "SELECT string_agg(reason, ',') FROM download_rejections WHERE track_id = upper('$T_SMOKE')")"
}

test_rejections_of_unsynced_tracks_stay_on_staging() {
    reset_databases
    write_env
    local orphan=70000000-0000-0000-0000-000000000007
    sql staging -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES ('$orphan', 'orphan-src', 'orphan'), ('$T_SMOKE', 'smoke-src', 'smoke')"
    run_sync
    check "a sync with unsynced rejections exits 0" 0 "$?"
    check "a rejection for a track on no tier stays on staging" "orphan" "$(staging_value "SELECT string_agg(reason, ',') FROM download_rejections WHERE track_id = '$orphan'")"
    run_sync
    check "a staging-only account's rejection survives two syncs" "smoke" "$(staging_value "SELECT string_agg(reason, ',') FROM download_rejections WHERE track_id = '$T_SMOKE'")"
}

test_track_deleted_on_prod_drops_its_rejections_from_staging() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES ('$T1', 'prod-src', 'from-prod')"
    run_sync
    check "the first sync before a prod delete exits 0" 0 "$?"
    check "the rejection crosses before the prod delete" 1 "$(staging_value "SELECT count(*) FROM download_rejections WHERE track_id = '$T1'")"
    sql prod -c "DELETE FROM tracks WHERE id = '$T1'"
    run_sync
    check "a sync after a prod track delete exits 0" 0 "$?"
    check "a track deleted on prod leaves staging" 0 "$(staging_value "SELECT count(*) FROM tracks WHERE id = '$T1'")"
    check "a track deleted on prod takes its staging rejections with it" 0 "$(staging_value "SELECT count(*) FROM download_rejections WHERE track_id = '$T1'")"
    check "a track deleted on prod takes its staging cooldowns with it" 0 "$(staging_value "SELECT count(*) FROM download_cooldowns WHERE track_id = '$T1'")"
}

test_cooldowns_are_replaced_on_resync_and_kept_for_unsynced_accounts() {
    reset_databases
    write_env
    sql staging -c "INSERT INTO download_cooldowns VALUES ('$T_STALE', 'retry', now()), ('$T_SMOKE', 'reacquire', now())"
    run_sync
    check "a sync with staging cooldowns exits 0" 0 "$?"
    check "a stale staging track's cooldown goes with it" 0 "$(staging_value "SELECT count(*) FROM download_cooldowns WHERE track_id = '$T_STALE'")"
    check "a staging-only account keeps its cooldown" "reacquire" "$(staging_value "SELECT string_agg(kind, ',') FROM download_cooldowns WHERE track_id = '$T_SMOKE'")"
    sql prod -c "UPDATE download_cooldowns SET kind = 'reacquire' WHERE track_id = '$T1'"
    run_sync
    check "a second sync with cooldowns exits 0" 0 "$?"
    check "a second sync replaces the synced track's cooldown" "reacquire" "$(staging_value "SELECT string_agg(kind, ',') FROM download_cooldowns WHERE track_id = '$T1'")"
}

test_foreign_keyed_children_of_replaced_parents_are_cleared() {
    reset_databases
    write_env
    local stale_pl=80000000-0000-0000-0000-000000000008 smoke_pl=90000000-0000-0000-0000-000000000009
    local stale_fa=a0000000-0000-0000-0000-00000000000a
    sql staging -c "INSERT INTO playlists (id, user_id, name) VALUES ('$stale_pl', '$S1', 'Stale'), ('$smoke_pl', '$S2', 'Smoke')" \
        -c "INSERT INTO playlist_tracks VALUES ('$stale_pl', '$T_STALE', 0), ('$smoke_pl', '$T_SMOKE', 0)" \
        -c "INSERT INTO featured_artists (id, user_id, name, norm_name) VALUES ('$stale_fa', '$S1', 'G', 'g')" \
        -c "INSERT INTO track_featured_artists VALUES ('$T_STALE', '$stale_fa', 0)"
    run_sync
    check "a sync with foreign-keyed staging children exits 0" 0 "$?"
    check "a replaced playlist's tracks are cleared" 0 "$(staging_value "SELECT count(*) FROM playlist_tracks WHERE playlist_id = '$stale_pl'")"
    check "a staging-only account's playlist tracks stay" 1 "$(staging_value "SELECT count(*) FROM playlist_tracks WHERE playlist_id = '$smoke_pl'")"
    check "a replaced track's featured artists are cleared" 0 "$(staging_value "SELECT count(*) FROM track_featured_artists WHERE track_id = '$T_STALE'")"
    check "prod's playlist tracks land" 1 "$(staging_value "SELECT count(*) FROM playlist_tracks WHERE playlist_id = '$PL1'")"
}

test_track_deleted_on_staging_between_syncs_resyncs_its_rejections() {
    reset_databases
    write_env
    sql prod -c "INSERT INTO download_rejections (track_id, source_key, reason) VALUES ('$T1', 'prod-src', 'from-prod')"
    run_sync
    check "the first sync before a staging delete exits 0" 0 "$?"
    sql staging -c "DELETE FROM tracks WHERE id = '$T1'"
    run_sync
    check "a sync after a staging track delete exits 0" 0 "$?"
    check "a re-synced track carries prod's rejection exactly once" "prod-src" "$(staging_value "SELECT string_agg(source_key, ',') FROM download_rejections WHERE track_id = '$T1'")"
}

test_two_syncs_leave_identical_rejections() {
    reset_databases
    write_env
    local t3=b0000000-0000-0000-0000-00000000000b
    sql prod -c "INSERT INTO tracks (id, user_id, title, artist, dedup_key, audio_ref) VALUES ('$t3', '$P1', 'Second', 'A', 'k3', 'a/second.mp3')" \
        -c "INSERT INTO download_rejections (track_id, source_key, reason, rejected_at) VALUES ('$T1', 'src-a', 'r', '2026-10-01 00:00:00+00'), ('$T1', 'src-b', 'r', '2026-10-02 00:00:00+00'), ('$t3', 'src-a', 'r', '2026-10-03 00:00:00+00')"
    run_sync
    check "the first of two syncs exits 0" 0 "$?"
    check "every rejection of every synced track crosses" "$T1/src-a,$T1/src-b,$t3/src-a" "$(staging_value "SELECT string_agg(track_id || '/' || source_key, ',' ORDER BY track_id, source_key) FROM download_rejections")"
    local first
    first=$(staging_value "SELECT string_agg(track_id || '/' || source_key || '/' || rejected_at, ',' ORDER BY track_id, source_key) FROM download_rejections")
    run_sync
    check "the second of two syncs exits 0" 0 "$?"
    check "a second unchanged sync leaves the same rejections" "$first" "$(staging_value "SELECT string_agg(track_id || '/' || source_key || '/' || rejected_at, ',' ORDER BY track_id, source_key) FROM download_rejections")"
}

start_postgres
install_docker_stub
build_schema_template
test_sync_copies_matched_account
test_failed_swap_rolls_back
test_env_gates
test_table_without_a_rule_aborts_sync
test_staging_only_table_without_a_rule_aborts_sync
test_manifest_line_for_a_table_on_neither_tier_aborts_sync
test_commented_out_line_is_not_a_rule
test_manifest_with_comments_blank_lines_and_tabs_syncs
test_skip_tables_are_never_touched
test_a_skipped_outcome_linked_to_a_track_goes_only_with_that_track
test_copied_events_are_flagged_and_staging_own_events_are_not
test_a_matched_account_keeps_its_own_events_across_syncs
test_a_copy_made_before_the_flag_existed_is_replaced_not_duplicated
test_sync_copies_rejections_of_synced_tracks
test_reset_clears_only_matched_users_orphaned_audio
test_manifest_rule_for_a_table_on_one_tier_only_syncs
test_missing_manifest_aborts_sync
test_table_with_two_rules_aborts_sync
test_unknown_rule_aborts_sync
test_prod_only_column_aborts_sync
test_staging_only_column_aborts_sync
test_array_element_type_drift_aborts_sync
test_generated_column_drift_aborts_sync
test_generated_column_on_both_tiers_syncs
test_staging_ahead_with_a_migration_file_skips_sync
test_staging_ahead_skips_even_when_prod_still_has_a_table_the_manifest_dropped
test_staging_ahead_without_a_migration_file_aborts_sync
test_staging_version_shaped_like_a_path_aborts_sync
test_prod_ahead_of_staging_aborts_sync
test_prod_fingerprint_covers_every_manifest_table
test_staging_ahead_by_a_fileless_and_a_filed_version_aborts_sync
test_staging_ahead_by_two_filed_versions_skips_naming_both
test_staging_ahead_mid_contract_skips_despite_column_drift
test_prod_ahead_while_staging_ahead_aborts_sync
test_column_drift_on_a_child_table_aborts_sync
test_type_modifier_drift_on_a_global_table_aborts_sync
test_column_drift_on_a_skip_table_still_syncs
test_a_dropped_column_on_one_tier_is_not_drift
test_same_columns_in_a_different_order_copy_by_name
test_a_long_table_list_does_not_abort_a_ruled_table
test_sync_keeps_rejection_timestamps_and_detail_from_prod
test_rejections_with_non_uuid_track_ids_do_not_abort_sync
test_rejections_with_uppercase_track_ids_do_not_abort_sync
test_rejections_of_unsynced_tracks_stay_on_staging
test_track_deleted_on_prod_drops_its_rejections_from_staging
test_cooldowns_are_replaced_on_resync_and_kept_for_unsynced_accounts
test_foreign_keyed_children_of_replaced_parents_are_cleared
test_two_syncs_leave_identical_rejections
test_track_deleted_on_staging_between_syncs_resyncs_its_rejections

if [ "$FAILURES" -gt 0 ]; then
    printf '\n%s check(s) failed; last script output:\n' "$FAILURES"
    cat "$WORK/out"
    exit 1
fi
printf '\nall staging-sync checks passed\n'
