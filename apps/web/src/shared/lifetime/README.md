`lifetime` ends everything an owner started, when that owner ends.

An owner is whatever starts work that runs later: a player, an outbox, one React effect. It gets its own lifetime from `startLifetime()` and names what may wait there:

```ts
const life = startLifetime<'save'>();
if (!life.has('save')) life.after('save', SAVE_DELAY_MS, flush);
life.stop('save');
life.end();
```

A key holds one thing, so starting another under it ends the one before. After `end()` nothing the owner started runs, and what it starts next belongs to its next life, such as the next account.

It runs on the browser's timers. A module whose tests move time by hand takes an optional `Scheduler` and passes it to `startLifetime(scheduler)`. It never calls `scheduler.after` itself, because that hands back a handle to remember.

`setTimeout` works only in the files that `TIMERS` in `apps/web/eslint/capabilityHomes.js` lists.

## Must not

- Decide when or how long to wait: a retry, its backoff and a debounce belong to the module that has the reason.
- Read a clock or set a deadline: `@shared/timing` does.
- Guard a reply that arrives late: the module that asked knows whether it still wants the answer.
- Hold state at module level: it belongs to one `startLifetime` call, so ending one owner never touches another.
