package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadCardsWithTopics(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, p := range []string{
		"cards/root.md",
		"cards/neural-networks/a.md",
		"cards/math/linear/b.md",
		"cards/.hidden/x.md",
		"cards/math/notes.txt",
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("# "+p+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cards, err := loadCards()
	if err != nil {
		t.Fatal(err)
	}
	want := []struct{ path, topic string }{
		{"cards/root.md", ""},
		{"cards/math/linear/b.md", "math/linear"},
		{"cards/neural-networks/a.md", "neural-networks"},
	}
	if len(cards) != len(want) {
		t.Fatalf("got %d cards, want %d: %+v", len(cards), len(want), cards)
	}
	for i, w := range want {
		if cards[i].path != filepath.FromSlash(w.path) || cards[i].topic != w.topic {
			t.Errorf("card %d = (%q, %q), want (%q, %q)", i, cards[i].path, cards[i].topic, w.path, w.topic)
		}
	}
}
