`search` finds, merges and ranks search and browse results across providers.

## Must not

- Hand `download` a copy of a result's fields: it produces the shared `music.RecordingIdentity`, whole, so a field `search` knows is never dropped at a bridge.

## Replay

`api search-replay-capture` reads recorded taps (JSON lines) on stdin and writes each query's provider answers to stdout. `api search-replay-score` reads those answers and prints how many taps each ranking puts at #1. Both read and write only stdin and stdout: the taps are people's searches, so keep captures outside the repo.
