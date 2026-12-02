`apiClient` owns how the app calls go-api over HTTP and decodes what it sends back.

`core/wire.generated.ts` holds the request and response types, written from `services/go-api/openapi.json` by `npm run gen:wire` in `client/`; never edit it by hand. `precheck` fails when it is stale. Playback and library use them; the other adapters still hold their own wire interfaces until their module moves over.
