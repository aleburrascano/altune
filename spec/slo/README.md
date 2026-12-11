`slo` holds the service level objectives (SLOs) of the app: what a person should feel, written as [OpenSLO v1](https://github.com/OpenSLO/OpenSLO/blob/main/website/docs/specification.md) YAML, one file per feature. The repo allows no comments in YAML, so the rules live here and in the `description` fields.

## Files

`_global.yaml` holds what every feature shares: the data sources, the alert condition, the notification target and the alert policy. Each other file is one feature, named after it (`playback.yaml` holds the Service `playback`), and holds that Service and its SLOs. Every SLO has a name that starts with `<feature>-`.

## Rules for every feature

- Premium: every tap shows feedback within 100 ms, and every result within 1 s ([Nielsen's limits](https://www.nngroup.com/videos/3-response-time-limits-interaction-design/)).
- Window: 4 weeks rolling, reviewed weekly ([Google SRE workbook](https://sre.google/workbook/implementing-slos/)), with `Occurrences` budgeting.
- Targets only go up, and only after a full window held at the new level.
- Policy: a spent budget opens an issue for that feature, and it goes ahead of new features. An `aspirational` SLO is tracked but does not trigger the policy until it has been met for a full window.
- Every client (web, iOS, later desktop) sends the same events at the same moments, by one rule in `spec/cases`.
- Release blockers have zero tolerance, so they get no budget and no SLO. A lab test on every client must pass before any release: nothing of the previous person is left after sign-out (account), and the next person on a device never sees another's downloads (offline).

## Tiers

Every SLO has `metadata.labels.tier`. Google advises "five or fewer" SLI types for the most critical functionality, which is why a feature has at most 5 headline SLOs.

| Tier | Meaning | Alerts |
| --- | --- | --- |
| `headline` | A journey the person feels. At most 5 per file; it alerts and triggers the policy. | `alertPolicyRef: default` |
| `diagnostic` | Breakdowns, costs and finer correctness; shown in the weekly review to explain a headline miss. | none |
| `aspirational` | A best-in-class bar, tracked; becomes headline once held for a full window. | none |

## Annotations

OpenSLO allows any prefixed key, and the feature files use these:

| Key | Holds |
| --- | --- |
| `altune.app/says` | The journey in the person's words. |
| `altune.app/start` | The event that starts the clock. |
| `altune.app/end` | The event that stops it. |
| `altune.app/valid` | Which starts count. |
| `altune.app/breakdown` | Timed steps between start and end, for finding the slow one. |
| `altune.app/judge` | What makes an event good, and why. |
| `altune.app/source` | Where the threshold comes from, with a link when there is one. |

## Alerts

`_global.yaml` is the one source of every alert number. The go-api email notifier sends the alert to `ALERT_EMAIL_TO`; the overseer has no notifier and only shows the result.

- `budget-burning-fast` fires when the burn rate is at least `threshold` (14.4, which is 2% of a 30 day budget and 2.14% of this 4 week window) over both `lookbackWindow` (1 h) and `alertAfter` (5 min).
- No SLO can burn faster than `1 / (1 - target)` times, so the evaluator pages at the lower of `threshold` and that number. An SLO with a target under about 93% therefore pages only when every event in both windows is bad.
- The evidence floor keeps one person's handful of events from paging: the long window needs at least `altune.app/min-total` events, and at least `altune.app/min-bad` of them bad. Both are annotations on the condition, written as strings.
- `alertWhenNoData: true` means the evaluator is stale or failing. It never means that no events arrived: nobody uses the app for 8 hours a night, so a quiet night stays silent.

## Check

```bash
bash scripts/check/slo-specs.sh
```

It runs in the `push` and `ci` tiers of `scripts/check/run.sh` and fails when `oslo validate` rejects a file, or when a repo rule in `scripts/check/slo-specs.mjs` is broken: one Service named after the file, SLO names and `spec.service` tied to the feature, a tier on every SLO, at most 5 headline SLOs, alert policies on headline SLOs only, the evidence floor annotations on every alert condition, a 4 week rolling window with `Occurrences`, and every `metricSourceRef` and `alertPolicyRef` naming a document in `_global.yaml`. `oslo` is the OpenSLO CLI, pinned in `scripts/check/tools/go.mod` and built by `scripts/check/go-tool.sh`. A file must not start with `---`, since oslo rejects the empty document it makes.

## Add a feature

1. Add `<feature>.yaml` with a `Service` named `<feature>`, then its SLOs, each document after the first separated by `---`.
2. Point every `metricSourceRef` and `alertPolicyRef` at a document in `_global.yaml`.
3. Run `bash scripts/check/slo-specs.sh`.

## Not built yet

Two things come later, together with the client instrumentation, and nothing runs them today:

- The event-coverage check: every event a spec names is sent by web and iOS.
- The release-blocker lab tests above.

The journey lab, where CI runs each journey and fails a PR past an SLO's threshold, is not built either. Today CI checks only that these files are valid and follow the repo rules.
