Shared kernel: `music` owns the vocabulary search, library and download agree on about a recording: its identity, title markers, length, text matching, file-host links and how a download ended.

## Must not

- Do I/O: it is the vocabulary three modules agree on, so it stays pure.
- Export a way to fold a name into a key other than a `*IdentityKey` function: a key built elsewhere loses the symbol-only fallback, so such a name matches nothing. `NormalizeWords` is for text that is not a key: file names, slugs, and evidence that must carry letters (a credit or title of only symbols proves nothing, so it folds to empty).

## Fuzz

`go test` runs only the seed corpus of `FuzzIdentityKeys` (a non-blank name keeps a non-empty key; a key of a key is itself), so it adds no time. To search further, from `apps/api`: `go test ./shared/music -run '^$' -fuzz '^FuzzIdentityKeys$' -fuzztime 60s`. Commit any input it saves under `shared/music/testdata/fuzz/`.
