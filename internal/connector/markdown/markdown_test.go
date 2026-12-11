package markdown

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jfryman/tally/internal/config"
	"github.com/jfryman/tally/internal/model"
	"github.com/jfryman/tally/internal/testcfg"
)

func byPath(items []model.Item) map[string]model.Item {
	m := map[string]model.Item{}
	for _, it := range items {
		m[it.Ref] = it
	}
	return m
}

func TestFetchDir(t *testing.T) {
	c := testcfg.Config()
	m, err := New(c, c.Sources[2])
	if err != nil {
		t.Fatal(err)
	}
	items, err := m.Fetch(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := byPath(items)
	if len(got) != 3 {
		t.Fatalf("want 3 open plans (done + placeholder skipped), got %d: %v", len(got), got)
	}
	s := got["plans/active/storage.md"]
	if s.Key != "plans:plans/active/storage.md" || s.Title != "Storage relayout" || s.Kind != model.KindPlan {
		t.Errorf("identity %+v", s)
	}
	if s.URL != "https://gitlab.example.com/acme/notes/-/blob/main/plans/active/storage.md" {
		t.Errorf("url %q", s.URL)
	}
	if s.Impact != 3 || s.Size != "L" || s.BlockedOn != "alice" {
		t.Errorf("frontmatter fields %+v", s)
	}
	if strings.Join(s.Refs, ",") != "acme/backlog#129,acme/infra!12" {
		t.Errorf("refs %v", s.Refs)
	}
	if !strings.Contains(s.Excerpt, "[1/3 done]") {
		t.Errorf("excerpt %q", s.Excerpt)
	}
	if u := got["plans/active/upstream.md"]; u.BlockedOn != "external" {
		t.Errorf("blocked plan: %q", u.BlockedOn)
	}
	if k := got["plans/ideas/kiosk.md"]; k.Kind != model.KindIdea || k.State != model.StateIdea {
		t.Errorf("idea: %+v", k)
	}
}

func TestNormalizeStatusForms(t *testing.T) {
	c := testcfg.Config()
	cases := map[string]string{
		"# T\n**Status:** for review, nothing built yet. Long enough body text here.": "alice",
		"# T\nstatus: needs alice to pick an option. Long enough body text here..":    "alice",
		"# T\nstatus: in progress, step 3 of 5. Long enough body text goes here..":    "",
	}
	for body, want := range cases {
		it, ok := Normalize(c, "p", File{Path: "x.md", Body: body})
		if !ok || it.BlockedOn != want {
			t.Errorf("%q: ok=%v blocked=%q want %q", body, ok, it.BlockedOn, want)
		}
	}
}

// GitLab backend: every project ("*"), tree under lode/plans, raw + last commit.
func TestFetchGitLab(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		p := r.URL.EscapedPath()
		switch {
		case p == "/api/v4/projects":
			fmt.Fprint(w, `[{"id":1,"path_with_namespace":"infra/a","default_branch":"main","web_url":"https://gl.example.com/infra/a"},
			                {"id":2,"path_with_namespace":"infra/b","default_branch":"main","web_url":"https://gl.example.com/infra/b"}]`)
		case p == "/api/v4/projects/1/repository/tree":
			fmt.Fprint(w, `[{"id":"abc","type":"blob","path":"lode/plans/next.md"},{"id":"d","type":"tree","path":"lode/plans/x"}]`)
		case p == "/api/v4/projects/2/repository/tree":
			http.NotFound(w, r)
		case strings.HasPrefix(p, "/api/v4/projects/1/repository/files/"):
			fmt.Fprint(w, "# Next steps\nstatus: phase 2 open\n\n- [ ] wire the exporter into the dashboard\n")
		case p == "/api/v4/projects/1/repository/commits":
			fmt.Fprint(w, `[{"committed_date":"2026-12-01T10:00:00Z"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("TALLY_TEST_TOKEN", "tok")
	c := testcfg.Config()
	s := config.Source{Name: "lode", Kind: "markdown", URL: srv.URL, TokenEnv: "TALLY_TEST_TOKEN", Project: "*", Paths: []string{"lode/plans"}}
	m, err := New(c, s)
	if err != nil {
		t.Fatal(err)
	}
	items, err := m.Fetch(context.Background(), nil)
	if err != nil || len(items) != 1 {
		t.Fatalf("items %v err %v", items, err)
	}
	it := items[0]
	if it.Ref != "infra/a:lode/plans/next.md" || it.URL != "https://gl.example.com/infra/a/-/blob/main/lode/plans/next.md" || it.Title != "Next steps" {
		t.Errorf("%+v", it)
	}
	first := calls
	if _, err := m.Fetch(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if calls-first != 3 { // projects + 2 trees; the unchanged blob is cached
		t.Errorf("second fetch made %d calls, want 3", calls-first)
	}
}
