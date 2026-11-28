`discovery` owns how a search query becomes the results and suggestions the Discover screen shows.

## Must not

- Draw unreleased hits itself. Detail owns how a hit looks and features never import each other, so `mobile` hands the view in through `DiscoveryProvider`.
- Keep the query or the input text anywhere but the search state store. It has to survive a trip to a detail screen and clear on sign-out.
- Record a search in the history unless the user submitted it or picked a suggestion. Typing alone would fill the history with half-typed queries.
- Send a query the server rejects. `core/searchPaging.ts` owns the minimum length, the character cap and the word cap, and every commit path goes through it.
