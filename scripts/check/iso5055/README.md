Which ISO/IEC 5055 weaknesses (CWEs) the repo's lint tools cover, and the check that keeps the map true.

- `cwe-5055.csv`: every CWE of the four measures, with `languages` (`go`, `ts`, `swift`, or `none` when the weakness cannot arise in them, such as buffer overflows). The list is the CISQ one as MITRE publishes it in view CWE-1305 (https://cwe.mitre.org/data/definitions/1305.html, fetched 2026-12-09): 137 unique CWEs, where CISQ's slide deck says 138. The CISQ PDFs named in the task were unreachable (one URL answered 404, the blog host's TLS certificate has expired), and the check was not run against them.
- `map.csv`: one row per CWE, language and rule: `status` is `enabled` (the rule runs at zero violations) or `candidate` (the rule exists in the tool, is off, and fixing its findings is large); `basis` is `metadata` (the tool's own data names this CWE, such as gosec's `ruleToCWE` table) or `semantic` (judged from the rule's documentation, since most tools carry no CWE ids); `source` is the link or repo path that backs the row.
- `scripts/check/iso5055.mjs` (the `iso5055` check, push and ci tiers) fails when a CSV is malformed, an `enabled` row's rule is disabled or missing in its tool's config, a `candidate` rule is on (promote the row), or the lines and `## Gaps` below differ from what the map computes. `node scripts/check/iso5055.mjs --report` prints the four lines.

Tools read: golangci-lint (`apps/api/.golangci.strict.yml`), ESLint (`apps/web/eslint.config.js` only; `apps/expo` is not mapped), Biome (`biome.json`, linted on `apps/dashboard`, `scripts` and every project's `scripts` and `checks` folders), ast-grep (`tools/ast-grep/rules/`), SwiftLint (`apps/ios/.swiftlint.yml`, cross-checked with `swiftlint rules` when the pinned binary is installed), and the repo checks in `scripts/check/checks/` and each project's `checks/` folder (a map row names a project check by its project folder and file name, with no `checks/`).

A `ts` row counts as covered by the apps it is configured for: ESLint rules cover `apps/web`, Biome rules `apps/dashboard`, ast-grep rules the three TypeScript apps; the TypeScript in `apps/expo/src` gets only ast-grep. `secret-scan` (CWE-259, CWE-321, CWE-798) scans every commit as it comes in against main, not the files already in the tree.

The check reads each config as text, so it proves a rule is set to error and not switched off by the usual routes (revive `disabled`, gosec `excludes`, a catch-all golangci exclusion, a Biome override, a second ESLint setting); it does not resolve file scope (an ESLint `files` or `ignores` narrowing, a gosec `severity` or `confidence` filter, `nosec` settings). Those stay review items, and the tools' own zero-violation runs are the other half of the proof.

Applicability is decided by what the repo writes: Go, Swift and TypeScript are memory safe, the clients hold no SQL or XML, and nothing here uses inheritance hierarchies from C++ or Java, so those rows are `none`. A CWE counts as mapped only when every language it applies to has an enabled rule.

## Coverage

reliability: mapped 7, unmapped 38, n/a 28
maintainability: mapped 4, unmapped 20, n/a 4
security: mapped 9, unmapped 46, n/a 23
performance_efficiency: mapped 2, unmapped 14, n/a 2

## Gaps

Unmapped CWEs, with the cheapest cover. No new package is added by this change.

Rule exists and is off because the fix is large (a `candidate` row each):

- CWE-22, CWE-23, CWE-36 (go): gosec G304 (109 findings, 30 outside tests) and G703 (21); `G111` and `G305` are on. TypeScript and Swift path traversal have no rule.
- CWE-77, CWE-78, CWE-88 (go): gosec G702 (3, the `git` helper of three dev tools) and G204 (16). gosec's own table tags G107 with CWE-88, but G107 flags a variable URL, not argument injection, so it is on without a map row.
- CWE-194, CWE-195, CWE-196, CWE-197, CWE-681 (go): gosec G115 (16 integer conversions).
- CWE-704 (go): revive `unchecked-type-assertion` (about 60) or `forcetypeassert` (52).
- CWE-1064 (go): revive `argument-limit` (6); the Biome `useMaxParams` for the dashboard has 3.
- CWE-1080 (go): revive `file-length-limit`, 27 files over 1000 lines.
- CWE-1052 (go is covered): SwiftLint `no_magic_numbers` has 12.

An existing tool with a rule I did not measure (try it, then fix or list): CWE-732 (gosec G301, G302, G306 on file modes), CWE-456, CWE-457, CWE-908 (ESLint `no-use-before-define`), CWE-477 (`@typescript-eslint/no-deprecated`).

An ast-grep rule (pinned, reads Go, TypeScript and Swift, no package): CWE-369 (division by a non-constant), CWE-394 (status compared to a literal), CWE-404, CWE-772, CWE-775 (TypeScript and Swift handles opened and never closed), CWE-789 (`make` sized by input), CWE-99, CWE-434, CWE-606 (loop bound from input), CWE-624 (`new RegExp` of a variable), CWE-1046 (string `+=` in a loop), CWE-1050, CWE-1060 and CWE-1073 (a query inside a loop), CWE-1075 (`goto`), CWE-1095 (loop variable changed in the body), CWE-1077 (`==` on floats), CWE-835 (TypeScript and Swift `while true` with no exit), CWE-1088 (TypeScript `fetch` and Swift `URLSession` calls with no timeout or signal), CWE-1043, CWE-1084, CWE-1090, CWE-1048 (size and coupling counts per function or class, noisy).

A Swift or Go flag, no package: CWE-366, CWE-543, CWE-567, CWE-662, CWE-667, CWE-764, CWE-820, CWE-821, CWE-833, CWE-1058, CWE-1096 (Swift: turn on complete strict concurrency in `swift build`, which already fails on warnings; Go: run the tests with `-race`, which finds a race only where a test reaches it).

A new tool, which needs the owner's approval: CWE-1047 (a dependency-cycle checker such as dependency-cruiser or madge for npm, none for Swift), CWE-1041 for Swift (a clone detector such as jscpd), CWE-1049, CWE-1067, CWE-1089, CWE-1094 (query plans and index counts, so a SQL analyser such as sqlfluff or a script over `apps/api/migrations`).

No static rule fits, so each stays a review item until a probe is written: CWE-129, CWE-134, CWE-390, CWE-392, CWE-401 and CWE-502 for Swift; CWE-424, CWE-459, CWE-478, CWE-561 and CWE-1085 for Swift; CWE-665, CWE-672, CWE-682, CWE-758, CWE-778, CWE-783, CWE-407, CWE-1051, CWE-1054, CWE-1062, CWE-1074, CWE-1086.
