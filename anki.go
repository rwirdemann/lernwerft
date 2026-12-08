package main

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
)

// Export to Anki as a text import file (File → Import in Anki). Every card
// becomes a "Basic" note: front = question, back = answer, both as HTML.
// The deck is the topic, which is also added as a tag. Math in $…$ / $$…$$ is
// converted to Anki's MathJax delimiters \(…\) / \[…\]. File header lines
// ("#separator:tab" etc.) tell Anki how to read the file.

var ankiMarkdown = goldmark.New(goldmark.WithExtensions(extension.Table, extension.Strikethrough))

var (
	mathPlaceholder = regexp.MustCompile(`LWMATH(\d+)X`)
	displayMathPara = regexp.MustCompile(`<p>(\\\[[\s\S]*?\\\])</p>`)
)

// splitCard splits a card into question and answer Markdown at the first
// "## Answer" / "## Antwort" heading outside code fences. The leading "# "
// of the title is removed so the question is not rendered as a huge heading.
func splitCard(md string) (front, back string) {
	lines := strings.Split(strings.TrimSpace(md), "\n")
	inFence, split := false, -1
	for i, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
			inFence = !inFence
			continue
		}
		if !inFence && answerHeading.MatchString(t) {
			split = i
			break
		}
	}
	q := lines
	var a []string
	if split >= 0 {
		q, a = lines[:split], lines[split+1:]
	}
	for i, line := range q {
		if strings.HasPrefix(line, "# ") {
			q[i] = strings.TrimPrefix(line, "# ")
			break
		}
	}
	return strings.TrimSpace(strings.Join(q, "\n")), strings.TrimSpace(strings.Join(a, "\n"))
}

// extractMath replaces $$…$$ and $…$ outside code (fences and `inline`) by
// placeholders so Markdown rendering does not mangle them (e.g. "*" or "_"
// in formulas). It returns the text and the MathJax snippets per placeholder.
func extractMath(md string) (string, []string) {
	var out strings.Builder
	var maths []string
	add := func(tex string, display bool) {
		tex = strings.TrimSpace(tex)
		if display {
			maths = append(maths, `\[`+tex+`\]`)
		} else {
			maths = append(maths, `\(`+tex+`\)`)
		}
		fmt.Fprintf(&out, "LWMATH%dX", len(maths)-1)
	}
	lineStart, inFence := true, false
	for i := 0; i < len(md); {
		if lineStart {
			rest := md[i:]
			end := strings.IndexByte(rest, '\n')
			if end < 0 {
				end = len(rest)
			}
			t := strings.TrimSpace(rest[:end])
			if strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				inFence = !inFence
			}
			if inFence || strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~") {
				out.WriteString(rest[:end])
				if end < len(rest) {
					out.WriteByte('\n')
				}
				i += end + 1
				continue
			}
		}
		lineStart = false
		c := md[i]
		switch {
		case c == '\n':
			lineStart = true
		case c == '\\' && i+1 < len(md):
			out.WriteString(md[i : i+2])
			i += 2
			continue
		case c == '`':
			if j := strings.IndexByte(md[i+1:], '`'); j >= 0 {
				out.WriteString(md[i : i+j+2])
				i += j + 2
				continue
			}
		case strings.HasPrefix(md[i:], "$$"):
			if j := strings.Index(md[i+2:], "$$"); j >= 0 {
				add(md[i+2:i+2+j], true)
				i += j + 4
				continue
			}
		case c == '$':
			if j := strings.IndexByte(md[i+1:], '$'); j > 0 && !strings.Contains(md[i+1:i+1+j], "\n\n") {
				add(md[i+1:i+1+j], false)
				i += j + 2
				continue
			}
		}
		out.WriteByte(c)
		i++
	}
	return out.String(), maths
}

// ankiHTML renders card Markdown to HTML with MathJax math.
func ankiHTML(md string) (string, error) {
	text, maths := extractMath(md)
	var buf bytes.Buffer
	if err := ankiMarkdown.Convert([]byte(text), &buf); err != nil {
		return "", err
	}
	s := mathPlaceholder.ReplaceAllStringFunc(buf.String(), func(p string) string {
		var n int
		fmt.Sscanf(p, "LWMATH%dX", &n)
		if n < len(maths) {
			return html.EscapeString(maths[n])
		}
		return p
	})
	// A paragraph holding only display math becomes a plain div.
	s = displayMathPara.ReplaceAllString(s, "<div>$1</div>")
	return strings.TrimSpace(s), nil
}

// ankiField quotes a field for Anki's text import (CSV-style quoting allows
// tabs and newlines inside fields).
func ankiField(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
}

// ankiTag turns a topic into an Anki tag (no spaces allowed).
func ankiTag(topic string) string {
	return strings.ReplaceAll(mochiDeckName(topic), " ", "_")
}

// exportAnki writes cards of the given topic ("" = all) as an Anki text
// import file to w and returns the number of exported cards.
func exportAnki(w io.Writer, topic string) (int, error) {
	cards, err := loadCards()
	if err != nil {
		return 0, err
	}
	var b strings.Builder
	b.WriteString("#separator:tab\n#html:true\n#notetype:Basic\n#deck column:3\n#tags column:4\n")
	n := 0
	for _, c := range cards {
		if topic != "" && c.topic != topic {
			continue
		}
		data, err := os.ReadFile(c.path)
		if err != nil {
			return 0, err
		}
		q, a := splitCard(string(data))
		front, err := ankiHTML(q)
		if err != nil {
			return 0, err
		}
		back, err := ankiHTML(a)
		if err != nil {
			return 0, err
		}
		fmt.Fprintf(&b, "%s\t%s\t%s\t%s\n", ankiField(front), ankiField(back),
			ankiField(mochiDeckName(c.topic)), ankiField(ankiTag(c.topic)))
		n++
	}
	if topic != "" && n == 0 {
		return 0, fmt.Errorf("no cards in topic %q", topic)
	}
	_, err = io.WriteString(w, b.String())
	return n, err
}

// exportAnkiFile writes the Anki import file to path.
func exportAnkiFile(path, topic string) (int, error) {
	var buf bytes.Buffer
	n, err := exportAnki(&buf, topic)
	if err != nil {
		return 0, err
	}
	return n, os.WriteFile(path, buf.Bytes(), 0o644)
}
