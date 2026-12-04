# Altune

Self-hosted music manager: discover music across providers, build a library you own, stream it. Solo + Claude, production-grade.

## Stack

- **Mobile:** Expo (React Native + TypeScript) — [`client/`](client/)
- **API:** Go, hexagonal modular monolith — [`services/go-api/`](services/go-api/)
- **Data:** Supabase Postgres (session-mode pooler) + Redis
- **Prod:** single OCI VM, Caddy in front, blue-green deploys from `main`

## Getting started

```bash
pnpm install                    # repo tooling: husky
pnpm dev:up                     # Postgres + Redis for local work
cd services/go-api
cp .env.example .env.development   # fill the blanks; every other setting has a default in config.go
go build -o ./tmp/api.exe ./cmd/api && ./tmp/api.exe

cd client && npm start
```

## Layout

```
.
├── client/              # Expo app; vertical slices under src/features/
├── apps/dashboard/      # overseer web UI (Vite and React), built into the overseer binary
├── services/go-api/     # Go API; hexagonal, deploy/ holds everything Docker; internal/overseer is the read-only ops dashboard over /observe/*, cmd/overseer its binary
├── services/supabase/   # Supabase auth config per tier and the script that checks it for drift
├── docs/                # durable docs: conventions, features, providers, diagrams, glossary (see docs/README.md)
├── scripts/             # repo tooling by job: check (the runner and its checks), release/{ios,ota,web}, runner (CI machine setup), ops
├── .gitea/workflows/    # all CI and deploys, on the self-hosted Gitea
└── .github/workflows/   # the iOS release only (needs a macOS runner); GitHub is otherwise a read mirror of main
```

**`client/` and `services/go-api/` are comment-free.** If code needs explaining, it gets renamed or split — durable rationale goes in `docs/`.

## Conventions

- PR titles: `type(scope): subject`, checked by `scripts/check/pr-shape.sh`
- One edited file: `bash scripts/check/check-file.sh <path>` runs the fast checks on it; the editor's post-edit hook calls it
- Go formatting: `bash services/go-api/scripts/guardrails.sh fmt` is the formatter of record — golangci-lint's bundled gofumpt, the exact formatter the CI gate enforces, across both Go modules. **Never run standalone `gofumpt -w`:** it splits stdlib from local imports while the gate wants a single alphabetical group (local `altune/...` first), so its output is rejected by CI.
- Domain vocabulary is fixed by [`docs/ubiquitous-language.md`](docs/ubiquitous-language.md) — "Song" is banned; the noun is `Track`
- Features are planned and tracked as Gitea issues — one ticket per unit of work, closed by its PR
