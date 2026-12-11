# tally: practices

## Changing code

- Go, module `github.com/jfryman/tally`. Standard library first; each new
  dependency needs a line in [decisions.md](decisions.md).
- Layout and package roles: [architecture.md](architecture.md).
- Connectors split fetch (HTTP) from `Normalize*` (pure, fixture-tested). A new
  source field means: fixture in `testdata/`, a normalizer assertion, and the
  connector table in architecture.md.
- Scoring changes change `internal/score`, its tests (the design examples in
  `TestScoreDesignExamples` stay), and the Scoring section of architecture.md
  and README in one commit.
- Schema changes are a new entry at the end of `migrations` in
  `internal/store/store.go`; never edit a shipped migration.
- tally is read-only towards sources. Writing to a source needs a decision first.
- Update the lode in the same commit as the change.

## Testing

- `gofmt -l .` prints nothing; `go vet ./...`; `go test -race ./...`.
- GitHub Actions `ci` runs the same on every PR and push to `main`;
  `gitleaks` scans history; `canon-guard` protects `canon/`; `image` builds
  the container on PRs that touch it (no push).
- A real-data check: a config in `lode/tmp/` (git-ignored) and
  `tally --config lode/tmp/x.yaml sync && tally … digest`.

## Merging and releasing

- Work happens on GitHub (issues, PRs, releases). PRs need green `ci`,
  `gitleaks`, `canon-guard`.
- Release: update CHANGELOG.md, merge, tag `vX.Y.Z` on main, push the tag.
  `image` pushes `ghcr.io/<owner>/tally:vX.Y.Z`, `X.Y`, `latest` (multi-arch,
  provenance + SBOM) and prints the digest in the job summary.
- Deployments pin the digest (`tally:vX.Y.Z@sha256:…`).

## Public repo rules

- No environment-specific hostnames, IPs, paths, usernames or organisation
  names in code, defaults, tests, docs or commit messages. Real setups go in
  `examples/` with made-up names (`*.example`, `lab.example`).
- Check before pushing: `git grep -n -i -E '<your domains and usernames>'` is empty.

## Canon
- `canon/` holds the maintainer's design docs, requirements and decisions; code + lode derive from it.
  Agents read and cite it, never edit it. enforced-by: CI `canon-guard` + CODEOWNERS `/canon/ @jfryman`.
  Conflict with canon: quote it in an issue/PR comment, the maintainer edits.

## gitleaks on the first push
- The gitleaks action scans `<first>^..<last>` on push; a repo's very first push has no parent, so that
  run fails with `ambiguous argument` and scans nothing. It is not a finding: the next push or any PR
  scans normally. Seen on tally's initial push (2026-12-11).
