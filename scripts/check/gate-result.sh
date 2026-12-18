#!/usr/bin/env bash
set -euo pipefail
usage="usage: gate-result.sh JOB=RESULT[:WANTED]...   the verdict of a gate job of .github/workflows/pr-checks.yml: exits 0 only when every JOB has RESULT success, or RESULT skipped while WANTED, the flag that decides whether the job runs, says false. A failed or cancelled job, a job skipped while its flag is not false, and a flag that is neither true nor false (the job that sets it broke) exit 1, so a skip never hides a failure. Without WANTED the job must succeed"
[ $# -ge 1 ] || { echo "$usage" >&2; exit 2; }

bad=0
for entry in "$@"; do
  case $entry in
    ?*=*) ;;
    *) echo "gate-result: '$entry' is not JOB=RESULT[:WANTED]" >&2; exit 2 ;;
  esac
  job=${entry%%=*}
  result=${entry#*=}
  wanted=true
  case $result in
    *:*)
      wanted=${result#*:}
      result=${result%%:*}
      ;;
  esac
  case $wanted in
    true | false) ;;
    *)
      echo "FAIL $job: the flag that decides whether it runs is '$wanted', not true or false, so its result '$result' proves nothing"
      bad=1
      continue
      ;;
  esac
  if [ "$result" = success ]; then
    echo "ok   $job"
  elif [ "$result" = skipped ] && [ "$wanted" = false ]; then
    echo "ok   $job was skipped: the change does not reach it (see the changes job)"
  else
    echo "FAIL $job ended as '$result' and had to succeed (wanted: $wanted)"
    bad=1
  fi
done
exit "$bad"
