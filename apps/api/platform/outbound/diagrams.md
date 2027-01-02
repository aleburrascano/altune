# platform/outbound diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|4| m_platform_2Foutbound["platform/outbound"]
  m_auth["auth"] -->|1| m_platform_2Foutbound
  m_download["download"] -->|7| m_platform_2Foutbound
  m_library["library"] -->|1| m_platform_2Foutbound
  m_overseer["overseer"] -->|4| m_platform_2Foutbound
  m_platform_2Fauth["platform/auth"] -->|2| m_platform_2Foutbound
  m_platform_2Fmonitoring["platform/monitoring"] -->|3| m_platform_2Foutbound
  m_playback["playback"] -->|2| m_platform_2Foutbound
  m_search["search"] -->|15| m_platform_2Foutbound
  m_platform_2Foutbound -->|14| shared["shared"]
  m_platform_2Foutbound --> h_music_2Eyoutube_2Ecom(["music.youtube.com"])
```

| Shared package | Import lines |
|---|---|
| background | 1 |
| childprocess | 1 |
| clock | 5 |
| logging | 3 |
| random | 1 |
| resilience | 3 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| core["core"]
  door -->|4| adapters["adapters (5)"]
  adapters -->|5| core
  test_20door["test door"] -->|2| adapters
```
