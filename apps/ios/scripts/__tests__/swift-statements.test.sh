#!/usr/bin/env bash
set -uo pipefail
. "$(dirname "$0")/../lib/swift-statements.sh"
fail=0
work=$(mktemp -d); trap 'rm -rf "$work"' EXIT

failed() { echo "FAIL $1"; fail=1; }

joins() {
  printf '%s\n' "${@:3}" >"$work/in.swift"
  swift_statements "$work/in.swift" >"$work/out.swift"
  OUT=$(cat "$work/out.swift")
  [ "$OUT" = "$1" ] || failed "$2: want [$1] got [$OUT]"
  [ "$(wc -l <"$work/out.swift")" = "$(wc -l <"$work/in.swift")" ] || failed "$2: the line count changed: [$OUT]"
}

joins "$(printf '%s\n' '        let a = f(x)' '        let b = g(y)')" "balanced lines stay as they are" \
  '        let a = f(x)' '        let b = g(y)'
joins "$(printf '%s\n' '        let grouped = Dictionary(grouping: hits, by: { hit.kind })' '')" "a call wrapped onto the next line joins on its first line" \
  '        let grouped = Dictionary(' '            grouping: hits, by: { hit.kind })'
joins "$(printf '%s\n' '        let kinds: [HitKind] = [.artist, .track,]' '' '' '')" "a list over several lines joins" \
  '        let kinds: [HitKind] = [' '            .artist,' '            .track,' '        ]'
joins "$(printf '%s\n' '        let any = hits.pick(where: {' '            hit.isSaved' '        })')" "a closure body left open inside brackets keeps its lines" \
  '        let any = hits.pick(where: {' '            hit.isSaved' '        })'
joins "$(printf '%s\n' '        poll.start(while: { [weak self] in self?.isAcquiring == true }, refresh: { [weak self] in' '' '' '                guard let self else { return }' '                if !isAcquiring { tracks = nil }' '                guard isAcquiring else { return }' '                await refresh()' '            })' '')" "an if and a guard inside a multi-line closure argument keep their own lines" \
  '        poll.start(' '            while: { [weak self] in self?.isAcquiring == true },' '            refresh: { [weak self] in' '                guard let self else { return }' '                if !isAcquiring { tracks = nil }' '                guard isAcquiring else { return }' '                await refresh()' '            }' '        )'
joins "$(printf '%s\n' '        poll.start(while: { [weak self] in self?.isAcquiring == true }, refresh: { [weak self] in await self?.refresh() })' '' '' '')" "Shell's own poll.start, whose closures close on their lines, joins whole" \
  '        poll.start(' '            while: { [weak self] in self?.isAcquiring == true },' '            refresh: { [weak self] in await self?.refresh() }' '        )'
joins "$(printf '%s\n' '        run(work: {' '            let grouped = Dictionary(grouping: hits, by: { hit.kind })' '' '            if grouped.isEmpty { return }' '        })')" "a wrapped call inside a closure body joins on its own first line" \
  '        run(work: {' '            let grouped = Dictionary(' '                grouping: hits, by: { hit.kind })' '            if grouped.isEmpty { return }' '        })'
joins "$(printf '%s\n' '                if Task.isCancelled {' '                    leave(place)' '' '                }')" "a call wrapped after its open bracket joins with no space" \
  '                if Task.isCancelled {' '                    leave(' '                        place)' '                }'
joins "$(printf '%s\n' '        poll.start(while: {' '            [weak self] in self?.isAcquiring == true' '        }) { [weak self] in' '            await self?.refresh()' '        }' '    }' '' '    func later() {' '        if !isAcquiring { tracks = nil }' '    }')" "a line that closes a closure argument and opens a trailing closure ends the join" \
  '        poll.start(while: {' '            [weak self] in self?.isAcquiring == true' '        }) { [weak self] in' '            await self?.refresh()' '        }' '    }' '' '    func later() {' '        if !isAcquiring { tracks = nil }' '    }'
joins "$(printf '%s\n' '        if ready {' '            go()' '        }')" "a brace alone does not join, so a body keeps its lines" \
  '        if ready {' '            go()' '        }'
joins "$(printf '%s\n' '        let a = f(")(")' '        let b = g(y)')" "brackets inside a string are not counted" \
  '        let a = f(")(")' '        let b = g(y)'
joins "$(printf '%s\n' '        let a = f("\")(")' '        let b = g(y)')" "an escaped quote does not end the string" \
  '        let a = f("\")(")' '        let b = g(y)'
joins "$(printf '%s\n' '        let a = f(x' '')" "an unclosed bracket at the end of the file still prints, with its lines" \
  '        let a = f(' '            x'

[ "$fail" = 0 ] && echo "swift-statements tests passed"
exit "$fail"
