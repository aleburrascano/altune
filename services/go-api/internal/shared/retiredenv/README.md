Infrastructure: `retiredenv` owns which environment keys were retired and what replaced them.

- `Check` decides whether a process may start: it fails, naming the old key and its new name (or saying to remove it), while any retired key is still set, so a stale deploy file fails at startup instead of silently losing a setting.

go-api and overseer both call it, so the list lives here once.
