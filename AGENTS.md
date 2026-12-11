# AGENTS.md

Start with [lode/lode-map.md](lode/lode-map.md). It indexes the design,
practices and plans.

- Update the lode in the **same commit** as the change it describes.
- `canon/` belongs to the maintainer: read and cite it, never edit it.
- tally is public and environment-agnostic. No real hostnames, IPs, paths,
  usernames or organisation names in code, defaults, tests, docs or commit
  messages. Environment-specific setups go in `examples/`, anonymised.
- tally is read-only towards its sources. A change that writes to a source is
  a design change: it needs a decision in `lode/decisions.md` first.
- Never put a secret value anywhere: not in tests (use obviously fake
  strings), not in logs or errors.
- Before pushing: `gofmt -l .` is empty, `go vet ./...` and `go test ./...` pass.
