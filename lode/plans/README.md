# tally: roadmap

| phase | scope | done when |
|---|---|---|
| **P0** (v0.1.0) | read-only aggregation (gitlab, github, markdown); store; scoring; next/waiting/stale/search; CLI; MCP; digest | shipped; a deployment uses it for "what's next" for a few days |
| P1 | OpenClaw-style automation reminders and deferred-promise connectors (a small exporter pushes names + schedules only); leases (`claim/heartbeat/release`); `attach` and evidence-checked `close` as **proposals**; annotations CLI; `Task:` trailer linking; MR -> issue `implements` links | two agents can't hold one lease; 5 items closed through the flow with evidence |
| P2 | webhooks (GitLab, GitHub App) for freshness; read-only web view | p95 sync lag < 60 s |
| P3 | gated write-back (priority labels, housekeeping batches with approval); duplicate proposals by similarity | one approved batch applied with an event per write |
| P4 | more connectors as plugins (Jira, Linear, Todoist); demo install docs | a fresh install against a demo GitLab works from the README |

## Open items

- [ ] lode plans via a document indexer (MCP/HTTP) instead of scanning every GitLab project (P1; the scan takes ~45 s per sync today).
- [ ] cross-source `unblocks` from `blocked-by` links in plans and descriptions.
- [ ] waiting-on re-check at render time (today: freshness = last sync, shown in the digest).
