package store

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jfryman/tally/internal/model"
)

var now = time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(context.Background(), filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func fixed(it model.Item) (float64, string) { return 1, "fixed" }

func sample() []model.Item {
	return []model.Item{
		{Key: "gl:a/b#1", Source: "gl", Kind: model.KindIssue, Ref: "a/b#1", URL: "https://x/a/b/-/issues/1", Title: "one", State: "open", Labels: []string{"z", "a"}, Refs: []string{"a/b#2"}},
		{Key: "gl:a/b#2", Source: "gl", Kind: model.KindIssue, Ref: "a/b#2", URL: "https://x/a/b/-/issues/2", Title: "two", State: "open"},
	}
}

// dump returns every row of the tables a sync may touch (not sync_runs, the log of attempts).
func dump(t *testing.T, s *Store) string {
	t.Helper()
	var b strings.Builder
	for _, q := range []string{
		`SELECT key||'|'||hash||'|'||data||'|'||first_seen||'|'||changed_at||'|'||COALESCE(gone_at,'') FROM items ORDER BY key`,
		`SELECT from_key||'|'||to_ref||'|'||kind FROM links ORDER BY 1`,
		`SELECT id||'|'||at||'|'||kind||'|'||key FROM events ORDER BY id`,
	} {
		rows, err := s.DB.Query(q)
		if err != nil {
			t.Fatal(err)
		}
		for rows.Next() {
			var l string
			_ = rows.Scan(&l)
			b.WriteString(l + "\n")
		}
		rows.Close()
	}
	return b.String()
}

func TestSyncIdempotent(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	r1, err := s.Sync(ctx, "gl", sample(), now, fixed)
	if err != nil || r1.Added != 2 {
		t.Fatalf("first sync %+v %v", r1, err)
	}
	before := dump(t, s)
	// Same data later, and with labels in another order: no diff at all.
	again := sample()
	again[0].Labels = []string{"a", "z"}
	r2, err := s.Sync(ctx, "gl", again, now.Add(time.Hour), fixed)
	if err != nil {
		t.Fatal(err)
	}
	if r2.Added+r2.Changed+r2.Gone != 0 {
		t.Errorf("second sync changed things: %+v", r2)
	}
	if after := dump(t, s); after != before {
		t.Errorf("two syncs differ:\n--- before\n%s--- after\n%s", before, after)
	}
}

func TestSyncChangeGoneBack(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	if _, err := s.Sync(ctx, "gl", sample(), now, fixed); err != nil {
		t.Fatal(err)
	}
	ch := sample()[:1]
	ch[0].Title = "one (renamed)"
	r, err := s.Sync(ctx, "gl", ch, now.Add(time.Hour), fixed)
	if err != nil || r.Changed != 1 || r.Gone != 1 {
		t.Fatalf("%+v %v", r, err)
	}
	items, _ := s.Items(ctx)
	if len(items) != 1 || items[0].Title != "one (renamed)" {
		t.Fatalf("live items %+v", items)
	}
	var n int
	_ = s.DB.QueryRow(`SELECT COUNT(*) FROM items`).Scan(&n)
	if n != 2 {
		t.Errorf("gone items must be kept, rows=%d", n)
	}
	r, _ = s.Sync(ctx, "gl", sample(), now.Add(2*time.Hour), fixed)
	if r.Changed != 2 { // renamed back + returned
		t.Errorf("back: %+v", r)
	}
	var kinds string
	_ = s.DB.QueryRow(`SELECT group_concat(kind, ',') FROM (SELECT kind FROM events ORDER BY id)`).Scan(&kinds)
	if kinds != "added,added,changed,gone,changed,back" {
		t.Errorf("events %s", kinds)
	}
	// Another source's sync never touches gl's items.
	if _, err := s.Sync(ctx, "gh", nil, now, fixed); err != nil {
		t.Fatal(err)
	}
	if items, _ := s.Items(ctx); len(items) != 2 {
		t.Errorf("other source affected gl: %d", len(items))
	}
}

func TestRunsAndBackup(t *testing.T) {
	s := open(t)
	ctx := context.Background()
	_, _ = s.Sync(ctx, "gl", sample(), now, fixed)
	_ = s.RecordRun(ctx, "gl", now, now, "ok", Result{Items: 2}, "")
	_ = s.RecordRun(ctx, "gl", now.Add(time.Hour), now.Add(time.Hour), "error", Result{}, "boom")
	runs, err := s.LastRuns(ctx)
	if err != nil || len(runs) != 1 || runs[0].Status != "error" || !runs[0].LastOK.Equal(now) {
		t.Fatalf("runs %+v %v", runs, err)
	}
	out := filepath.Join(t.TempDir(), "copy.db")
	if err := s.Backup(ctx, out); err != nil {
		t.Fatal(err)
	}
	c, err := Open(ctx, out)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	items, _ := c.Items(ctx)
	if len(items) != 2 {
		t.Errorf("backup has %d items", len(items))
	}
	if v, _ := c.SchemaVersion(ctx); v != len(migrations) {
		t.Errorf("schema %d", v)
	}
}
