`overseer` watches go-api from outside: it reads go-api's observe routes, keeps its own history and serves the owner dashboard, as its own process and container.

## Must not

- Import a go-api module (only `shared` is allowed): it watches go-api from outside, so a go-api failure must never reach the watcher through code.
- Call a go-api admin route: it reads only the `/observe` routes with a read-only account, so a leaked token can only read (`contracttest` fails any admin path).
- Serve an `/api` route to anyone but the owner: it shows operator data, so every route passes the owner check.
- Start a second source of go-api credentials: the door builds one token source and every bucket shares it, so a refresh token rotates once.
