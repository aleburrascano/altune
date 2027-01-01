# platform/leader diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|4| m_platform_leader["platform/leader"]
  m_platform_leader -->|9| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| background | 1 |
| clock | 3 |
| logging | 1 |
| telemetry | 4 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| shell["shell"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  shell -->|3| ports
  shell -->|5| core
  ports -->|1| core
  test_door["test door"] -->|2| door
  test_door -->|1| core
```

| Port | Filled by |
|---|---|
| ports.LockSession | none |
| ports.LockStore | none |
