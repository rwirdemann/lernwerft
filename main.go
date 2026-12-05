// Lernwerft PoC: write flashcards as Markdown and view them in the terminal.
//
// Left: list of cards (title = first H1), right: Markdown preview.
// Keys: ↑/↓ or j/k navigate, e edit, a new card, Tab toggle edit/learn
// mode, Space reveal answer (learn mode), q quit.
// Changes to the cards directory on disk are picked up automatically.
package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

const cardsDir = "cards"

type card struct {
	path  string
	title string
}

type model struct {
	cards    []card
	cursor   int
	width    int
	height   int
	preview  viewport.Model
	status   string
	renderer *glamour.TermRenderer
	style    string // "dark" or "light", detected once before the program starts
	learn    bool   // learn mode: the answer section is hidden until revealed
	revealed bool   // learn mode: answer of the current card is shown
	sig      string // cardsSignature() at the last load, to detect changes
	delPath  string // card waiting for delete confirmation (second 'd'), "" if none
}

type tickMsg struct{}

const reloadInterval = time.Second

func tick() tea.Cmd {
	return tea.Tick(reloadInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

// cardsSignature summarizes name, size and modification time of all cards,
// so a changed signature means something on disk changed.
func cardsSignature() string {
	matches, _ := filepath.Glob(filepath.Join(cardsDir, "*.md"))
	sort.Strings(matches)
	var b strings.Builder
	for _, p := range matches {
		if fi, err := os.Stat(p); err == nil {
			fmt.Fprintf(&b, "%s|%d|%d\n", p, fi.Size(), fi.ModTime().UnixNano())
		}
	}
	return b.String()
}

type editorDoneMsg struct {
	path string
	err  error
}

var (
	listStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("63")).
			Padding(0, 1)
	previewStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240"))
	selectedStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	normalStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("252"))
	helpStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	headerStyle   = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("63"))
	learnStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("214"))
)

func loadCards() ([]card, error) {
	if err := os.MkdirAll(cardsDir, 0o755); err != nil {
		return nil, err
	}
	matches, err := filepath.Glob(filepath.Join(cardsDir, "*.md"))
	if err != nil {
		return nil, err
	}
	sort.Strings(matches)
	cards := make([]card, 0, len(matches))
	for _, p := range matches {
		cards = append(cards, card{path: p, title: extractTitle(p)})
	}
	return cards, nil
}

// extractTitle returns the text of the first H1 line, otherwise the file name.
func extractTitle(path string) string {
	f, err := os.Open(path)
	if err == nil {
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := strings.TrimSpace(sc.Text())
			if strings.HasPrefix(line, "# ") {
				return renderMathPlain(strings.TrimSpace(strings.TrimPrefix(line, "# ")))
			}
		}
	}
	return "(untitled) " + strings.TrimSuffix(filepath.Base(path), ".md")
}

func editorCmd(path string) tea.Cmd {
	editor := os.Getenv("VISUAL")
	if editor == "" {
		editor = os.Getenv("EDITOR")
	}
	if editor == "" {
		editor = "nvim"
	}
	parts := strings.Fields(editor)
	c := exec.Command(parts[0], append(parts[1:], path)...)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return editorDoneMsg{path: path, err: err}
	})
}

func newCard() (string, error) {
	name := time.Now().Format("20060102-150405") + ".md"
	path := filepath.Join(cardsDir, name)
	tmpl := "# New question?\n\n## Answer\n\n"
	return path, os.WriteFile(path, []byte(tmpl), 0o644)
}

func (m *model) listWidth() int {
	w := m.width / 3
	if w < 24 {
		w = 24
	}
	return w
}

func (m *model) layout() {
	lw := m.listWidth()
	pw := m.width - lw - 2 // preview border
	if pw < 10 {
		pw = 10
	}
	ph := m.height - 4 // border + help line
	if ph < 3 {
		ph = 3
	}
	m.preview.Width = pw
	m.preview.Height = ph
	if m.renderer == nil {
		r, err := glamour.NewTermRenderer(
			glamour.WithStandardStyle(m.style),
			glamour.WithWordWrap(0),         // no wrapping: long lines are cut off, ←/→ scrolls
			glamour.WithPreservedNewLines(), // needed for multi-line $$ blocks
		)
		if err == nil {
			m.renderer = r
		}
	}
	m.refreshPreview()
}

func (m *model) refreshPreview() {
	if len(m.cards) == 0 {
		m.preview.SetContent("\n  No cards yet. Press 'a' to create one.")
		return
	}
	data, err := os.ReadFile(m.cards[m.cursor].path)
	if err != nil {
		m.preview.SetContent("Error: " + err.Error())
		return
	}
	md := string(data)
	if m.learn && !m.revealed {
		md, _ = hideAnswer(md)
	}
	out := renderMathInMarkdown(md)
	if m.renderer != nil {
		if r, err := m.renderer.Render(out); err == nil {
			out = r
		}
	}
	m.preview.SetContent(out)
	m.preview.GotoTop()
	m.preview.SetXOffset(0)
}

func (m *model) currentPath() string {
	if len(m.cards) == 0 {
		return ""
	}
	return m.cards[m.cursor].path
}

// autoReload reloads the cards after a change on disk. Selection, revealed
// answer and scroll position stay as they are where possible.
func (m *model) autoReload() {
	path, offset := m.currentPath(), m.preview.YOffset
	m.reload(path)
	if m.currentPath() == path {
		m.preview.SetYOffset(offset)
	} else if m.revealed {
		m.revealed = false // selected card is gone: hide the answer of the new one
		m.refreshPreview()
	}
}

func (m *model) reload(selectPath string) {
	cards, err := loadCards()
	if err != nil {
		m.status = "Error: " + err.Error()
		return
	}
	m.cards = cards
	m.sig = cardsSignature()
	if selectPath != "" {
		for i, c := range cards {
			if c.path == selectPath {
				m.cursor = i
			}
		}
	}
	if m.cursor >= len(m.cards) {
		m.cursor = max(0, len(m.cards)-1)
	}
	m.refreshPreview()
}

func (m model) Init() tea.Cmd { return tick() }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()
		return m, nil

	case tickMsg:
		if cardsSignature() != m.sig {
			m.autoReload()
		}
		return m, tick()

	case editorDoneMsg:
		if msg.err != nil {
			m.status = "Editor error: " + msg.err.Error()
		} else {
			m.status = "Saved: " + filepath.Base(msg.path)
		}
		m.reload(msg.path)
		return m, nil

	case tea.KeyMsg:
		m.status = ""
		if m.delPath != "" {
			// Delete confirmation pending: 'd' confirms, any other key cancels.
			path := m.delPath
			m.delPath = ""
			if msg.String() != "d" {
				m.status = "Delete cancelled"
				return m, nil
			}
			if err := os.Remove(path); err != nil {
				m.status = "Error: " + err.Error()
				return m, nil
			}
			m.revealed = false
			m.reload("") // cursor stays on the same index -> next card
			m.status = "Deleted: " + filepath.Base(path)
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				m.revealed = false
				m.refreshPreview()
			}
			return m, nil
		case "down", "j":
			if m.cursor < len(m.cards)-1 {
				m.cursor++
				m.revealed = false
				m.refreshPreview()
			}
			return m, nil
		case "tab":
			m.learn = !m.learn
			m.revealed = false
			m.refreshPreview()
			return m, nil
		case " ":
			if m.learn {
				m.revealed = !m.revealed
				m.refreshPreview()
				return m, nil
			}
		case "e":
			if len(m.cards) > 0 {
				return m, editorCmd(m.cards[m.cursor].path)
			}
			return m, nil
		case "d":
			if len(m.cards) == 0 {
				return m, nil
			}
			m.delPath = m.cards[m.cursor].path
			m.status = "Delete " + filepath.Base(m.delPath) + "? d = yes, any other key = no"
			return m, nil
		case "a":
			path, err := newCard()
			if err != nil {
				m.status = "Error: " + err.Error()
				return m, nil
			}
			return m, editorCmd(path)
		}
		// PgUp/PgDn etc. scroll the preview
		var cmd tea.Cmd
		m.preview, cmd = m.preview.Update(msg)
		return m, cmd
	}
	return m, nil
}

func truncate(s string, w int) string {
	r := []rune(s)
	if len(r) <= w {
		return s
	}
	if w <= 1 {
		return string(r[:w])
	}
	return string(r[:w-1]) + "…"
}

func (m model) View() string {
	if m.width == 0 {
		return "Loading…"
	}
	lw := m.listWidth()
	inner := lw - 2 // padding
	var b strings.Builder
	b.WriteString(headerStyle.Render(fmt.Sprintf("Cards (%d)", len(m.cards))))
	if m.learn {
		b.WriteString("  " + learnStyle.Render("LEARN"))
	} else {
		b.WriteString("  " + helpStyle.Render("EDIT"))
	}
	b.WriteString("\n\n")
	for i, c := range m.cards {
		line := truncate(c.title, inner-4) // padding + "▸ "
		if i == m.cursor {
			b.WriteString(selectedStyle.Render("▸ " + line))
		} else {
			b.WriteString(normalStyle.Render("  " + line))
		}
		b.WriteString("\n")
	}
	h := m.height - 4
	left := listStyle.Width(lw - 2).Height(h).Render(b.String())
	right := previewStyle.Render(m.preview.View())

	help := "↑/↓ select · e edit · a new · d delete · Tab learn mode · PgUp/PgDn ←/→ scroll · q quit"
	if m.learn {
		help = "↑/↓ select · Space show/hide answer · Tab edit mode · e edit · a new · d delete · PgUp/PgDn ←/→ scroll · q quit"
	}
	if m.status != "" {
		help = m.status + "  ·  " + help
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right) + "\n" + helpStyle.Render(help)
}

func main() {
	// Query the background once BEFORE Bubble Tea starts. If the query runs
	// while Bubble Tea is reading stdin, the reply never arrives -> 5 s timeout.
	style := "light"
	if lipgloss.HasDarkBackground() {
		style = "dark"
	}
	if s := os.Getenv("GLAMOUR_STYLE"); s != "" {
		style = s
	}
	m := model{preview: viewport.New(0, 0), style: style}
	m.preview.SetHorizontalStep(4)
	m.reload("")
	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
