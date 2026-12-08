package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitCard(t *testing.T) {
	q, a := splitCard("# Was ist $x$?\n\nKontext\n\n## Antwort\n\nEine Zahl.\n\n```\n## Answer\n```\n")
	if q != "Was ist $x$?\n\nKontext" {
		t.Errorf("front: %q", q)
	}
	if a != "Eine Zahl.\n\n```\n## Answer\n```" {
		t.Errorf("back: %q", a)
	}
	if q, a := splitCard("# Q\nText"); q != "Q\nText" || a != "" {
		t.Errorf("no answer: %q / %q", q, a)
	}
}

func TestAnkiHTMLMath(t *testing.T) {
	got, err := ankiHTML("Mit $a_1 * b_2$ und\n\n$$\nx < y * z\n$$\n\nPreis \\$5 und `$code$`")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`\(a_1 * b_2\)`,
		"<div>\\[x &lt; y * z\\]</div>",
		"Preis $5",
		"<code>$code$</code>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestAnkiHTMLFenceKeepsDollar(t *testing.T) {
	got, _ := ankiHTML("```\necho $HOME $PATH\n```")
	if !strings.Contains(got, "echo $HOME $PATH") {
		t.Errorf("math replaced inside fence: %s", got)
	}
}

func TestExportAnkiTopic(t *testing.T) {
	t.Chdir(t.TempDir())
	cardsDir = "cards"
	for p, c := range map[string]string{
		"cards/nn/a.md":  "# Was ist \"ReLU\"?\n## Antwort\n$\\max(0,x)$\n",
		"cards/att/b.md": "# Q\n## Answer\nA\n",
	} {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(c), 0o644)
	}
	var b strings.Builder
	n, err := exportAnki(&b, "nn")
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	out := b.String()
	if !strings.HasPrefix(out, "#separator:tab\n#html:true\n") {
		t.Errorf("header missing: %q", out)
	}
	if !strings.Contains(out, "\"<p>Was ist &quot;ReLU&quot;?</p>\"\t\"<p>\\(\\max(0,x)\\)</p>\"\t\"nn\"\t\"nn\"\n") {
		t.Errorf("unexpected row:\n%s", out)
	}
	if _, err := exportAnki(&b, "nope"); err == nil {
		t.Error("expected error for unknown topic")
	}
}
