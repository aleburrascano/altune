Infrastructure: `background` owns how background jobs run on a schedule under leadership, and the one panic guard every goroutine goes through.

- Panics: `SafeRun`, `Try` and `RecoverContext` are the only `recover()`; one log format, the panic value redacted.
- Detached work: `Tracker.LaunchWithin(ctx, label, budget, fn)` caps in flight, counts drops and panics, and is drained at shutdown before the datastores close.
- Outliving a request: `Detach` (with a budget), `DetachWith` (with a budget measured by the clock the caller was given) or `DetachCancelable`; waiting with a deadline: `WaitWithin`.

## Must not

- Launch work that must not be lost through `Tracker.LaunchWithin`: at the cap or while draining it is dropped, so it is for telemetry and caches only.
- Call `recover()`, `sync.WaitGroup` or `context.WithoutCancel` outside this package and `parallel`, tests included: a test uses `timingtest.ExpectPanic`, `timingtest.NewGroup` and `timingtest.CleanupContext`, and `forbidigo` fails the build.
