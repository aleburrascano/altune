`ui` owns the small pieces every feature words and draws the same way: the loading and retry notices, the thumbnail, the modal dialog, how a length, a count and a failure read, and which image addresses a page may load.

A piece here takes plain props and knows no feature. A feature's own screens stay in the feature; a piece moves here when a second feature needs it, so two copies never drift.

## Must not

- Import a feature or the network layer.
- Show a raw status or error text. `failureText(action, kind)` words every failure and says what to do next.
- Load an image from an address that is not `http` or `https`: `webUrlOrNull` is the one gate.
- Let a dialog trap a person. It moves focus in, keeps Tab inside, closes on Escape and gives focus back to what opened it.
