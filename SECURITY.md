# Security policy

tally holds read tokens for your trackers and a copy of their open items, so
security bugs here matter. Thanks for reporting them responsibly.

## Reporting a vulnerability

**Please don't open a public issue for a security problem.**

Use GitHub's private reporting: the repository's **Security** tab, then
**Report a vulnerability**. Only the maintainers can see it.

Please include what you found and why it matters (a token in a log or error,
a write to a source, data from one source leaking past its scope), the tally
version, and steps to reproduce against a lab setup.

## Scope notes

- tally needs read-only tokens only (GitLab `read_api`; GitHub fine-grained
  read-only Issues, Pull requests and Metadata). A token with more is a
  deployment mistake, not something tally asks for.
- The HTTP API and MCP endpoint have no authentication of their own: run them
  on a trusted network or behind your own auth.
