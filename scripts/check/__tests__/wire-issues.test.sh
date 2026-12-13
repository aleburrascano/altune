#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/wire-issues.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

cat > "$work/forge" <<'STUB'
#!/usr/bin/env bash
if [ "$1 $2" = "pr view" ]; then
  case "$3" in
    7) jq -n '{title:"fix(web): x",body:"Closes #101. Refs #100."}' ;;
    9) jq -n '{title:"fix(web): x",body:"Refs #100."}' ;;
    6)
      echo "pr6" >> "$CALLS"
      [ "$(grep -c '^pr6$' "$CALLS")" -ge 2 ] || { echo "forge: HTTP 502" >&2; exit 1; }
      jq -n '{title:"fix(web): x",body:"Refs #100."}' ;;
    *) echo "forge: HTTP 500" >&2; exit 1 ;;
  esac
  exit 0
fi
[ "$1 $2" = "issue view" ] || exit 1
echo "$3" >> "$CALLS"
case "$3" in
  100|0100|101) echo '{"state":"OPEN","number":'"$3"'}' ;;
  400)
    [ "$(grep -c '^400$' "$CALLS")" -ge 2 ] || { echo "forge: HTTP 502" >&2; exit 1; }
    echo '{"state":"OPEN","number":400}' ;;
  200) echo '{"state":"CLOSED","number":200}' ;;
  300) echo "forge: #300 not found in o/r" >&2; exit 1 ;;
  *) echo "forge: HTTP 401 unauthorized" >&2; exit 1 ;;
esac
STUB
chmod +x "$work/forge"
export FORGE="$work/forge" CALLS="$work/calls" WIRE_RETRY_SLEEP=0

cat > "$work/flaky.json" <<'JSON'
{
  "A.x": {"pending": {"web": "#400"}}
}
JSON
cat > "$work/zeros.json" <<'JSON'
{
  "A.x": {"pending": {"web": "#100", "ios": "#0100"}}
}
JSON

cat > "$work/open.json" <<'JSON'
{
  "A.x": {"pending": {"web": "#100", "ios": "#101"}},
  "B.y": {"pending": {"web": "#100"}, "retire": "#101"},
  "C.z": {"absent": {"web": "a reason"}}
}
JSON
cat > "$work/closed.json" <<'JSON'
{
  "A.x": {"pending": {"web": "#100", "ios": "#200"}},
  "B.y": {"retire": "#200"}
}
JSON
cat > "$work/missing.json" <<'JSON'
{
  "A.x": {"pending": {"web": "#100"}},
  "B.y": {"retire": "#300"}
}
JSON
cat > "$work/unreadable.json" <<'JSON'
{
  "A.x": {"pending": {"web": "#100"}, "retire": "#999"}
}
JSON

t() {
  local want=$1 desc=$2 file=$3 pat=$4
  : > "$CALLS"
  out=$(WIRE_USAGE="$work/$file" bash "$script" ${PR:+"$PR"} 2>&1); got=$?
  [ "$got" = "$want" ] || { echo "FAIL want exit $want got $got: $desc"; printf '    %s\n' "$out"; fail=1; return; }
  grep -qE "$pat" <<<"$out" || { echo "FAIL output lacks /$pat/: $desc"; printf '    %s\n' "$out"; fail=1; return; }
  echo "ok: $desc"
}

t 0 "all open passes" open.json "3 pending and retire entries|4 pending and retire entries"
[ "$(sort "$CALLS" | uniq -d | wc -l)" = 0 ] || { echo "FAIL an issue was read more than once"; fail=1; }
t 1 "closed issue fails, naming field, client and number" closed.json "B.y retire for server names #200, which is closed"
grep -q "A.x pending for ios names #200, which is closed" <<<"$out" || { echo "FAIL pending ios not named"; fail=1; }
grep -q "A.x pending for web" <<<"$out" && { echo "FAIL open entry reported"; fail=1; }
t 1 "missing issue fails" missing.json "B.y retire for server names #300, which was not found"
t 2 "unreadable Gitea fails" unreadable.json "could not read issue #999.*unauthorized"
FORGE="$work/absent" t 2 "forge missing fails" open.json "forge not found"
t 2 "catalog missing fails" nothing.json "cannot read"
PR=7 t 1 "an entry naming an issue the PR closes fails" open.json "B.y retire for server names #101, which PR #7 closes"
grep -q "A.x pending for ios names #101, which PR #7 closes" <<<"$out" || { echo "FAIL pending ios not named"; fail=1; }
grep -q "names #100" <<<"$out" && { echo "FAIL a Refs issue was reported"; fail=1; }
PR=9 t 0 "a PR that only says Refs passes" open.json "entries name open issues"
t 0 "an issue read that fails once and then succeeds passes" flaky.json "entries name open issues"
t 0 "#100 and #0100 are two keys and both pass" zeros.json "entries name open issues"
PR=6 t 0 "a PR read that fails once and then succeeds passes" open.json "entries name open issues"
PR=8 t 2 "an unreadable PR fails" open.json "could not read PR #8"

exit $fail
