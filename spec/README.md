`spec` holds what every app must meet: the rules written as data, which tests and checks read. Nothing in it runs, and nothing is built from it into an app.

## Folders

| Folder  | Holds                                                                                              | Read by                                                                                                                                                                         |
| ------- | -------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `cases` | Behaviour cases as JSON, one folder per feature (`account`, `download`, `playback`, `search`, `telemetry`) | The web tests (`apps/web/testing/testCases.ts` and each feature's `__tests__/sharedCases.ts`), the Swift tests (`AltuneTestCases` in `apps/ios/AltuneKit`) and `scripts/check/shared-cases.mjs`, which fails when a case file is not loaded by both |
| `slo`   | The service level objectives, OpenSLO YAML, one file per feature                                   | `scripts/check/slo-specs.sh`, which runs `oslo validate` and the repo rules in `slo-specs.mjs`                                                                                  |

The API contract and an event catalog will be added here as their own folders. A rule that two clients must agree on goes in `cases`; a bar the running system must hold goes in `slo`. Change the rule here first, then the code.

## How it differs from `packages/`

`packages/` is shared code and assets that the apps build in: only `packages/design-tokens` is left there, and each client compiles its output. `spec/` is not built into anything. An app meets it, and a test or a check proves that it does.

Each folder has its own README where it needs one (`slo/README.md`), and `cases` is described by the README of the feature that loads it.

## Must not

- Put code, generated output or an app's own fixtures here: the Swift offline cases stay in `apps/ios/AltuneKit/Tests/AltuneOfflineTests/Cases`, because the web has no offline downloads.
- Change a case or an SLO to fit the code. Change it when the rule changes, and change the apps in the same pull request.
