`app` builds every module in order, hands each its part of the settings, schedules the background jobs and runs the server.

## Must not

- Decide anything a module owns: an alert rule, a metric definition, a table's erase or prune and the choice of a notifier live in the module that owns the decision, and `app` only calls and schedules them.
