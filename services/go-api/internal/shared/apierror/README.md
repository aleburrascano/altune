Contracts: `apierror` owns the one catalog of error codes a feature hands back to a client.

## Must not

- Put an HTTP status in a code, or give two sentinels one code: a code names one condition and a kind, and only `shared/httpserver` turns a kind into a status.
- Add, rename or remove a code without the client: the catalog is public API, and the catalog test lists every code.
