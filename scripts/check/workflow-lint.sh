#!/usr/bin/env bash
set -euo pipefail
usage="usage: workflow-lint.sh   runs actionlint over every workflow in .github/workflows and .gitea/workflows with .github/actionlint.yaml, from the repo root; CI's workflow-lint job and the push tier both run it. Exit 3 when actionlint is not installed (its pinned install is the workflow-lint job in .github/workflows/pr-checks.yml)"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
cd "$(git rev-parse --show-toplevel)"
bin=$(command -v actionlint || true)
[ -n "$bin" ] || bin=$(go env GOPATH 2>/dev/null || true)/bin/actionlint
[ -x "$bin" ] || { echo "workflow-lint: actionlint is not installed, so no workflow was checked. Install the version the workflow-lint job pins in .github/workflows/pr-checks.yml" >&2; exit 3; }
exec "$bin" -config-file .github/actionlint.yaml .github/workflows/*.yml .gitea/workflows/*.yml
