#!/usr/bin/env bash
usage() {
  cat <<'USAGE'
Debug audio acquisition against the live backend from a terminal, without the
app. Everything runs on the OCI VM over SSH and is read-only: every database
query runs in a read-only transaction, yt-dlp runs with --simulate against a throwaway
copy of the cookie file, and no secret is ever printed.

Usage: bash scripts/ops/acq-debug.sh [--staging] <command> [args]
  summary [days]        status mix, failure codes, which sources delivered, stuck pending (default 14 days)
  track <text|uuid>     a track's acquisition row(s), then its log lines from the running go-api
  capture <title|uuid>  replay a track's rejection log through cmd/acquisitioneval's evaluator
  audit-qualifiers [limit]  ready tracks whose stored source title carries a veto qualifier (Instrumental,
                        reaction...) the track did not ask for; fetches titles via oEmbed, default limit 500
  export-tracks [days]  ready tracks added in the window as JSONL (id, title, artist, album, duration_seconds,
                        audio_source_url, acquisition_provenance, acquisition_evidence), input for
                        cmd/acquisitioneval live; default 14 days
  client [since] [track]  acquisition_ui/client_error events from client_events and the older search_events (default
                        since 24 hours ago; track filters on the event's track_id)
  probe <query>         run the app's own yt-dlp search for <query>, then try extracting each
                        candidate the way the download step would — shows bot-checks, previews, dead ids
  tools                 binary versions and a live canary per source (is YouTube / SoundCloud reachable?)
  logs [since] [regex] [width]  acquisition log lines from the running go-api (default since 1h;
                        width cuts each line, default 400; 'full' keeps whole lines and the last 2000)
  sql <select>          an ad-hoc read-only query against the tier's database

Env: ALTUNE_HOST (required: user@host or an ~/.ssh/config alias for the VM),
     ALTUNE_SSH_KEY (optional identity file; else ssh's config and agent decide),
     ALTUNE_REMOTE_DIR (checkout on the VM, relative to the remote home; default altune).
Exit: 0 ok, 1 a check failed, 3 could not run (no SSH, no container, bad usage).
USAGE
}
set -uo pipefail

tier=prod
if [ "${1:-}" = --staging ]; then tier=staging; shift; fi
if [ $# -eq 0 ] || [ "$1" = help ] || [ "$1" = -h ]; then
  usage
  exit 0
fi

host=${ALTUNE_HOST:-}
[ -n "$host" ] || { echo "acq-debug: set ALTUNE_HOST to the VM's ssh target (user@host or an ssh config alias)" >&2; exit 3; }
ssh_opts=(-o BatchMode=yes -o ConnectTimeout=10)
[ -n "${ALTUNE_SSH_KEY:-}" ] && ssh_opts=(-i "$ALTUNE_SSH_KEY" "${ssh_opts[@]}")
remote_dir=${ALTUNE_REMOTE_DIR:-altune}

run_remote() {
  {
    printf 'set -- %s\n' "$(printf '%q ' "$remote_dir" "$tier" "$@")"
    cat <<'REMOTE'
set -uo pipefail
dir=$1; tier=$2; cmd=$3; shift 3
cd "$dir/services/go-api" || { echo "acq-debug: no checkout at $dir on the VM" >&2; exit 3; }

case $tier in
  prod)    prefix=altune-go-api;         envfile=.env.production ;;
  staging) prefix=altune-staging-go-api; envfile=.env.staging ;;
esac
api=$(docker ps --filter "name=^${prefix}-" --format '{{.Names}}' | head -1)

need_api() { [ -n "$api" ] || { echo "acq-debug: no running ${prefix}-* container" >&2; exit 3; }; }

archive_cutoff() {
  local window=$1 spec
  case $window in
    '') return 0 ;;
    *[!0-9hms]*) date -u -d "$window" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null; return ;;
  esac
  [[ $window =~ ^([0-9]+[hms])+$ ]] || return 1
  spec=$(sed -E 's/([0-9]+)h/\1 hours /g; s/([0-9]+)m/\1 minutes /g; s/([0-9]+)s/\1 seconds /g' <<<"$window")
  date -u -d "$spec ago" +%Y-%m-%dT%H:%M:%SZ 2>/dev/null
}

archived_lines() {
  local window="" cutoff f
  [ "${1:-}" = --since ] && window=${2:-}
  cutoff=$(archive_cutoff "$window") || return 0
  [ -z "$window" ] || [ -n "$cutoff" ] || return 0
  for f in "$HOME"/altune-logs/go-api-*.log.gz; do
    [ -f "$f" ] || continue
    zcat "$f" 2>/dev/null | awk -v cutoff="$cutoff" '
      cutoff == "" { print; next }
      match($0, /^\{"time":"[^"]+"/) && substr($0, 10, RLENGTH - 10) >= cutoff { print }'
  done
}

api_logs() {
  {
    for c in $(docker ps -a --filter "name=^${prefix}-" --format '{{.Names}}'); do docker logs "$@" "$c" 2>&1; done
    archived_lines "$@"
  } | sort -u
}

db() {
  local url
  url=$(grep -E '^DATABASE_URL=' "$envfile" | head -1 | cut -d= -f2- | tr -d "\"'")
  [ -n "$url" ] || { echo "acq-debug: no DATABASE_URL in $envfile" >&2; exit 3; }
  { printf 'BEGIN READ ONLY;\nSET LOCAL statement_timeout = '"'30s'"';\n'; cat; printf 'COMMIT;\n'; } |
    psql "$url" -X -q -v ON_ERROR_STOP=1 "$@"
}

YTDLP_PRELUDE='ck=$(mktemp); trap "rm -f $ck" EXIT
[ -n "${YTDLP_COOKIE_FILE:-}" ] && [ -f "$YTDLP_COOKIE_FILE" ] && cp "$YTDLP_COOKIE_FILE" "$ck"
yt() { set -- --no-warnings "$@"
  [ -n "${YTDLP_JS_RUNTIME:-}" ] && set -- --js-runtimes "$YTDLP_JS_RUNTIME" --remote-components ejs:github "$@"
  [ -s "$ck" ] && set -- --cookies "$ck" "$@"
  timeout 60 yt-dlp "$@"; }'

in_api() { docker exec "$api" sh -c "$YTDLP_PRELUDE
$1" sh "${@:2}"; }

case $cmd in
summary)
  days=${1:-14}
  db -v days="$days" <<'SQL'
\echo '== status of tracks added in the window'
SELECT acquisition_status, count(*) FROM tracks
 WHERE added_at > now() - (:'days' || ' days')::interval GROUP BY 1 ORDER BY 2 DESC;
\echo '== failure codes'
SELECT split_part(failure_reason, ': ', 1) AS code, count(*) FROM tracks
 WHERE acquisition_status = 'failed' AND added_at > now() - (:'days' || ' days')::interval
 GROUP BY 1 ORDER BY 2 DESC;
\echo '== which source delivered the ready tracks, by day'
SELECT added_at::date AS day, substring(audio_source_url from '//([^/]+)/') AS source,
       acquisition_provenance AS provenance, count(*)
  FROM tracks WHERE acquisition_status = 'ready' AND added_at > now() - (:'days' || ' days')::interval
 GROUP BY 1, 2, 3 ORDER BY 1 DESC, 4 DESC;
\echo '== pending for over 30 minutes (the sweep fails these after 15m of in-flight time)'
SELECT id, left(title, 40) AS title, left(artist, 25) AS artist, added_at::timestamp(0),
       acquisition_started_at::timestamp(0) AS started_at
  FROM tracks WHERE acquisition_status = 'pending'
   AND coalesce(acquisition_started_at, added_at) < now() - interval '30 minutes'
   AND id::text NOT LIKE '11111111-1111-1111-1111-%'  -- the seed fixtures, never acquired
 ORDER BY added_at DESC LIMIT 20;
\echo '== latest failures'
SELECT left(title, 35) AS title, left(artist, 20) AS artist, added_at::timestamp(0),
       left(failure_reason, 150) AS reason
  FROM tracks WHERE acquisition_status = 'failed' ORDER BY added_at DESC LIMIT 15;
SQL
  ;;

track)
  [ $# -ge 1 ] || { echo "usage: track <text|uuid>" >&2; exit 3; }
  db_url=$(grep -E '^DATABASE_URL=' "$envfile" | head -1 | cut -d= -f2- | tr -d "\"'")
  [ -n "$db_url" ] || { echo "acq-debug: no DATABASE_URL in $envfile" >&2; exit 3; }
  ids=$(db -A -t -v q="$1" <<'SQL' | grep -E '^[0-9a-f-]{36}$'
SELECT id FROM tracks WHERE id::text = :'q' OR title ILIKE '%' || :'q' || '%' OR artist ILIKE '%' || :'q' || '%'
 ORDER BY added_at DESC LIMIT 5;
SQL
)
  [ -n "$ids" ] || { echo "no track matches '$1'" >&2; exit 1; }
  for id in $ids; do
    db -x -v id="$id" <<'SQL'
SELECT t.id, t.title, t.artist, t.album, t.duration_seconds, t.acquisition_status, t.failure_reason,
       t.acquisition_provenance, t.acquisition_confidence, t.acquisition_evidence, s.evidence AS upgrade_state,
       t.audio_source_url, COALESCE(cardinality(s.rejected_source_keys), 0) AS rejected_sources,
       j.job_kind, j.available_at, j.lease_until, j.attempts, j.run_attempts, j.needs_pending,
       t.added_at, t.acquisition_started_at, t.audio_ref IS NOT NULL AS has_audio
  FROM tracks t
  LEFT JOIN download_upgrade_state s ON s.track_id = t.id
  LEFT JOIN download_jobs j ON j.track_id = t.id
 WHERE t.id = :'id';
SQL
    if [ -n "$api" ]; then
      echo "-- log lines for $id in every ${prefix}-* colour"
      api_logs | grep -F "$id" | cut -c1-400 | tail -60
    fi
  done
  ;;

capture)
  need_api
  [ $# -ge 1 ] || { echo "usage: capture <title|uuid>" >&2; exit 3; }
  db_url=$(grep -E '^DATABASE_URL=' "$envfile" | head -1 | cut -d= -f2- | tr -d "\"'")
  [ -n "$db_url" ] || { echo "acq-debug: no DATABASE_URL in $envfile" >&2; exit 3; }
  id=$(db -A -t -v q="$1" <<'SQL' | grep -E '^[0-9a-f-]{36}$' | head -1
SELECT id FROM tracks WHERE id::text = :'q' OR title ILIKE '%' || :'q' || '%' OR artist ILIKE '%' || :'q' || '%'
 ORDER BY added_at DESC LIMIT 5;
SQL
)
  [ -n "$id" ] || { echo "no track matches '$1'" >&2; exit 1; }
  track_json=$(db -A -t -v id="$id" <<'SQL'
SELECT json_build_object(
         'id', id, 'title', title, 'artist', artist, 'album', album,
         'duration_seconds', duration_seconds, 'isrc', isrc,
         'catalog_duration_seconds', catalog_duration_seconds, 'catalog_mbid', catalog_mbid,
         'catalog_explicit', catalog_explicit, 'catalog_sources', catalog_sources,
         'acquisition_status', acquisition_status, 'failure_reason', failure_reason,
         'audio_source_url', audio_source_url)
  FROM tracks WHERE id = :'id';
SQL
)
  [ -n "$track_json" ] || { echo "acq-debug: no track row for $id" >&2; exit 1; }
  lines=$(api_logs | grep -F "$id" | grep -E '"msg":"(candidate_evaluated|acquisition\.rejection_summary)"')
  logs_json=""
  [ -n "$lines" ] && logs_json=$(printf '%s\n' "$lines" | paste -sd, -)
  printf '{"track": %s, "logs": [%s]}\n' "$track_json" "$logs_json"
  ;;

audit-qualifiers)
  limit=${1:-500}
  case $limit in ''|*[!0-9]*) echo "usage: audit-qualifiers [limit]" >&2; exit 3 ;; esac
  oembed_title() {
    case $1 in
      *youtube.com/*|*youtu.be/*) endpoint=https://www.youtube.com/oembed ;;
      *soundcloud.com/*) endpoint=https://soundcloud.com/oembed ;;
      *) return 0 ;;
    esac
    curl -sfG --max-time 10 --data-urlencode "url=$1" --data-urlencode format=json "$endpoint" |
      sed -nE 's/.*"title" *: *"(([^"\\]|\\.)*)".*/\1/p' | tr -d '\t\r\n'
  }
  field_sep=$(printf '\037')
  db -A -t -F "$field_sep" -v limit="$limit" <<'SQL' |
SELECT id, translate(title, E'\t\037', '  '), translate(artist, E'\t\037', '  '), audio_source_url
  FROM tracks WHERE acquisition_status = 'ready' AND audio_source_url <> ''
 ORDER BY added_at DESC LIMIT :limit;
SQL
  while IFS="$field_sep" read -r id title artist url; do
    printf '%s\t%s\t%s\t%s\t%s\n' "$id" "$title" "$artist" "$url" "$(oembed_title "$url")"
    sleep 0.5
  done
  ;;

export-tracks)
  days=${1:-14}
  case $days in ''|*[!0-9]*) echo "usage: export-tracks [days]" >&2; exit 3 ;; esac
  db -A -t -v days="$days" <<'SQL'
SELECT json_build_object(
         'id', id, 'title', title, 'artist', artist, 'album', album,
         'duration_seconds', duration_seconds, 'audio_source_url', audio_source_url,
         'acquisition_provenance', acquisition_provenance, 'acquisition_evidence', acquisition_evidence)
  FROM tracks
 WHERE acquisition_status = 'ready' AND audio_source_url <> ''
   AND added_at > now() - (:'days' || ' days')::interval
 ORDER BY added_at DESC;
SQL
  ;;

client)
  since=${1:-24h}
  track=${2:-}
  db -v since="$since" -v track="$track" <<'SQL'
SELECT occurred_at::timestamp(0), event_type, payload->>'track_id' AS track_id,
       payload->>'action' AS action, payload->>'entry_point' AS entry_point,
       payload->>'outcome' AS outcome, payload->>'reason' AS reason,
       payload->>'status' AS status, payload->>'correlation_id' AS correlation_id,
       payload->>'from' AS from_status, payload->>'to' AS to_status,
       payload->>'source' AS source, left(payload->>'message', 150) AS message,
       left(payload->>'stack', 200) AS stack, payload->>'app_version' AS app_version
  FROM (SELECT user_id, event_type, payload, occurred_at FROM search_events
        UNION ALL
        SELECT user_id, event_type, payload, occurred_at FROM client_events) e
 WHERE event_type IN ('acquisition_ui', 'client_error')
   AND occurred_at > now() - (:'since')::interval
   AND (:'track' = '' OR payload->>'track_id' = :'track')
 ORDER BY occurred_at DESC LIMIT 200;
SQL
  ;;

probe)
  need_api
  [ $# -ge 1 ] || { echo "usage: probe <artist title>" >&2; exit 3; }
  echo "== $api, yt-dlp $(docker exec "$api" yt-dlp --version)"
  in_api '
for engine in ytsearch5 scsearch5; do
  echo "== $engine: $1"
  yt --no-download --flat-playlist --print "%(url)s	%(title)s" -- "$engine:$1" 2>&1 |
    while IFS="	" read -r url title; do
      case $url in ERROR*) echo "  search failed: $url"; continue ;; esac
      got=$(yt --simulate --print "%(duration)ss %(uploader)s" -- "$url" 2>&1 | tail -1 | cut -c1-110)
      printf "  %-45.45s %s\n     -> %s\n" "$title" "$url" "$got"
    done
done' "$*"
  ;;

tools)
  need_api
  echo "== $api"
  docker exec "$api" sh -c 'for b in yt-dlp ffprobe ffmpeg; do printf "%-8s %s\n" "$b" "$($b --version 2>&1 | head -1 | cut -c1-60)"; done
    printf "%-8s %s\n" fpcalc "$(fpcalc -version 2>&1 | head -1)"
    echo "cookie file: ${YTDLP_COOKIE_FILE:-unset}  js runtime: ${YTDLP_JS_RUNTIME:-unset}"'
  in_api '
status=0
for c in "youtube https://www.youtube.com/watch?v=jNQXAC9IVRw" "ytmusic https://music.youtube.com/watch?v=jNQXAC9IVRw" "soundcloud https://api.soundcloud.com/tracks/soundcloud%3Atracks%3A157015344"; do
  name=${c%% *}; url=${c#* }
  out=$(yt --simulate --print "%(duration)s" -- "$url" 2>&1 | tail -1)
  case $out in
    30|30.0) echo "canary $name: PREVIEW ONLY (30s)" ;;
    [0-9]*) echo "canary $name: OK (${out}s)" ;;
    *) echo "canary $name: FAIL $(echo "$out" | cut -c1-140)"; status=1 ;;
  esac
done
exit $status'
  ;;

logs)
  need_api
  since=${1:-1h}; pattern=${2:-.}; width=${3:-400}
  case $width in
    full) clip() { tail -2000; } ;;
    ''|*[!0-9]*) echo "acq-debug: logs width must be a number or 'full'" >&2; exit 3 ;;
    *) clip() { cut -c1-"$width" | tail -200; } ;;
  esac
  api_logs --since "$since" |
    grep -iE 'acqui|candidate|download|ytdlp|yt-dlp|schedul|reject|verif|stale' |
    grep -v '"path":"/observe/acquisition"' |
    grep -E -- "$pattern" | clip
  ;;

sql)
  [ $# -ge 1 ] || { echo "usage: sql <select>"; exit 3; }
  q=$(printf '%s' "$*" | sed -E 's/[[:space:];]+$//')
  case $q in *\;*|*\\*) echo "acq-debug: sql takes one statement, no ';' or backslash" >&2; exit 3 ;; esac
  grep -qiE '^[[:space:]]*(select|with|explain|show|table|values)[[:space:](]' <<<"$q" ||
    { echo "acq-debug: sql only runs SELECT / WITH / EXPLAIN / SHOW / TABLE / VALUES" >&2; exit 3; }
  printf '%s;\n' "$q" | db
  ;;

*) echo "acq-debug: unknown command '$cmd' (try: help)" >&2; exit 3 ;;
esac
REMOTE
  } | ssh "${ssh_opts[@]}" "$host" 'bash -s'
}

if [ "${1:-}" = audit-qualifiers ]; then
  root=$(cd "$(dirname "$0")/../.." && pwd)
  dump=$(run_remote "$@")
  status=$?
  [ $status -eq 0 ] || exit $status
  bin=$(mktemp)
  trap 'rm -f "$bin"' EXIT
  (cd "$root/services/go-api" && go build -o "$bin" ./cmd/acquisitioneval) || exit 1
  printf '%s\n' "$dump" | "$bin" audit-qualifiers
  exit $?
fi

if [ "${1:-}" = capture ]; then
  root=$(cd "$(dirname "$0")/../.." && pwd)
  dump=$(run_remote "$@")
  status=$?
  [ $status -eq 0 ] || exit $status
  bin=$(mktemp)
  trap 'rm -f "$bin"' EXIT
  (cd "$root/services/go-api" && go build -o "$bin" ./cmd/acquisitioneval) || exit 1
  printf '%s' "$dump" | "$bin" capture -tier "$tier"
  exit $?
fi

run_remote "$@"
exit $?
