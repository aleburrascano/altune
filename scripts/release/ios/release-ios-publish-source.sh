#!/usr/bin/env bash

set -euo pipefail

VERSION=${VERSION:?VERSION is not set}
SOURCE_LABEL=${SOURCE_LABEL:-v$VERSION}

git config user.name "github-actions[bot]"
git config user.email "41898282+github-actions[bot]@users.noreply.github.com"
git worktree add wt altstore
cp apps.json wt/apps.json
cd wt
if git diff --quiet -- apps.json; then echo "apps.json unchanged"; exit 0; fi
git add apps.json
git commit -m "ci(release): altstore source ${SOURCE_LABEL}"
git push origin altstore
