`monitoring` shows operators the backend's health, metrics and alerts.

`POST /v1/public/telemetry/events` takes one signed-out client event with no session. It is the only write path with no user: data class anonymous telemetry, table `open_client_events` (no user, session or address column), kept 7 days and pruned daily, never logged with its body.
- Accepts the events whose `session` marker in `spec/events/catalog.json` is not `required` (`domain/open_events.generated.go`, generated, never hand-listed), and the signed-in endpoint refuses the ones the marker sends without a session. Body at most 2 KiB, payload at most 12 scalar keys, unknown keys refused, `event_id` and `correlation_id` UUIDs, `X-Altune-Platform` web or ios.
- Limits (`domain.DefaultOpenEventLimits`): 30 requests a minute per client with burst 20, 600 a minute for everyone with burst 100, 20,000 stored rows a UTC day. Over any of them: 429 with `Retry-After`.

`GET /observe/telemetry/coverage?window_hours=24` (1 to 168) gives the operator, per platform (web, ios, synthetic, server, other; `server` holds the events the backend writes itself), the events stored and distinct event types per channel (`client_events`, `search_events`, `open_client_events`; rows copied from prod are left out) and the refused requests of the window. Refusals live in `telemetry_refusals`: one row per hour, channel, platform and closed reason (`invalid`, `unauthorized`, `too_large`, `rate_limited`, `unavailable`, `rejected`), counted at the router for the three event routes, flushed every minute by an upsert and pruned after 30 days.

## Must not

- Put error text, a user, an event type or a raw `X-Altune-Platform` value in `telemetry_refusals`: reasons come from the status and an unknown platform is `other`.
- Read another module directly: every reading comes through a port in `ports/ports.go` that a `monitoringfrom<module>` bridge serves, so the alert rules and metric definitions stay here and a source can change without touching them.
- Store, log or derive a user, session, token or address from a signed-out event: the key of a rate-limit bucket lives in memory only.
