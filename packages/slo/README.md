`slo` holds the service level objectives (SLOs) of the app: what a person should feel, written as [OpenSLO v1](https://github.com/OpenSLO/OpenSLO/blob/main/website/docs/specification.md) YAML, one file per feature.

## Files

`_global.yaml` holds what every feature shares: the data sources, the alert policy and the rules in its header comments. Each other file is one feature, named after it (`playback.yaml` holds the Service `playback`), and holds that Service and its SLOs. Every SLO is a 4 week rolling window with `Occurrences` budgeting, and its name starts with `<feature>-`.

## Tiers

Every SLO has `metadata.labels.tier`:

| Tier           | Meaning                                                                             | Alerts                 |
| -------------- | ----------------------------------------------------------------------------------- | ---------------------- |
| `headline`     | A journey the person feels. At most 5 per file.                                     | `alertPolicyRef: default` |
| `diagnostic`   | Breakdowns, costs and finer correctness; explains a headline miss in the weekly review. | none               |
| `aspirational` | A best-in-class bar, tracked; becomes headline once held for a full window.          | none                   |

## Check

```bash
bash scripts/check/slo-specs.sh
```

It runs in the `push` and `ci` tiers of `scripts/check/run.sh` and fails when `oslo validate` rejects a file, or when a repo rule in `scripts/check/slo-specs.mjs` is broken: the Service, naming, tier, alert policy, window and `_global.yaml` reference rules above. `oslo` is the OpenSLO CLI, pinned in `scripts/check/tools/go.mod` and built by `scripts/check/go-tool.sh`. A file must not start with `---`, since oslo rejects the empty document it makes: put the comments directly before the first document.

## Add a feature

1. Add `<feature>.yaml` with a comment line, then a `Service` named `<feature>`, then its SLOs, each document after the first separated by `---`.
2. Point every `metricSourceRef` and `alertPolicyRef` at a document in `_global.yaml`.
3. Run `bash scripts/check/slo-specs.sh`.

## Not built yet

Two things come later, together with the client instrumentation, and nothing runs them today:

- The event-coverage check: every event a spec names is sent by web and iOS.
- The release-blocker lab tests named in `_global.yaml` (nothing of the previous person is left after sign-out, and the next person on a device never sees another's downloads).
