package gitlab

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jfryman/tally/internal/config"
	"github.com/jfryman/tally/internal/connector"
	"github.com/jfryman/tally/internal/model"
	"github.com/jfryman/tally/internal/testcfg"
)

func load[T any](t *testing.T, f string) T {
	t.Helper()
	b, err := os.ReadFile("testdata/" + f)
	if err != nil {
		t.Fatal(err)
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestNormalizeIssue(t *testing.T) {
	c := testcfg.Config()
	is := load[[]Issue](t, "issues.json")
	notes := load[[]Note](t, "notes.json")

	a := NormalizeIssue(c, "gitlab", is[0], LastHuman(c, notes))
	if a.Key != "gitlab:acme/backlog#12" || a.Ref != "acme/backlog#12" || a.Project != "acme/backlog" {
		t.Errorf("identity: %+v", a)
	}
	if a.URL != "https://gitlab.example.com/acme/backlog/-/issues/12" {
		t.Errorf("url %q", a.URL)
	}
	if a.Impact != 3 || a.Size != "S" || !a.Promised || !a.AgentOK || a.Unblocks != 1 || a.BlockedOn != "" {
		t.Errorf("priority fields: %+v", a)
	}
	if a.Due == nil || a.Due.Format("2006-01-02") != "2026-12-29" {
		t.Errorf("due %v", a.Due)
	}
	// Newest human note is alice's 12-05 (system and bot notes are skipped).
	if got := a.LastHumanActivity.Format(time.RFC3339); got != "2026-12-05T08:00:00Z" {
		t.Errorf("last human %s", got)
	}

	b := NormalizeIssue(c, "gitlab", is[1], time.Time{})
	if b.BlockedOn != "alice" {
		t.Errorf("decision-needed should block on the owner, got %q", b.BlockedOn)
	}
	// No notes: activity is creation, not the polluted updated_at.
	if !b.LastHumanActivity.Equal(b.Created) {
		t.Errorf("activity %v, want created %v", b.LastHumanActivity, b.Created)
	}

	d := NormalizeIssue(c, "gitlab", is[2], time.Time{})
	if !d.Bot {
		t.Error("Dependency Dashboard should be bot noise")
	}
}

func TestNormalizeMR(t *testing.T) {
	c := testcfg.Config()
	ms := load[[]MR](t, "mrs.json")
	a := NormalizeMR(c, "gitlab", ms[0])
	if a.Kind != model.KindMR || a.Ref != "acme/backlog!41" || a.Project != "acme/backlog" {
		t.Errorf("identity %+v", a)
	}
	if a.BlockedOn != "alice" {
		t.Errorf("agent MR should wait on its reviewer, got %q", a.BlockedOn)
	}
	if a.Size != "S" {
		t.Errorf("MR size %q", a.Size)
	}
	if b := NormalizeMR(c, "gitlab", ms[1]); !b.Bot || b.BlockedOn != "" {
		t.Errorf("renovate MR: %+v", b)
	}
	if d := NormalizeMR(c, "gitlab", ms[2]); d.State != model.StateDraft || d.BlockedOn != "" {
		t.Errorf("draft MR should not wait on review: %+v", d)
	}
}

// Fetch end to end against a fake API: pagination, notes reuse via prev.
func TestFetch(t *testing.T) {
	var noteCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("PRIVATE-TOKEN") != "tok" {
			http.Error(w, "no", 401)
			return
		}
		switch {
		case r.URL.Path == "/api/v4/issues" && r.URL.Query().Get("page") == "":
			w.Header().Set("Link", `<`+"http://"+r.Host+`/api/v4/issues?page=2>; rel="next"`)
			b, _ := os.ReadFile("testdata/issues.json")
			var all []json.RawMessage
			_ = json.Unmarshal(b, &all)
			_ = json.NewEncoder(w).Encode(all[:2])
		case r.URL.Path == "/api/v4/issues":
			b, _ := os.ReadFile("testdata/issues.json")
			var all []json.RawMessage
			_ = json.Unmarshal(b, &all)
			_ = json.NewEncoder(w).Encode(all[2:])
		case r.URL.Path == "/api/v4/merge_requests":
			b, _ := os.ReadFile("testdata/mrs.json")
			_, _ = w.Write(b)
		case strings.HasSuffix(r.URL.Path, "/notes"):
			noteCalls++
			b, _ := os.ReadFile("testdata/notes.json")
			_, _ = w.Write(b)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("TALLY_TEST_TOKEN", "tok")
	c := testcfg.Config()
	src := c.Sources[0]
	src.URL = srv.URL
	g, err := New(c, src)
	if err != nil {
		t.Fatal(err)
	}
	items, err := g.Fetch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 6 {
		t.Fatalf("got %d items, want 6", len(items))
	}
	if noteCalls != 1 { // only the issue with user notes
		t.Errorf("note calls %d, want 1", noteCalls)
	}
	prev := map[string]connector.Prev{}
	for _, it := range items {
		prev[it.Key] = connector.Prev{Updated: it.Updated, LastHuman: it.LastHumanActivity}
	}
	if _, err := g.Fetch(context.Background(), prev); err != nil {
		t.Fatal(err)
	}
	if noteCalls != 1 {
		t.Errorf("unchanged issue re-fetched notes (%d calls)", noteCalls)
	}
}

func TestOptionalWithoutToken(t *testing.T) {
	c := testcfg.Config()
	s := config.Source{Name: "gl2", Kind: "gitlab", TokenEnv: "TALLY_NOPE", Optional: true}
	if _, err := New(c, s); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Errorf("want disabled, got %v", err)
	}
}
