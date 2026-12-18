`domain` holds the outbound policy as plain rules: each host's limit, which answers are refusals, which requests may be sent twice, which addresses are public and which yt-dlp output means the source is down.

## Must not

- Do I/O or keep state: every rule is a function of its input, so the adapters can share it and a test checks it without a network or a clock.
- Hand out the host table itself: `PacedHosts` returns a copy, so no caller can change another's limits.
