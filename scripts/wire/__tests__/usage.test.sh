#!/usr/bin/env bash
cd "$(dirname "$0")/../../.." || exit 1
repo=$PWD
script=$repo/scripts/wire/usage.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
limit=${WIRE_TEST_JOBS:-4}

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

for app in web expo; do
  [ -d "$repo/apps/$app/node_modules/typescript" ] || { echo "usage.test: apps/$app has no node_modules/typescript; run bash scripts/runner/worktree-deps.sh apps/$app" >&2; exit 2; }
done

build() {
  local dir=$1
  mkdir -p "$dir/apps/api" "$dir/spec/wire"
  cat >"$dir/apps/api/openapi.json" <<'JSON'
{
  "paths": {"/v1/albums": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/AlbumDTO"}}}}}}}},
  "components": {"schemas": {"AlbumDTO": {"type": "object", "properties": {
    "title": {"type": "string", "description": "the album title"},
    "track_count": {"type": "integer"},
    "year": {"type": ["integer", "null"]},
    "checksum": {"type": "string"}
  }}}}
}
JSON
  cat >"$dir/spec/wire/usage.json" <<'JSON'
{
  "AlbumDTO.title": {},
  "AlbumDTO.track_count": {},
  "AlbumDTO.year": {"absent": {"web": "the web album card shows no year yet"}},
  "AlbumDTO.checksum": {"absent": {"expo": "expo never verifies a download", "ios": "ios never verifies a download"}}
}
JSON
  local app
  for app in web expo; do
    mkdir -p "$dir/apps/$app"
    ln -s "$repo/apps/$app/node_modules" "$dir/apps/$app/node_modules"
    printf '{"name": "%s"}\n' "$app" >"$dir/apps/$app/package.json"
    cat >"$dir/apps/$app/tsconfig.json" <<'JSON'
{"compilerOptions": {"strict": true, "target": "ES2022", "module": "ESNext", "moduleResolution": "bundler", "noEmit": true, "skipLibCheck": true, "types": []}, "include": ["src"]}
JSON
  done

  local web=$dir/apps/web/src/features/album
  mkdir -p "$web/core" "$web/adapters/http" "$web/view" "$web/__tests__"
  cat >"$web/core/types.ts" <<'TS'
export interface Album {
  readonly title: string;
  readonly trackCount: number;
}
TS
  cat >"$web/adapters/http/albumDecode.ts" <<'TS'
import type { Album } from '../../core/types';

type Fields = Readonly<Record<string, unknown>>;

function fieldsOf(value: unknown): Fields {
  if (typeof value !== 'object' || value === null) throw new Error('not an object');
  return value as Fields;
}

export function parseAlbum(value: unknown): Album {
  const fields = fieldsOf(value);
  if (fields.checksum === '') throw new Error('empty checksum');
  const title = String(fields.title);
  return { title, trackCount: Number(fields.track_count) };
}
TS
  cat >"$web/view/Card.ts" <<'TS'
import type { Album } from '../core/types';

export const line = (album: Album): string => `${album.title} ${album.trackCount}`;
TS
  cat >"$web/__tests__/card.test.ts" <<'TS'
import type { Album } from '../core/types';

export const total = (album: Album): number => album.trackCount;
TS

  local expo=$dir/apps/expo/src
  mkdir -p "$expo/shared/wire/core" "$expo/features/album" "$expo/features/album/__tests__"
  cat >"$expo/shared/wire/core/wire.generated.ts" <<'TS'
export interface components {
  schemas: {
    AlbumDTO: {
      checksum: string;
      title: string;
      track_count: number;
      year: number | null;
    };
  };
}
TS
  cat >"$expo/features/album/card.ts" <<'TS'
import type { components } from '../../shared/wire/core/wire.generated';

type Album = components['schemas']['AlbumDTO'];

export const line = (album: Album): string => `${album.title} ${album.track_count} ${album.year}`;
TS
  printf 'import type { components } from "../../../shared/wire/core/wire.generated";\nexport const c = (a: components["schemas"]["AlbumDTO"]) => a.checksum;\n' >"$expo/features/album/__tests__/card.test.ts"

  local gen=$dir/apps/ios/AltuneKit/Sources/AltuneAPI/Generated
  mkdir -p "$gen" "$dir/apps/ios/Altune" "$dir/apps/ios/AltuneKit/Tests"
  cat >"$gen/Types+Components+Schemas.swift" <<'SWIFT'
public enum Components {
    public enum Schemas {
        public struct AlbumDTO: Codable, Hashable, Sendable {
            public var checksum: Swift.String
            public var releaseYear: Swift.Int?
            public var title: Swift.String
            public var trackCount: Swift.Int
            public enum CodingKeys: String, CodingKey {
                case checksum
                case releaseYear = "year"
                case title
                case trackCount = "track_count"
            }
        }
    }
}
SWIFT
  cat >"$dir/apps/ios/Altune/Card.swift" <<'SWIFT'
func line(album: Components.Schemas.AlbumDTO) -> String {
    "\(album.title) \(album.trackCount) \(album.releaseYear ?? 0)"
}
SWIFT
  printf 'func c(a: Components.Schemas.AlbumDTO) -> String { a.checksum }\n' >"$dir/apps/ios/AltuneKit/Tests/CardTests.swift"
}

build "$work/base"

tree() {
  cp -a "$work/base" "$work/$1"
  echo "$work/$1"
}

edit_json() {
  node -e '
    const fs = require("node:fs");
    const [file, body] = process.argv.slice(1);
    const data = JSON.parse(fs.readFileSync(file, "utf8"));
    new Function("data", body)(data);
    fs.writeFileSync(file, JSON.stringify(data));
  ' "$1" "$2"
}

catalog() { edit_json "$1/spec/wire/usage.json" "$2"; }

start() {
  local name=$1 dir=$2
  shift 2
  while [ "$(jobs -rp | wc -l)" -ge "$limit" ]; do wait -n || true; done
  (
    code=0
    node "$script" --root "$dir" "$@" >"$work/$name.out" 2>&1 || code=$?
    echo "$code" >"$work/$name.code"
  ) &
}

expect() {
  local name=$1 want=$2 desc=$3 pattern=${4:-}
  local code out
  code=$(cat "$work/$name.code")
  out=$(cat "$work/$name.out")
  [ "$code" = "$want" ] || { fail "$desc: want exit $want, got $code: $out"; return; }
  [ -z "$pattern" ] || grep -qF -- "$pattern" <<<"$out" || fail "$desc: output lacks '$pattern': $out"
}

start base "$work/base" --triage "$work/base.tsv"

t=$(tree no-entry); catalog "$t" 'delete data["AlbumDTO.title"]'; start no-entry "$t"
t=$(tree unknown); catalog "$t" 'data["AlbumDTO.gone"] = {}'; start unknown "$t"
t=$(tree missing-absent); catalog "$t" 'data["AlbumDTO.year"] = {}'; start missing-absent "$t"
t=$(tree stale); catalog "$t" 'data["AlbumDTO.title"] = {absent: {web: "the web title is shown in the card"}}'; start stale "$t"
t=$(tree stale-expo); catalog "$t" 'data["AlbumDTO.year"].absent.expo = "expo shows the year on its card"'; start stale-expo "$t"
t=$(tree every-client)
edit_json "$t/apps/api/openapi.json" 'data.components.schemas.AlbumDTO.properties.dead = {type: "string"}'
catalog "$t" 'data["AlbumDTO.dead"] = {absent: {web: "no web screen needs it", expo: "no expo screen needs it", ios: "no ios screen needs it"}}'
start every-client "$t"
t=$(tree why-todo); catalog "$t" 'data["AlbumDTO.year"].absent.web = "todo"'; start why-todo "$t"
t=$(tree why-later); catalog "$t" 'data["AlbumDTO.year"].absent.web = "TBD, todo, later..."'; start why-later "$t"
t=$(tree why-short); catalog "$t" 'data["AlbumDTO.year"].absent.web = "no screen yet"'; start why-short "$t"
t=$(tree why-empty); catalog "$t" 'data["AlbumDTO.year"].absent.web = ""'; start why-empty "$t"
t=$(tree why-edge); catalog "$t" 'data["AlbumDTO.year"].absent.web = "fifteen letters"'; start why-edge "$t"
t=$(tree bad-client); catalog "$t" 'data["AlbumDTO.year"].absent.desktop = "a desktop client does not exist"'; start bad-client "$t"
t=$(tree bad-shape); catalog "$t" 'data["AlbumDTO.title"] = {note: "x"}'; start bad-shape "$t"
t=$(tree bad-json); printf '{not json' >"$t/spec/wire/usage.json"; start bad-json "$t"

t=$(tree hop-unread)
printf "import type { Album } from '../core/types';\n\nexport const line = (album: Album): string => album.title;\n" >"$t/apps/web/src/features/album/view/Card.ts"
start hop-unread "$t"
t=$(tree hop-by-core-rule)
printf "import type { Album } from '../core/types';\n\nexport const line = (album: Album): string => String(album.trackCount);\n" >"$t/apps/web/src/features/album/core/rule.ts"
printf "import type { Album } from '../core/types';\n\nexport const line = (album: Album): string => album.title;\n" >"$t/apps/web/src/features/album/view/Card.ts"
start hop-by-core-rule "$t"
t=$(tree branch-only)
printf "import type { Album } from '../../core/types';\n\ntype Fields = Readonly<Record<string, unknown>>;\n\nexport function parseAlbum(fields: Fields): Album {\n  return { title: String(fields.title), trackCount: Number(fields.track_count) };\n}\n" >"$t/apps/web/src/features/album/adapters/http/albumDecode.ts"
start branch-only "$t"
t=$(tree expo-test-only)
printf 'export const line = (title: string): string => title;\n' >"$t/apps/expo/src/features/album/card.ts"
printf 'import type { components } from "../../../shared/wire/core/wire.generated";\nexport const c = (a: components["schemas"]["AlbumDTO"]) => a.track_count;\n' >"$t/apps/expo/src/features/album/__tests__/card.test.ts"
start expo-test-only "$t"
t=$(tree ios-test-only)
printf 'func line(title: String) -> String { title }\n' >"$t/apps/ios/Altune/Card.swift"
printf 'func c(a: Components.Schemas.AlbumDTO) -> Int { a.trackCount }\n' >"$t/apps/ios/AltuneKit/Tests/CardTests.swift"
start ios-test-only "$t"
t=$(tree ios-wire-name)
printf 'func line(album: Components.Schemas.AlbumDTO) -> String {\n    "\\(album.title) \\(album.trackCount) \\(album.year ?? 0)"\n}\n' >"$t/apps/ios/Altune/Card.swift"
start ios-wire-name "$t"

wait

expect base 0 "a tree where every field is used or declared absent passes" "4 response fields"
grep -qF "web: used 3, not-decoded 1" "$work/base.out" || fail "the report counts web statuses: $(cat "$work/base.out")"
expect no-entry 1 "a field with no entry fails" "AlbumDTO.title: no entry in spec/wire/usage.json"
expect unknown 1 "an entry for a field the spec lacks fails" "AlbumDTO.gone: the spec has no such response field"
expect missing-absent 1 "a client that does not use a field and does not declare it fails" "AlbumDTO.year: web does not use it (not-decoded)"
expect stale 1 "an absent declaration for a field the client uses fails" "AlbumDTO.title: web uses it, so absent.web is stale"
expect stale-expo 1 "a stale absent on expo fails" "AlbumDTO.year: expo uses it, so absent.expo is stale"
expect every-client 1 "a field absent on every client fails" "AlbumDTO.dead: absent on every client; the server should stop sending it"
expect why-todo 1 "a todo reason fails" "AlbumDTO.year: absent.web has no real reason"
expect why-later 1 "a later reason fails" "AlbumDTO.year: absent.web has no real reason"
expect why-short 1 "a reason under 15 characters fails" "AlbumDTO.year: absent.web has no real reason"
expect why-empty 1 "an empty reason fails" "AlbumDTO.year: absent.web has no real reason"
expect why-edge 0 "a reason of 15 characters passes"
expect bad-client 1 "an absent for an unknown client fails" "absent.desktop is not a client"
expect bad-shape 1 "an unknown entry field fails" 'unknown field "note"'
expect bad-json 2 "an unreadable catalog stops the run" "not valid JSON"

expect hop-unread 1 "a field decoded into a core property no view reads fails" "AlbumDTO.track_count: web does not use it (decoded-unused)"
expect hop-by-core-rule 0 "a field read only by a core rule passes"
expect branch-only 1 "a field the decoder no longer reads is not decoded (the base tree's checksum, read only in a branch, counted as used)" "AlbumDTO.checksum: web does not use it (not-decoded)"
expect expo-test-only 1 "a field expo reads only in a test fails" "AlbumDTO.track_count: expo does not use it (unused)"
expect ios-test-only 1 "a field iOS reads only in a test fails" "AlbumDTO.track_count: ios does not use it (unused)"
expect ios-wire-name 1 "iOS reads the generated name, not the wire name" "AlbumDTO.year: ios does not use it (unused)"

row=$(grep -F "AlbumDTO.track_count" "$work/base.tsv" | cut -f1-4 | tr '\t' ' ')
[ "$row" = "AlbumDTO.track_count used used used" ] || fail "the triage file lists the statuses: $row"
row=$(grep -F "AlbumDTO.year" "$work/base.tsv" | cut -f1-4 | tr '\t' ' ')
[ "$row" = "AlbumDTO.year not-decoded used used" ] || fail "the triage file lists a not-decoded field: $row"
head -1 "$work/base.tsv" | grep -qxF "$(printf 'field\tweb\texpo\tios\tnote')" || fail "the triage file has a header"

[ "$failures" = 0 ] || { echo "$failures wire usage test(s) failed"; exit 1; }
echo "wire usage tests passed"
