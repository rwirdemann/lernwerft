package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDeckPath(t *testing.T) {
	if got, want := deckPath(filepath.Join("cards", "neural-networks")), filepath.Join("cards", "neural-networks", "neural-networks.json"); got != want {
		t.Errorf("deckPath = %q, want %q", got, want)
	}
}

func TestDeckDueAndSave(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "topic")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	d, err := loadDeck(dir)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	d.States["fresh.md"] = cardState{Interval: "10m", Last: now.Add(-5 * time.Minute)}
	d.States["old.md"] = cardState{Interval: "1d", Last: now.Add(-25 * time.Hour)}
	d.States["gone.md"] = cardState{Interval: "8d", Last: now}

	names := []string{"new.md", "fresh.md", "old.md"}
	due := d.dueCards(names, now)
	if len(due) != 2 || due[0] != "new.md" || due[1] != "old.md" {
		t.Errorf("due = %v, want [new.md old.md]", due)
	}
	if n := d.pickDue([]string{"fresh.md"}, now); n != "" {
		t.Errorf("pickDue = %q, want none", n)
	}

	if err := d.save(names); err != nil {
		t.Fatal(err)
	}
	d2, err := loadDeck(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := d2.States["gone.md"]; ok {
		t.Error("entry of deleted card was not pruned")
	}
	if got := d2.States["old.md"]; got.Interval != "1d" || !got.Last.Equal(now.Add(-25*time.Hour)) {
		t.Errorf("old.md = %+v after round trip", got)
	}
}
