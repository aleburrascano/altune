# download diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|19| m_download["download"]
  m_download -->|7| m_platform_outbound["platform/outbound"]
  m_download -->|317| shared["shared"]
  m_download --> h_api_acoustid_org(["api.acoustid.org"])
  m_download --> h_api_deezer_com(["api.deezer.com"])
  m_download --> h_api_soundcloud_com(["api.soundcloud.com"])
  m_download --> h_music_youtube_com(["music.youtube.com"])
  m_download --> h_www_youtube_com(["www.youtube.com"])
```

| Shared package | Import lines |
|---|---|
| apierror | 2 |
| apispec | 1 |
| background | 14 |
| childprocess | 8 |
| clock | 46 |
| correlation | 7 |
| database | 10 |
| errtest | 1 |
| events | 10 |
| expiringcache | 3 |
| httpserver | 2 |
| ids | 62 |
| logging | 52 |
| music | 53 |
| parallel | 5 |
| random | 8 |
| redact | 26 |
| requestuser | 2 |
| resilience | 4 |
| telemetry | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|4| adapters["adapters (17)"]
  wiring -->|3| shell["shell"]
  wiring -->|1| ports
  wiring -->|1| core
  wiring -->|12| adapters
  shell -->|42| ports
  shell -->|69| core
  ports -->|1| core
  adapters -->|35| ports
  adapters -->|46| core
  contracttest["contracttest"] -->|10| ports
  contracttest -->|10| core
  test_door["test door"] -->|5| shell
  test_door -->|6| ports
  test_door -->|10| core
  test_door -->|15| adapters
  test_door -->|1| contracttest
```

| Port | Filled by |
|---|---|
| ports.AudioIdentifier | chromaprint.Identifier, memory.noopAudioIdentifier |
| ports.AudioProber | ytdlp.FfprobeProber |
| ports.AudioRefLookup | memory.Ledger, memory.Library |
| ports.AudioSource | fakesources.Source, savedlink.Source, youtubemusic.Source, ytdlp.Source, ytmsearch.Source |
| ports.AudioTagger | ffmpegtag.Tagger, id3.Tagger, memory.noopAudioTagger |
| ports.AudioWriter | memory.AudioStore |
| ports.CooldownStore | memory.CooldownStore, persistence.PostgresCooldownStore |
| ports.Database | memory.Database, persistence.Database |
| ports.DownloadQueue | memory.Queue, persistence.PostgresJobQueue |
| ports.EventOutbox | memory.EventOutbox, persistence.PostgresEventOutbox |
| ports.ISRCLookup | memory.noopISRCLookup |
| ports.InPlaceState | memory.UpgradeState, persistence.PostgresUpgradeStore |
| ports.InPlaceStore | none |
| ports.InPlaceVerdicts | none |
| ports.JobNotifier | memory.neverWakes, persistence.PostgresJobNotifier |
| ports.LibraryTracks | memory.Ledger, memory.Library |
| ports.OrphanedAudioRecorder | none |
| ports.OutcomeRecorder | memory.OutcomeRepo, memory.forgetsOutcomes, persistence.PostgresOutcomeStore |
| ports.PipelineEventRecorder | memory.PipelineEvents |
| ports.PreviewFetcher | ytdlp.Source |
| ports.PreviewMatcher | memory.noopPreviewMatcher, previewcheck.Matcher |
| ports.PreviewingSource | ytdlp.Source |
| ports.QueueDepthReader | memory.Queue, persistence.PostgresJobQueue, persistence.jobLeases |
| ports.RecordingLookup | memory.noopRecordingLookup |
| ports.RecordingResolver | memory.noopRecordingResolver |
| ports.RecordingSearch | none |
| ports.RejectionStore | memory.RejectionRepo, memory.noopRejectionStore, persistence.PostgresRejectionStore |
| ports.RequeueRules | memory.Ledger, memory.Library |
| ports.RerecordingFinder | memory.noopRerecordingFinder |
| ports.RerecordingLookup | memory.noopRerecordingLookup |
| ports.RetentionPruner | memory.EventOutbox, memory.keepsEverything, persistence.PostgresEventOutbox, persistence.PostgresOutcomeStore, persistence.PostgresRejectionStore |
| ports.ScratchFolder | scratchfiles.Workspace |
| ports.SignInReader | ytdlp.Client, ytdlp.ytDlpAuth |
| ports.SourceKeyer | sourcekey.Keyer |
| ports.StatusRules | memory.Ledger, memory.Library |
| ports.StoredAudioReader | memory.noopStoredAudioReader |
| ports.TrackLibrary | memory.Library |
| ports.TrackRequeueStep | memory.Ledger, memory.Library |
| ports.TrackRequeuer | memory.Ledger, memory.Library |
| ports.UnqueuedTrackFinder | memory.UnqueuedTracks, memory.holdsNoTracks, persistence.PostgresUnqueuedTracks |
| ports.UpgradeJobQueue | memory.Queue, persistence.PostgresJobQueue, persistence.jobLeases |
| ports.UpgradeRecords | memory.UpgradeState, persistence.PostgresUpgradeStore |
| ports.UpgradeState | memory.UpgradeState, persistence.PostgresUpgradeStore |
| ports.UpgradeStore | memory.UpgradeState, persistence.PostgresUpgradeStore |
| ports.VerifySkipRecorder | memory.noopVerifySkipRecorder |
