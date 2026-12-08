#!/usr/bin/env bash
set -euo pipefail
usage="usage: noop-reachable.sh [DIR]
  Fails when a Noop constructor (func Noop*) declared in a tracked non-test Go file under DIR (default: apps/api)
  is used by no other tracked non-test Go file. A door file (door_*.go, *_door.go) only re-exports a name, so it is not a use.
  A Noop that only tests use belongs in a test-support package or a _test.go file, and a Noop nobody uses is dead.
  Untracked files are not read, so git add a new file first.
  Exit 1 lists each unused Noop, and exit 2 means the check could not run."
case "${1:-}" in
  -h | --help)
    echo "$usage"
    exit 0
    ;;
esac
[ $# -le 1 ] || {
  echo "$usage" >&2
  exit 2
}
root=$(git rev-parse --show-toplevel)
cd "$root"
dir=${1:-apps/api}
[ -d "$dir" ] || {
  echo "noop-reachable: $dir is not a directory, so nothing was checked" >&2
  exit 2
}
dir=$(realpath --relative-to="$root" "$dir")

declared_rc=0
declared=$(git grep -nE '^func Noop[A-Za-z0-9_]*\(' -- "$dir/*.go" ':!*_test.go') || declared_rc=$?
[ "$declared_rc" -le 1 ] || { echo "noop-reachable: git grep failed with exit $declared_rc, so nothing was checked" >&2; exit 2; }
[ -n "$declared" ] || exit 0
uses_rc=0
uses=$(git grep -nE '\bNoop[A-Za-z0-9_]*\b' -- "$dir/*.go" ':!*_test.go') || uses_rc=$?
[ "$uses_rc" -le 1 ] || { echo "noop-reachable: git grep failed with exit $uses_rc, so nothing was checked" >&2; exit 2; }
awk -v declared="$declared" '
  BEGIN {
    n = split(declared, lines, "\n")
    for (i = 1; i <= n; i++) {
      if (lines[i] == "") continue
      c1 = index(lines[i], ":")
      file = substr(lines[i], 1, c1 - 1)
      rest = substr(lines[i], c1 + 1)
      c2 = index(rest, ":")
      body = substr(rest, c2 + 1)
      sub(/^func /, "", body)
      sub(/\(.*/, "", body)
      decl_file[++count] = file
      decl_name[count] = body
      wanted[body] = 1
    }
  }
  {
    c1 = index($0, ":")
    file = substr($0, 1, c1 - 1)
    if (file ~ /(^|\/)(door_[^\/]*|[^\/]*_door)\.go$/) next
    rest = substr($0, c1 + 1)
    c2 = index(rest, ":")
    body = substr(rest, c2 + 1)
    while (match(body, /Noop[A-Za-z0-9_]*/)) {
      tok = substr(body, RSTART, RLENGTH)
      before = RSTART > 1 ? substr(body, RSTART - 1, 1) : ""
      after = substr(body, RSTART + RLENGTH, 1)
      if (before !~ /[A-Za-z0-9_]/ && after !~ /[A-Za-z0-9_]/ && (tok in wanted)) {
        seen[tok SUBSEP file] = 1
        files_of[tok] = files_of[tok] "\n" file
      }
      body = substr(body, RSTART + RLENGTH)
    }
  }
  END {
    status = 0
    for (i = 1; i <= count; i++) {
      name = decl_name[i]
      file = decl_file[i]
      used = 0
      m = split(files_of[name], ufiles, "\n")
      for (j = 1; j <= m; j++) {
        if (ufiles[j] != "" && ufiles[j] != file) {
          used = 1
          break
        }
      }
      if (!used) {
        printf "noop-reachable: %s (%s) is used by no production code; delete it, or move the double into a test-support package\n", name, file > "/dev/stderr"
        status = 1
      }
    }
    exit status
  }
' <<<"$uses"
