`features` holds one JSON file per feature, named for the feature's id (`discover.json`). A file says what the feature lets a person do and which screens, routes, events, error codes, strings and cases it owns, so a check can tell when something a feature declares is missing, or when something exists that no feature owns.

The file name is the id, in lower-case kebab-case. `spec/catalog.config.json` is the one file that names repo paths, platforms and the sibling catalogs. `scripts/catalog` reads both.

## Fields

Only `says` and `code` are required. A missing key means none.

| Field | Shape | Meaning |
| --- | --- | --- |
| `says` | one line, at most 120 characters | what a person does with the feature, in the person's words |
| `absent` | `{ "web": "reason" }` | a platform the feature does not have by design, with the reason. A platform not listed is present |
| `code` | `{ "web": [dirs], "ios": [dirs], "server": [dirs] }` | the directories that implement the feature on each present platform |
| `screens` | screen names | claimed from `spec/events/catalog.json` |
| `routes` | `[{ "id": "GET /path" }]` | claimed from `apps/api/openapi.json`. `auth`, `rate` and `write` are accepted but fail the full check until `apispec` emits them. `"absent": { "web": "reason" }` on a route excuses one client from calling it, and cannot name both. `"callers": ["expo"]` marks a route only `apps/expo` calls, the way the event catalog marks a legacy event: web and iOS are not checked for it, and it is deleted with Expo. It cannot also carry `absent` |
| `events` | event names | claimed only when the SLOs do not already derive the event to this feature |
| `errors` | codes or `prefix.*` | claimed only where the module that owns the namespace is shared |
| `strings` | key prefixes, or `{ "prefix", "platforms", "reason" }` | claimed from `packages/strings/en` |
| `cases` | files or folders | claimed from `spec/cases` and the Swift-only cases |
| `actions` | `[{ "id", "screen", "event", "absent" }]` | a user action and the one live event that records it. The id is `<feature>.<noun>.<verb>`. `absent` is optional, as on a route: `{ "web": "reason" }` for an action one client does not have by design. Every action needs a test tagged with its id on each platform that has it: on web an `it(` or `test(` title under the feature's web code containing `[<id>]`, on iOS a Swift Testing `@Test("... [<id>]")` display string under `apps/ios/AltuneKit/Tests` or `apps/ios/AltuneTests`. A tag in a comment, a `describe` or a plain string does not count |
| `server` | `tables`, `jobs`, `outbound`, `publishes`, `caches`, `config` | server facts, validated for shape; their wiring is checked once the Go facts program exists |

SLOs carry the link the other way: each SLO in `spec/slo` has `metadata.labels.feature: <id>`, and `slo-specs` fails an SLO whose label names no file here. Icons are derived from the code a feature lists.

## Owners

An item is owned in this order. A claim names it, else it is derived from another catalog (an event from the SLOs that name it, an error code from the module that owns its namespace, an SLO from its label, an icon from the code that draws it). A claim that the derivation already makes is redundant and fails. For strings, cases and error prefixes the longest matching claim wins, so a feature can narrow a prefix another feature holds.

## Kinds

Each kind of item has one adapter in `scripts/catalog/kinds`, named in `spec/catalog.config.json`: `scripts/catalog/kinds/screens.mjs`, `scripts/catalog/kinds/events.mjs`, `scripts/catalog/kinds/actions.mjs`, `scripts/catalog/kinds/routes.mjs`, `scripts/catalog/kinds/errors.mjs`, `scripts/catalog/kinds/strings.mjs`, `scripts/catalog/kinds/cases.mjs`, `scripts/catalog/kinds/slos.mjs` and `scripts/catalog/kinds/icons.mjs`.

## Checks

- `node scripts/catalog/cli.mjs --validate spec/features` checks that each file is well formed. It runs in CI.
- `node scripts/catalog/cli.mjs` checks that every declared name exists and is wired on each present platform, and that every screen, event, route, error code, string, case, SLO and icon has one owner. It runs in the push and ci tiers as the `catalog` check (`scripts/check/checks/catalog.sh`), at zero with no allowlist: an item with no owner, a declared name missing from its catalog, or a platform that does not wire an item fails the run.
- `node scripts/catalog/cli.mjs --report` prints what each feature still misses and exits 0. `--only <id>` and `--todo <id>` look at one feature.
- `node scripts/catalog/cli.mjs --draft <dir>` writes the files named in `scripts/catalog/draft.seed.json` and never overwrites one.

Exit codes: 0 pass, 1 a rule is broken, 2 a tree or tool could not be read, so nothing was checked.

## Must not

- Declare what is not true today. A platform that is missing a feature is not `absent`: leave its `code` empty and the check lists it.
- Repeat what a catalog already says, such as a screen's platforms.
