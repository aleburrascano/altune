# platform/requestmetrics diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|5| m_platform_requestmetrics["platform/requestmetrics"]
  m_platform_requestmetrics -->|4| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| background | 1 |
| clock | 1 |
| httpserver | 1 |
| telemetry | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| shell["shell"]
  door -->|1| core["core"]
  door -->|2| adapters["adapters (3)"]
  shell -->|1| ports["ports"]
  shell -->|3| core
  ports -->|1| core
  adapters -->|1| shell
  adapters -->|2| ports
  adapters -->|2| core
  contracttest["contracttest"] -->|1| ports
  contracttest -->|1| core
  test_door["test door"] -->|1| shell
```

| Port | Filled by |
|---|---|
| ports.OutcomeSource | none |
| ports.OutcomeStore | memory.OutcomeStore, persistence.PostgresOutcomeStore |
