# overseer diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_overseer["overseer"]
  m_overseer -->|4| m_platform_2Foutbound["platform/outbound"]
  m_overseer -->|54| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| background | 11 |
| clock | 26 |
| correlation | 1 |
| httpserver | 2 |
| logging | 13 |
| parallel | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| shell["shell"]
  door -->|1| core["core"]
  door -->|6| adapters["adapters (9)"]
  shell -->|2| ports["ports"]
  shell -->|19| core
  ports -->|1| core
  adapters -->|3| shell
  adapters -->|1| ports
  adapters -->|17| core
  contracttest["contracttest"]
```

| Port | Filled by |
|---|---|
| ports.Database | history.Disk, history.unavailable |
| ports.Server | none |
| ports.Signals | history.Disk, history.Signals, history.unavailable |
| ports.Store | history.Disk, history.unavailable |
