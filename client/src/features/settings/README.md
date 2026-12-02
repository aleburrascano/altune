`settings` owns what the user can change about the app and their account.

## Must not

- Run a destructive action (remove downloads, clear search history, sign out) without its confirm step: each one deletes data or ends the session, and a mis-tap cannot be undone. `dangerZoneActions` builds the row and its confirm together.
- Show a partial removal of downloads as done: files that stayed on the device still take space, so the row says they could not be removed and offers a retry.
