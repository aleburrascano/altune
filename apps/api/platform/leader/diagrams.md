# platform/leader diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|3| m_platform_leader["platform/leader"]
  m_platform_leader -->|4| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| background | 1 |
| clock | 2 |
| logging | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| shell["shell"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  shell -->|2| ports
  shell -->|3| core
  test_door["test door"] -->|1| core
```

| Port | Filled by |
|---|---|
| ports.LockSession | none |
| ports.LockStore | none |
