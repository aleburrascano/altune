# library diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|16| m_library["library"]
  m_library -->|1| m_platform_2Foutbound["platform/outbound"]
  m_library -->|139| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| apierror | 7 |
| apispec | 8 |
| background | 3 |
| clock | 21 |
| database | 5 |
| events | 9 |
| httpserver | 10 |
| ids | 38 |
| logging | 15 |
| music | 13 |
| parallel | 1 |
| requestuser | 7 |
| telemetry | 2 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| shell["shell"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|4| adapters["adapters (5)"]
  wiring -->|1| shell
  wiring -->|1| ports
  wiring -->|2| adapters
  shell -->|12| ports
  shell -->|13| core
  ports -->|1| core
  adapters -->|7| shell
  adapters -->|25| ports
  adapters -->|29| core
  contracttest["contracttest"] -->|5| ports
  contracttest -->|5| core
  test_20door["test door"] -->|1| shell
  test_20door -->|1| ports
  test_20door -->|5| core
  test_20door -->|13| adapters
  test_20door -->|1| contracttest
```

| Port | Filled by |
|---|---|
| ports.AcquisitionScheduler | memory.Scheduler, memory.StuckScheduler |
| ports.AudioAgeLister | storage.FilesystemAudioStore, storage.NoAgeListing, storage.ObjectStorageAudioStore, storage.scopedAgeLister |
| ports.AudioLinkSigner | storage.NoAudioLinks, storage.ObjectStorageAudioStore |
| ports.AudioRefPrefixLister | persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.AudioStore | memory.AudioStore, storage.FilesystemAudioStore, storage.ObjectStorageAudioStore, storage.scopedAudioStore |
| ports.AudioStoreMetrics | memory.Metrics, telemetry.RegistryAudioStoreMetrics |
| ports.AudioStream | memory.audioStream |
| ports.DBCallMetrics | telemetry.RegistryDBCallMetrics |
| ports.DownloadAttemptReader | memory.DownloadAttempts |
| ports.FSCallMetrics | telemetry.RegistryFSCallMetrics |
| ports.FeaturedArtistCreditSource | none |
| ports.FeaturedArtistRepository | memory.FeaturedArtistRepo, memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresFeaturedArtistRepository |
| ports.FeaturedArtistResolver | memory.FeaturedResolver |
| ports.LibraryViewRepository | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresLibraryLensRepository |
| ports.OrphanedAudioQueue | memory.OrphanedAudioQueue, persistence.PostgresOrphanedAudioRepository |
| ports.OrphanedAudioRecorder | memory.OrphanedAudioQueue, persistence.PostgresOrphanedAudioRepository |
| ports.PlaylistLifecycleRepository | memory.PlaylistRepo, persistence.PostgresPlaylistRepository |
| ports.PlaylistMembershipRepository | memory.PlaylistRepo, persistence.PostgresPlaylistRepository |
| ports.ReadyAudioLister | persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackAddUpdater | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackAdder | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackAudioDeleter | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackAudioRefLookup | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackBatchGetter | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackCounter | memory.PlaylistRepo, memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresPlaylistRepository, persistence.PostgresTrackRepository |
| ports.TrackDeleter | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackEvents | handler.wireEvents, memory.trackEvents |
| ports.TrackFactsReader | memory.TrackFacts, persistence.PostgresTrackFactsRepository |
| ports.TrackGetter | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackLister | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackLookup | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackReadWriter | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
| ports.TrackUpdater | memory.TrackRepo, persistence.PostgresCatalogTrackRepository, persistence.PostgresTrackRepository |
