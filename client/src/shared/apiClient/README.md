`apiClient` owns how the app calls go-api over HTTP and decodes what it sends back.

`createApiClient({ baseUrl, fetch, random })` builds the http core: `apiFetch`, `apiSend`, `apiSendWithoutSession`, the correlation id (`newCorrelationId(random)`) and `url(path)`, which the audio stream and the event stream use to build their URLs. Each endpoint module is a `createXApi(client)` that returns its functions. `src/mobile/wiring` builds the client and every `XApi` once and hands each consumer what it needs; a consumer destructures the functions inside its own factory or hook, never at module scope, and a test builds its own client over the fetch double.

`core/wireDecoders.ts` is the one place a response is checked: `isRecord`, `asStringArray`, `textOrNull` and the other decoders return a typed value or throw a `ContractError` that names the field, so no adapter casts a response. Ids leave this module as `TrackId` or `PlaylistId`, parsed here and never again.

`core/wire.generated.ts` holds the request and response types, written from `services/go-api/openapi.json` by `npm run gen:wire` in `client/`; never edit it by hand. `precheck` fails when it is stale. Playback and library use them, and the discovery and lyrics decoders return objects that must fit the generated search types (`conformsTo`); the other adapters still hold their own wire interfaces until their module moves over.
