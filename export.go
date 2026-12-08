package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Export to Mochi (https://mochi.cards). A .mochi file is a zip archive with
// a data.edn describing decks and cards (format version 2). Each topic
// becomes a deck; card content is Markdown where a line "---" separates the
// sides, so the "## Answer" heading is replaced by that separator. Mochi
// renders $…$ and $$…$$ with KaTeX, so math is passed through unchanged.

// toMochiContent converts a card to Mochi Markdown: the first "## Answer" /
// "## Antwort" heading outside code fences becomes the side separator "---".
// Existing "---" lines outside fences would create extra sides in Mochi, so
// they are turned into "----" (a horizontal rule in Mochi).
func toMochiContent(md string) string {
	lines := strings.Split(strings.TrimSpace(md), "\n")
	inFence, split := false, false
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		switch {
		case t == "---":
			lines[i] = "----"
		case !split && answerHeading.MatchString(t):
			lines[i] = "---"
			split = true
		}
	}
	return strings.Join(lines, "\n") + "\n"
}

// ednString quotes s as an EDN string literal.
func ednString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)
	return `"` + r.Replace(s) + `"`
}

// mochiDeckName returns the deck name for a topic; cards directly in the
// cards directory go into a deck named after that directory.
func mochiDeckName(topic string) string {
	if topic != "" {
		return topic
	}
	if name := filepath.Base(cardsDir); name != "." && name != string(filepath.Separator) {
		return name
	}
	return "lernwerft"
}

// mochiEDN builds the data.edn content for the given cards (grouped by topic,
// as returned by loadCards).
func mochiEDN(cards []card) (string, error) {
	var b strings.Builder
	b.WriteString("{:version 2\n :decks [")
	for i := 0; i < len(cards); {
		topic := cards[i].topic
		if i > 0 {
			b.WriteString("\n         ")
		}
		fmt.Fprintf(&b, "{:name %s\n          :cards [", ednString(mochiDeckName(topic)))
		first := true
		for ; i < len(cards) && cards[i].topic == topic; i++ {
			data, err := os.ReadFile(cards[i].path)
			if err != nil {
				return "", err
			}
			if !first {
				b.WriteString("\n                  ")
			}
			first = false
			fmt.Fprintf(&b, "{:content %s}", ednString(toMochiContent(string(data))))
		}
		b.WriteString("]}")
	}
	b.WriteString("]}\n")
	return b.String(), nil
}

// exportMochi writes all cards below cardsDir as a .mochi archive to w and
// returns the number of exported cards.
func exportMochi(w io.Writer) (int, error) {
	cards, err := loadCards()
	if err != nil {
		return 0, err
	}
	edn, err := mochiEDN(cards)
	if err != nil {
		return 0, err
	}
	zw := zip.NewWriter(w)
	f, err := zw.Create("data.edn")
	if err != nil {
		return 0, err
	}
	if _, err := io.WriteString(f, edn); err != nil {
		return 0, err
	}
	return len(cards), zw.Close()
}

// exportMochiFile writes the .mochi archive to path.
func exportMochiFile(path string) (int, error) {
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	n, err := exportMochi(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return n, err
}
