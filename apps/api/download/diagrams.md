# download diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|20| m_download["download"]
  m_download -->|7| m_platform_2Foutbound["platform/outbound"]
  m_download -->|338| shared["shared"]
  m_download --> h_api_2Eacoustid_2Eorg(["api.acoustid.org"])
  m_download --> h_api_2Edeezer_2Ecom(["api.deezer.com"])
  m_download --> h_api_2Esoundcloud_2Ecom(["api.soundcloud.com"])
  m_download --> h_music_2Eyoutube_2Ecom(["music.youtube.com"])
  m_download --> h_www_2Eyoutube_2Ecom(["www.youtube.com"])
```

| Shared package | Import lines |
|---|---|
| apierror | 2 |
| apispec | 1 |
| background | 14 |
| childprocess | 8 |
| clock | 46 |
| correlation | 7 |
| database | 15 |
| errtest | 1 |
| events | 12 |
| expiringcache | 3 |
| httpserver | 3 |
| ids | 73 |
| logging | 52 |
| music | 54 |
| parallel | 5 |
| random | 8 |
| redact | 26 |
| requestuser | 3 |
| resilience | 4 |
| telemetry | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|3| adapters["adapters (16)"]
  wiring -->|3| shell["shell"]
  wiring -->|1| ports
  wiring -->|1| core
  wiring -->|12| adapters
  shell -->|43| ports
  shell -->|68| core
  ports -->|1| core
  adapters -->|40| ports
  adapters -->|51| core
  contracttest["contracttest"] -->|12| ports
  contracttest -->|12| core
  contracttest -->|1| adapters
  test_20door["test door"] -->|5| shell
  test_20door -->|6| ports
  test_20door -->|10| core
  test_20door -->|14| adapters
  test_20door -->|1| contracttest
```

| Port | Filled by |
|---|---|
| ports.AcquisitionEvidence | memory.AcquisitionEvidence, persistence.PostgresAcquisitionEvidence |
| ports.AttemptFinder | memory.RunningJobs, persistence.PostgresRunningJobs |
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
| ports.InPlaceVerdicts | memory.InPlaceVerdicts |
| ports.JobNotifier | memory.neverWakes, persistence.PostgresJobNotifier |
| ports.LibraryTracks | memory.Ledger |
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
| ports.RunningJobFinder | memory.RunningJobs, persistence.PostgresRunningJobs |
| ports.ScratchFolder | scratchfiles.Workspace |
| ports.SignInReader | ytdlp.Client, ytdlp.ytDlpAuth |
| ports.SourceKeyer | sourcekey.Keyer |
| ports.StatusRules | memory.Ledger, memory.Library |
| ports.StoredAudioReader | memory.noopStoredAudioReader |
| ports.TrackLibrary | memory.Library |
| ports.TrackNames | memory.Ledger, memory.Library |
| ports.TrackRequeueStep | memory.Ledger, memory.Library |
| ports.TrackRequeuer | memory.Ledger, memory.Library |
| ports.UnqueuedTrackFinder | memory.UnqueuedTracks, memory.holdsNoTracks, persistence.PostgresUnqueuedTracks |
| ports.UpgradeJobQueue | memory.Queue, persistence.PostgresJobQueue, persistence.jobLeases |
| ports.UpgradeRecords | memory.UpgradeState, persistence.PostgresUpgradeStore |
| ports.UpgradeState | memory.UpgradeState, persistence.PostgresUpgradeStore |
| ports.UpgradeStore | memory.UpgradeState, persistence.PostgresUpgradeStore |
| ports.VerifySkipRecorder | memory.noopVerifySkipRecorder |
