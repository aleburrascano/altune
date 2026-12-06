`timing` owns the wall clock and the deadline that bounds work: `wallNow()` is the one read of the clock, and `startDeadline(signal, ms)` gives a signal that aborts when the time is up or the caller's signal aborts, and a `release()` that clears its timer.

Read the clock through `wallNow()` and bound work with `startDeadline`, never `Date.now()` or `Promise.race`: `apps/web/eslint.config.js` fails both.
