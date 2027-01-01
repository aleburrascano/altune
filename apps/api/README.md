`go-api` is the backend of altune: feature modules and platform modules that all follow one shape.

This page holds every rule that applies to all modules, each next to its check. The checks run from `apps/api/checks/` and CI at zero, with no baseline, and read the folders, so a new module needs no config. A module is a folder of `apps/api` (or of `platform/`) with a door file `<name>.go`; `app` wires them, `shared/<x>` are shared packages, and `cmd`, `checks`, `deploy`, `migrations`, `scripts` and `_rules` are not modules.

### Commands, run from `apps/api`, each through `bash ~/.claude/bin/heavy.sh`
- Test one module: `go test -count=1 ./search/...`. One test, with its output: `go test -count=1 -v -run '^TestName$' ./search/...`. Build: `go build ./...`. Vet one module: `go vet ./search/...`. Check the module rules below: `go run ./scripts/lintdoors [--shape|--exports] .` and `go run ./scripts/lintarch .` To run the server, see "Getting started" in the root `README.md`.
- Every test that calls `shared/dbtest` needs Postgres. Without `INTEGRATION=1` it skips and the package still prints `ok`; `-v` shows `--- SKIP`. Run the database tests with `INTEGRATION=1 bash ~/.claude/bin/heavy.sh go test -count=1 ./search/...`. heavy.sh lends a migrated test database.
- CI runs `go test -race -shuffle=on -count=1` with `INTEGRATION=1` on the packages your change can affect, and on every package on main. From the repo root, `bash apps/api/scripts/test-shard.sh --plan gitea/main` prints them by shard, and `--packages './search ./playback'` runs the named ones as CI does. heavy.sh lends no database to this script, so set `DATABASE_URL` yourself.
- Lint and format the lines you changed, from the repo root: `bash scripts/check/check-file.sh --tier commit <file>` and `bash apps/api/scripts/guardrails.sh fmt`.
### Rule 1: one shape per module
The root holds only the door, `README.md`, `CLAUDE.md`, `diagrams.md` (drawn from the code by `apps/api/scripts/diagrams`, and `apps/api/checks/diagrams.sh` fails it when stale), `internal/`, an optional `<module>test/`, `<module>_test.go` and an optional `parts.json`, the vault's list of a big module's parts. Enforced by `lintdoors --shape`.

### Rule 2: one door file
`<module>.go` declares `New`, the few interfaces and value types others call, and nothing else. Enforced by `lintdoors --shape` and `lintdoors --exports` (every door name has an outside production caller).

### Rule 5: the inside imports nothing from adapters
`core/`, `shell/` and `ports/` import no adapter and no I/O package, and `core/` no logging. Enforced by `lintdoors --shape` and `depguard` (`layer`, `core-logging`).

### Rule 6: only the owner writes its tables
The owner of a table is the module whose `adapters/persistence/*_repo.go` writes it. A write by another module, a written table no repo file writes, a table a migration creates that no repo file writes, or one two modules' repos write fails. A table renamed by a migration keeps its owner. Reads of another module's table, and of a view such as `auth_user_ids`, are allowed and unchecked. A repo function with two or more write statements runs them in one `database.InTx`, or takes the `pgx.Tx` of the caller that does; the check counts the writes written in the function itself (a named query const once, a field or local that shares its name never), so independent batches (a prune) are split into one function each. A table kept only for a switch back may have no writer when `apps/api/scripts/lintarch/retiring.txt` names it with the ticket that stopped its writes (`search_models #4481`); a listed table that a repo writes again, or that a migration dropped, fails. Enforced by `lintarch`.

### Rule 7: one package per layer
`internal/` holds only `core` (the pure rules), `shell` (the steps that use them), `ports`, `contracttest`, `wiring`, `learning` (a module's offline fit and replay, which reads captures and writes model files, so it may do I/O and import adapters) and one `adapters/<outside system>` folder each; `wiring` builds the module from `Deps` (the adapters, the shell and the handler), the door's `New` calls it, and the door holds nothing else. When a module's `core/` or `shell/` grows past one screen of files, each slice of its job may get its own package folder inside that layer, one level deep; the layer stays the layer, so a slice never moves beside `core`, `shell` or `ports`, and a slice of `core` keeps every rule of `core`. Nothing else nests deeper except `testdata` and folders with no Go file (built assets). Enforced by `lintdoors --shape`. I/O always stays in an adapter folder, but a system's few lines that do no I/O (a name, a constant, a pure check) get no folder of their own: they live in `core` when pure, else in the one adapter that uses them, because a folder that holds only those adds a step for every reader. This covers outside systems only, not bridges or the folders Rule 10 requires, and when a system is small enough to merge is review.

### Rule 10: one file map
`core/errors.go`, `ports/ports.go`, `adapters/handler/{routes,dto,errors}.go`, and `adapters/persistence/<table>_repo.go` with a memory fake beside it. A `json:` tag lives only in an adapter (in the handler only in `dto.go`), so a domain type never goes on the wire, and `apierror` is imported only in the handler, so only `errors.go` maps errors to HTTP. In every module, `core/` and `dto.go` hold no `any` or `interface{}` value (a generic bound is not a value) and no id field (`...ID`, `...Id`) of a bare `string` or `int`, so every value has a named type. A module whose `core/provider.go` declares provider texts spells each only there: the one type for a music service, so a second type or a hand-spelled text fails. Enforced by `lintdoors --shape`; what a file holds is review.

### Rule 13: complete at construction
`New(Deps)` takes every dependency and setting, and a module reads no environment (`forbidigo`). Rule 19: a module takes its own part of the settings as a `Settings` in `Deps` and imports no `shared/config`; `app/internal/wiring/config.go` fills each part (`depguard` `module-config`). A pointer-receiver `With...` method fails, and so does a door `New` with inputs that takes anything but one `Deps` value after an optional context. Platform modules are held to the same rule. Enforced by `lintdoors --shape`.

### Rule 14: modules meet only in app's adapters
A module imports only itself and `shared` (`platform/outbound` is open to all). `app` and `cmd` import any door, a shared package imports no module, and outside a module only its door and `<module>test` are importable. A bridge `app/internal/adapters/<to>from<from>` serves the ports of `<to>` from `<from>`, translates types only, and passes a shared type whole. Enforced by `lintdoors`.

### Rules 15 and 16: context and errors
A context is never stored in a struct (`containedctx`); an error is wrapped once, where it crosses a door (`wrapcheck`) and logged once, at the edge, never logged and also returned (`_rules/errors.rules`). A handler reads a body, query value or path parameter only through `httpserver` (`_rules/boundary.rules`). All run from `.golangci.strict.yml`.

### Rule 18: no package-level mutable state
No package-level `var` that non-test code changes, and none holding a `sync` or `atomic` type, in every package of the module outside `testdata`, test support included. A token source, counter set or cache is built once in the composition root and passed in; a test builds its own. Enforced by `lintdoors --shape`, which misses a change through a method call.

### Rule 20: package names are one plain word
Lowercase, no underscore, never `util`, `common`, `helper` or `misc`. Enforced by `lintdoors --shape`.

### One home
Time, randomness, UUIDs, logs, correlation ids, metrics, child processes, panics, goroutines, detached contexts and outbound HTTP each have one home, and the lint message names it. Enforced by `forbidigo`, ruleguard (`_rules/`) and `depguard` in `.golangci.strict.yml`. Each ruleguard rule keeps a probe it must flag and a near miss it must not under `testdata/ruleguard/<rule>/probe` and `nearmiss` (`_rules/testdata`, or a package's own `testdata` when the rule names its internal types); `apps/api/scripts/ruleguard-selftest.sh` runs them in precheck and CI, so a rule that never loads fails. Give each `Match` branch its own probe file, since a file counts as flagged when any branch of its rule flags it.

### Collaborators and tests
A required collaborator is a constructor parameter the constructor refuses nil for; an optional one defaults to its `Noop`, and a `Noop*` exists only while production code uses it. Tests live in `package <name>_test`. Enforced by `cmd/collabcheck`, `apps/api/scripts/noop-reachable.sh` and `testpackage`. Both constructor idioms stay, each for its own job. A collaborator (a port, repo, client, clock, logger: anything with behaviour) comes in through `Deps` or a required constructor parameter, never an option func. An option func (`type XOption func(*x)`, `WithY(...)`) carries only an optional plain-value setting with a default (a number, duration, string or flag), or builds test data (`librarytest.Track`, `memory.NewResult`, `downloadtest`). `cmd/collabcheck` fails any func that returns an option func (`func(*x)`, or an `XOption`), or a `With*` builder, and has an interface or func parameter, variadic included, outside `_test.go` files and packages named `*test`; test builders that take a collaborator therefore live in a `<module>test` package. A collaborator passed as a concrete pointer is not seen by it.

### Rule 21: every module README opens with its one job
Line 1 says the job. A module README ends at 15 lines with a `## Must not` list of only that module's rules, each with its reason; this page ends at 60. Name a folder as `platform/<m>`, `shared/<m>` or `app/internal/adapters/<b>`: it must exist. Enforced by `lintdoors --shape`.

### Rule 23: app is the composition root and nothing else
`app` has the shape of every module (Rules 1, 2, 7, 13 and 21): the door `app.go` with `New(Deps)`, which `cmd` calls, and `internal/`. Its layers are `wiring` (builds every module in order), `jobs`, `server`, `shutdown` and `adapters/<to>from<from>` (the bridges), with no core, shell or ports since app decides nothing. Enforced by `lintdoors --shape`: any other file or folder fails.

### Rule 24: shared holds three kinds of package
Infrastructure, shared kernel and contracts. A `shared/<x>/README.md` is optional for self-evident packages; when present, line 1 opens with `Infrastructure:`, `Shared kernel:` or `Contracts:`. Enforced by `lintdoors --shape`.

### File layout
(1) A method lives in the file that declares its receiver type; a type whose methods do different jobs is split into two types, never spread over files (`lintlayout`). (2) A new file means a new reason to change, never a short function wanting a home. (3) Three or more non-test files in a folder sharing a name prefix (the text before the first `_`) are a sub-module: give them a package where the module rules allow one, or merge them, or name each file for what it does; a prefix equal to the folder name is a stutter, so drop it (`lintlayout`). (4) Test files mirror source files: `x_test.go` tests `x.go`. Enforced by `lintlayout` for 1 and 3; 2 and 4 are review.
