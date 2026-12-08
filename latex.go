package main

// Simple LaTeX-to-Unicode converter for the terminal preview.
// Not full math typesetting: fractions, roots etc. are rendered on a single line.

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var latexSymbols = map[string]string{
	// Greek
	"alpha": "α", "beta": "β", "gamma": "γ", "delta": "δ", "epsilon": "ε", "varepsilon": "ε",
	"zeta": "ζ", "eta": "η", "theta": "θ", "vartheta": "ϑ", "iota": "ι", "kappa": "κ",
	"lambda": "λ", "mu": "μ", "nu": "ν", "xi": "ξ", "pi": "π", "varpi": "ϖ", "rho": "ρ",
	"sigma": "σ", "varsigma": "ς", "tau": "τ", "upsilon": "υ", "phi": "φ", "varphi": "φ",
	"chi": "χ", "psi": "ψ", "omega": "ω",
	"Gamma": "Γ", "Delta": "Δ", "Theta": "Θ", "Lambda": "Λ", "Xi": "Ξ", "Pi": "Π",
	"Sigma": "Σ", "Upsilon": "Υ", "Phi": "Φ", "Psi": "Ψ", "Omega": "Ω",
	// Arrows
	"rightarrow": "→", "to": "→", "leftarrow": "←", "gets": "←", "leftrightarrow": "↔",
	"Rightarrow": "⇒", "implies": "⇒", "Leftarrow": "⇐", "Leftrightarrow": "⇔", "iff": "⇔",
	"mapsto": "↦", "uparrow": "↑", "downarrow": "↓", "longrightarrow": "⟶", "longleftarrow": "⟵",
	"Longrightarrow": "⟹", "Longleftrightarrow": "⟺",
	// Operators & relations
	"cdot": "·", "times": "×", "div": "÷", "pm": "±", "mp": "∓", "ast": "∗", "star": "⋆",
	"circ": "∘", "bullet": "•", "leq": "≤", "le": "≤", "geq": "≥", "ge": "≥", "neq": "≠",
	"ne": "≠", "approx": "≈", "sim": "∼", "simeq": "≃", "cong": "≅", "equiv": "≡",
	"propto": "∝", "ll": "≪", "gg": "≫", "infty": "∞", "partial": "∂", "nabla": "∇",
	"sum": "∑", "prod": "∏", "int": "∫", "iint": "∬", "oint": "∮", "in": "∈", "notin": "∉",
	"ni": "∋", "subset": "⊂", "subseteq": "⊆", "supset": "⊃", "supseteq": "⊇", "cup": "∪",
	"cap": "∩", "setminus": "∖", "emptyset": "∅", "varnothing": "∅", "forall": "∀",
	"exists": "∃", "nexists": "∄", "neg": "¬", "lnot": "¬", "land": "∧", "wedge": "∧",
	"lor": "∨", "vee": "∨", "oplus": "⊕", "otimes": "⊗", "perp": "⊥", "parallel": "∥",
	"angle": "∠", "triangle": "△", "ldots": "…", "dots": "…", "cdots": "⋯", "vdots": "⋮",
	"ddots": "⋱", "prime": "′", "degree": "°", "hbar": "ℏ", "ell": "ℓ", "Re": "ℜ", "Im": "ℑ",
	"aleph": "ℵ", "langle": "⟨", "rangle": "⟩", "lfloor": "⌊", "rfloor": "⌋", "lceil": "⌈",
	"rceil": "⌉", "mid": "|", "vert": "|", "Vert": "‖", "lbrace": "{", "rbrace": "}",
	"quad": "  ", "qquad": "    ", "colon": ":",
	// Function names
	"sin": "sin", "cos": "cos", "tan": "tan", "cot": "cot", "arcsin": "arcsin",
	"arccos": "arccos", "arctan": "arctan", "sinh": "sinh", "cosh": "cosh", "tanh": "tanh",
	"log": "log", "ln": "ln", "exp": "exp", "lim": "lim", "max": "max", "min": "min",
	"sup": "sup", "inf": "inf", "det": "det", "dim": "dim", "deg": "deg", "gcd": "gcd",
	"arg": "arg",
}

var mathbb = map[rune]string{
	'R': "ℝ", 'N': "ℕ", 'Z': "ℤ", 'Q': "ℚ", 'C': "ℂ", 'P': "ℙ", 'E': "𝔼",
}

var accents = map[string]string{
	"vec": "⃗", "hat": "̂", "widehat": "̂", "bar": "̄",
	"overline": "̅", "tilde": "̃", "widetilde": "̃", "dot": "̇",
	"ddot": "̈",
}

// Commands that just pass their argument through.
var passThrough = map[string]bool{
	"text": true, "mathrm": true, "mathbf": true, "mathit": true, "mathsf": true,
	"mathtt": true, "operatorname": true, "textbf": true, "textit": true, "boldsymbol": true,
	"mathcal": true, "mathfrak": true, "emph": true,
}

// Commands that are dropped entirely (size modifiers etc.).
var ignored = map[string]bool{
	"left": true, "right": true, "big": true, "Big": true, "bigg": true, "Bigg": true,
	"bigl": true, "bigr": true, "Bigl": true, "Bigr": true, "displaystyle": true,
	"textstyle": true, "limits": true, "nolimits": true,
}

var supMap = map[rune]rune{
	'0': '⁰', '1': '¹', '2': '²', '3': '³', '4': '⁴', '5': '⁵', '6': '⁶', '7': '⁷', '8': '⁸', '9': '⁹',
	'+': '⁺', '-': '⁻', '=': '⁼', '(': '⁽', ')': '⁾', 'n': 'ⁿ', 'i': 'ⁱ',
	'a': 'ᵃ', 'b': 'ᵇ', 'c': 'ᶜ', 'd': 'ᵈ', 'e': 'ᵉ', 'f': 'ᶠ', 'g': 'ᵍ', 'h': 'ʰ', 'j': 'ʲ',
	'k': 'ᵏ', 'l': 'ˡ', 'm': 'ᵐ', 'o': 'ᵒ', 'p': 'ᵖ', 'r': 'ʳ', 's': 'ˢ', 't': 'ᵗ', 'u': 'ᵘ',
	'v': 'ᵛ', 'w': 'ʷ', 'x': 'ˣ', 'y': 'ʸ', 'z': 'ᶻ',
	'A': 'ᴬ', 'B': 'ᴮ', 'D': 'ᴰ', 'E': 'ᴱ', 'G': 'ᴳ', 'H': 'ᴴ', 'I': 'ᴵ', 'J': 'ᴶ', 'K': 'ᴷ',
	'L': 'ᴸ', 'M': 'ᴹ', 'N': 'ᴺ', 'O': 'ᴼ', 'P': 'ᴾ', 'R': 'ᴿ', 'T': 'ᵀ', 'U': 'ᵁ', 'V': 'ⱽ', 'W': 'ᵂ',
	'′': '′', '∗': '*', '*': '*', 'α': 'ᵅ', 'β': 'ᵝ', 'γ': 'ᵞ', 'δ': 'ᵟ', 'φ': 'ᵠ', 'χ': 'ᵡ',
	'θ': 'ᶿ', '∞': '∞', '·': '·', '−': '⁻',
}

var subMap = map[rune]rune{
	'0': '₀', '1': '₁', '2': '₂', '3': '₃', '4': '₄', '5': '₅', '6': '₆', '7': '₇', '8': '₈', '9': '₉',
	'+': '₊', '-': '₋', '=': '₌', '(': '₍', ')': '₎',
	'a': 'ₐ', 'e': 'ₑ', 'h': 'ₕ', 'i': 'ᵢ', 'j': 'ⱼ', 'k': 'ₖ', 'l': 'ₗ', 'm': 'ₘ', 'n': 'ₙ',
	'o': 'ₒ', 'p': 'ₚ', 'r': 'ᵣ', 's': 'ₛ', 't': 'ₜ', 'u': 'ᵤ', 'v': 'ᵥ', 'x': 'ₓ',
	'β': 'ᵦ', 'γ': 'ᵧ', 'ρ': 'ᵨ', 'φ': 'ᵩ', 'χ': 'ᵪ', '−': '₋',
}

type latexParser struct {
	r   []rune
	pos int
}

// alignMark stands for an alignment point (&) in the parser output.
// Display math aligns on it, everywhere else it is dropped.
const alignMark = '\uE000'

// latexToUnicode converts a LaTeX math expression (without $) to Unicode text.
// "\\" becomes a line break.
func latexToUnicode(s string) string {
	p := &latexParser{r: []rune(s)}
	return p.parseSeq(false)
}

func (p *latexParser) eof() bool { return p.pos >= len(p.r) }

// parseSeq reads until the end or until the closing brace (inGroup).
func (p *latexParser) parseSeq(inGroup bool) string {
	var b strings.Builder
	for !p.eof() {
		c := p.r[p.pos]
		if c == '}' && inGroup {
			p.pos++
			return b.String()
		}
		b.WriteString(p.parseAtom())
	}
	return b.String()
}

// parseAtom reads one unit: character, group, command or super-/subscript.
func (p *latexParser) parseAtom() string {
	c := p.r[p.pos]
	switch c {
	case '{':
		p.pos++
		return p.parseSeq(true)
	case '}':
		p.pos++ // ignore surplus brace
		return ""
	case '\\':
		return p.parseCommand()
	case '^':
		p.pos++
		return script(p.parseArg(), supMap, "^")
	case '_':
		p.pos++
		return script(p.parseArg(), subMap, "_")
	case '&':
		p.pos++
		return string(alignMark)
	case '~':
		p.pos++
		return " "
	case '\'':
		p.pos++
		return "′"
	case '-':
		p.pos++
		return "−"
	}
	p.pos++
	return string(c)
}

// parseArg reads a command argument: {group}, \command or a single character.
func (p *latexParser) parseArg() string {
	for !p.eof() && p.r[p.pos] == ' ' {
		p.pos++
	}
	if p.eof() {
		return ""
	}
	return p.parseAtom()
}

func (p *latexParser) parseCommand() string {
	p.pos++ // '\'
	if p.eof() {
		return ""
	}
	c := p.r[p.pos]
	if !unicode.IsLetter(c) {
		p.pos++
		switch c {
		case '\\':
			return "\n"
		case ',':
			// A thin space next to a written space adds nothing visible.
			if !p.eof() && p.r[p.pos] == ' ' {
				return ""
			}
			return " "
		case ':', ';', ' ':
			return " "
		case '!':
			return ""
		default: // \{ \} \_ \% \$ \& \#
			return string(c)
		}
	}
	start := p.pos
	for !p.eof() && unicode.IsLetter(p.r[p.pos]) {
		p.pos++
	}
	name := string(p.r[start:p.pos])

	switch {
	case name == "begin" || name == "end":
		// Environments like aligned only structure the layout; rows and
		// alignment marks are handled without them.
		p.parseArg()
		return ""
	case name == "frac" || name == "dfrac" || name == "tfrac":
		num, den := p.parseArg(), p.parseArg()
		return wrap(num) + "/" + wrap(den)
	case name == "sqrt":
		idx := ""
		if !p.eof() && p.r[p.pos] == '[' {
			end := p.pos + 1
			for end < len(p.r) && p.r[end] != ']' {
				end++
			}
			idx = latexToUnicode(string(p.r[p.pos+1 : min(end, len(p.r))]))
			p.pos = min(end+1, len(p.r))
		}
		root := "√"
		switch idx {
		case "":
		case "3":
			root = "∛"
		case "4":
			root = "∜"
		default:
			root = script(idx, supMap, "") + "√"
		}
		return root + wrap(p.parseArg())
	case name == "mathbb":
		arg := p.parseArg()
		var b strings.Builder
		for _, r := range arg {
			if s, ok := mathbb[r]; ok {
				b.WriteString(s)
			} else {
				b.WriteRune(r)
			}
		}
		return b.String()
	case passThrough[name]:
		return p.parseArg()
	case ignored[name]:
		// Swallow the dot in \left. or \right.
		if (name == "left" || name == "right") && !p.eof() && p.r[p.pos] == '.' {
			p.pos++
		}
		return ""
	}
	if mark, ok := accents[name]; ok {
		arg := p.parseArg()
		if utf8.RuneCountInString(arg) == 1 {
			return arg + mark
		}
		return arg
	}
	if s, ok := latexSymbols[name]; ok {
		return s
	}
	return "\\" + name // unknown: leave unchanged
}

// script renders s as super-/subscript if every character has a Unicode counterpart,
// otherwise falls back to ^x or ^(xyz).
func script(s string, m map[rune]rune, fallback string) string {
	var b strings.Builder
	ok := true
	for _, r := range s {
		if r == ' ' {
			continue
		}
		if mr, found := m[r]; found {
			b.WriteRune(mr)
		} else {
			ok = false
			break
		}
	}
	if ok {
		return b.String()
	}
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 1 {
		return fallback + "(" + s + ")"
	}
	return fallback + s
}

// wrap parenthesizes multi-part expressions.
func wrap(s string) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= 1 {
		return s
	}
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' {
			return "(" + s + ")"
		}
	}
	return s
}

// --- Embedding in Markdown ---

var (
	fenceRe   = regexp.MustCompile("(?m)^\\s*(```|~~~)")
	displayRe = regexp.MustCompile(`(?s)\$\$(.+?)\$\$`)
	// Inline code is matched too, so that $ inside it stays untouched.
	// Single line breaks are allowed, blank lines (end of paragraph) are not.
	inlineRe = regexp.MustCompile("`[^`\n]*`|\\$([^\\s$](?:(?:[^$\n]|\n[^$\n])*[^\\s$\\\\])?)\\$")
)

var mdSpecial = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", "*", `\*`, "_", `\_`, "[", `\[`, "]", `\]`,
	"<", `\<`, ">", `\>`, "#", `\#`, "|", `\|`, "~", `\~`,
)

// renderMathInMarkdown replaces $…$ and $$…$$ outside of code blocks
// with Unicode text that is escaped for Markdown.
func renderMathInMarkdown(md string) string {
	lines := strings.SplitAfter(md, "\n")
	var out, chunk strings.Builder
	inFence := false
	flush := func() {
		out.WriteString(convertMathChunk(chunk.String()))
		chunk.Reset()
	}
	for _, l := range lines {
		if fenceRe.MatchString(l) {
			if !inFence {
				flush()
			}
			inFence = !inFence
			out.WriteString(l)
			continue
		}
		if inFence {
			out.WriteString(l)
		} else {
			chunk.WriteString(l)
		}
	}
	flush()
	return out.String()
}

func convertMathChunk(s string) string {
	s = displayRe.ReplaceAllStringFunc(s, func(m string) string {
		body := displayRe.FindStringSubmatch(m)[1]
		var rows []string
		for _, row := range alignRows(latexToUnicode(body)) {
			// Non-breaking spaces as indentation
			rows = append(rows, "    "+mdSpecial.Replace(row))
		}
		// Separate lines only by \\n (Glamour runs with WithPreservedNewLines)
		return "\n\n" + strings.Join(rows, "\n") + "\n\n"
	})
	return inlineRe.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "`") {
			return m
		}
		return mdSpecial.Replace(inlineMath(m[1 : len(m)-1]))
	})
}

// alignRows splits display math into rows and aligns the columns separated
// by alignMark like LaTeX's aligned environment: columns alternate right- and
// left-aligned, so "y &= a \\ &= b" puts the = signs under each other.
// Rows without & stay left-aligned. Runs of spaces written in the source are
// kept, so manual alignment with spaces works too. Padding and kept spaces use
// non-breaking spaces, which Markdown does not collapse.
func alignRows(s string) []string {
	var table [][]string
	var widths []int
	for _, row := range strings.Split(s, "\n") {
		cells := strings.Split(row, string(alignMark))
		for i, c := range cells {
			cells[i] = keepSpaces(strings.TrimSpace(c))
		}
		for len(cells) > 0 && cells[len(cells)-1] == "" {
			cells = cells[:len(cells)-1]
		}
		if len(cells) == 0 {
			continue
		}
		// Only cells followed by another cell are padded, so only they count.
		for i, c := range cells[:len(cells)-1] {
			if i == len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], utf8.RuneCountInString(c))
		}
		table = append(table, cells)
	}
	rows := make([]string, 0, len(table))
	for _, cells := range table {
		var b strings.Builder
		for i, c := range cells {
			pad := ""
			if i < len(cells)-1 {
				pad = strings.Repeat("\u00a0", widths[i]-utf8.RuneCountInString(c))
			}
			switch {
			case i == 0:
			case i%2 == 1:
				b.WriteString(" ")
			default:
				b.WriteString("\u00a0\u00a0")
			}
			if i%2 == 0 {
				b.WriteString(pad + c) // right-aligned
			} else {
				b.WriteString(c + pad) // left-aligned
			}
		}
		rows = append(rows, b.String())
	}
	return rows
}

var spaceRun = regexp.MustCompile(` {2,}`)

// keepSpaces turns runs of two or more spaces into non-breaking spaces.
func keepSpaces(s string) string {
	return spaceRun.ReplaceAllStringFunc(s, func(m string) string {
		return strings.Repeat("\u00a0", len(m))
	})
}

func inlineMath(s string) string {
	s = strings.ReplaceAll(latexToUnicode(s), string(alignMark), "")
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ")), " ")
}

// renderMathPlain replaces math in running text without Markdown escaping (for titles).
func renderMathPlain(s string) string {
	s = displayRe.ReplaceAllStringFunc(s, func(m string) string {
		return inlineMath(m[2 : len(m)-2])
	})
	return inlineRe.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "`") {
			return m
		}
		return inlineMath(m[1 : len(m)-1])
	})
}
