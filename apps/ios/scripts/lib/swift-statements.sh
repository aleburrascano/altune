#!/usr/bin/env bash

swift_statements_program=$(cat <<'AWK'
function measure(text,    i, c, quoted) {
  parens = 0
  curls = 0
  lowest = 0
  quoted = 0
  for (i = 1; i <= length(text); i++) {
    c = substr(text, i, 1)
    if (quoted) {
      if (c == "\\") i++
      else if (c == "\"") quoted = 0
      continue
    }
    if (c == "\"") quoted = 1
    else if (c == "/" && substr(text, i + 1, 1) == "/") break
    else if (c == "(" || c == "[") parens++
    else if (c == ")" || c == "]") parens--
    else if (c == "{") curls++
    else if (c == "}") { curls--; if (curls < lowest) lowest = curls }
  }
}
function flush(    i) {
  print joined
  for (i = 0; i < held; i++) print ""
  held = 0
  joining = 0
}
function push(saved, depth) {
  frames++
  savedOpen[frames] = saved
  blockDepth[frames] = depth
  open = 0
}
function start(text) {
  joined = text
  held = 0
  open = parens
  joinCurls = curls
  if (open <= 0) {
    flush()
    if (frames > 0) blockDepth[frames] += curls
  } else if (joinCurls > 0) {
    flush()
    push(open, joinCurls)
  } else joining = 1
}
{
  measure($0)
  if (joining) {
    text = $0
    sub(/^[ \t]+/, "", text)
    if (joined ~ /[([]$/ || text ~ /^[])]/) joined = joined text
    else joined = joined " " text
    held++
    open += parens
    joinCurls += curls
    if (open <= 0) {
      flush()
      if (frames > 0) blockDepth[frames] += joinCurls
    } else if (joinCurls > 0) {
      flush()
      push(open, joinCurls)
    }
    next
  }
  if (frames > 0 && blockDepth[frames] + lowest <= 0) {
    rest = blockDepth[frames] + curls
    resumed = savedOpen[frames] + parens
    frames--
    if (resumed > 0) {
      joined = $0
      held = 0
      open = resumed
      joinCurls = rest
      if (joinCurls > 0) {
        flush()
        push(open, joinCurls)
      } else joining = 1
    } else {
      print
      if (frames > 0) blockDepth[frames] += rest
    }
    next
  }
  if (parens > 0) {
    start($0)
    next
  }
  print
  if (frames > 0) blockDepth[frames] += curls
}
END { if (joining) flush() }
AWK
)

swift_statements() {
  awk "$swift_statements_program" "$1"
}
