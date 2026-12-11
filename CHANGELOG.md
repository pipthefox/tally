# Changelog

## v0.1.0 (2026-12-11)

First release (P0, read-only).

- Connectors: GitLab issues + merge requests, GitHub issues + pull requests
  (search API, optional), markdown plan files from a directory or GitLab
  repositories (one project or every project).
- Normalised item model in SQLite with migrations, idempotent sync, gone
  marking, an event log and per-source sync runs.
- Scoring as code (impact × urgency ÷ effort + boosts) with explanations.
- Views: next, waiting-on, stale, search, bot folding.
- `tally serve` (scheduler, /healthz, /metrics, read-only API, MCP over
  streamable HTTP), CLI, Markdown digest, `backup` / `check`.
- OpenTelemetry tracing, off unless configured.
