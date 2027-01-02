# auth diagrams

Drawn from the code by `go run ./scripts/diagrams .` in `apps/api`. `apps/api/checks/diagrams.sh` fails when this file is stale.

## Outside

```mermaid
flowchart LR
  m_app["app"] -->|2| m_auth["auth"]
  m_auth -->|1| m_platform_2Foutbound["platform/outbound"]
  m_auth -->|13| shared["shared"]
  m_auth --> h_accounts_2Egoogle_2Ecom(["accounts.google.com"])
  m_auth --> h_oauth2_2Egoogleapis_2Ecom(["oauth2.googleapis.com"])
  m_auth --> h_www_2Egoogleapis_2Ecom(["www.googleapis.com"])
```

| Shared package | Import lines |
|---|---|
| apispec | 1 |
| clock | 4 |
| database | 2 |
| httpserver | 2 |
| ids | 2 |
| logging | 1 |
| requestuser | 1 |

## Inside

```mermaid
flowchart LR
  door["door"] -->|1| wiring["wiring"]
  door -->|1| shell["shell"]
  door -->|1| core["core"]
  door -->|1| adapters["adapters (7)"]
  wiring -->|1| shell
  wiring -->|1| ports["ports"]
  wiring -->|6| adapters
  shell -->|9| ports
  shell -->|10| core
  ports -->|1| core
  adapters -->|3| shell
  adapters -->|5| ports
  adapters -->|22| core
  test_20door["test door"] -->|1| ports
  test_20door -->|1| core
  test_20door -->|2| adapters
```

| Port | Filled by |
|---|---|
| ports.FlowRepo | memory.flowRepo, persistence.flowRepo |
| ports.IdentityProvider | oauth.Disabled, oauth.Google |
| ports.IdentityRepo | memory.identityRepo, persistence.identityRepo |
| ports.Limiter | none |
| ports.Mailer | mailer.SMTP |
| ports.OneTimeTokenRepo | memory.oneTimeRepo, persistence.oneTimeRepo |
| ports.RefreshTokenRepo | memory.tokenRepo, persistence.refreshTokenRepo |
| ports.SessionRepo | memory.sessionRepo, persistence.sessionRepo |
| ports.Signer | signing.Signer |
| ports.Store | memory.Store, persistence.Store |
| ports.Tx | memory.tx, persistence.txn |
| ports.UserRepo | memory.userRepo, persistence.userRepo |
