Plain JSON cases for the account rules. The web tests (`apps/web/src/features/account/__tests__/recoveryWindow.test.ts`) load them from here by path, and the Swift app runs the same files. Nothing copies them. A rule changes here first, and each platform's test then fails until its code agrees. Write the expected values by hand from the rule, never from the output of the code under test.

## `recovery-window.json`

A reset link opens the new-password form for five minutes (300 000 ms), the window the server keeps a recovery link open for. `remaining` rows are `{ name, openedAtMs, nowMs, expectMs, expectOpen }`: the milliseconds left when the link was opened at `openedAtMs` and it is now `nowMs`, and whether the form is open. The window is spent at exactly five minutes, and a clock that reads earlier than the opening leaves it closed.
