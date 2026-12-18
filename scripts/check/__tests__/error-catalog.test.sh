#!/usr/bin/env bash
cd "$(dirname "$0")/.." || exit 1
script=$PWD/error-catalog.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

catalog='{
  "kinds": {
    "internal": { "status": 500, "retryable": true },
    "not_found": { "status": 404, "retryable": false }
  },
  "namespaces": {
    "internal": { "owner": "apps/api/shared/httpserver" },
    "library": { "owner": "apps/api/library" }
  },
  "legacyPrefixes": { "catalog": "library" },
  "codes": [
    { "code": "internal", "surface": "problem", "kind": "internal", "namespace": "internal", "title": "Internal server error", "go": "CodeInternal", "meaning": "An unexpected server fault.", "returnedBy": ["apps/api/shared/httpserver"] },
    { "code": "library.track_not_found", "surface": "problem", "kind": "not_found", "title": "Track not found", "go": "CodeCatalogTrackNotFound", "meaning": "The track is not in the library.", "returnedBy": ["apps/api/library"] }
  ]
}'

new_tree() {
  local root=$work/$1
  mkdir -p "$root/spec/errors" "$root/apps/api/shared/httpserver" "$root/apps/api/library" \
    "$root/apps/web/src/features" "$root/apps/web/src/__tests__" \
    "$root/apps/ios/Altune/Screens" "$root/apps/ios/AltuneKit/Sources/Kit"
  printf '%s\n' "$catalog" >"$root/spec/errors/codes.json"
  printf 'package httpserver\n\nvar _ = CodeInternal\n' >"$root/apps/api/shared/httpserver/use.go"
  printf 'package library\n\nvar _ = CodeCatalogTrackNotFound\n' >"$root/apps/api/library/use.go"
  openapi "$root" '"internal", "catalog.track_not_found", "library.track_not_found"'
  echo "$root"
}

openapi() {
  printf '{"components": {"schemas": {"Problem": {"properties": {"code": {"enum": [%s]}}}}}}\n' "$2" >"$1/apps/api/openapi.json"
}

web_source() { printf '%s\n' "$2" >"$1/apps/web/src/features/send.ts"; }
ios_source() { printf '%s\n' "$2" >"$1/apps/ios/AltuneKit/Sources/Kit/Send.swift"; }

expect() {
  local want=$1 desc=$2 root=$3 pattern=$4 out code=0
  out=$(node "$script" "$root" 2>&1) || code=$?
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

root=$(new_tree ok)
expect 0 "a tree that follows the catalog passes" "$root" "2 codes are used by the server"

root=$(new_tree openapi-missing)
openapi "$root" '"internal", "library.track_not_found"'
expect 1 "an openapi enum missing a catalog spelling fails" "$root" "Problem.code does not list catalog.track_not_found"

root=$(new_tree openapi-extra)
openapi "$root" '"internal", "catalog.track_not_found", "library.track_not_found", "library.made_up"'
expect 1 "an openapi enum with a spelling the catalog lacks fails" "$root" "Problem.code lists library.made_up, which the catalog does not have"

root=$(new_tree openapi-order)
openapi "$root" '"library.track_not_found", "catalog.track_not_found", "internal"'
expect 1 "an openapi enum in another order fails" "$root" "the same, in the same order"

root=$(new_tree openapi-repeat)
openapi "$root" '"internal", "catalog.track_not_found", "library.track_not_found", "internal"'
expect 1 "an openapi enum that repeats a spelling fails" "$root" "has internal at position 3 where the catalog has nothing"

root=$(new_tree openapi-none)
printf '{}\n' >"$root/apps/api/openapi.json"
expect 2 "an openapi file with no Problem.code could not be checked" "$root" "has no Problem.code enum"

root=$(new_tree unused)
printf 'package library\n' >"$root/apps/api/library/use.go"
expect 1 "a code the server never uses fails" "$root" "CodeCatalogTrackNotFound) is never used"

root=$(new_tree test-use-only)
mv "$root/apps/api/library/use.go" "$root/apps/api/library/use_test.go"
expect 1 "a use only in a test does not count" "$root" "CodeCatalogTrackNotFound) is never used"

root=$(new_tree generated-use-only)
mv "$root/apps/api/library/use.go" "$root/apps/api/library/use.generated.go"
expect 1 "a use only in a generated file does not count" "$root" "CodeCatalogTrackNotFound) is never used"

root=$(new_tree planted-return)
mkdir -p "$root/apps/api/download/internal/adapters/handler"
printf 'package handler\n\nvar _ = CodeCatalogTrackNotFound\n' >"$root/apps/api/download/internal/adapters/handler/leak.go"
expect 1 "a module that returns a code but is not listed fails" "$root" "CodeCatalogTrackNotFound) is returned from apps/api/download, which its returnedBy does not list"

auth_tree() {
  local root
  root=$(new_tree "$1")
  mkdir -p "$root/apps/api/auth" "$root/apps/api/download"
  sed -i 's|^  "codes": \[$|  "codes": [\n    { "code": "over_request_rate_limit", "surface": "auth", "kind": "internal", "namespace": "internal", "go": "KindRateLimited", "meaning": "Too many auth requests.", "returnedBy": ["apps/api/auth"] },|' "$root/spec/errors/codes.json"
  printf 'package auth\n\nvar _ = KindRateLimited\n' >"$root/apps/api/auth/use.go"
  echo "$root"
}

root=$(auth_tree own-kind)
printf 'package download\n\nconst KindRateLimited = 1\n' >"$root/apps/api/download/kinds.go"
expect 0 "a module's own Kind that shares an auth code's name passes" "$root" "3 codes are used by the server"

root=$(auth_tree auth-kind)
printf 'package download\n\nimport "altune/api/auth"\n\nvar _ = auth.KindRateLimited\n' >"$root/apps/api/download/leak.go"
expect 1 "a module that uses auth's Kind but is not listed fails" "$root" "KindRateLimited) is returned from apps/api/download, which its returnedBy does not list"

root=$(auth_tree auth-kind-unused)
printf 'package auth\n' >"$root/apps/api/auth/use.go"
printf 'package download\n\nconst KindRateLimited = 1\n' >"$root/apps/api/download/kinds.go"
expect 1 "another module's own Kind does not count as auth's use" "$root" "KindRateLimited) is never used"

root=$(new_tree stale-listing)
sed -i 's|"returnedBy": \["apps/api/library"\]|"returnedBy": ["apps/api/library", "apps/api/search"]|' "$root/spec/errors/codes.json"
expect 1 "a listed module that does not return the code fails" "$root" "lists apps/api/search in returnedBy, but apps/api/search never uses CodeCatalogTrackNotFound"

root=$(new_tree stopped-returning)
printf 'package library\n' >"$root/apps/api/library/use.go"
mkdir -p "$root/apps/api/search/internal/adapters/handler"
printf 'package handler\n\nvar _ = CodeCatalogTrackNotFound\n' >"$root/apps/api/search/internal/adapters/handler/use.go"
expect 1 "a listed module that moved its return elsewhere fails for the old one" "$root" "lists apps/api/library in returnedBy, but apps/api/library never uses"
expect 1 "a listed module that moved its return elsewhere fails for the new one" "$root" "returned from apps/api/search, which its returnedBy does not list"

root=$(new_tree outside-module-unrelated)
mkdir -p "$root/apps/api/platform"
printf 'package platform\n\nvar _ = KindSomethingElse\n' >"$root/apps/api/platform/stray.go"
expect 0 "a Go file outside any module that holds only a non-catalog Kind passes" "$root" ""

root=$(new_tree outside-module)
mkdir -p "$root/apps/api/platform"
printf 'package platform\n\nvar _ = CodeCatalogTrackNotFound\n' >"$root/apps/api/platform/stray.go"
expect 2 "a Go file that uses a code outside any module folder could not be attributed" "$root" "is not inside a module folder"

root=$(new_tree platform-and-shared)
mkdir -p "$root/apps/api/platform/auth/internal" "$root/apps/api/shared/apierror"
printf 'package auth\n\nvar _ = CodeCatalogTrackNotFound\n' >"$root/apps/api/platform/auth/internal/use.go"
printf 'package apierror\n\nvar _ = CodeInternal\n' >"$root/apps/api/shared/apierror/use.go"
sed -i 's|"returnedBy": \["apps/api/library"\]|"returnedBy": ["apps/api/library", "apps/api/platform/auth"]|; s|"returnedBy": \["apps/api/shared/httpserver"\]|"returnedBy": ["apps/api/shared/apierror", "apps/api/shared/httpserver"]|' "$root/spec/errors/codes.json"
expect 0 "a platform or shared module is named by its own folder" "$root" "2 codes are used by the server"

root=$(new_tree no-returned-by)
sed -i 's|, "returnedBy": \["apps/api/library"\]||' "$root/spec/errors/codes.json"
expect 2 "a code with no returnedBy could not be checked" "$root" "returnedBy"

root=$(new_tree web-dotted)
web_source "$root" "if (error.code === 'library.track_not_found') return;"
expect 1 "a web comparison to a dotted code fails" "$root" "send.ts:1 compares web code to the string \"library.track_not_found\""

root=$(new_tree web-legacy)
web_source "$root" "const gone = new Set(['catalog.track_not_found']);"
expect 1 "a web list holding a legacy spelling fails" "$root" "compares web code to the string \"catalog.track_not_found\""

root=$(new_tree web-plain)
web_source "$root" "if (errorCode === 'internal') return;"
expect 1 "a web comparison of a plain code to a code value fails" "$root" "compares web code to the string \"internal\""

root=$(new_tree web-reason)
web_source "$root" "switch (reason) { case 'internal': return 'x'; }"
expect 0 "a web switch on a reason that shares a code's name passes" "$root" ""

root=$(new_tree web-test)
printf '%s\n' "expect(error.code).toBe('library.track_not_found');" >"$root/apps/web/src/__tests__/send.test.ts"
expect 0 "a literal in a web test passes" "$root" ""

root=$(new_tree web-generated)
mkdir -p "$root/apps/web/src/shared/failure/core"
printf '%s\n' "export const A = ['library.track_not_found'];" >"$root/apps/web/src/shared/failure/core/apiErrorCodes.generated.ts"
expect 0 "a literal in a generated web file passes" "$root" ""

root=$(new_tree ios-dotted)
ios_source "$root" 'let known = ["library.track_not_found"]'
expect 1 "an iOS list holding a dotted code fails" "$root" "compares iOS code to the string \"library.track_not_found\""

root=$(new_tree ios-case)
ios_source "$root" 'switch code { case "internal": break; default: break }'
expect 1 "an iOS switch case on a plain code fails" "$root" "compares iOS code to the string \"internal\""

root=$(new_tree ios-generated)
printf '%s\n' 'case libraryTrackNotFound = "library.track_not_found"' >"$root/apps/ios/AltuneKit/Sources/Kit/ApiErrorCode.generated.swift"
expect 0 "a literal in a generated iOS file passes" "$root" ""

root=$(new_tree bad-catalog)
printf '{"kinds": 1}\n' >"$root/spec/errors/codes.json"
expect 2 "an invalid catalog could not be checked" "$root" "is not valid"

[ "$failures" = 0 ] || { echo "error-catalog tests: $failures failed"; exit 1; }
echo "error-catalog tests ok"
