`scripts/dx` measures how easy the code is to change, so a clean-up is judged by numbers.

`node scripts/dx/module-changes.mjs` reads the merged changes and prints how many modules a feature touches, which modules keep changing together, and how many fixes each module had beside its other changes. Add `--module web:features/search` for one module, `--since` for the period and `--ref` for the branch.

The numbers say where to look, not what is wrong, so nothing fails on them. Compare a module only with its own past, over changes of the same kind. The first build of an app touches more modules than a later change. The folders moved in December 2026, so older changes match no module.
