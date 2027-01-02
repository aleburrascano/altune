# platform/eventstream diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|1| m_platform_2Feventstream["platform/eventstream"]
  m_platform_2Feventstream -->|15| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| apierror | 2 |
| apispec | 1 |
| clock | 2 |
| events | 4 |
| httpserver | 1 |
| ids | 3 |
| logging | 1 |
| requestuser | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| adapters["adapters (1)"]
  adapters -->|1| ports["ports"]
  adapters -->|2| core["core"]
```

| Port | Filled by |
|---|---|
| ports.EventSubscriber | none |
