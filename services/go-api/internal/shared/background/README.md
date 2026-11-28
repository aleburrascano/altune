Infrastructure: `background` owns how background jobs run on a schedule under leadership, and the one panic guard every goroutine goes through.

## Must not

- Launch work that must not be lost through `Tracker.LaunchWithin`: at the cap or while draining it is dropped, so it is for telemetry and caches only.
