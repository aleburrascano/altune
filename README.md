# Altune

Self-hosted music manager: discover music across providers, build a library you own, stream it. Solo + Claude, production-grade.

## Stack

- **Web:** React, TypeScript and Vite — [`apps/web/`](apps/web/)
- **iOS:** SwiftUI — [`apps/ios/`](apps/ios/)
- **API:** Go, hexagonal modular monolith — [`apps/api/`](apps/api/)
- **Data:** our own Postgres 17 (`altune-pg`, on the VM) + Redis; sign-in is go-api's own `auth` module (`/auth/v1`)
- **Prod:** single OCI VM, Caddy in front, blue-green deploys from `main`

## Getting started

```bash
pnpm install                    # repo tooling, and points git at the hooks in .husky
pnpm dev:up                     # Postgres + Redis for local work
cd apps/api
cp .env.example .env.development   # fill the blanks; every other setting has a default in config.go
go build -o ./tmp/api.exe ./cmd/api && ./tmp/api.exe

cd apps/web && npm run dev
```

## Layout

```
.
├── apps/web/            # web app (React and Vite); vertical slices under src/features/
├── apps/ios/            # native SwiftUI app (see apps/ios/README.md), checked on Linux and on a CI iOS simulator
├── apps/dashboard/      # overseer web UI (Vite and React), built into the overseer binary
├── apps/api/            # Go API, features at apps/api/<feature>; hexagonal, deploy/ holds everything Docker; overseer is the read-only ops dashboard over /observe/*, cmd/overseer its binary
├── docs/                # durable docs: features and provider notes (see docs/README.md)
├── scripts/             # repo tooling by job: check (the runner and its checks), release/{ios,web}, runner (CI machine setup), ops
├── .gitea/workflows/    # all CI and deploys, on the self-hosted Gitea
└── .github/workflows/   # the iOS release only (needs a macOS runner); GitHub is otherwise a read mirror of main
```

**`apps/web/`, `apps/dashboard/` and `apps/api/` are comment-free.** If code needs explaining, it gets renamed or split — durable rationale goes in `docs/`.

## Conventions

- PR titles: `type(scope): subject`, checked by `scripts/check/pr-shape.sh`
- One edited file: `bash scripts/check/check-file.sh <path>` runs the fast checks on it (format, comments, names, ast-grep); the editor's post-edit hook calls it. `--tier commit` adds the strict golangci-lint and eslint, as the commit hook runs them
- Go formatting: `bash apps/api/scripts/guardrails.sh fmt` is the formatter of record — golangci-lint's bundled gofumpt, the exact formatter the CI gate enforces, across both Go modules. **Never run standalone `gofumpt -w`:** it splits stdlib from local imports while the gate wants a single alphabetical group (local `altune/...` first), so its output is rejected by CI.
- The noun is `Track`, never "Song": the `no-banned-noun` eslint rule fails it in the app's source (the Go API has no such check)
- Features are planned and tracked as Gitea issues — one ticket per unit of work, closed by its PR
