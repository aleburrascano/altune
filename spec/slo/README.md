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
| `altune.app/start` | The one catalog event that starts the clock. Left out when the SLO counts one event that carries its fields. |
| `altune.app/end` | The one catalog event that stops it, or that is counted. Every `client-events` SLO has one. |
| `altune.app/per` | Optional, `search_id`, on a discovery SLO with no start. The SLO counts one verdict per search, not one per end event: the earliest end event of each search (by time), or when the search has none, its `altune.app/otherwise` row. Needs `altune.app/otherwise`. |
| `altune.app/otherwise` | The one catalog event, also discovery, whose row judges a search that has no end event, always as bad. The keys that pick its rows go under `otherwise` in the `total` spec, written like any other key and resolved against this event (`noPick: true`, `refinedMsMin: 0` for a refine). |
| `altune.app/platform` | Optional, `web` or `ios` (the catalog's platforms). The SLO counts only the rows of that platform: the start event of a timed pair, or the event itself. An SLO for a feature one platform has, such as offline saves, sets it so the other platform's opens do not count as bad. |
| `altune.app/pending` | Optional, a non-empty reason, on a `client-events` SLO. It holds the SLO pending even though its events are live: the reason is added to the SLO's `Pending` list, so the evaluator reports `pending-events` and counts nothing, until the reason is gone and the annotation is deleted. Use it when the events are sent but would be judged wrongly. |
| `altune.app/valid` | Which starts count. |
| `altune.app/judge` | What makes an event good, and why. |
| `altune.app/source` | Where the threshold comes from, with a link when there is one. |

## Events and fields

`altune.app/start` and `altune.app/end` each hold exactly one event name from `spec/events/catalog.json`: no prose, no "or", no legacy event. A journey that can end in two ways ends in one event with an `outcome`, a `failed` flag or a cause field. A timed pair is two events linked by the same `correlation_id`; the end event carries `elapsed_ms`, measured on the device's monotonic clock. A step of the journey is a field on the end event, such as `server_first_byte_ms` or `failure_cause`, so the slow step shows in the same rows.

The generated queries read an operational event from the union of `client_events` and `open_client_events` (signed-out events, no user), and a discovery event from `search_events`. The union is written into each query and not kept as a view, because a view in `public` would hold the default privileges of the web roles. A pair joins its end to its start by `correlation_id`; when either side is a signed-out row it joins by `correlation_id` alone, and otherwise the user must match too, so a signed-out start such as `signin_submitted` still meets its signed-in end `session_established`, and a signed-in start such as the sign-out tap meets its signed-out end `signed_out_screen_shown`. The synthetic journeys seed an event whose catalog `session` is `none` in `open_client_events`, with a UUID correlation id that table requires. The open endpoint takes any correlation UUID without a token, so the `correlation_id` alone is the trust boundary of a signed-out join: a holder of a journey's id could write its signed-out end, which is why the id is a random UUID the client never shows and the open rows are rate-limited and kept 7 days.

A key under `metricSource.spec` names a field of the end event, or of the start event: `endWithinMs` is `elapsed_ms`, `<name>WithinMs` is `<name>_ms` at most, `max<Name>`, `<name>AtMost` and `<name>Max` are at most, `<name>Min` is at least, `not<Name>` is not equal, a boolean or an enum value is equal, a list of enum values such as `kind: [album, artist]` is any of them and after `not<Name>` none of them, and a string such as `'1-3'` on an integer field is a range. A number needs one of these, so a bare `queueWaitMs: 1000` is rejected. `scripts/spec/genslo.mjs --check` resolves every key and every event.

An event an SLO names that no client sends yet is `planned` in the catalog, and the mark is removed the day the event ships. `node scripts/spec/genspec.mjs --uses <event>` lists the SLOs that name an event, which is what to read before changing or removing one.

## Burn status

SLOs are measured and reported, never alerted: nothing pages or emails when one burns, and a failing SLO job raises no alert either. `_global.yaml` keeps its OpenSLO alert policy because it is the one source of the numbers that set an SLO's `burning` status on `/observe/slos`.

- An SLO reports `burning` when the burn rate is at least `threshold` (14.4, which is 2% of a 30 day budget and 2.14% of this 4 week window) over both `lookbackWindow` (1 h) and `alertAfter` (5 min).
- No SLO can burn faster than `1 / (1 - target)` times, so the evaluator uses the lower of `threshold` and that number. An SLO with a target under about 93% therefore reports `burning` only when every event in both windows is bad.
- The evidence floor keeps one person's handful of events from marking an SLO `burning`: the long window needs at least `altune.app/min-total` events, and at least `altune.app/min-bad` of them bad. Both are annotations on the condition, written as strings.
- An evaluator that is stale or failing shows the SLO as stale. No events arriving never does: nobody uses the app for 8 hours a night.

## Check

```bash
bash scripts/check/slo-specs.sh
```

It runs in the `push` and `ci` tiers of `scripts/check/run.sh` and fails when `oslo validate` rejects a file, or when a repo rule in `scripts/check/slo-specs.mjs` is broken: one Service named after the file, SLO names and `spec.service` tied to the feature, a tier on every SLO, at most 5 headline SLOs, alert policies on headline SLOs only, the evidence floor annotations on every alert condition, a 4 week rolling window with `Occurrences`, every `metricSourceRef` and `alertPolicyRef` naming a document in `_global.yaml`, every `client-events` SLO naming its end event (and its start event when timed) as exactly one event of the catalog that is not legacy, and every `planned` event named by an SLO. `oslo` is the OpenSLO CLI, pinned in `scripts/check/tools/go.mod` and built by `scripts/check/go-tool.sh`. A file must not start with `---`, since oslo rejects the empty document it makes.

## Add a feature

1. Add `<feature>.yaml` with a `Service` named `<feature>`, then its SLOs, each document after the first separated by `---`.
2. Point every `metricSourceRef` and `alertPolicyRef` at a document in `_global.yaml`.
3. Run `bash scripts/check/slo-specs.sh`.

## Not built yet

Two things come later, together with the client instrumentation, and nothing runs them today:

- The event-coverage check: every event a spec names is sent by web and iOS.
- The release-blocker lab tests above.

The journey lab, where CI runs each journey and fails a PR past an SLO's threshold, is not built either. Today CI checks only that these files are valid and follow the repo rules.
