# playback diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|6| m_playback["playback"]
  m_playback -->|2| m_platform_outbound["platform/outbound"]
  m_playback -->|53| shared["shared"]
  m_playback --> h_api_deezer_com(["api.deezer.com"])
  m_playback --> h_auth_deezer_com(["auth.deezer.com"])
  m_playback --> h_pipe_deezer_com(["pipe.deezer.com"])
```

| Shared package | Import lines |
|---|---|
| apierror | 3 |
| apispec | 3 |
| clock | 13 |
| database | 1 |
| httpserver | 4 |
| ids | 12 |
| ids/idstest | 1 |
| logging | 5 |
| music | 2 |
| requestuser | 4 |
| resilience | 3 |
| telemetry | 2 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|2| adapters["adapters (7)"]
  wiring -->|1| shell["shell"]
  wiring -->|1| ports
  wiring -->|6| adapters
  shell -->|4| ports
  shell -->|4| core
  ports -->|1| core
  adapters -->|3| shell
  adapters -->|12| ports
  adapters -->|11| core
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
| ports.LyricsCache | cache.RedisLyricsCache, memory.LyricsCache |
| ports.LyricsCacheMetrics | memory.LyricsCacheCounts, telemetry.RegistryPlaybackMetrics |
| ports.LyricsMetrics | telemetry.RegistryPlaybackMetrics |
| ports.LyricsSource | deezer.LyricsSource, memory.LyricsSource |
| ports.NowPlayingReader | none |
| ports.QueueStateMetrics | telemetry.RegistryPlaybackMetrics |
| ports.QueueStateRepository | memory.QueueStateRepo, persistence.PostgresQueueStateRepository |
| ports.RateLimitMetrics | telemetry.RegistryPlaybackMetrics |
| ports.TrackSource | catalog.GuardedSource |
