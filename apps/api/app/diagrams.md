# app diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"]
  m_app -->|2| m_auth["auth"]
  m_app -->|19| m_download["download"]
  m_app -->|16| m_library["library"]
  m_app -->|4| m_platform_auth["platform/auth"]
  m_app -->|1| m_platform_eventstream["platform/eventstream"]
  m_app -->|3| m_platform_leader["platform/leader"]
  m_app -->|22| m_platform_monitoring["platform/monitoring"]
  m_app -->|4| m_platform_outbound["platform/outbound"]
  m_app -->|5| m_platform_requestmetrics["platform/requestmetrics"]
  m_app -->|6| m_playback["playback"]
  m_app -->|16| m_search["search"]
  m_app -->|59| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| background | 5 |
| clock | 10 |
| config | 4 |
| database | 4 |
| events | 3 |
| httpserver | 3 |
| ids | 8 |
| logging | 5 |
| music | 2 |
| random | 2 |
| redact | 1 |
| redis | 1 |
| telemetry | 11 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  wiring -->|4| jobs["jobs"]
  wiring -->|4| server["server"]
  wiring -->|2| shutdown["shutdown"]
  wiring -->|15| adapters["adapters (15)"]
  server -->|1| shutdown
```
