# Runbooks

Runbooks describe supported commands, checks, stop conditions, and cleanup.
**Supported** means the named operation has a documented command path. **Open
host procedure** means the host operation lacks a reviewed procedure and must
not run. A runbook can support setup while leaving key rotation open.

| Runbook                                               | State                               | Purpose                                                                      |
| ----------------------------------------------------- | ----------------------------------- | ---------------------------------------------------------------------------- |
| [Native development](native-development.md)           | Supported                           | Start, inspect, and stop the daily local stack                               |
| [Local HTTPS checks](local-uat.md)                    | Supported                           | Verify features in Linux container browser checks                            |
| [Resume exports](exports.md)                          | Supported                           | Check PDF/image rendering, public gates, and resource limits                 |
| [Realtime](realtime.md)                               | Supported                           | Check stream bounds, recovery, refresh, and revocation                       |
| [Authentication email](email.md)                      | Supported                           | Operate Bizfly SMTP and the Google Workspace mailbox                         |
| [CrowdSec privacy notice](crowdsec-privacy-notice.md) | Supported                           | First adoption, initial reconciliation, notification, and activation         |
| [CrowdSec PostgreSQL](crowdsec-postgresql.md)         | Supported                           | Ordinary storage migration, retention failure, and explicit database reset   |
| [Production](production.md)                           | Supported                           | Access, edge settings, host operations, backups, and alarms                  |
| [Production secrets](secrets.md)                      | Supported                           | Secret files, imports, rotations, flags, and the mail sender                 |
| [Production deploy](deploy.md)                        | Supported                           | Eligibility, deploy steps, failed deploys, rollback, and the release fence   |
| [Vulnerability scans](vulnerability-scans.md)         | Supported                           | Weekly security scan and explicit release dispatch                           |
| [DNS](dns.md)                                         | Supported                           | Cloudflare DNS-only records and DNSSEC                                       |
| [Deployment observer](observer.md)                    | Supported                           | Operate the Vietnam host reporter and observer                               |
| [Privacy and media cleanup](privacy.md)               | Supported                           | Four host lifecycle jobs                                                     |
| [Account delete](account-delete.md)                   | Supported                           | Required checks for operator deletion after an abuse report                  |
| [Mobile app sign-in](mobile-app-sign-in.md)           | Supported                           | Turn sign-in for the iOS and Android app on or off, and check it             |
| [Authenticator-app keys](totp-keys.md)                | Supported setup; open host rotation | Bootstrap and enrollment; first rotation pending a release and runtime proof |
| [Key rotation proofs](key-rotation-proofs.md)         | Open host procedure                 | Preconditions and approved step list for TOTP and view-pass rotation         |
| [Sign in to view](sign-in-to-view.md)                 | Supported setup; open host rotation | Bootstrap and enablement; first rotation pending a release and runtime proof |
| [Review of assistant changes](change-review.md)       | Open host procedure                 | Flag-off deploy, floor activation, enablement, and rollback                  |

The production runbook covers shipped scripts and current operator steps. Open
host procedures state required safeguards without authorizing an operation.
Planned behavior belongs in the [deployment design](../design/deployment.md).

Use [`../guides/`](../guides/README.md) for setup and explanatory workflows.
