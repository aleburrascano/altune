#!/usr/bin/env bash
set -uo pipefail

script=$(cd "$(dirname "$0")/.." && pwd)/move-client.sh
parent=$(mktemp -d)
trap 'rm -rf "$parent"' EXIT
FAILURES=0

old=client
new=apps/ios

fail() {
    printf 'FAIL: %s\n      %s\n' "$CASE" "$1"
    FAILURES=$((FAILURES + 1))
}

write() {
    mkdir -p "$(dirname "$1")"
    cat >"$1"
}

commit() {
    git add -A
    git -c user.email=t@example.com -c user.name=t commit -q -m "$1"
}

make_repo() {
    REPO=$(mktemp -d -p "$parent")
    cd "$REPO" || exit 1
    git init -q -b main
    write "$old/package.json" <<<'{"name":"altune"}'
    write "$old/src/README.md" <<<"See $old/src/README.md and run npx jest in $old/."
    write "$old/scripts/genWireTypes.ts" <<<"const SPEC_URL = new URL('../../apps/api/openapi.json', import.meta.url);"
    write "$old/jest/wireSpec.ts" <<<"const SPEC_PATH = path.join(__dirname, '..', '..', 'apps', 'api', 'openapi.json');"
    write "$old/src/imports.ts" <<<"import { x } from '../react-dom/client';"
    write apps/api/openapi.json <<<'{}'
    write apps/api/shared/music/testdata/identity_old_client_golden.json <<<"{\"source\": \"$old/src/a.ts at an old commit\"}"
    write "$old/src/deep/x.ts" <<<"const p = '../../../../apps/api/openapi.json';"
    write docs/conventions/auth.md <<<"no SDK is a dependency of \`client\` or \`apps/dashboard\`."
    write "$old/eslint.config.test.js" <<<$'cwd: join(__dirname, \'..\'),\nassert.match(message, /client\\/src\\/README\\.md/);'
    write scripts/runner/__tests__/step-worktree.test.sh <<<"grep -q \"deps=. client\$\" \"\$work/out\""
    write README.md <<<'├── client/              # Expo app'
    write scripts/check/__tests__/client-mutate.test.sh <<<"bash \"\$real_client/../scripts/runner/worktree-deps.sh\" client"
    write .github/workflows/ci.yml <<<$'    working-directory: client\n    cache-dependency-path: client/package-lock.json'
    write .gitea/workflows/deploy.yml <<<"run: bash \"\$WT/scripts/runner/node-deps.sh\" client"
    write scripts/check/checks/lint.sh <<<$'export inputs="client apps/api/openapi.json"\nexport deps="client"\ncd client'
    write scripts/release/web/web-build.sh <<<$'cd "$WT/client"\ndist=$root/client/dist'
    write apps/dashboard/eslint.config.js <<<'import noComments from "../../client/eslint/rules/no-comments.js";'
    write apps/api/tools/go-http-client.txt <<<'tools/client/index and go-http-client/1.1 and react-dom/client stay'
    write docs/design-review/dated.md <<<"the old layout was $old/src/README.md"
    commit base
}

run() {
    out=$(bash "$script" 2>&1)
    RC=$?
}

CASE="a dirty tree fails loudly and changes nothing"
make_repo
echo scratch >untracked.txt
before=$(git status --porcelain | sort | tr '\n' '|')
run
[ "$RC" = 1 ] || fail "expected exit 1, got $RC: $out"
grep -q 'not clean' <<<"$out" || fail "the message should say the tree is not clean: $out"
[ -d "$old" ] && [ ! -e "$new" ] || fail "a refused run must leave the folders alone"
[ "$(git status --porcelain | sort | tr '\n' '|')" = "$before" ] || fail "a refused run changed the tree"

CASE="a target that already exists is refused"
make_repo
write "$new/keep.txt" <<<"x"
commit target
run
[ "$RC" = 1 ] || fail "expected exit 1, got $RC: $out"
grep -q 'already exists' <<<"$out" || fail "the message should name the clash: $out"
[ -d "$old" ] || fail "a refused run must leave the folders alone"

CASE="a clean tree is moved and every path that names the old place is rewritten"
make_repo
run
[ "$RC" = 0 ] || fail "expected exit 0, got $RC: $out"
[ -f "$new/package.json" ] && [ ! -e "$old" ] || fail "the folder should have moved to $new"
grep -q "See apps/ios/src/README.md and run npx jest in apps/ios/." "$new/src/README.md" || fail "a doc inside should be rewritten: $(cat "$new/src/README.md")"
grep -q "'../../api/openapi.json'" "$new/scripts/genWireTypes.ts" || fail "a URL out of the folder should lose apps/: $(cat "$new/scripts/genWireTypes.ts")"
grep -q "'..', '..', 'api', 'openapi.json'" "$new/jest/wireSpec.ts" || fail "a joined path out of the folder should lose apps: $(cat "$new/jest/wireSpec.ts")"
grep -qF 'deps=. apps/ios$' scripts/runner/__tests__/step-worktree.test.sh || fail "a runner test's deps line should be rewritten"
grep -qF '/apps\/ios\/src\/README\.md/' "$new/eslint.config.test.js" || fail "an escaped path in a regex should be rewritten: $(cat "$new/eslint.config.test.js")"
grep -qF "cwd: join(__dirname, '..', '..')," "$new/eslint.config.test.js" || fail "a test that starts at the repo root should climb one more level: $(cat "$new/eslint.config.test.js")"
grep -qF "'../../../../apps/api/openapi.json'" "$new/src/deep/x.ts" || fail "a path out of a deeper file must not be touched"
grep -qF "$old/src/a.ts at an old commit" apps/api/shared/music/testdata/identity_old_client_golden.json || fail "a golden file that records history must stay as written"
grep -qF "dependency of \`apps/ios\` or" docs/conventions/auth.md || fail "a bare folder name in backticks should be rewritten: $(cat docs/conventions/auth.md)"
grep -q "react-dom/client" "$new/src/imports.ts" || fail "an import of a package named client must stay"
grep -q 'working-directory: apps/ios' .github/workflows/ci.yml || fail "a workflow directory should be rewritten"
grep -q 'cache-dependency-path: apps/ios/package-lock.json' .github/workflows/ci.yml || fail "a workflow path should be rewritten"
grep -q 'node-deps.sh" apps/ios' .gitea/workflows/deploy.yml || fail "the node-deps argument should be rewritten"
grep -qx 'export inputs="apps/ios apps/api/openapi.json"' scripts/check/checks/lint.sh || fail "a check's inputs should be rewritten: $(cat scripts/check/checks/lint.sh)"
grep -qx 'export deps="apps/ios"' scripts/check/checks/lint.sh || fail "a check's deps should be rewritten"
grep -qx 'cd apps/ios' scripts/check/checks/lint.sh || fail "a cd should be rewritten"
grep -qx "cd \"\$WT/apps/ios\"" scripts/release/web/web-build.sh || fail "a variable path should be rewritten: $(cat scripts/release/web/web-build.sh)"
grep -qx "dist=\$root/apps/ios/dist" scripts/release/web/web-build.sh || fail "a variable path should be rewritten"
grep -q '"../ios/eslint/rules/no-comments.js"' apps/dashboard/eslint.config.js || fail "a relative import from a sibling app should be rewritten: $(cat apps/dashboard/eslint.config.js)"
grep -qx '├── apps/ios/            # Expo app' README.md || fail "the layout tree should keep its comment column: $(cat README.md)"
grep -q 'real_client/../../scripts/runner' scripts/check/__tests__/client-mutate.test.sh || fail "a path up from the folder should gain a level: $(cat scripts/check/__tests__/client-mutate.test.sh)"
grep -q 'tools/client/index and go-http-client/1.1 and react-dom/client stay' apps/api/tools/go-http-client.txt || fail "other things named client must stay"
grep -q "$old/src/README.md" docs/design-review/dated.md || fail "a dated design review must stay as written"
[ -z "$(git diff --name-only)" ] || fail "everything should be staged: $(git diff --name-only)"

CASE="a second run is a no-op"
before=$(git write-tree)
run
[ "$RC" = 0 ] || fail "expected exit 0, got $RC: $out"
grep -q 'already moved' <<<"$out" || fail "the message should say it is already moved: $out"
[ "$(git write-tree)" = "$before" ] && [ -z "$(git diff --name-only)" ] || fail "a second run changed the tree"

CASE="a path added after the move is rewritten by a rerun on a committed tree"
commit moved
write docs/late.md <<<"run bash $old/deploy/web-release.sh"
commit late
run
[ "$RC" = 0 ] || fail "expected exit 0, got $RC: $out"
grep -q 'bash apps/ios/deploy/web-release.sh' docs/late.md || fail "the late path should be rewritten: $(cat docs/late.md)"
run
grep -q 'already moved' <<<"$out" || fail "the rerun after the late path should be a no-op: $out"

[ "$FAILURES" = 0 ] || { echo "move-client.test.sh: $FAILURES failure(s)"; exit 1; }
echo "move-client.test.sh: all cases passed"
