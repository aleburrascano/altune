`download` gets a saved track its playable audio file: it finds the best source, checks it is the right recording, stores it and records how it went.

## Must not

- Decide a track's status in `library`: the library half of the track ledger comes in through `Deps.Library` and `download` joins its own upgrade state to it, so the two never disagree about a track.
- Keep state without a database: `Deps.Database` and `Deps.InPlaceVerdicts` are required, so production never falls back to memory state.
- Let `service` or `domain` know the stored JSON shape of evidence: it lives in `adapters/evidence`, where its tests fix the keys.
