---
name: land
description: "Lands a finished change from a worktree branch as a merged PR that is green on its first push: rebase on main, let the push run the fast checks, review that exact head, open the PR with the report, watch CI to the merge. Use when a change is built and tested and the next step is a PR, or when a PR is red, stale against main, or its review no longer covers its head. Not for building or debugging the change, or for releasing to staging or prod."
argument-hint: "[issues the PR closes, e.g. #3716]"
---

# Land

A branch lands *green*: every check that can fail runs before the review, so the review approves the exact commit CI tests and the PR merges without another round. Run every command from the worktree root. When the branch already has an open PR, skip steps 3 and 5: review first and push with `update.sh`, as step 6 says.

## 1. Sync with main

```bash
bash ${CLAUDE_SKILL_DIR}/scripts/sync.sh
```

It refuses a dirty tree or the main branch, fetches `gitea/main` and rebases onto it. On a conflict it names the files: resolve each, `git add` it, `git rebase --continue`, and run it again.

Done when: it prints `land/sync: in sync with gitea/main`.

## 2. Prove the change on the rebased tree

Run only what no hook or CI job runs for you, through the machine's `heavy.sh` slot limiter when it has one:
- Go, in `apps/api/`: `INTEGRATION=1 go test` on the packages that touch the database. The push tier sets no `INTEGRATION`, so nothing else runs these tests before CI.
- Go, when the branch deletes Go code: `golangci-lint run` on the changed packages, because the commit hook lints only changed lines and the whole-module `apps/api/checks/lint.sh` runs only in CI (an unexported function left unused is first caught there), and `bash apps/api/scripts/deadcode.sh` from the repo root, because an exported function left unreachable is otherwise first caught in CI too.

Do not run the rest by hand. The commit hook runs the strict linters on the changed lines and the generated-output, layout and migration checks (`run.sh commit`). The pre-push hook runs the push tier: the narrowed Go tests (`apps/api/scripts/test-shard.sh --related`, which includes the wiring tests when a handler or DTO changed) and the narrowed jest (`--findRelatedTests`). The whole-tree lint, vet and typecheck, the Swift build and the full suites run once, in CI. See `scripts/check/README.md`, "Before you push".

Mutation testing is paused: do not run `apps/api/scripts/mutate.sh` or `apps/expo/scripts/mutate.sh`, except the expo mutate run the review gate asks for and a one-off the owner approved.

Run `go test` with no `-count` or `-shuffle`: either flag turns off Go's test cache. When a test fails, rerun only that test while you fix it (`go test -run '^TestName$' ./path/`), then the whole command once more.

Done when: the commands above that apply exit 0 on the rebased `HEAD`, or none applies.

## 3. Push

```bash
git push -u gitea HEAD
```

When the branch is already on gitea and step 1 rebased it, the plain push is refused: push with `git push --force-with-lease gitea HEAD`, which fails rather than overwrite a commit you have not fetched.

The pre-push hook runs the push tier (`scripts/check/run.sh push`) on a merge with main; a branch with no change beyond main fails its `pr-not-empty` check, as CI's would. Before the PR exists a branch push starts no CI, so a failure here costs one fix: fix it, commit, push again.

Done when: `git ls-remote gitea "refs/heads/$(git branch --show-current)"` prints `git rev-parse HEAD`.

## 4. Review the pushed head

Call the review agent in the foreground (`Agent`, `subagent_type: "review"`) with the goal (the issues and what the change promised, what is out of scope), the worktree path and the base `gitea/main`. Save its whole reply to a file in the scratch folder.

- Fix every blocker and every note you agree with. Each fix is a commit, then step 3 (or, once the PR is open, nothing: review the local head and push with step 6's `update.sh`), then this step again with the earlier report in the request.
- A note you leave gets one line in the PR summary saying why.
- On `redesign`, or the same blocker back after two fixes, stop and report it with the review: no fix on this branch reaches it.

A review survives a rebase. Review only reads the change, so a report whose `HEAD:` is the pre-rebase head still covers the rebased head when both make the same patch: `scripts/check/same-patch.sh` compares each head's diff from its own merge base with `gitea/main` (line numbers dropped, whitespace kept, unlike `git patch-id`), and `check-report.sh` and CI's `pr-reviewed-head.sh` both accept a match. Any other change fails the match and needs a new review: a commit added after the review, an edit, or a conflict resolution that changed the diff.

Done when: the saved report's `HEAD:` line is a prefix of `git rev-parse HEAD`, or `bash scripts/check/same-patch.sh gitea/main <the HEAD: sha> HEAD` exits 0, and its last line is `VERDICT: approve`.

## 5. Open the PR

Write the summary to a file in the scratch folder: what changed and why, the evidence: step 2's output when it ran, and the pre-push hook's green push-tier line, `Closes #<n>` for each issue it finishes, and any `API-Break:` reason. Gitea closes an issue on any closing word before `#n`, mid-sentence too (`closes: #n`), so write `Refs #<n>` for an issue that still has unticked `- [ ]` rows: `pr-shape` refuses a closing word that names one. For each `## Done when` bullet in a closed issue add a line `DONE-WHEN: <bullet> → <file>::<test>`; when an issue is `risk` or `complexity:deep` add a `## Coverage` section. Then build and check the body, and open the PR with a conventional title that has a scope (`refactor(player): ...`), the same title for both commands:

```bash
bash ${CLAUDE_SKILL_DIR}/scripts/pr-body.sh <summary file> <report file> <body file> "<type(scope): what>"
forge pr create --base main --title "<type(scope): what>" --body-file <body file>
```

`pr-body.sh` first runs `main-green.sh`: while an open issue titled `main red: ...` exists (the GitHub bridge opens it when `pr-checks` fails on main's head and closes it when main is green again), no PR opens unless its summary says `Closes #<that issue>`, so the next PR fixes main. It also fails unless the report covers the pushed `HEAD`, ends `VERDICT: approve` and holds no code fence (CI reads the report as plain lines). It then runs CI's `scripts/check/pr-shape.sh --draft` on the title, the body and the branch diff, so a missing `DONE-WHEN:` line, a missing `## Coverage` or a bad title fails here, writes no body file and costs no CI run. `forge pr create` turns on auto-merge with a merge commit, which keeps `API-Break:` trailers.

Done when: `bash scripts/check/pr-reviewed-head.sh <n>` passes.

## 6. Watch CI to the merge

Run `forge pr checks <n> --watch --fail-fast` in the background and wait for its notification.

- **Main moved and the PR needs only a rebase:** run step 1 and push with `update.sh`; the existing report still covers the rebased head when `same-patch.sh` matches, so no new review is needed. `update.sh` refuses with "review the new head" when the patch changed.
- **Red, or any change to an open PR:** read the failing job's log, fix and commit, then step 1 (it fetches, and prints "in sync" when main has not moved), step 2 for what the fix touched, and step 4 on the local head: the review reads the worktree, so it needs no push. Do not run the checks by hand before pushing: CI is the gate and the push runs the push tier itself (`scripts/check/run.sh push`, which serves unchanged checks from its cache), so push once and let CI answer. Push only once the report approves `HEAD`, with the body update in the same command:

  ```bash
  bash ${CLAUDE_SKILL_DIR}/scripts/update.sh <n> <summary file> <report file> <body file> "<type(scope): what>"
  ```

  It builds and checks the body against the local `HEAD` first, so nothing unreviewed or mis-shaped reaches the open PR; then it pushes and runs `forge pr edit`. The push starts a run whose review gate fails within seconds; the edit starts the run that counts, so that one red run is expected. If the edit fails after the push, run it again: the push is then a no-op. Each push to an open PR starts a run whose review gate fails until the body names the new head, so pushing before the review leaves the PR red for the whole review (#4148 sat red for hours this way). If the pre-push hook refuses, fix, commit and review again.
- **Green:** auto-merge merges it. When `forge pr view <n> --json state` still says `OPEN` after green, run `forge pr merge <n> --merge`.

Done when: `forge pr view <n> --json state -q .state` prints `MERGED`.

## 7. Clean up

From the main checkout (`git -C "$(git rev-parse --git-common-dir)/.." ...`): `git worktree remove <worktree path>`, then `git branch -D <branch>`.

Done when: `git worktree list` no longer shows the worktree.

## Report

```
LANDED: #<n> as <merge sha> · closes <issues>
PUSHES: <count> · REVIEW ROUNDS: <count> · CI RUNS: <count>
NOTES LEFT: <count, each with why, or none>
```
