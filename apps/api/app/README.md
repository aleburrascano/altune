`app` builds every module in order, hands each its part of the settings, schedules the background jobs and runs the server.

`app.go` is the door `cmd` calls: `New(Deps)` and the few settings and startup helpers the commands share. Everything else is under `internal/`:

- `wiring`: builds the modules (`<module>_wiring.go`), fills each module's settings (`config.go`) and runs the process.
- `jobs`: the job names, the leader election and the runner that ticks them.
- `server`: the router, the `/v1` mount and the HTTP server.
- `shutdown`: the stop plan and the datastore close.
- `adapters/<to>from<from>`: the bridges, each serving the ports of one module from another.

## Must not

- Decide anything a module owns: an alert rule, a metric definition, a table's erase or prune and the choice of a notifier live in the module that owns the decision, and `app` only calls and schedules them.
