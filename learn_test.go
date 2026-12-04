package main

import (
	"strings"
	"testing"
)

func TestHideAnswer(t *testing.T) {
	md := "# Q?\n\n## Antwort\n\nsecret\n\n### Beispiel\n\nmore secret\n```\n## not a heading\n```\n\n## Notes\n\nvisible\n"
	got, found := hideAnswer(md)
	if !found {
		t.Fatal("answer section not found")
	}
	for _, s := range []string{"secret", "Beispiel", "not a heading"} {
		if strings.Contains(got, s) {
			t.Errorf("%q should be hidden:\n%s", s, got)
		}
	}
	for _, s := range []string{"# Q?", "## Antwort", answerPlaceholder, "## Notes", "visible"} {
		if !strings.Contains(got, s) {
			t.Errorf("%q should be visible:\n%s", s, got)
		}
	}
}

func TestHideAnswerNoSection(t *testing.T) {
	md := "# Q?\n\njust text\n"
	got, found := hideAnswer(md)
	if found || got != md {
		t.Errorf("expected unchanged, got found=%v:\n%s", found, got)
	}
}
