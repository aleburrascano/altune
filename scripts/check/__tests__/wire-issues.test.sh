#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/wire-issues.sh
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

cat > "$work/forge" <<'STUB'
#!/usr/bin/env bash
[ "$1 $2" = "issue view" ] || exit 1
echo "$3" >> "$CALLS"
case "$3" in
  100|101) echo '{"state":"OPEN","number":'"$3"'}' ;;
  200) echo '{"state":"CLOSED","number":200}' ;;
  300) echo "forge: #300 not found in o/r" >&2; exit 1 ;;
  *) echo "forge: HTTP 401 unauthorized" >&2; exit 1 ;;
esac
STUB
chmod +x "$work/forge"
export FORGE="$work/forge" CALLS="$work/calls"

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
  out=$(bash "$script" "$work/$file" 2>&1); got=$?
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

exit $fail
