`search` finds, merges and ranks search and browse results across providers.

## Must not

- Hand `download` a copy of a result's fields: it produces the shared `music.RecordingIdentity`, whole, so a field `search` knows is never dropped at a bridge.

## Replay

`api search-replay-capture` reads recorded taps (JSON lines) on stdin and writes each query's provider answers to stdout. `api search-replay-score` reads those answers and prints how many taps each ranking puts at #1, then the same count with each provider's answers removed in turn from the served ranking (providers are told apart by the first source of each answer group), then how many queries show the same recording twice in the served top 3 and top 10 (same ISRC for tracks, same UPC for albums, no other matching) with the first few examples. Both read and write only stdin and stdout: the taps are people's searches, so keep captures outside the repo.
