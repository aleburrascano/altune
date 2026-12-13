`settings` owns what a person can change about the app: the theme and the player shortcuts switch (both stored on this browser only, by `@shared/devicePrefs`), the library maintenance action that resolves featured artists, and the danger zone that clears the search history. The account section holds the email and the sign-out button. The screen is calm grouped rows (name and help left, control right, `SettingRow`) styled at the end of `src/styles.css`.

The web port of the Expo settings screen. Expo's offline-downloads card and "remove all downloads" row do not exist here: Expo hides them on web (`offlineDownloadsSupported` is false), because a browser cannot pin audio files. The app version line is not ported; this client has no release version yet. Account email and the sign-out button belong to `account`: `src/web` hands the email and the button in as props. After a backfill or a history clear, `src/web` refreshes the cached lists (`libraryChanged`, `historyCleared`), since a feature never imports another.

## Must not

- Run a destructive action without its confirm step: clearing the history deletes data on the server and a mis-click cannot be undone.
- Keep a server-backed setting in `localStorage`, or a device-only one on the server: device-only settings are named `altune-device-*` in `@shared/devicePrefs`.
- Show a failed action as done: the section says what failed and the button stays usable, so the person can retry.
- Run the featured-artist backfill twice at once, or loop forever: a page that does not move `next_offset` forward fails the run.
- Import `account`, `search`, `library` or `playback`.
