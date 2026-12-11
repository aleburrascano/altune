Running the project day to day: acquisition debugging, DuckDNS records, the GitHub mirror and bridge, the CI budget, the delivery scoreboard and the SLO staging proof (`scripts/ops/slo/staging-proof.sh`, staging only; see `scripts/ops/slo/README.md`).

The bridge (`github-bridge.sh`, every minute) also watches main: when `pr-checks` fails on main's head it opens one Gitea issue titled `main red: ...` (Gitea mails the owner), and when it passes it comments and closes it. `.claude/skills/land/scripts/main-green.sh` reads that issue and refuses to open a PR unless the PR closes it.
