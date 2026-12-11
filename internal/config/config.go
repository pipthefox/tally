// Package config loads tally's YAML config. Everything site-specific (URLs,
// owners, usernames, label conventions) lives here, never in code.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the whole file.
type Config struct {
	DB           string        `yaml:"db"`
	Listen       string        `yaml:"listen"`
	SyncInterval time.Duration `yaml:"sync_interval"`

	// Owner is the default human for waiting-on views ("tally waiting" with no name).
	Owner string `yaml:"owner"`
	// Humans maps a tally name to that person's usernames on every source.
	Humans map[string][]string `yaml:"humans"`
	// Agents are usernames whose open, non-draft MRs wait on a human review.
	Agents []string `yaml:"agents"`
	// Bots are usernames whose items are noise (folded to one line per repo).
	Bots []string `yaml:"bots"`
	// BotTitles are exact titles that mark bot noise (e.g. "Dependency Dashboard").
	BotTitles []string `yaml:"bot_titles"`

	StaleDays int    `yaml:"stale_days"`
	Score     Score  `yaml:"score"`
	Labels    Labels `yaml:"labels"`

	Sources []Source `yaml:"sources"`
}

// Score holds the scoring weights (plans/backlog-wrangle §5).
type Score struct {
	Effort        map[string]float64 `yaml:"effort"`
	BoostAsked    float64            `yaml:"boost_asked"`
	BoostPromised float64            `yaml:"boost_promised"`
	BoostUnblocks float64            `yaml:"boost_unblocks"`
	BoostAgent    float64            `yaml:"boost_agent"`
}

// Labels are the label conventions that map onto priority fields. Scoped
// labels impact::N, urgency::N, size::X and blocked::<who> are always read.
type Labels struct {
	Asked      []string `yaml:"asked"`
	Promised   []string `yaml:"promised"`
	AgentOK    []string `yaml:"agent_ok"`
	BlockedOwn []string `yaml:"blocked_owner"`    // blocked on the default owner
	BlockedExt []string `yaml:"blocked_external"` // blocked on someone outside
	Security   []string `yaml:"security"`
	Idea       []string `yaml:"idea"`
}

// Source is one connector instance.
type Source struct {
	Name     string `yaml:"name"`
	Kind     string `yaml:"kind"` // gitlab | github | markdown
	Optional bool   `yaml:"optional"`

	URL       string `yaml:"url"`
	TokenFile string `yaml:"token_file"`
	TokenEnv  string `yaml:"token_env"`

	// gitlab
	Groups        []string `yaml:"groups"`         // empty: everything the token sees
	HumanActivity string   `yaml:"human_activity"` // "notes" (per-issue notes, cached) or "" (updated_at)
	// github
	Owners []string `yaml:"owners"`
	// markdown
	Dir       string   `yaml:"dir"`       // filesystem root (plans/... under it)
	Paths     []string `yaml:"paths"`     // sub-dirs to scan
	Recursive bool     `yaml:"recursive"` // also scan sub-dirs of paths (default: top level only)
	Project   string   `yaml:"project"`   // gitlab project holding the files, or "*" for every project
	GitRef    string   `yaml:"ref"`       // gitlab ref (default HEAD)
	LinkBase  string   `yaml:"link_base"` // URL prefix for fs files
}

// Load reads and validates the file at path, filling defaults.
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(b)
}

// Parse parses YAML bytes and fills defaults.
func Parse(b []byte) (*Config, error) {
	var c Config
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("config: %w", err)
	}
	c.defaults()
	return &c, c.validate()
}

// Default returns a config with only defaults (no sources).
func Default() *Config {
	c := &Config{}
	c.defaults()
	return c
}

func (c *Config) defaults() {
	if c.DB == "" {
		c.DB = "tally.db"
	}
	if c.Listen == "" {
		c.Listen = ":8080"
	}
	if c.SyncInterval == 0 {
		c.SyncInterval = 30 * time.Minute
	}
	if c.StaleDays == 0 {
		c.StaleDays = 60
	}
	if c.Score.Effort == nil {
		c.Score.Effort = map[string]float64{"S": 1, "M": 2, "L": 4}
	}
	if c.Score.BoostAsked == 0 && c.Score.BoostPromised == 0 && c.Score.BoostUnblocks == 0 && c.Score.BoostAgent == 0 {
		c.Score.BoostAsked, c.Score.BoostPromised, c.Score.BoostUnblocks, c.Score.BoostAgent = 2, 1, 2, 1
	}
	if len(c.BotTitles) == 0 {
		c.BotTitles = []string{"Dependency Dashboard"}
	}
	if len(c.Labels.Security) == 0 {
		c.Labels.Security = []string{"security"}
	}
	if len(c.Labels.Idea) == 0 {
		c.Labels.Idea = []string{"idea"}
	}
	for i := range c.Sources {
		if c.Sources[i].GitRef == "" {
			c.Sources[i].GitRef = "HEAD"
		}
	}
}

func (c *Config) validate() error {
	seen := map[string]bool{}
	for _, s := range c.Sources {
		if s.Name == "" || strings.ContainsAny(s.Name, ": ") {
			return fmt.Errorf("config: source name %q must be non-empty without ':' or spaces", s.Name)
		}
		if seen[s.Name] {
			return fmt.Errorf("config: duplicate source %q", s.Name)
		}
		seen[s.Name] = true
		switch s.Kind {
		case "gitlab", "github":
		case "markdown":
			if s.Dir == "" && s.Project == "" {
				return fmt.Errorf("config: markdown source %q needs dir or project", s.Name)
			}
		default:
			return fmt.Errorf("config: source %q: unknown kind %q", s.Name, s.Kind)
		}
	}
	return nil
}

// ErrNoToken means a source's token is not configured or empty.
var ErrNoToken = errors.New("no token")

// Token reads the source's token from token_file or token_env. It never logs it.
func (s Source) Token() (string, error) {
	if s.TokenFile != "" {
		b, err := os.ReadFile(s.TokenFile)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return "", ErrNoToken
			}
			return "", err
		}
		if t := strings.TrimSpace(string(b)); t != "" {
			return t, nil
		}
		return "", ErrNoToken
	}
	if s.TokenEnv != "" {
		if t := strings.TrimSpace(os.Getenv(s.TokenEnv)); t != "" {
			return t, nil
		}
	}
	return "", ErrNoToken
}

// HumanOf returns the tally name for a source username ("" if unknown).
func (c *Config) HumanOf(user string) string {
	for name, ids := range c.Humans {
		if strings.EqualFold(name, user) {
			return name
		}
		for _, id := range ids {
			if strings.EqualFold(id, user) {
				return name
			}
		}
	}
	return ""
}

// IsBot reports whether user is a configured bot.
func (c *Config) IsBot(user string) bool { return containsFold(c.Bots, user) }

// IsAgent reports whether user is a configured agent account.
func (c *Config) IsAgent(user string) bool { return containsFold(c.Agents, user) }

func containsFold(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
