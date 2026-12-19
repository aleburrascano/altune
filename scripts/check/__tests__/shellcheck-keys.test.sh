#!/usr/bin/env bash
set -uo pipefail
check_folder=$(cd "$(dirname "$0")/.." && pwd)
keys=$check_folder/shellcheck-keys.mjs
. "$(dirname "$0")/../shellcheck.pin"
shellcheck=${SHELLCHECK_CACHE:-${XDG_CACHE_HOME:-$HOME/.cache}/altune/shellcheck}/$shellcheck_version/shellcheck
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT
fail=0
export HOME=$work/home
unset SHELLCHECK_OPTS XDG_CONFIG_HOME
mkdir -p "$HOME" "$work/repo/d" "$work/repo/apps/api/deploy" "$work/repo/up"
cd "$work/repo" || exit 1

failed() { echo "FAIL $1"; fail=1; }
key() { printf '%s\0' d/main.sh | node "$keys" apps/api; }
script() { printf '%s\n' '#!/usr/bin/env bash' "$@" >d/main.sh; }
put() { mkdir -p "$(dirname "$1")" && printf '%s\n' "$2" >"$1"; }

changes_key() {
  local what=$1 before after
  shift
  before=$(key)
  [[ $before =~ ^[0-9a-f]{64}$ ]] || failed "$what: the script has no key before: $before"
  "$@"
  after=$(key)
  [ "$before" != "$after" ] || failed "$what: the key stayed the same"
}

keeps_key() {
  local what=$1 before
  shift
  before=$(key)
  "$@"
  [ "$before" = "$(key)" ] || failed "$what: the key changed"
}

script 'echo hi'
changes_key "an edit of the script" script 'echo ho'
keeps_key "a file it never sources" put d/other.sh 'x=1'
changes_key "other shellcheck options" export SHELLCHECK_OPTS=-a
unset SHELLCHECK_OPTS

mapfile -t forms <<'FORMS'
. "$(dirname "$0")/LIB"
source "${BASH_SOURCE[0]%/*}/LIB"
. "$here"/LIB
. "$here/"LIB
. $here/LIB
. d/LIB
. 'd/LIB'
. "d/"LIB
x=$(. d/LIB; echo "$x")
(. d/LIB)
true && . d/LIB
X=1 . d/LIB
source -- d/LIB
'source' d/LIB
\. d/LIB
sou"rce" d/LIB
command . d/LIB
. "${CHECK_ROOT:?}/d/LIB"
. "$(cd "$(dirname "$0")" && pwd)/LIB"
. \@@  d/LIB
. deploy/LIB
. CHECKOUT/d/LIB
. "$(dirname "$0")/LIB" # why
. 2>/dev/null d/LIB
. &>/dev/null >>"out file" d/LIB
. d/LIB>/dev/null
. d\/LIB
# shellcheck source=d/LIB@@. "$x"
# shellcheck source=SCRIPTDIR/LIB@@. "$x"
# shellcheck disable=SC2034 source=d/LIB@@. "$x"
FORMS
libs=()
for n in "${!forms[@]}"; do
  case ${forms[$n]} in
    *deploy/LIB*) libs+=("apps/api/deploy/lib$n.sh") ;;
    *) libs+=("d/lib$n.sh") ;;
  esac
  form=${forms[$n]//LIB/lib$n.sh}
  form=${form//CHECKOUT/$PWD}
  printf '%s\n' '#!/usr/bin/env bash' "${form//@@/$'\n'}" >"d/form$n.sh"
done
form_keys() { printf 'd/form%s.sh\0' "${!forms[@]}" | node "$keys" apps/api; }
each_form_changed() {
  local what=$1 n
  mapfile -t after < <(form_keys)
  for n in "${!forms[@]}"; do
    [[ ${before[$n]} =~ ^[0-9a-f]{64}$ ]] || failed "$what: no key before for: ${forms[$n]}"
    [ "${before[$n]}" != "${after[$n]}" ] || failed "$what: the key stayed the same for: ${forms[$n]}"
  done
  before=("${after[@]}")
}
mapfile -t before < <(form_keys)
for lib in "${libs[@]}"; do put "$lib" 'a=1'; done
each_form_changed "a new file"
for lib in "${libs[@]}"; do put "$lib" 'a=2'; done
each_form_changed "a changed file"
rm "${libs[@]}"
each_form_changed "a deleted file"

script '. ./d/one.sh'
put d/one.sh ". \"\$(dirname \"\$0\")/two.sh\""
changes_key "a new file two levels deep" put d/two.sh '. d/three.pin'
changes_key "a new file three levels deep" put d/three.pin 'a=1'
changes_key "a changed file three levels deep" put d/three.pin 'a=2'
changes_key "a deleted file three levels deep" rm d/three.pin
changes_key "a file that shadows the one it sourced" put two.sh 'b=1'
put d/three.pin '. ./d/main.sh'
changes_key "files that source each other" put d/three.pin '. ./d/main.sh; . ./d/one.sh'

put d/real.sh 'a=1'
ln -s real.sh d/link.sh
script '. d/link.sh'
changes_key "the target of a sourced symlink" put d/real.sh 'a=2'

script 'echo hi'
changes_key "a new .shellcheckrc beside it" put d/.shellcheckrc 'disable=SC2034'
changes_key "a changed .shellcheckrc beside it" put d/.shellcheckrc 'disable=SC2154'
rm d/.shellcheckrc
changes_key "a new shellcheckrc above it" put shellcheckrc 'disable=SC2034'
rm shellcheckrc
changes_key "a .shellcheckrc above the checkout" put ../.shellcheckrc 'disable=SC2034'
rm ../.shellcheckrc
changes_key "a .shellcheckrc in the home folder" put "$HOME/.shellcheckrc" 'disable=SC2034'
rm "$HOME/.shellcheckrc"
changes_key "a shellcheckrc in the config folder" put "$HOME/.config/shellcheckrc" 'disable=SC2034'
rm "$HOME/.config/shellcheckrc"
keeps_key "a .shellcheckrc of another folder" put up/.shellcheckrc 'disable=SC2034'
put .shellcheckrc 'source-path=up'
[ "$(key)" = - ] || failed "a .shellcheckrc that steers sourcing: the script has a key"
rm .shellcheckrc

mkfifo d/pipe
put d/steers.sh '# shellcheck source-path=up'
mapfile -t unclear <<'UNCLEAR'
# shellcheck source-path=up@@. "$x/lib.sh"
# shellcheck source="d/a b.sh"@@. "$x"
x=`. \"d/lib.sh\" `
x=`. \$x/lib.sh `
x=`. d/lib.sh`
. $'d/lib.sh'
$'\x2e' d/lib.sh
. <(echo x) d/lib.sh
. <<<"a b" d/lib.sh
. "d/lib.sh
. "${x:?can't}/lib.sh"@@echo 'a}/b'
. "${x:-{}/lib.sh"@@echo "}"
. $(case $x in a) echo d ;; esac)/lib.sh
. d/pipe
. d/steers.sh
. -p d lib.sh
source "-p" "$PATH" d/lib.sh
. >/dev/null -p d lib.sh
.<<E d/lib.sh@@E
UNCLEAR
for n in "${!unclear[@]}"; do printf '%s\n' '#!/usr/bin/env bash' "${unclear[$n]//@@/$'\n'}" >"d/unclear$n.sh"; done
mapfile -t unclear_keys < <(printf 'd/unclear%s.sh\0' "${!unclear[@]}" | node "$keys" apps/api)
for n in "${!unclear[@]}"; do [ "${unclear_keys[$n]}" = - ] || failed "a script that cannot be told has a key: ${unclear[$n]}"; done

if [ ! -x "$shellcheck" ]; then
  SHELLCHECK_CACHE=$work/bin bash "$check_folder/shellcheck-install.sh" >/dev/null || failed "the pinned shellcheck could not be installed"
  shellcheck=$work/bin/$shellcheck_version/shellcheck
fi
mapfile -t more_forms <<'MORE'
.</dev/null d/LIB
source>/dev/null d/LIB
source&>/dev/null d/LIB
.<d/LIB d/LIB
.<<E d/LIB@@E
. -p d LIB
. -p d d/LIB
. -pd LIB
source "-p" "$PATH" d/LIB
source -- -p d/LIB
.>/dev/null -p d LIB
. >&2 d/LIB
. {fd}>/dev/null d/LIB
. 3>&1 d/LIB
. <<E d/LIB@@E
builtin source d/LIB
builtin . d/LIB
exec . d/LIB
time . d/LIB
! . d/LIB
{ . d/LIB; }
$'source' d/LIB
s\ource d/LIB
sou\@@rce d/LIB
. $"d/LIB"
. d//LIB
. ./d/../d/LIB
. "$a"d/LIB
. "$a/$b"/d/LIB
. "`pwd`/d/LIB"
. "$((1 + 1))/d/LIB"
. ~/d/LIB
. {d,e}/LIB
. d/LI?
cat < <(. d/LIB)
eval '. d/LIB'
trap '. d/LIB' EXIT
coproc . d/LIB
f() { . d/LIB; }; f
if . d/LIB; then :; fi
case x in x) . d/LIB ;; esac
[[ -f x ]]&&. d/LIB
for f in 1; do . "d/LIB"; done
. "d/LIB" argument
# shellcheck source=/dev/null@@. d/LIB
# shellcheck source=./d/LIB disable=SC2034@@. "$x"
# shellcheck disable=all@@. "$x"
MORE
probes=("${forms[@]}" "${more_forms[@]}")
for form in "${unclear[@]}"; do [[ $form == 'x=`'* ]] || probes+=("$form"); done
probe_files=()
for n in "${!probes[@]}"; do
  form=${probes[$n]//LIB/lib.sh}
  form=${form//CHECKOUT/$PWD}
  printf '%s\n' '#!/usr/bin/env bash' "${form//@@/$'\n'}" "echo \"\$seen\"" >"d/probe$n.sh"
  probe_files+=("d/probe$n.sh")
done
fill_probe_libs() { for lib in d/lib.sh d/m.sh apps/api/deploy/lib.sh; do echo "$1=1" >"$lib"; done; }
probe_keys() { printf '%s\0' "${probe_files[@]}" | node "$keys" apps/api; }
probe_findings() { "$shellcheck" -x -P SCRIPTDIR -P apps/api -f gcc "${probe_files[@]}" | grep -F 'seen is referenced'; }
fill_probe_libs seen
mapfile -t keys_with < <(probe_keys)
findings_with=$(probe_findings)
fill_probe_libs other
mapfile -t keys_without < <(probe_keys)
findings_without=$(probe_findings)
followed=0
for n in "${!probes[@]}"; do
  at="d/probe$n.sh:"
  if [[ $findings_with == *"$at"* || $findings_without != *"$at"* ]]; then continue; fi
  followed=$((followed + 1))
  [ "${keys_with[$n]}" = - ] || [ "${keys_with[$n]}" != "${keys_without[$n]}" ] || failed "shellcheck follows this and the key leaves it out: ${probes[$n]}"
done
[ "$followed" -ge "${#forms[@]}" ] || failed "shellcheck followed only $followed of ${#probes[@]} planted forms, so the comparison proves nothing"

script 'echo hi'
two=$(printf '%s\0' d/main.sh d/missing.sh | node "$keys" apps/api)
[ "$two" = "$(key)"$'\n-' ] || failed "a script that cannot be read got a key, or the order is wrong: $two"
node "$keys" >/dev/null 2>&1 </dev/null && rc=0 || rc=$?
[ "$rc" = 2 ] || failed "no source root: exit $rc"

[ "$fail" = 0 ] && echo "shellcheck-keys.test.sh: all cases pass (shellcheck follows $followed of ${#probes[@]} planted forms)"
exit "$fail"
