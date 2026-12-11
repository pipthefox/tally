// Package testcfg is the shared, anonymised config used by unit tests.
package testcfg

import "github.com/jfryman/tally/internal/config"

// YAML is a small but complete config.
const YAML = `
db: ":memory:"
owner: alice
humans:
  alice: [alice, alice-gh]
agents: [agent, agent-gh]
bots: [renovate-bot, "dependabot[bot]", "renovate[bot]"]
labels:
  asked: [high-priority]
  promised: [queued]
  agent_ok: [queued, agent-todo]
  blocked_owner: [decision-needed]
  blocked_external: [blocked-upstream]
sources:
  - {name: gitlab, kind: gitlab, url: https://gitlab.example.com, token_env: TALLY_TEST_TOKEN, human_activity: notes}
  - {name: github, kind: github, owners: [acme], token_env: TALLY_TEST_GH, optional: true}
  - {name: plans, kind: markdown, dir: testdata, paths: [plans/active, plans/ideas], link_base: "https://gitlab.example.com/acme/notes/-/blob/main/"}
`

// Config parses YAML; it panics on error (tests only).
func Config() *config.Config {
	c, err := config.Parse([]byte(YAML))
	if err != nil {
		panic(err)
	}
	return c
}
