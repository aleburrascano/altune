# app diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"]
  m_app -->|2| m_auth["auth"]
  m_app -->|20| m_download["download"]
  m_app -->|16| m_library["library"]
  m_app -->|5| m_platform_2Fauth["platform/auth"]
  m_app -->|1| m_platform_2Feventstream["platform/eventstream"]
  m_app -->|4| m_platform_2Fleader["platform/leader"]
  m_app -->|22| m_platform_2Fmonitoring["platform/monitoring"]
  m_app -->|4| m_platform_2Foutbound["platform/outbound"]
  m_app -->|6| m_platform_2Frequestmetrics["platform/requestmetrics"]
  m_app -->|6| m_playback["playback"]
  m_app -->|14| m_search["search"]
  m_app -->|62| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| background | 4 |
| clock | 10 |
| config | 4 |
| database | 6 |
| events | 3 |
| httpserver | 3 |
| ids | 8 |
| logging | 6 |
| music | 2 |
| random | 2 |
| redact | 1 |
| redis | 1 |
| telemetry | 12 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  wiring -->|4| jobs["jobs"]
  wiring -->|4| server["server"]
  wiring -->|2| shutdown["shutdown"]
  wiring -->|16| adapters["adapters (16)"]
  server -->|1| shutdown
```
