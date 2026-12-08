package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestToMochiContent(t *testing.T) {
	in := "# Was ist $\\sigma$?\n\n## Answer\n\nDie Wurzel der Varianz.\n\n---\n\n## Beispiel\n\n```\n## Answer\n---\n```\n"
	want := "# Was ist $\\sigma$?\n\n---\n\nDie Wurzel der Varianz.\n\n----\n\n## Beispiel\n\n```\n## Answer\n---\n```\n"
	if got := toMochiContent(in); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestToMochiContentAntwortAndNoAnswer(t *testing.T) {
	if got := toMochiContent("# Q\n## Antwort\nA\n## Answer\nB"); got != "# Q\n---\nA\n## Answer\nB\n" {
		t.Errorf("only the first answer heading should split: %q", got)
	}
	if got := toMochiContent("# Q\nnur Text\n"); got != "# Q\nnur Text\n" {
		t.Errorf("card without answer should stay one-sided: %q", got)
	}
}

func TestEdnString(t *testing.T) {
	got := ednString("a \"b\"\n\\frac\t")
	want := `"a \"b\"\n\\frac\t"`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestExportMochi(t *testing.T) {
	t.Chdir(t.TempDir())
	files := map[string]string{
		"cards/root.md":      "# Root\n## Answer\nR\n",
		"cards/nn/a.md":      "# A\n## Answer\n$x$\n",
		"cards/nn/b.md":      "# B\n## Antwort\nB\n",
		"cards/nn/deck.json": "{}",
	}
	for p, c := range files {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var buf bytes.Buffer
	n, err := exportMochi(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("exported %d cards, want 3", n)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 1 || zr.File[0].Name != "data.edn" {
		t.Fatalf("archive should contain only data.edn, got %v", zr.File)
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := io.ReadAll(rc)
	rc.Close()
	want := `{:version 2
 :decks [{:name "cards"
          :cards [{:content "# Root\n---\nR\n"}]}
         {:name "nn"
          :cards [{:content "# A\n---\n$x$\n"}
                  {:content "# B\n---\nB\n"}]}]}
`
	if got := string(data); got != want {
		t.Errorf("data.edn:\n%s\nwant:\n%s", got, want)
	}
	if strings.Contains(string(data), "deck.json") {
		t.Error("non-card files must not be exported")
	}
}
