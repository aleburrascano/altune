`detail` owns what the track, album and artist detail screens show and let the user do.

The door, `index.ts`, exports only what `mobile` and the routes use: the screens (`DetailScreen`, `UnreleasedAllScreen`, `UnreleasedSearchHits`), `DetailProvider`, and the port `DetailPort` with its adapter `httpDetailPort`. Tests reach the parts directly.

- `core/`: the rules and types, with no React. `content.ts` and `unreleased.ts` hold the shapes the port returns, and the rest are plain functions (`saveTrack`, `ownedTrack`, `trackExtras`, `unreleasedView`, `detailHealth` and more). `detailHealth` counts fetch outcomes as `'ok' | 'failed'`. Detail has no failure union of its own, so it has no `errors.ts`, and no client store. `detailKeys` stays in `@shared/query` because settings invalidates them.
- `ports/ports.ts`: `DetailPort`, the one port, filled by `mobile`. Its methods use the `core` types and the `@shared/catalog` kernel types.
- `adapters/http/`: `detailHttp.ts` fills the port, and `mapping.ts` maps the `@shared/apiClient` responses to the `core` types. No other part imports `@shared/apiClient`.
- `view/`: `DetailProvider.tsx` hands the port to the hooks and screens, the screens and their parts (the unreleased views included), and the `use<Thing>.ts` hooks, the only place that calls `useQuery` or `useMutation`. A query that cannot run yet gets `skipToken` instead of `enabled` plus `!`.
- `__tests__/`: every test.
