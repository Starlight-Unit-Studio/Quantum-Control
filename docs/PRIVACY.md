# Quantum Control privacy and audit lifecycle

Quantum Control is a self-hostable administration API and broker, not a public user-account service. The actual deployment operator determines the controller/processor role and must provide appropriate information to human operators and other affected individuals. The software distributor is not automatically their controller.

## Implemented data paths

| Data set | Source behavior and operator implications |
| --- | --- |
| Actor registry | Human/service/TCI actor IDs, display names, roles, permissions and SHA-256 token digests. Human identifiers and linkable pseudonyms are personal data; the registry does not store raw actor bearer tokens. Use stable minimally identifying IDs and avoid email addresses or unnecessary real names. |
| Plans | Immutable in-memory operation plans correlate actor, session, request, action, typed parameters, digest and creation/expiry. Default expiry is five minutes (maximum fifteen); restart invalidates unexecuted plans. Expiry is an authorization boundary, not a guarantee of deletion of all records. |
| Approvals | Root-owned broker grant store (default /var/lib/quantum-control-broker/grants.json) persists approver, subject actor, session, action, plan ID/digest, expiry and consumption timestamp plus token digest. Raw token returned once, no automatic retention claim; verify expired/used grant storage. |
| Audit | Local append-only JSONL (default /var/lib/quantum-control/audit/audit.jsonl), private state directory and 0600 file creation. Contains actor data, request/session/plan correlation, timestamps, action/risk/status, redacted parameters, stable error codes and chain hashes. No automatic deletion/rotation in v1alpha1. |
| Host metadata | Component inventory, service status, system snapshot, version and bounded detection evidence may reveal infrastructure or information linked to human operators. Restrict permission-scoped access and actual recipients. |
| Network and credentials | Loopback-first API 127.0.0.1:17440, read-only bootstrap identity only without configured credentials on loopback; authenticated remote access if configured. Separate broker token and protected Unix socket. Verify TLS, proxy and local socket access, logs and network configuration. |
| Diagnostics and backups | Systemd journals, web/proxy logs, audit exports, actor/grant configuration and backup copies may persist beyond API operations. Actual retention and permissions are operator-specific. |

Audit redaction is based on parameter names. It is not generic detection of every personal detail or secret embedded in other values, and it does not anonymize the actor or session data. The v1alpha1 hash canonicalization binds actor ID/kind, roles and permissions, not the display name; treat the display label as non-authoritative. A future complete-field integrity change requires a versioned audit contract and compatibility/migration tests. Do not silently rewrite old chain records.

## Retention and rights

The legitimate need to preserve trustworthy security evidence does not justify unspecified permanent retention in every deployment. Establish and document retention periods or meaningful criteria separately for registry, expired/used grants, audit records, diagnostic logs, export files and backups. Determine the actual legal basis for each, for example necessary security interests under Art. 6(1)(f) GDPR subject to a documented balancing test, or a specific applicable legal obligation under Art. 6(1)(c). Do not use blanket consent.

Provide a verified rights-request channel and a process for scoped access, correction, erasure or restriction when applicable. Distinguish correction of the current identity registry from changing historical evidence. A privacy export must be appropriately filtered and must not expose another actor's data, tokens, unrelated infrastructure information or unrestricted audit history. The existing permission-scoped read API is not itself an end-user access-rights workflow.

No audit mutation or deletion API exists. Do not edit or remove individual JSONL entries, relax permission checks or delete a grant in a way that permits replay. A future reviewed lifecycle mechanism must define:
- minimal identity fields and correction/linking policy;
- lawful retention and legal-hold criteria per record category, including expired and consumed grants;
- verifiable chain segment boundaries, safe archival and expiry/deletion, including backups;
- integrity and recovery tests, anti-replay guarantees, access restriction, and a documented migration from existing v1alpha1 state.

Until such a mechanism exists, verify a deployment-specific lawful retention solution before production use with personal data. Do not claim automatic erasure or anonymization.

## Acceptance

- Identify controller/contact, purposes, actual legal bases and legitimate interests, recipients, transfer safeguards, retention, rights and supervisory authority; assess processor arrangements, special categories and DPIA requirement where relevant.
- Verify operator/approver/mutator/auditor access and TCI boundaries; keep raw tokens, secrets, private logs and real identity inventories out of Git.
- Confirm synthetic secret redaction, audit filtering and integrity, no TCI self-approval, grant replay rejection and persistence across restart. Keep existing tests and security gates.
- Verify actual host state, TLS/proxy configuration, access, journal, grant and audit retention, backups and rights process. This document is technical operator guidance, not a final notice for a specific deployment.

Source: internal/security/{types,auth,plan,grants,audit}.go, internal/control/security_routes.go, internal/config/config.go, docs/AUDIT.md and docs/SECURITY-CONTRACTS.md.
Law: https://eur-lex.europa.eu/eli/reg/2016/679/oj
