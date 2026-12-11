// Package score is the priority model as code (backlog-wrangle §5):
//
//	score = Impact × Urgency ÷ Effort + boosts
//
// Impact and Urgency are 1-3, Effort comes from size (S=1, M=2, L=4 by
// default). Boosts: asked, promised, unblocks others, agent can finish it.
// Blocked and stale items are gated out of "next" by views, not scored down.
// Score is a pure function of the item, the time and the weights.
package score

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/jfryman/tally/internal/config"
	"github.com/jfryman/tally/internal/model"
)

// Result is a score with a one-line explanation.
type Result struct {
	Score   float64
	Explain string
}

// Impact returns the item's impact (1-3) and where it came from.
func Impact(it model.Item) (int, string) {
	switch {
	case it.Impact > 0:
		return it.Impact, "label"
	case it.Security:
		return 3, "security"
	case it.Kind == model.KindIdea || it.State == model.StateIdea:
		return 1, "idea"
	}
	return 2, "default"
}

// Urgency returns the item's urgency (1-3) at now, and why. A due date
// raises it as it approaches, so it is recomputed on every sync.
func Urgency(it model.Item, now time.Time) (int, string) {
	if it.Due != nil {
		days := it.Due.Sub(now).Hours() / 24
		switch {
		case days <= 30:
			return 3, fmt.Sprintf("due in %.0fd", math.Max(days, 0))
		case days <= 60:
			return 2, fmt.Sprintf("due in %.0fd", days)
		}
	}
	if it.Urgency > 0 {
		return it.Urgency, "label"
	}
	if it.Kind == model.KindMR {
		return 2, "in flight"
	}
	if !it.LastHumanActivity.IsZero() && now.Sub(it.LastHumanActivity) <= 14*24*time.Hour {
		return 2, "active ≤14d"
	}
	return 1, "someday"
}

// Effort maps size to effort with the configured table.
func Effort(c *config.Config, it model.Item) float64 {
	if e, ok := c.Score.Effort[strings.ToUpper(it.Size)]; ok && e > 0 {
		return e
	}
	if e, ok := c.Score.Effort["M"]; ok && e > 0 {
		return e
	}
	return 2
}

// Score computes the item's score at now.
func Score(c *config.Config, it model.Item, now time.Time) Result {
	imp, impWhy := Impact(it)
	urg, urgWhy := Urgency(it, now)
	eff := Effort(c, it)
	s := float64(imp) * float64(urg) / eff
	parts := []string{fmt.Sprintf("I%d(%s)×U%d(%s)÷E%g(%s)=%.2f", imp, impWhy, urg, urgWhy, eff, sizeOr(it.Size), s)}
	add := func(cond bool, v float64, name string) {
		if cond && v != 0 {
			s += v
			parts = append(parts, fmt.Sprintf("+%g %s", v, name))
		}
	}
	add(it.Asked, c.Score.BoostAsked, "asked")
	add(it.Promised, c.Score.BoostPromised, "promised")
	add(it.Unblocks > 0, c.Score.BoostUnblocks, fmt.Sprintf("unblocks %d", it.Unblocks))
	add(it.AgentOK, c.Score.BoostAgent, "agent-ok")
	s = math.Round(s*100) / 100
	return Result{Score: s, Explain: strings.Join(parts, " ") + fmt.Sprintf(" → %.2f", s)}
}

// Stale reports whether the item has had no human activity for StaleDays.
// Items with no known activity time fall back to created.
func Stale(c *config.Config, it model.Item, now time.Time) bool {
	t := it.LastHumanActivity
	if t.IsZero() {
		t = it.Created
	}
	if t.IsZero() {
		return false
	}
	return now.Sub(t) > time.Duration(c.StaleDays)*24*time.Hour
}

func sizeOr(s string) string {
	if s == "" {
		return "M"
	}
	return s
}
