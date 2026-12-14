`search` finds, merges and ranks search and browse results across providers.

## Must not

- Hand `download` a copy of a result's fields: it produces the shared `music.RecordingIdentity`, whole, so a field `search` knows is never dropped at a bridge.

## Replay

`api search-replay-capture` reads recorded taps (JSON lines) on stdin and writes each query's provider answers to stdout. `api search-replay-score` reads those answers and prints how many taps each ranking puts at #1, then the same count with each provider's answers removed in turn from the served ranking (providers are told apart by the first source of each answer group), then how many queries show the same recording twice in the served top 3 and top 10 (same ISRC for tracks, same UPC for albums, no other matching) with the first few examples. A tap is found by source: its signature is resolved to the (provider, external_id) sources that carry it in the record's answers, and any ranked result with one of them counts, so a merge that keeps another provider's title still finds it; the signature is the fallback only when no source is known. A second duplicate count, labelled an evaluation oracle and not a merge rule, counts the same title (punctuation and case ignored, version text kept) and lead credit in the served top 3 and top 10. A record may carry `facts` (`provider:external_id` to ISRC and UPC); when any does, the score prints a "with facts" row beside the "no facts" row, with the facts filled in before ranking, and a capture without facts scores as before.

`api discography-replay-capture` reads `provider:id` lines on stdin (extra `provider:id` pairs on a line are the artist's known ids on other providers) and writes, for each, every provider's raw release listing before merging, as JSON lines. `api discography-replay-score` merges those listings with the served merge and prints the releases, the single-provider releases, and the split pairs: two merged releases that share a UPC or that the title oracle folds. All four commands read and write only stdin and stdout: the taps and listings are people's listening, so keep captures outside the repo.
