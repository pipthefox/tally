package digest

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jfryman/tally/internal/model"
	"github.com/jfryman/tally/internal/store"
	"github.com/jfryman/tally/internal/testcfg"
)

var now = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func TestLinkFormat(t *testing.T) {
	it := model.Item{Ref: "acme/tool#12", URL: "https://gitlab.example.com/acme/tool/-/issues/12", Title: "Fix [the] *thing*"}
	want := `[acme/tool#12](https://gitlab.example.com/acme/tool/-/issues/12) Fix \[the\] \*thing\*`
	if got := Link(it); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
	// URLs that would break a Markdown link are encoded.
	it.URL = "https://x.example.com/a b/(c)"
	if got := Link(it); !strings.Contains(got, "(https://x.example.com/a%20b/%28c%29)") {
		t.Errorf("url not escaped: %s", got)
	}
}

var linkRx = regexp.MustCompile(`^\[[^\]]*(\\\][^\]]*)*\]\(https?://[^\s()]+\)`)

func TestDigestEveryItemIsALink(t *testing.T) {
	c := testcfg.Config()
	items := []model.Item{
		{Key: "g:a/b#1", Source: "g", Kind: model.KindIssue, Ref: "a/b#1", URL: "https://gl.example.com/a/b/-/issues/1", Title: "top", Score: 9, Size: "S", LastHumanActivity: now},
		{Key: "g:a/b!2", Source: "g", Kind: model.KindMR, Ref: "a/b!2", URL: "https://gl.example.com/a/b/-/merge_requests/2", Title: "review me", BlockedOn: "alice", LastHumanActivity: now},
		{Key: "g:a/b#3", Source: "g", Kind: model.KindIssue, Ref: "a/b#3", URL: "https://gl.example.com/a/b/-/issues/3", Title: "old", Created: now.AddDate(0, -6, 0)},
		{Key: "g:a/b!4", Source: "g", Kind: model.KindMR, Ref: "a/b!4", URL: "https://gl.example.com/a/b/-/merge_requests/4", Title: "[SECURITY] bump", Bot: true, Security: true, Project: "a/b"},
	}
	runs := []store.Run{{Source: "g", Finished: now.Add(-5 * time.Minute), Status: "ok", Items: 4}}
	out := Render(c, items, runs, now, Options{})
	for _, want := range []string{"## Next 1", "1. [a/b#1](https://gl.example.com/a/b/-/issues/1) top (9.0; S)", "## Waiting on alice (1)", "- [a/b!2](https://gl.example.com/a/b/-/merge_requests/2) review me", "## Stale: 1 items", "- oldest: [a/b#3]", "Bot noise: 1 items in 1 repos folded (1 security)", "- g: ok, 4 items, 5m0s ago"} {
		if !strings.Contains(out, want) {
			t.Errorf("digest missing %q:\n%s", want, out)
		}
	}
	// Every list line that names an item starts with a well-formed link.
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimPrefix(l, "- oldest: ")
		l = regexp.MustCompile(`^(\d+\. |- )`).ReplaceAllString(l, "")
		if strings.HasPrefix(l, "[") && !linkRx.MatchString(l) {
			t.Errorf("malformed link line: %q", l)
		}
	}
}
