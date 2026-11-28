Infrastructure: `requestuser` owns who a request comes from: its signed-in user, when their token expires, and its client address.

## Must not

- Answer 401 outside the auth middleware: `UserID` on a request that skipped it panics, so a route mounted outside fails closed with a 500.
