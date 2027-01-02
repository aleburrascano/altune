# platform/requestmetrics diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|6| m_platform_2Frequestmetrics["platform/requestmetrics"]
  m_platform_2Frequestmetrics -->|15| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| background | 1 |
| clock | 5 |
| database | 1 |
| httpserver | 2 |
| redact | 1 |
| telemetry | 5 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| shell["shell"]
  door -->|1| core["core"]
  door -->|1| adapters["adapters (3)"]
  wiring -->|1| shell
  wiring -->|1| ports["ports"]
  wiring -->|1| core
  wiring -->|2| adapters
  shell -->|2| ports
  shell -->|4| core
  ports -->|1| core
  adapters -->|2| ports
  adapters -->|3| core
  contracttest["contracttest"] -->|1| ports
  contracttest -->|1| core
  test_20door["test door"] -->|1| door
  test_20door -->|1| wiring
  test_20door -->|1| core
  test_20door -->|1| adapters
```

| Port | Filled by |
|---|---|
| ports.OutcomeSource | none |
| ports.OutcomeStore | memory.OutcomeStore, persistence.PostgresOutcomeStore |
