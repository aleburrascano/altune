`ui` owns the small pieces every feature words and draws the same way: the notices (loading, retry, empty, and the inline `Notice`), the thumbnail, the modal dialog, the row menu, how a length, a failure reason and a track's acquisition status read, and which image addresses a page may load.

A piece here takes plain props and knows no feature. The thumbnail draws a centred icon (album, artist, or the one a caller names) while it has no image, and the large cover then gets the hero gradient. A thumb given a `label` and a big `size` (`head`, `cover` or `fill`) sets the name as a typographic sleeve (initials when round) instead of an icon; the small `list` size keeps the icon. `hero` gives a thumb with no image the hero gradient, as `large` does for the now playing cover. `Menu` is a button that opens a list of `MenuItem`s in a fixed-position popover on the page body, so a table that scrolls sideways cannot clip it; it takes focus in, moves with the arrow keys, closes on Escape, Tab or a press outside, gives focus back to its button, and hands its items a `close()` to call before they act. An item's accessible name is its visible text. A feature's own screens stay in the feature; a piece moves here when a second feature needs it, so two copies never drift.

## Must not

- Import a feature or the network layer.
- Show a raw status or error text. `failureReason(kind)` words why a request failed, and each feature's own `failed` sentence adds what it was doing and what to do next.
- Load an image from an address that is not `http` or `https`: `webUrlOrNull` is the one gate.
- Let a dialog trap a person. It moves focus in (to its first control, or to itself with `startsOn="panel"`, so a long list starts at its top), keeps Tab inside, closes on Escape and gives focus back to what opened it.
