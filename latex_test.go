package main

import (
	"strings"
	"testing"
)

func TestLatexToUnicode(t *testing.T) {
	cases := map[string]string{
		`A \rightarrow B \rightarrow C`: "A → B → C",
		`x^2 + y_1`:                     "x² + y₁",
		`e^{i\pi} + 1 = 0`:              "e^(iπ) + 1 = 0",
		`\frac{a+b}{2}`:                 "(a+b)/2",
		`\frac{1}{2}`:                   "1/2",
		`\sqrt{x^2 + 1}`:                "√(x² + 1)",
		`\sqrt[3]{8}`:                   "∛8",
		`\alpha \leq \beta`:             "α ≤ β",
		`\sum_{i=1}^{n} i`:              "∑ᵢ₌₁ⁿ i",
		`x \in \mathbb{R}`:              "x ∈ ℝ",
		`\left( a \cdot b \right)`:      "( a · b )",
		`\text{Kosten} = 3`:             "Kosten = 3",
		`a - b`:                         "a − b",
		`x^{\#}`:                        "x^#",
		`f'(x)`:                         "f′(x)",
		`\vec{v}`:                       "v⃗",
		`\unknowncmd`:                   `\unknowncmd`,
	}
	for in, want := range cases {
		if got := latexToUnicode(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

func TestRenderMathPlain(t *testing.T) {
	in := `Wie ändert sich $C$ wenn ich $A$ ändere bei $A \rightarrow B \rightarrow C$?`
	want := "Wie ändert sich C wenn ich A ändere bei A → B → C?"
	if got := renderMathPlain(in); got != want {
		t.Errorf("got %q", got)
	}
	if got := renderMathPlain("kostet $5 und $10"); got != "kostet $5 und $10" {
		t.Errorf("Geldbeträge verändert: %q", got)
	}
}

func TestRenderMathInMarkdownSkipsCode(t *testing.T) {
	in := "```\n$x^2$\n```\n`$y^2$` und $z^2$\n"
	want := "```\n$x^2$\n```\n`$y^2$` und z²\n"
	if got := renderMathInMarkdown(in); got != want {
		t.Errorf("got %q", got)
	}
}

func TestInlineMathAcrossLineBreak(t *testing.T) {
	got := renderMathInMarkdown("Kette $A\n\\rightarrow B$ fertig\n")
	if !strings.Contains(got, "A → B") || strings.Contains(got, "$") {
		t.Errorf("got %q", got)
	}
	// A blank line ends the paragraph: no match across paragraphs.
	got = renderMathInMarkdown("Preis 5$\n\nund 3$ mehr\n")
	if !strings.Contains(got, "5$") || !strings.Contains(got, "3$") {
		t.Errorf("über Absatz gematcht: %q", got)
	}
}

func TestAlignRows(t *testing.T) {
	got := alignRows(latexToUnicode(`y &= a + b && \\ &= c \\ \text{lang:}\quad z &= d`))
	want := []string{
		"\u00a0\u00a0\u00a0\u00a0\u00a0\u00a0\u00a0\u00a0y = a + b",
		"\u00a0\u00a0\u00a0\u00a0\u00a0\u00a0\u00a0\u00a0\u00a0 = c",
		"lang:\u00a0\u00a0\u00a0z = d",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
	if s := inlineMath(`a &= b`); s != "a = b" {
		t.Errorf("inline: got %q", s)
	}
}

func TestAlignRowsWithoutAmpersand(t *testing.T) {
	got := alignRows(latexToUnicode("f(x)   = x^2\n\nf'(-2) = -4 fällt"))
	want := []string{"f(x)\u00a0\u00a0\u00a0= x²", "f′(−2) = −4 fällt"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestLatexIgnoresEnvironments(t *testing.T) {
	got := latexToUnicode(`\begin{aligned}y &= x\end{aligned}`)
	if strings.Contains(got, "begin") || strings.Contains(got, "end") || strings.Contains(got, "aligned") {
		t.Errorf("environment markers not removed: %q", got)
	}
}
