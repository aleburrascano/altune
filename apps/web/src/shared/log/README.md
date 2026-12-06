`log` owns where the app's warnings go, the console in the app and a sink the test hands in.

`warn(message, ...details)` writes to the console; a message that starts with `[tag]` keeps the tag. `consoleLogger(sink)` builds a logger over any sink with `warn` and `error`. Code never calls `console` itself: `apps/web/eslint.config.js` fails it outside `shell/log.ts`.
