#!/usr/bin/env bash
export name="workflow lint, actionlint over every workflow (CI's workflow-lint job runs it)"
export tiers="push"
export inputs=".github .gitea scripts/check/workflow-lint.sh"
export needs="git"
. "$(dirname "$0")/../lib.sh"
bash scripts/check/workflow-lint.sh
