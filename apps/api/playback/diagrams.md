# playback diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|6| m_playback["playback"]
  m_playback -->|43| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| apierror | 2 |
| apispec | 2 |
| clock | 10 |
| database | 1 |
| httpserver | 3 |
| ids | 12 |
| ids/idstest | 1 |
| logging | 4 |
| music | 1 |
| requestuser | 3 |
| resilience | 2 |
| telemetry | 2 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|2| adapters["adapters (5)"]
  wiring -->|1| shell["shell"]
  wiring -->|1| ports
  wiring -->|4| adapters
  shell -->|3| ports
  shell -->|3| core
  ports -->|1| core
  adapters -->|2| shell
  adapters -->|8| ports
  adapters -->|7| core
  contracttest["contracttest"] -->|2| ports
  contracttest -->|1| core
  test_door["test door"] -->|1| shell
  test_door -->|1| ports
  test_door -->|2| core
  test_door -->|1| adapters
```

| Port | Filled by |
|---|---|
| ports.DeletedUserDataCleaner | persistence.PostgresQueueStateRepository |
| ports.DeletedUserDataLister | memory.DeletedIdentityRepo, persistence.PostgresDeletedIdentityRepository |
| ports.EnrichmentMetrics | telemetry.RegistryPlaybackMetrics |
| ports.ErasureSweepMetrics | telemetry.RegistryPlaybackMetrics |
| ports.NowPlayingReader | none |
| ports.QueueStateMetrics | telemetry.RegistryPlaybackMetrics |
| ports.QueueStateRepository | memory.QueueStateRepo, persistence.PostgresQueueStateRepository |
| ports.RateLimitMetrics | telemetry.RegistryPlaybackMetrics |
| ports.TrackSource | catalog.GuardedSource |
