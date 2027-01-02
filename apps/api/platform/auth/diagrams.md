# platform/auth diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|5| m_platform_2Fauth["platform/auth"]
  m_platform_2Fauth -->|2| m_platform_2Foutbound["platform/outbound"]
  m_platform_2Fauth -->|21| shared["shared"]
```

| Shared package | Import lines |
|---|---|
| apierror | 2 |
| background | 1 |
| clock | 5 |
| expiringcache | 1 |
| httpserver | 1 |
| ids | 3 |
| logging | 2 |
| random | 3 |
| requestuser | 1 |
| resilience | 1 |
| telemetry | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| ports["ports"]
  door -->|1| core["core"]
  door -->|3| adapters["adapters (3)"]
  ports -->|1| core
  adapters -->|3| ports
  adapters -->|4| core
  test_20door["test door"] -->|1| core
  test_20door -->|2| adapters
```

| Port | Filled by |
|---|---|
| ports.AuthMetrics | telemetry.RegistryAuthMetrics |
| ports.TokenRevoker | none |
| ports.TokenVerifier | tokenverify.JWTVerifier |
