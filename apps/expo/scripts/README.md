Client-only tools: wire type generation, lint helpers, the jest, mutation and offline-list runners, the OTA bundle builder and the cast and route censuses.

- `jest.sh`, `jest-test-names.sh`, `jest-test-names-merge.sh`: the CI jest run and the list of test names it keeps.
- `mutate.sh`: Stryker over the lines changed since a base commit.
- `offline-list.sh`: every row of the offline list has a network-off test.
- `ota/`: the over-the-air update release (see `ota/README.md`).
- `__tests__/`: self-tests for the shell scripts, run by `apps/expo/checks/script-tests.sh` (`mutate.test.sh` by `apps/expo/checks/mutate-test.sh`).
