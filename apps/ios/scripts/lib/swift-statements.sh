#!/usr/bin/env bash

swift_statements_program=$(cat <<'AWK'
function opened(text,    i, c, quoted, depth) {
  depth = 0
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
    else if (c == "(" || c == "[") depth++
    else if (c == ")" || c == "]") depth--
  }
  return depth
}
function flush(    i) {
  print joined
  for (i = 0; i < held; i++) print ""
  held = 0
  open = 0
}
{
  if (open > 0) {
    text = $0
    sub(/^[ \t]+/, "", text)
    joined = joined " " text
    held++
  } else {
    joined = $0
    held = 0
  }
  open += opened($0)
  if (open <= 0) flush()
}
END { if (held > 0 || open > 0) flush() }
AWK
)

swift_statements() {
  awk "$swift_statements_program" "$1"
}
