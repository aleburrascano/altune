# platform/monitoring diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|22| m_platform_monitoring["platform/monitoring"]
  m_platform_monitoring -->|3| m_platform_outbound["platform/outbound"]
  m_platform_monitoring -->|82| shared["shared"]
  m_platform_monitoring --> h_api_resend_com(["api.resend.com"])
```

| Shared package | Import lines |
|---|---|
| apierror | 7 |
| apispec | 4 |
| background | 6 |
| clock | 22 |
| correlation | 3 |
| database | 3 |
| eventfields | 2 |
| events | 4 |
| httpserver | 7 |
| ids | 7 |
| logging | 8 |
| redis | 1 |
| requestuser | 5 |
| telemetry | 3 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| shell["shell"]
  door -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|3| adapters["adapters (4)"]
  shell -->|10| ports
  shell -->|11| core
  ports -->|1| core
  adapters -->|7| shell
  adapters -->|19| ports
  adapters -->|23| core
  contracttest["contracttest"] -->|4| ports
  contracttest -->|4| core
  test_door["test door"] -->|1| shell
  test_door -->|1| ports
  test_door -->|1| core
  test_door -->|2| adapters
```

| Port | Filled by |
|---|---|
| ports.AcquisitionReader | none |
| ports.AlertNotifier | notifier.EmailNotifier, notifier.SilentNotifier, notifier.WebhookNotifier |
| ports.ClientEventEraser | memory.ClientEventRepo, persistence.PostgresClientEventStore |
| ports.ClientEventPruner | memory.ClientEventRepo, memory.OpenClientEventRepo, memory.RefusalRepo, persistence.PostgresClientEventStore, persistence.PostgresOpenClientEventStore, persistence.PostgresRefusalStore |
| ports.ClientEventStore | memory.ClientEventRepo, persistence.PostgresClientEventStore |
| ports.CoverageEvents | none |
| ports.CoverageReader | memory.CoverageRepo, persistence.PostgresCoverageReader |
| ports.DiscographyQualityReader | none |
| ports.JobHealthReader | none |
| ports.LeaderReader | none |
| ports.OpenClientEventStore | memory.OpenClientEventRepo, persistence.PostgresOpenClientEventStore |
| ports.PostgresHealthReader | persistence.PostgresHealthStore |
| ports.RefusalStore | memory.RefusalRepo, persistence.PostgresRefusalStore |
| ports.RequestLatencyReader | none |
| ports.RouteOutcomeReader | none |
| ports.SLOReportReader | none |
| ports.SLOStore | memory.SLOStore, persistence.PostgresSLOStore |
| ports.SnapshotReader | none |
| ports.SourceSessions | none |
