Dashboard tooling: the bundle size budget check that `apps/dashboard/checks/quality.sh` runs.

- `size.mjs` sums the gzipped JS an `index.html` loads and fails over the budget (`SIZE_BUDGET_BYTES`, default 250 KB).
