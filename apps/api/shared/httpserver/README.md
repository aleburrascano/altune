Infrastructure: `httpserver` owns how HTTP requests are limited, logged, recovered and answered with errors.

## Must not

- Let a handler pick a status or write an error itself: `HandleServiceError` is the one error writer, and it logs each failure once.
