#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
failures=0

t() {
  local want=$1 name=$2 contains=$3 out rc=0
  shift 3
  out=$(bash ./gate-result.sh "$@" 2>&1) || rc=$?
  if [ "$rc" != "$want" ] || ! grep -qF -- "$contains" <<<"$out"; then
    echo "FAIL $name: exit $rc (want $want), output: $out"
    failures=$((failures + 1))
  fi
}

t 0 "every job green passes" "ok   precheck" changes=success precheck=success backend-tests=success:true
t 0 "a skip passes when the flag says the change does not reach the job" "was skipped" changes=success ios-simulator=skipped:false
t 1 "a failed job fails" "FAIL precheck ended as 'failure'" changes=success precheck=failure
t 1 "a cancelled job fails" "FAIL precheck ended as 'cancelled'" precheck=cancelled
t 1 "a job that failed while its flag says false fails" "FAIL ios-simulator" ios-simulator=failure:false
t 1 "a job skipped while its flag is on fails" "FAIL ios-simulator ended as 'skipped'" changes=success ios-simulator=skipped:true
t 1 "a skip with no flag fails" "FAIL precheck ended as 'skipped'" precheck=skipped
t 1 "an empty flag fails, because the job that sets it broke" "proves nothing" changes=success ios-simulator=skipped:
t 1 "one bad job among good ones fails" "FAIL b" a=success b=failure c=success
t 2 "no job is a usage error" "usage: gate-result.sh"
t 2 "an entry without a result is refused" "is not JOB=RESULT" precheck

[ "$failures" = 0 ] || { echo "gate-result tests: $failures failed"; exit 1; }
echo "gate-result tests ok"
