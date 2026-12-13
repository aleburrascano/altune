`routes` owns the addresses that more than one feature builds, so each has one author: today the search page and its `q` parameter.

`searchPath(query)` is `/search?q=<query>`, or `/search` for an empty query. `search` reads the parameter, and the frame's top bar and the now playing panel's artist link link to it, none of them importing another feature.

## Must not

- Hold an address only one feature uses: that stays in the feature.
- Import a feature.
