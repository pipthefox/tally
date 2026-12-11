package score

import (
	"strings"
	"testing"
	"time"

	"github.com/jfryman/tally/internal/config"
	"github.com/jfryman/tally/internal/model"
)

var now = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func ptr(t time.Time) *time.Time { return &t }

// The three worked examples from the design (backlog-wrangle §5).
func TestScoreDesignExamples(t *testing.T) {
	c := config.Default()
	cases := []struct {
		name string
		it   model.Item
		want float64
	}{
		{"kubectl fix: I3 U3 S, promised, agent", model.Item{Kind: model.KindIssue, Impact: 3, Urgency: 3, Size: "S", Promised: true, AgentOK: true}, 11},
		{"apt key: I2, due in 18d, S, promised, agent", model.Item{Kind: model.KindIssue, Impact: 2, Due: ptr(now.Add(18 * 24 * time.Hour)), Size: "S", Promised: true, AgentOK: true}, 8},
		{"service P0: I3 U3 L, asked, unblocks, agent", model.Item{Kind: model.KindIssue, Impact: 3, Urgency: 3, Size: "L", Asked: true, Unblocks: 3, AgentOK: true}, 7.25},
	}
	for _, tc := range cases {
		got := Score(c, tc.it, now)
		if got.Score != tc.want {
			t.Errorf("%s: score %v, want %v (%s)", tc.name, got.Score, tc.want, got.Explain)
		}
		if !strings.Contains(got.Explain, "→") {
			t.Errorf("%s: explanation missing result: %q", tc.name, got.Explain)
		}
	}
}

func TestDefaults(t *testing.T) {
	c := config.Default()
	// Nothing set: I2 (default) × U1 (someday) ÷ M2 = 1
	if got := Score(c, model.Item{Kind: model.KindIssue}, now).Score; got != 1 {
		t.Errorf("default score %v, want 1", got)
	}
	// Idea: impact 1.
	if i, _ := Impact(model.Item{Kind: model.KindIdea}); i != 1 {
		t.Errorf("idea impact %d", i)
	}
	// Security: impact 3.
	if i, _ := Impact(model.Item{Security: true}); i != 3 {
		t.Errorf("security impact %d", i)
	}
	// MR in flight: urgency 2.
	if u, _ := Urgency(model.Item{Kind: model.KindMR}, now); u != 2 {
		t.Errorf("mr urgency %d", u)
	}
	// Recent human activity: urgency 2; old: 1.
	if u, _ := Urgency(model.Item{LastHumanActivity: now.Add(-3 * 24 * time.Hour)}, now); u != 2 {
		t.Errorf("active urgency %d", u)
	}
	if u, _ := Urgency(model.Item{LastHumanActivity: now.Add(-30 * 24 * time.Hour)}, now); u != 1 {
		t.Errorf("idle urgency %d", u)
	}
}

func TestDueRaisesUrgency(t *testing.T) {
	cases := []struct {
		days float64
		want int
	}{{-2, 3}, {0, 3}, {30, 3}, {45, 2}, {90, 1}}
	for _, tc := range cases {
		it := model.Item{Due: ptr(now.Add(time.Duration(tc.days*24) * time.Hour))}
		if u, _ := Urgency(it, now); u != tc.want {
			t.Errorf("due in %vd: urgency %d, want %d", tc.days, u, tc.want)
		}
	}
	// A due date beats a lower urgency label.
	if u, _ := Urgency(model.Item{Urgency: 1, Due: ptr(now.Add(24 * time.Hour))}, now); u != 3 {
		t.Errorf("due should override label, got %d", u)
	}
}

func TestEffortAndWeights(t *testing.T) {
	c := config.Default()
	for size, want := range map[string]float64{"S": 1, "M": 2, "L": 4, "": 2, "x": 2} {
		if got := Effort(c, model.Item{Size: size}); got != want {
			t.Errorf("effort(%q)=%v want %v", size, got, want)
		}
	}
	c.Score.BoostAgent = 5
	if got := Score(c, model.Item{AgentOK: true}, now).Score; got != 6 {
		t.Errorf("custom agent boost: %v", got)
	}
}

func TestStale(t *testing.T) {
	c := config.Default()
	if !Stale(c, model.Item{LastHumanActivity: now.Add(-61 * 24 * time.Hour)}, now) {
		t.Error("61d should be stale")
	}
	if Stale(c, model.Item{LastHumanActivity: now.Add(-59 * 24 * time.Hour)}, now) {
		t.Error("59d should not be stale")
	}
	if !Stale(c, model.Item{Created: now.Add(-100 * 24 * time.Hour)}, now) {
		t.Error("created 100d ago with no activity should be stale")
	}
	if Stale(c, model.Item{}, now) {
		t.Error("unknown times are not stale")
	}
}
