`settings` owns what the user can change about the app: its appearance, the offline downloads controls, library maintenance and the danger zone that lists them. The account email and sign-out belong to `account`.

## Must not

- Run a destructive action (remove downloads, clear search history, or the sign-out `account` hands in) without its confirm step: each one deletes data or ends the session, and a mis-tap cannot be undone. `dangerZoneActions` builds the row and its confirm together, and the card shows `account`'s action with its own confirm.
- Show a partial removal of downloads as done: files that stayed on the device still take space, so the row says they could not be removed and offers a retry.
- Import `account`, `search` or `offline`. `mobile` hands in the account email and sign-out (`accountFromSettings`), the history clear (`settingsToSearch`) and the downloads (`settingsToOffline`).
