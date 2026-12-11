// Package normalize holds the source-independent rules that turn labels,
// titles and authors into priority fields. Connectors call Apply after
// mapping their raw payloads onto model.Item.
package normalize

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/jfryman/tally/internal/config"
	"github.com/jfryman/tally/internal/model"
)

var (
	sizeL = regexp.MustCompile(`(?i)umbrella|epic|full port|\bphase\b|\bp[2-8]\b|platform|fleet|redesign|migration`)
	sizeS = regexp.MustCompile(`(?i)\b(tidy|rename|verify|confirm|bump|typo|note)\b`)
	// Scoped labels: impact::3, urgency-2 (GitHub has no scoped labels), size::S, blocked::alice.
	scoped = regexp.MustCompile(`^(impact|urgency|size|blocked|agent)(?:::|-)(.+)$`)
)

// Apply fills priority fields from labels, author and title. Fields a
// connector already set (e.g. from plan frontmatter) are kept.
func Apply(c *config.Config, it *model.Item) {
	for _, l := range it.Labels {
		if m := scoped.FindStringSubmatch(strings.ToLower(l)); m != nil {
			switch m[1] {
			case "impact":
				if n, err := strconv.Atoi(m[2]); err == nil && n >= 1 && n <= 3 && it.Impact == 0 {
					it.Impact = n
				}
			case "urgency":
				if n, err := strconv.Atoi(m[2]); err == nil && n >= 1 && n <= 3 && it.Urgency == 0 {
					it.Urgency = n
				}
			case "size":
				if s := strings.ToUpper(m[2]); (s == "S" || s == "M" || s == "L") && it.Size == "" {
					it.Size = s
				}
			case "blocked":
				if it.BlockedOn == "" {
					it.BlockedOn = m[2]
				}
			case "agent":
				if m[2] == "ok" {
					it.AgentOK = true
				}
			}
		}
		if inFold(c.Labels.Asked, l) {
			it.Asked = true
		}
		if inFold(c.Labels.Promised, l) {
			it.Promised = true
		}
		if inFold(c.Labels.AgentOK, l) {
			it.AgentOK = true
		}
		if inFold(c.Labels.BlockedOwn, l) && it.BlockedOn == "" {
			it.BlockedOn = c.Owner
		}
		if inFold(c.Labels.BlockedExt, l) && it.BlockedOn == "" {
			it.BlockedOn = "external"
		}
		if inFold(c.Labels.Security, l) {
			it.Security = true
		}
		if inFold(c.Labels.Idea, l) && it.Kind == model.KindIssue {
			it.Kind = model.KindIdea
		}
	}
	if c.IsBot(it.Author) || inFold(c.BotTitles, it.Title) {
		it.Bot = true
	}
	if strings.HasPrefix(it.Title, "[SECURITY]") {
		it.Security = true
	}
	// A blocked name that is a known username maps to its tally name.
	if h := c.HumanOf(it.BlockedOn); h != "" {
		it.BlockedOn = h
	}
	// Open, non-draft MRs by an agent wait on a human review.
	if it.Kind == model.KindMR && it.State == model.StateOpen && !it.Bot && c.IsAgent(it.Author) && it.BlockedOn == "" {
		it.BlockedOn = reviewer(c, it)
	}
	if it.Size == "" {
		it.Size = GuessSize(it)
	}
}

func reviewer(c *config.Config, it *model.Item) string {
	for _, r := range it.Reviewers {
		if h := c.HumanOf(r); h != "" {
			return h
		}
	}
	return c.Owner
}

// GuessSize is the fallback when no size label exists.
func GuessSize(it *model.Item) string {
	switch {
	case it.Kind == model.KindMR || it.Bot:
		return "S"
	case sizeL.MatchString(it.Title):
		return "L"
	case sizeS.MatchString(it.Title):
		return "S"
	}
	return "M"
}

// Excerpt trims a body to n runes on one line.
func Excerpt(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func inFold(list []string, s string) bool {
	for _, x := range list {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}
