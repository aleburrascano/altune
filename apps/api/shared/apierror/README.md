Contracts: `apierror` owns the Go form of the error codes a feature hands back to a client; the list itself is `spec/errors/codes.json`.

## Must not

- Put an HTTP status in a code, or give two sentinels one code: a code names one condition and a kind, and only `shared/httpserver` turns a kind into a status.
- Add, rename or remove a code without the client: the catalog is public API, and the catalog test lists every code.
- Edit `codes.generated.go`: the codes, kinds and titles come from `spec/errors/codes.json`, through `node scripts/spec/genspec.mjs`.
