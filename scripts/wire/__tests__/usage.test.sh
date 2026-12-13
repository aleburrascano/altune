#!/usr/bin/env bash
cd "$(dirname "$0")/../../.." || exit 1
repo=$PWD
script=$repo/scripts/wire/usage.mjs
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
failures=0
limit=${WIRE_TEST_JOBS:-4}

fail() { echo "FAIL $1"; failures=$((failures + 1)); }

[ -d "$repo/apps/web/node_modules/typescript" ] || { echo "usage.test: apps/web has no node_modules/typescript; run bash scripts/runner/worktree-deps.sh apps/web" >&2; exit 2; }

build() {
  local dir=$1
  mkdir -p "$dir/apps/api" "$dir/spec/wire" "$dir/spec/features"
  cat >"$dir/apps/api/openapi.json" <<'JSON'
{
  "paths": {
    "/v1/albums": {"get": {"responses": {
      "200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/AlbumDTO"}}}},
      "400": {"content": {"application/problem+json": {"schema": {"$ref": "#/components/schemas/ProblemDTO"}}}}
    }}},
    "/v1/events": {"get": {"responses": {"200": {"content": {"text/event-stream": {"schema": {"$ref": "#/components/schemas/TickFrame"}}}}}}},
    "/v1/covers": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/CoverDTO"}}}}}}},
    "/v1/jwks": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/KeyDTO"}}}}}}},
    "/observe/health": {"get": {"responses": {"200": {"content": {"application/json": {"schema": {"$ref": "#/components/schemas/HealthDTO"}}}}}}}
  },
  "components": {"schemas": {
    "AlbumDTO": {"type": "object", "required": ["title"], "properties": {
      "title": {"type": "string", "description": "the album title"},
      "track_count": {"type": "integer"},
      "year": {"type": ["integer", "null"]},
      "checksum": {"type": "string"}
    }},
    "ProblemDTO": {"type": "object", "properties": {"code": {"type": "string"}, "detail": {"type": "string"}, "hint": {"type": "string"}}},
    "TickFrame": {"type": "object", "properties": {"id": {"type": "string"}, "event": {"type": "string"}, "data": {"$ref": "#/components/schemas/TickData"}}},
    "TickData": {"type": "object", "properties": {"track_id": {"type": "string"}, "note": {"type": "string"}}},
    "CoverDTO": {"type": "object", "properties": {"url": {"type": "string"}}},
    "KeyDTO": {"type": "object", "properties": {"kid": {"type": "string"}}},
    "HealthDTO": {"type": "object", "properties": {"status": {"type": "string"}, "uptime": {"type": "integer"}}}
  }}
}
JSON
  printf '%s\n' '{"says": "see albums", "code": {"web": ["apps/web/src/features/album"], "ios": ["apps/ios/Altune"]}, "routes": [{"id": "GET /v1/albums"}]}' >"$dir/spec/features/album.json"
  printf '%s\n' '{"says": "see covers", "absent": {"ios": "the iOS app draws covers from the album artwork"}, "code": {"web": ["apps/web/src/features/album"]}, "routes": [{"id": "GET /v1/covers"}]}' >"$dir/spec/features/covers.json"
  printf '%s\n' '{"says": "third parties verify tokens", "absent": {"web": "only other servers call it", "ios": "only other servers call it"}, "code": {"server": ["apps/api/keys"]}, "routes": [{"id": "GET /v1/jwks"}]}' >"$dir/spec/features/keys.json"
  printf '%s\n' '{"says": "the operator sees health", "absent": {"web": "operators use the dashboard", "ios": "operators use the dashboard"}, "code": {"server": ["apps/api/overseer"]}, "routes": [{"id": "GET /observe/health"}]}' >"$dir/spec/features/observe.json"
  printf '%s\n' '{"says": "live changes", "absent": {"ios": "iOS reads the stream with its own opener"}, "code": {"web": ["apps/web/src/features/album"]}, "routes": [{"id": "GET /v1/events"}]}' >"$dir/spec/features/events.json"
  cat >"$dir/spec/wire/usage.json" <<'JSON'
{
  "AlbumDTO.year": {"absent": {"web": "the web album card shows no year yet"}},
  "AlbumDTO.checksum": {"absent": {"ios": "ios never verifies a download"}},
  "ProblemDTO.hint": {"absent": {"web": "the web shows the detail and never the hint"}}
}
JSON
  printf '{"web": {"ServerFrame": "*Frame"}}\n' >"$dir/spec/wire/readers.json"

  mkdir -p "$dir/apps/web"
  ln -s "$repo/apps/web/node_modules" "$dir/apps/web/node_modules"
  printf '{"name": "web"}\n' >"$dir/apps/web/package.json"
  cat >"$dir/apps/web/tsconfig.json" <<'JSON'
{"compilerOptions": {"strict": true, "target": "ES2022", "module": "ESNext", "moduleResolution": "bundler", "noEmit": true, "skipLibCheck": true, "types": []}, "include": ["src"]}
JSON
  local web=$dir/apps/web/src/features/album
  mkdir -p "$web/core" "$web/adapters/http" "$web/view" "$web/__tests__"
  cat >"$web/core/types.ts" <<'TS'
export interface Album {
  readonly title: string;
  readonly trackCount: number;
}

export interface Cover {
  readonly address: string;
}
TS
  cat >"$web/adapters/http/albumDecode.ts" <<'TS'
import type { Album, Cover } from '../../core/types';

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

export function parseCover(value: unknown): Cover {
  return { address: String(fieldsOf(value).url) };
}
TS
  cat >"$web/view/Card.ts" <<'TS'
import type { Album, Cover } from '../core/types';

export const line = (album: Album): string => `${album.title} ${album.trackCount}`;
export const image = (cover: Cover): string => cover.address;
TS
  cat >"$web/core/frames.ts" <<'TS'
export interface ServerFrame {
  readonly id: string;
  readonly event: string;
  readonly data: Readonly<Record<string, unknown>>;
}
TS
  cat >"$web/core/signal.ts" <<'TS'
import type { ServerFrame } from './frames';

export function signalOf(frame: ServerFrame): string {
  if (frame.event === 'tick') return `${String(frame.data.track_id)} ${String(frame.data.note)}`;
  return frame.id;
}
TS
  cat >"$web/core/failure.ts" <<'TS'
export class ApiFailure extends Error {
  readonly code: string | undefined;

  constructor(message: string, code: string | undefined) {
    super(message);
    this.code = code;
  }
}
TS
  cat >"$web/adapters/http/problem.ts" <<'TS'
import { ApiFailure } from '../../core/failure';

function textField(record: Readonly<Record<string, unknown>>, key: string): string | undefined {
  const value = record[key];
  return typeof value === 'string' ? value : undefined;
}

export function problemOf(body: Readonly<Record<string, unknown>>): ApiFailure {
  return new ApiFailure(textField(body, 'detail') ?? 'failed', textField(body, 'code'));
}
TS
  cat >"$web/view/Failure.ts" <<'TS'
import type { ApiFailure } from '../core/failure';

export const show = (failure: ApiFailure): string => `${failure.message} ${failure.code}`;
TS
  cat >"$web/__tests__/card.test.ts" <<'TS'
import type { Album } from '../core/types';

export const total = (album: Album): number => album.trackCount;
TS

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

func failure(problem: Components.Schemas.ProblemDTO) -> String {
    "\(problem.code) \(problem.detail) \(problem.hint)"
}
SWIFT
  printf 'func c(a: Components.Schemas.AlbumDTO) -> String { a.checksum }\n' >"$dir/apps/ios/AltuneKit/Tests/CardTests.swift"

  local goapi=$dir/apps/api/overseer/internal/adapters/goapi
  mkdir -p "$goapi" "$dir/apps/api/overseer/internal/service"
  cat >"$goapi/wire.generated.go" <<'GO'
package goapi

type HealthDTO struct {
	Status string `json:"status"`
	Uptime int64  `json:"uptime,omitempty"`
}
GO
  cat >"$dir/apps/api/overseer/internal/service/health.go" <<'GO'
package service

func healthy(h goapi.HealthDTO) bool { return h.Status == "ok" && h.Uptime > 0 }
GO
  mkdir -p "$dir/scripts/ops"
  printf '#!/usr/bin/env bash\ncurl -s "%s/observe/health" | jq -r ".status"\n' "\$base" >"$dir/scripts/ops/check.sh"
  printf 'package service\n\nfunc seen(h goapi.HealthDTO) string { return h.Status }\n' >"$dir/apps/api/overseer/internal/service/health_test.go"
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
feature() { edit_json "$1/spec/features/$2.json" "$3"; }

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

t=$(tree missing-absent); catalog "$t" 'delete data["AlbumDTO.year"]'; start missing-absent "$t"
t=$(tree unknown); catalog "$t" 'data["AlbumDTO.gone"] = {absent: {web: "a field the spec dropped"}}'; start unknown "$t"
t=$(tree stale); catalog "$t" 'data["AlbumDTO.title"] = {absent: {web: "the web title is shown in the card"}}'; start stale "$t"
t=$(tree stale-ios); catalog "$t" 'data["AlbumDTO.year"].absent.ios = "ios shows the year on its card"'; start stale-ios "$t"
t=$(tree no-consumer-entry); catalog "$t" 'data["KeyDTO.kid"] = {absent: {web: "web never calls the key route"}}'; start no-consumer-entry "$t"
t=$(tree non-consuming-client); catalog "$t" 'data["CoverDTO.url"] = {absent: {ios: "ios never calls the cover route"}}'; start non-consuming-client "$t"
t=$(tree every-client)
edit_json "$t/apps/api/openapi.json" 'data.components.schemas.AlbumDTO.properties.dead = {type: "string"}'
catalog "$t" 'data["AlbumDTO.dead"] = {absent: {web: "no web screen needs it", ios: "no ios screen needs it"}}'
start every-client "$t"
t=$(tree empty-entry); catalog "$t" 'data["AlbumDTO.title"] = {absent: {}}'; start empty-entry "$t"
t=$(tree why-todo); catalog "$t" 'data["AlbumDTO.year"].absent.web = "todo"'; start why-todo "$t"
t=$(tree why-later); catalog "$t" 'data["AlbumDTO.year"].absent.web = "TBD, todo, later..."'; start why-later "$t"
t=$(tree why-short); catalog "$t" 'data["AlbumDTO.year"].absent.web = "no screen yet"'; start why-short "$t"
t=$(tree why-empty); catalog "$t" 'data["AlbumDTO.year"].absent.web = ""'; start why-empty "$t"
t=$(tree why-edge); catalog "$t" 'data["AlbumDTO.year"].absent.web = "fifteen letters"'; start why-edge "$t"
t=$(tree bad-client); catalog "$t" 'data["AlbumDTO.year"].absent.desktop = "a desktop client does not exist"'; start bad-client "$t"
t=$(tree bad-shape); catalog "$t" 'data["AlbumDTO.title"] = {note: "x"}'; start bad-shape "$t"
t=$(tree bad-json); printf '{not json' >"$t/spec/wire/usage.json"; start bad-json "$t"

t=$(tree hop-unread)
printf "import type { Album, Cover } from '../core/types';\n\nexport const line = (album: Album): string => album.title;\nexport const image = (cover: Cover): string => cover.address;\n" >"$t/apps/web/src/features/album/view/Card.ts"
start hop-unread "$t"
t=$(tree hop-by-core-rule)
printf "import type { Album } from '../core/types';\n\nexport const line = (album: Album): string => String(album.trackCount);\n" >"$t/apps/web/src/features/album/core/rule.ts"
printf "import type { Album, Cover } from '../core/types';\n\nexport const line = (album: Album): string => album.title;\nexport const image = (cover: Cover): string => cover.address;\n" >"$t/apps/web/src/features/album/view/Card.ts"
start hop-by-core-rule "$t"
t=$(tree not-decoded)
printf "import type { Album } from '../../core/types';\n\ntype Fields = Readonly<Record<string, unknown>>;\n\nexport function parseAlbum(fields: Fields): Album {\n  return { title: String(fields.title), trackCount: Number(fields.track_count) };\n}\n" >"$t/apps/web/src/features/album/adapters/http/albumDecode.ts"
printf "import type { Album, Cover } from '../core/types';\n\nexport const line = (album: Album): string => \`\${album.title} \${album.trackCount}\`;\nexport const image = (cover: Cover): string => cover.address;\n" >"$t/apps/web/src/features/album/view/Card.ts"
start not-decoded "$t"
t=$(tree ios-test-only)
printf 'func line(title: String) -> String { title }\n' >"$t/apps/ios/Altune/Card.swift"
printf 'func c(a: Components.Schemas.AlbumDTO) -> Int { a.trackCount }\n' >"$t/apps/ios/AltuneKit/Tests/CardTests.swift"
start ios-test-only "$t"
t=$(tree ios-wire-name)
printf 'func line(album: Components.Schemas.AlbumDTO) -> String {\n    "\\(album.title) \\(album.trackCount) \\(album.year ?? 0)"\n}\n' >"$t/apps/ios/Altune/Card.swift"
start ios-wire-name "$t"

union() {
  local dir=$1 reads=$2
  edit_json "$dir/apps/api/openapi.json" '
    data.paths["/v1/choices"] = {get: {responses: {200: {content: {"application/json": {schema: {"\x24ref": "#/components/schemas/ChoiceDTO"}}}}}}};
    data.components.schemas.ChoiceDTO = {type: "object", properties: {label: {type: "string"}}};
  '
  printf '%s\n' '{"says": "choices", "absent": {"web": "the web app has no choices yet"}, "code": {"ios": ["apps/ios/Altune"]}, "routes": [{"id": "GET /v1/choices"}]}' >"$dir/spec/features/choices.json"
  cat >>"$dir/apps/ios/AltuneKit/Sources/AltuneAPI/Generated/Types+Components+Schemas.swift" <<'SWIFT'
extension Components.Schemas {
        public struct ChoiceDTO: Codable, Hashable, Sendable {
            public var label: Swift.String
            public enum CodingKeys: String, CodingKey {
                case label
            }
        }
        @frozen public enum PickDTO: Codable, Hashable, Sendable {
            case first(Components.Schemas.ChoiceDTO)
            public enum CodingKeys: String, CodingKey {
                case kind
            }
        }
}
SWIFT
  printf '%s\n' "func pick(value: Components.Schemas.PickDTO?) -> String {" "    switch value {" "    case .first(let choice):" "        return $reads" "    case nil:" "        return \"\"" "    }" "}" >"$dir/apps/ios/Altune/Pick.swift"
}

t=$(tree ios-union-variant)
union "$t" "choice.label"
start ios-union-variant "$t"
t=$(tree ios-union-variant-unread)
union "$t" "String(describing: choice)"
start ios-union-variant-unread "$t"

t=$(tree web-only-route-gets-ios)
feature "$t" covers 'delete data.absent; data.code.ios = ["apps/ios/Altune"]'
start web-only-route-gets-ios "$t"
t=$(tree route-excused-for-ios)
feature "$t" album 'data.routes[0].absent = {ios: "the iOS app has no album screen"}'
catalog "$t" 'delete data["AlbumDTO.checksum"]'
start route-excused-for-ios "$t"
t=$(tree legacy-route)
feature "$t" album 'data.routes[0].callers = ["expo"]'
catalog "$t" 'for (const key of Object.keys(data)) if (key.startsWith("AlbumDTO") || key.startsWith("ProblemDTO")) delete data[key]'
start legacy-route "$t"
t=$(tree route-gets-web)
feature "$t" keys 'delete data.absent.web'
feature "$t" keys 'data.code.web = ["apps/web/src/features/album"]'
start route-gets-web "$t"
t=$(tree overseer-unread)
printf 'package service\n\nfunc healthy(h goapi.HealthDTO) bool { return true }\n' >"$t/apps/api/overseer/internal/service/health.go"
start overseer-unread "$t"
t=$(tree overseer-stale)
catalog "$t" 'data["HealthDTO.status"] = {absent: {overseer: "the overseer ignores the status string"}}'
start overseer-stale "$t"

web=apps/web/src/features/album
t=$(tree frame-id-unused)
printf "import type { ServerFrame } from './frames';\n\nexport function signalOf(frame: ServerFrame): string {\n  if (frame.event === 'tick') return \`\${String(frame.data.track_id)} \${String(frame.data.note)}\`;\n  return 'none';\n}\n" >"$t/$web/core/signal.ts"
start frame-id-unused "$t"
t=$(tree frame-payload-unread)
printf "import type { ServerFrame } from './frames';\n\nexport function signalOf(frame: ServerFrame): string {\n  if (frame.event === 'tick') return String(frame.data.track_id);\n  return frame.id;\n}\n" >"$t/$web/core/signal.ts"
start frame-payload-unread "$t"
t=$(tree frame-payload-read-elsewhere)
printf "import type { ServerFrame } from './frames';\n\nexport function signalOf(frame: ServerFrame): string {\n  if (frame.event === 'tick') return String(frame.data.track_id);\n  return frame.id;\n}\n" >"$t/$web/core/signal.ts"
printf "export const noteOf = (record: Readonly<Record<string, unknown>>): string => String(record.note);\n" >"$t/$web/core/other.ts"
start frame-payload-read-elsewhere "$t"
t=$(tree ios-generated-format)
printf 'public enum Components {\n  public enum Schemas {\n    public struct AlbumDTO {\n      public enum CodingKeys: String, CodingKey {\n        case title\n      }\n    }\n  }\n}\n' >"$t/apps/ios/AltuneKit/Sources/AltuneAPI/Generated/Types+Components+Schemas.swift"
start ios-generated-format "$t"
t=$(tree overseer-generated-format)
printf 'package goapi\n\ntype HealthDTO struct { Status string }\n' >"$t/apps/api/overseer/internal/adapters/goapi/wire.generated.go"
start overseer-generated-format "$t"
t=$(tree readers-bad-type); printf '{"web": {"NoSuchFrame": "*Frame"}}\n' >"$t/spec/wire/readers.json"; start readers-bad-type "$t"
t=$(tree readers-absent); rm "$t/spec/wire/readers.json"; start readers-absent "$t"
t=$(tree error-code-unread)
printf "import type { ApiFailure } from '../core/failure';\n\nexport const show = (failure: ApiFailure): string => failure.message;\n" >"$t/$web/view/Failure.ts"
start error-code-unread "$t"
t=$(tree script-saves-field)
printf 'package service\n\nfunc healthy(h goapi.HealthDTO) bool { return true }\n' >"$t/apps/api/overseer/internal/service/health.go"
catalog "$t" 'data["HealthDTO.status"] = {absent: {overseer: "the overseer shows no health status yet"}}; data["HealthDTO.uptime"] = {absent: {overseer: "the overseer shows no uptime yet"}}'
start script-saves-field "$t"
t=$(tree script-only-in-tests)
printf 'package service\n\nfunc healthy(h goapi.HealthDTO) bool { return true }\n' >"$t/apps/api/overseer/internal/service/health.go"
catalog "$t" 'data["HealthDTO.status"] = {absent: {overseer: "the overseer shows no health status yet"}}'
mkdir -p "$t/scripts/ops/__tests__"; mv "$t/scripts/ops/check.sh" "$t/scripts/ops/__tests__/check.sh"
start script-only-in-tests "$t"
t=$(tree script-is-not-obliged); catalog "$t" 'data["HealthDTO.status"] = {absent: {ops: "the script reads only some fields"}}'; start script-is-not-obliged "$t"

shelf() {
  local dir=$1 calls=$2
  edit_json "$dir/apps/api/openapi.json" '
    const body = (name) => ({get: {responses: {200: {content: {"application/json": {schema: {"\u0024ref": "#/components/schemas/" + name}}}}}}});
    data.paths["/v1/singles"] = body("SingleDTO");
    data.paths["/v1/bundles"] = body("BundleDTO");
    data.components.schemas.SingleDTO = {type: "object", properties: {name: {type: "string"}, label: {type: "string"}, owner: {type: "string"}}};
    data.components.schemas.BundleDTO = {type: "object", properties: {name: {type: "string"}, label: {type: "string"}}};
  '
  printf '%s\n' '{"says": "shelves", "absent": {"ios": "the iOS app has no shelves yet"}, "code": {"web": ["apps/web/src/features/shelf"]}, "routes": [{"id": "GET /v1/singles"}, {"id": "GET /v1/bundles"}]}' >"$dir/spec/features/shelf.json"
  local shelf=$dir/apps/web/src/features/shelf
  mkdir -p "$shelf/core" "$shelf/adapters/http" "$shelf/view"
  printf 'export interface Shelf {\n  readonly name: string;\n  readonly label: string;\n  readonly owner: string;\n}\n' >"$shelf/core/types.ts"
  printf "import type { Shelf } from '../../core/types';\n\ntype Fields = Readonly<Record<string, unknown>>;\n\nexport function parseShelf(fields: Fields): Shelf {\n  return { name: String(fields.name), label: String(fields.label), owner: String(fields.owner) };\n}\n" >"$shelf/adapters/http/shelfDecode.ts"
  printf "import type { Shelf } from '../core/types';\n\nexport const line = (shelf: Shelf): string => \`\${shelf.name} \${shelf.label} \${shelf.owner}\`;\n" >"$shelf/view/Shelf.ts"
  printf "import { parseShelf } from './shelfDecode';\n\ndeclare function route(path: string): string;\ndeclare function send(path: string): Promise<Record<string, unknown>>;\n%b" "$calls" >"$shelf/adapters/http/shelfHttp.ts"
}

twin() {
  local dir=$1 like=$2
  edit_json "$dir/apps/api/openapi.json" '
    data.paths["/v1/pages"] = {get: {responses: {200: {content: {"application/json": {schema: {"\u0024ref": "#/components/schemas/PageDTO"}}}}}}};
    data.components.schemas.PageDTO = {type: "object", properties: {items: {type: "array", items: {type: "string"}}, total: {type: "integer"}}};
  '
  printf '%s\n' '{"says": "pages", "absent": {"ios": "the iOS app has no pages yet"}, "code": {"web": ["apps/web/src/features/pager"]}, "routes": [{"id": "GET /v1/pages"}]}' >"$dir/spec/features/pager.json"
  local pager=$dir/apps/web/src/features/pager
  mkdir -p "$pager/core" "$pager/adapters/http"
  printf 'export interface Page {\n  readonly items: readonly string[];\n  readonly total: number;\n}\n' >"$pager/core/types.ts"
  printf "import type { Page } from '../../core/types';\n\ntype Fields = Readonly<Record<string, unknown>>;\n\nexport function parsePage(fields: Fields): Page {\n  return { items: [String(fields.items)], total: Number(fields.total) };\n}\n" >"$pager/adapters/http/pagerDecode.ts"
  printf '%b' "$like" >"$pager/core/more.ts"
}

t=$(tree twin-read)
twin "$t" "interface PageLike {\n  readonly items: readonly unknown[];\n  readonly total: number;\n}\n\nexport const more = (last: PageLike): boolean => last.items.length < last.total;\n"
printf "import type { Page } from '../core/types';\n\nexport const next = (page: Page): number => page.items.length;\n" >"$t/apps/web/src/features/pager/core/use.ts"
start twin-read "$t"
t=$(tree twin-partial)
twin "$t" "interface PageLike {\n  readonly total: number;\n}\n\nexport const more = (last: PageLike): number => last.total;\n"
start twin-partial "$t"

dead() {
  local dir=$1 entry=$2
  edit_json "$dir/apps/api/openapi.json" 'data.components.schemas.AlbumDTO.properties.dead = {type: "string"}'
  catalog "$dir" "data[\"AlbumDTO.dead\"] = $entry"
}

t=$(tree pending-ok); catalog "$t" 'data["AlbumDTO.year"] = {pending: {web: "#12"}}'; start pending-ok "$t"
t=$(tree pending-stale); catalog "$t" 'data["AlbumDTO.title"] = {pending: {web: "#12"}}'; start pending-stale "$t"
t=$(tree pending-bad); catalog "$t" 'data["AlbumDTO.year"] = {pending: {web: "12"}}'; start pending-bad "$t"
t=$(tree pending-and-absent); catalog "$t" 'data["AlbumDTO.year"] = {pending: {web: "#12"}, absent: {web: "the web album card shows no year yet"}}'; start pending-and-absent "$t"
t=$(tree pending-everywhere); dead "$t" '{pending: {web: "#12", ios: "#13"}}'; start pending-everywhere "$t"
t=$(tree retire-ok); dead "$t" '{retire: "#9"}'; start retire-ok "$t"
t=$(tree retire-used); catalog "$t" 'data["AlbumDTO.title"] = {retire: "#9"}'; start retire-used "$t"
t=$(tree retire-bad); dead "$t" '{retire: "soon"}'; start retire-bad "$t"
t=$(tree keep-ok); dead "$t" '{keep: "an RFC 9457 member that a generic client expects"}'; start keep-ok "$t"
t=$(tree keep-used); catalog "$t" 'data["AlbumDTO.title"] = {keep: "an RFC 9457 member that a generic client expects"}'; start keep-used "$t"
t=$(tree keep-placeholder); dead "$t" '{keep: "todo"}'; start keep-placeholder "$t"
t=$(tree keep-and-absent); dead "$t" '{keep: "an RFC 9457 member that a generic client expects", absent: {web: "the web never shows it at all"}}'; start keep-and-absent "$t"
t=$(tree absent-everywhere-retire-hint); dead "$t" '{absent: {web: "no web screen needs it", ios: "no ios screen needs it"}}'; start absent-everywhere-retire-hint "$t"

t=$(tree route-shared-parser)
shelf "$t" "export const single = async () => parseShelf(await send(route('/v1/singles')));\nexport const bundle = async () => parseShelf(await send(route('/v1/bundles')));\n"
start route-shared-parser "$t"
t=$(tree route-one-schema)
shelf "$t" "export const single = async () => parseShelf(await send(route('/v1/singles')));\n"
start route-one-schema "$t"

twins() {
  local dir=$1
  edit_json "$dir/apps/api/openapi.json" '
    const ref = (name) => ({"\x24ref": "#/components/schemas/" + name});
    const body = (name) => ({get: {responses: {200: {content: {"application/json": {schema: ref(name)}}}}}});
    const list = (name) => ({type: "array", items: ref(name)});
    data.paths["/v1/lefts"] = body("LeftDTO");
    data.paths["/v1/rights"] = body("RightDTO");
    data.paths["/v1/crates"] = body("CrateDTO");
    data.components.schemas.LeftDTO = {type: "object", properties: {title: {type: "string"}, items: list("InnerDTO")}};
    data.components.schemas.RightDTO = {type: "object", properties: {title: {type: "string"}, items: list("OtherDTO")}};
    data.components.schemas.InnerDTO = {type: "object", properties: {label: {type: "string"}}};
    data.components.schemas.OtherDTO = {type: "object", properties: {label: {type: "string"}}};
    data.components.schemas.CrateDTO = {type: "object", properties: {items: list("LinkDTO"), mirrors: list("MirrorDTO")}};
    data.components.schemas.LinkDTO = {type: "object", properties: {provider: {type: "string"}, url: {type: "string"}}};
    data.components.schemas.MirrorDTO = {type: "object", properties: {provider: {type: "string"}, url: {type: "string"}}};
  '
  printf '%s\n' '{"says": "pairs", "absent": {"web": "the web has no pairs screen yet"}, "code": {"ios": ["apps/ios/Altune"]}, "routes": [{"id": "GET /v1/lefts"}, {"id": "GET /v1/rights"}]}' >"$dir/spec/features/pairs.json"
  printf '%s\n' '{"says": "crates", "absent": {"ios": "the iOS app has no crates yet"}, "code": {"web": ["apps/web/src/features/crate"]}, "routes": [{"id": "GET /v1/crates"}]}' >"$dir/spec/features/crates.json"
  local gen=$dir/apps/ios/AltuneKit/Sources/AltuneAPI/Generated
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
        public struct LeftDTO: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.InnerDTO]
            public var title: Swift.String
            public enum CodingKeys: String, CodingKey {
                case items
                case title
            }
        }
        public struct RightDTO: Codable, Hashable, Sendable {
            public var items: [Components.Schemas.OtherDTO]
            public var title: Swift.String
            public enum CodingKeys: String, CodingKey {
                case items
                case title
            }
        }
        public struct InnerDTO: Codable, Hashable, Sendable {
            public var label: Swift.String
            public enum CodingKeys: String, CodingKey {
                case label
            }
        }
        public struct OtherDTO: Codable, Hashable, Sendable {
            public var label: Swift.String
            public enum CodingKeys: String, CodingKey {
                case label
            }
        }
    }
}
SWIFT
  cat >"$dir/apps/ios/Altune/Pairs.swift" <<'SWIFT'
struct Row {
    let title: String
    let label: String
}

func show(row: Row) -> String { "\(row.title) \(row.label)" }

func left(wire: Components.Schemas.LeftDTO) -> [String] {
    [wire.title] + wire.items.map { $0.label }
}

func right(wire: Components.Schemas.RightDTO) -> Int { 1 }

extension Row {
    var shown: String { wire.title }
}
SWIFT
  local crate=$dir/apps/web/src/features/crate
  mkdir -p "$crate/core" "$crate/adapters/http"
  cat >"$crate/core/types.ts" <<'TS'
export interface Link {
  readonly provider: string;
  readonly url: string;
}

export interface Crate {
  readonly links: readonly Link[];
  readonly mirrors: number;
}

export const describe = (crate: Crate): string =>
  crate.links.map((link) => `${link.provider} ${link.url}`).join(', ') + String(crate.mirrors);
TS
  cat >"$crate/adapters/http/crateDecode.ts" <<'TS'
import type { Crate, Link } from '../../core/types';

type Fields = Readonly<Record<string, unknown>>;

function fieldsOf(value: unknown): Fields {
  if (typeof value !== 'object' || value === null) throw new Error('not an object');
  return value as Fields;
}

function listOf<T>(value: unknown, parse: (item: unknown) => T): readonly T[] {
  return Array.isArray(value) ? value.map(parse) : [];
}

function parseLink(value: unknown): Link {
  const fields = fieldsOf(value);
  return { provider: String(fields.provider), url: String(fields.url) };
}

export function parseCrate(value: unknown): Crate {
  const fields = fieldsOf(value);
  return {
    links: listOf(fields.items, parseLink),
    mirrors: listOf(fields.mirrors, (mirror) => mirror).length,
  };
}
TS
}

t=$(tree twin-schemas); twins "$t"; start twin-schemas "$t"
t=$(tree ios-decoder-reader); twins "$t"
cat >"$t/apps/ios/Altune/Refusal.swift" <<'SWIFT'
struct Refusal: Decodable {
    let title: String
}

func titleOf(body: Data) -> String? {
    (try? JSONDecoder().decode(Refusal.self, from: body))?.title
}
SWIFT
printf '{"web": {"ServerFrame": "*Frame"}, "ios": {"Refusal": "RightDTO"}}\n' >"$t/spec/wire/readers.json"
start ios-decoder-reader "$t"
t=$(tree ios-reader-bad-type); printf '{"ios": {"NoSuchStruct": "AlbumDTO"}}\n' >"$t/spec/wire/readers.json"; start ios-reader-bad-type "$t"
t=$(tree web-argument-position); twins "$t"
cat >"$t/apps/web/src/features/crate/adapters/http/crateDecode.ts" <<'TS'
import type { Crate, Link } from '../../core/types';

type Fields = Readonly<Record<string, unknown>>;

function fieldsOf(value: unknown): Fields {
  if (typeof value !== 'object' || value === null) throw new Error('not an object');
  return value as Fields;
}

function parseLink(value: unknown, extra: unknown): Link {
  const fields = fieldsOf(value);
  return { provider: String(fields.provider) + String(extra), url: String(fields.url) };
}

export function parseCrate(value: unknown): Crate {
  const fields = fieldsOf(value);
  return { links: [parseLink(fields.items, fields.mirrors)], mirrors: 0 };
}
TS
start web-argument-position "$t"

wait

expect base 0 "a tree where every consumer uses each field or declares it absent passes" "16 response fields, 1 of them on routes no client consumes"
for line in "web: 13 fields it consumes: used 11, not-decoded 2" "ios: 7 fields it consumes: used 6, unused 1" "overseer: 2 fields it consumes: used 2" "ops: 2 fields it consumes: used 1, unused 1"; do
  grep -qF "$line" "$work/base.out" || fail "the report counts statuses ('$line'): $(cat "$work/base.out")"
done
expect missing-absent 1 "a consuming client that does not use a field and does not declare it fails" "AlbumDTO.year: web does not use it (not-decoded) and the catalog does not declare it absent"
expect unknown 1 "an entry for a field the spec lacks fails" "AlbumDTO.gone: the spec has no such response field"
expect stale 1 "an absent declaration for a field the client uses fails" "AlbumDTO.title: web uses it, so absent.web is stale"
expect stale-ios 1 "a stale absent on ios fails" "AlbumDTO.year: ios uses it, so absent.ios is stale"
expect no-consumer-entry 1 "an entry for a field no client consumes fails" "KeyDTO.kid: no client consumes a route that returns it"
expect non-consuming-client 1 "an absent for a client that consumes no route returning the field fails" "CoverDTO.url: ios consumes no route that returns it"
expect every-client 1 "a field absent on every consuming client fails" "AlbumDTO.dead: absent on every client that consumes it (web, ios); retire it with"
expect empty-entry 1 "an entry that declares nothing fails" "AlbumDTO.title: absent declares nothing"
expect why-todo 1 "a todo reason fails" "AlbumDTO.year: absent.web has no real reason"
expect why-later 1 "a placeholder-only reason fails" "AlbumDTO.year: absent.web has no real reason"
expect why-short 1 "a reason under 15 characters fails" "AlbumDTO.year: absent.web has no real reason"
expect why-empty 1 "an empty reason fails" "AlbumDTO.year: absent.web has no real reason"
expect why-edge 0 "a reason of 15 characters passes"
expect bad-client 1 "an absent for an unknown client fails" "absent.desktop is not a client"
expect bad-shape 1 "an unknown entry field fails" 'unknown field "note"'
expect bad-json 2 "an unreadable catalog stops the run" "not valid JSON"

expect hop-unread 1 "a field decoded into a core property no view reads fails" "AlbumDTO.track_count: web does not use it (decoded-unused)"
expect hop-by-core-rule 0 "a field read only by a core rule passes"
expect not-decoded 1 "a field the decoder no longer reads is not decoded (the base checksum, read only in a branch, counted as used)" "AlbumDTO.checksum: web does not use it (not-decoded)"
expect ios-test-only 1 "a field iOS reads only in a test fails" "AlbumDTO.track_count: ios does not use it (unused)"
expect ios-wire-name 1 "iOS reads the generated name, not the wire name" "AlbumDTO.year: ios does not use it (unused)"
expect ios-union-variant 0 "a field read through a union case whose name differs from its schema counts as read"
expect ios-union-variant-unread 1 "a union case that binds a schema but never reads its field leaves the field unused" "ChoiceDTO.label: ios does not use it (unused)"

expect web-only-route-gets-ios 1 "a route consumed by web only asks nothing of iOS, until iOS consumes it" "CoverDTO.url: ios does not use it (unused)"
expect route-excused-for-ios 1 "a route a feature excuses iOS from leaves web its only consumer" "AlbumDTO.year: absent on every client that consumes it (web)"
grep -q "ios does not use" "$work/route-excused-for-ios.out" && fail "a route excused for iOS still asks iOS for its fields: $(cat "$work/route-excused-for-ios.out")"
expect legacy-route 0 "a route only expo calls asks nothing of web or iOS"
expect route-gets-web 1 "a route a client starts to consume asks that client for its fields" "KeyDTO.kid: web does not use it (not-decoded)"
expect overseer-unread 1 "a field the overseer never reads fails" "HealthDTO.status: overseer does not use it (unused)"
expect overseer-stale 1 "an absent for a field the overseer reads fails" "HealthDTO.status: overseer uses it, so absent.overseer is stale"

expect frame-id-unused 1 "a frame property no file outside the adapters reads is decoded but unused" "TickFrame.id: web does not use it (decoded-unused)"
expect frame-payload-unread 1 "a frame payload field no shared code reads is not decoded" "TickData.note: web does not use it (not-decoded)"
expect frame-payload-read-elsewhere 1 "a read of the same name on another record is not a frame read" "TickData.note: web does not use it (not-decoded)"
expect ios-generated-format 2 "a generated Swift file the reader cannot parse stops the run" "Types+Components+Schemas.swift has no CodingKeys table"
expect overseer-generated-format 2 "a generated Go file the reader cannot parse stops the run" "wire.generated.go has no struct fields with a json tag"
expect readers-bad-type 2 "a reader that names a type the app lacks stops the run" "names NoSuchFrame"
expect readers-absent 1 "without the reader declaration the frame is not decoded" "TickFrame.id: web does not use it (not-decoded)"
expect error-code-unread 1 "an error field decoded through a helper and a constructor into a property no view reads fails" "ProblemDTO.code: web does not use it (decoded-unused)"
expect script-saves-field 1 "a field an ops script reads is not one the server should stop sending" "HealthDTO.uptime: absent on every client that consumes it (overseer)"
grep -q "HealthDTO.status: absent on every" "$work/script-saves-field.out" && fail "a field an ops script reads was reported as one to stop sending: $(cat "$work/script-saves-field.out")"
expect script-only-in-tests 1 "a script under __tests__ is no consumer" "HealthDTO.status: absent on every client that consumes it (overseer)"
expect pending-ok 0 "a pending issue stands in for the declaration of a field a client will use"
expect pending-stale 1 "a pending for a field the client already uses is stale" "AlbumDTO.title: web uses it, so pending.web is stale"
expect pending-bad 1 "a pending that is not an issue number fails" 'AlbumDTO.year: pending.web must be an issue number like "#123"'
expect pending-and-absent 1 "a client cannot be both absent and pending" "AlbumDTO.year: web is both absent and pending"
expect pending-everywhere 0 "pending on every consumer is not a reason to stop sending the field"
expect retire-ok 0 "a retire replaces the stop-sending failure"
expect retire-used 1 "a retire for a field a client uses is stale" "AlbumDTO.title: web uses it, so retire is stale"
expect retire-bad 1 "a retire that is not an issue number fails" 'AlbumDTO.dead: retire must be an issue number like "#123"'
expect keep-ok 0 "a keep with a real reason passes"
expect keep-used 1 "a keep for a field a client uses is stale" "AlbumDTO.title: web uses it, so keep is stale"
expect keep-placeholder 1 "a keep with a placeholder reason fails" "AlbumDTO.dead: keep has no real reason"
expect keep-and-absent 1 "a keep covers every client and holds nothing else" "AlbumDTO.dead: keep covers every client"
expect absent-everywhere-retire-hint 1 "absent on every consumer says to retire it" 'retire it with "retire"'
expect twin-read 0 "a read on an interface with the same members counts for the decoded type"
expect twin-partial 1 "a read on an interface with fewer members does not" "PageDTO.total: web does not use it (decoded-unused)"
expect route-shared-parser 0 "a parser called for two routes gives its reads to both response schemas"
expect route-one-schema 1 "a schema whose route no decoder is called for is not decoded" "BundleDTO.name: web does not use it (not-decoded)"
expect twin-schemas 1 "two iOS schemas with the same field names: only the one whose type is read counts" "RightDTO.title: ios does not use it (unused)"
expect twin-schemas 1 "a read through a property type counts for the schema the property names, not for one with the same field" "OtherDTO.label: ios does not use it (unused)"
grep -qE "(LeftDTO|InnerDTO)\.[a-z]+: ios" "$work/twin-schemas.out" && fail "a field iOS reads through its own type was reported as unused: $(cat "$work/twin-schemas.out")"
expect twin-schemas 1 "two web schemas of one shape: only the one whose decoder is reached counts" "MirrorDTO.provider: web does not use it (not-decoded)"
grep -qE "(LinkDTO|CrateDTO)\.[a-z]+: web" "$work/twin-schemas.out" && fail "a field the web decodes was reported as unused: $(cat "$work/twin-schemas.out")"
grep -qF "RightDTO.title: ios does not use it" "$work/twin-schemas.out" || fail "a binding outlived its function body and counted for a later read: $(cat "$work/twin-schemas.out")"
expect ios-decoder-reader 1 "a hand-written Decodable named in readers.json reads the schema's fields" "OtherDTO.label: ios does not use it (unused)"
grep -qF "RightDTO.title: ios does not use it" "$work/ios-decoder-reader.out" && fail "a field a declared iOS decoder reads was reported as unused: $(cat "$work/ios-decoder-reader.out")"
expect ios-reader-bad-type 2 "an iOS reader that names a struct the app lacks stops the run" "declares no struct NoSuchStruct"
expect web-argument-position 1 "a parser called with two reads takes the one at its parameter" "MirrorDTO.provider: web does not use it (not-decoded)"
grep -qE "LinkDTO\.[a-z]+: web" "$work/web-argument-position.out" && fail "the parser's own argument was not attributed to its schema: $(cat "$work/web-argument-position.out")"
expect script-is-not-obliged 1 "an absent for the supplementary ops client is not a client declaration" "absent.ops is not a client"

row=$(grep -F "AlbumDTO.track_count" "$work/base.tsv" | cut -f1-5 | tr '\t' ' ')
[ "$row" = "AlbumDTO.track_count web,ios used used n/a" ] || fail "the triage file lists the consumers and statuses: $row"
row=$(grep -F "AlbumDTO.year" "$work/base.tsv" | cut -f1-5 | tr '\t' ' ')
[ "$row" = "AlbumDTO.year web,ios not-decoded used n/a" ] || fail "the triage file lists a not-decoded field: $row"
row=$(grep -F "KeyDTO.kid" "$work/base.tsv" | cut -f1-5 | tr '\t' ' ')
[ "$row" = "KeyDTO.kid none n/a n/a n/a" ] || fail "the triage file marks a field on a route nobody consumes: $row"
head -1 "$work/base.tsv" | grep -qxF "$(printf 'field\tconsumers\tweb\tios\toverseer\tops\tnote')" || fail "the triage file has a header"

[ "$failures" = 0 ] || { echo "$failures wire usage test(s) failed"; exit 1; }
echo "wire usage tests passed"
