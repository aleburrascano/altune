# jest setup

Shims in `jest.config.js` (`moduleNameMapper`) are only for native modules jest cannot load, never to steer behavior under test. Prefer the library's own published jest mock; a hand-written double is kept only where that mock cannot load or be mapped (safe-area-context: its mock requires the package it replaces; reanimated: its mock loads the native worklets runtime, which fails under jest; the swipeable has none).

`FakeResponse` in `doubles/fetch.js` is a plain object, not a real `Response` (its `.d.ts` still says `extends Response` so callers type-check): a real `Response` failed 3 tests, one on a cross-realm `SyntaxError` and one on a timer kept under fake timers, and a member the double lacks throws a `TypeError`, so the gap cannot hide a wrong result.
