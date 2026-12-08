// Lernwerft PoC: write flashcards as Markdown and view them in the terminal.
//
// Left: list of cards (title = first H1), right: Markdown preview.
// Keys: ↑/↓ or j/k navigate, e edit, a new card, Tab toggle edit/learn
// mode, q quit.
// Learn mode drills the directory of the selected card: a random due card is
// shown, Space reveals the answer, 1–4 set the next interval (see srs.go).
// Subdirectories of cards/ are topics; cards are grouped by topic in the list.
// Changes to the cards directory on disk are picked up automatically.
// The cards directory is set with -cards (default: ./cards).
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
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

// cardsDir is the root directory of all cards, set via the -cards flag.
var cardsDir = "cards"

type card struct {
	path  string
	title string
	topic string // directory relative to cardsDir, "" for cards directly in it
}

type model struct {
	cards       []card
	cursor      int
	width       int
	height      int
	preview     viewport.Model
	status      string
	renderer    *glamour.TermRenderer
	style       string // "dark" or "light", detected once before the program starts
	learn       bool   // learn mode: drill due cards of learnDir
	revealed    bool   // learn mode: answer of the current card is shown
	learnDir    string // learn mode: directory being learned
	learnPath   string // learn mode: card shown, "" if none is due
	dueCount    int    // learn mode: due cards in learnDir (incl. the shown one)
	curInterval string // learn mode: current interval of the shown card
	sig         string // cardsSignature() at the last load, to detect changes
	delPath     string // card waiting for delete confirmation (second 'd'), "" if none
}

type tickMsg struct{}

const reloadInterval = time.Second

func tick() tea.Cmd {
	return tea.Tick(reloadInterval, func(time.Time) tea.Msg { return tickMsg{} })
}

// cardsSignature summarizes name, size and modification time of all cards,
// so a changed signature means something on disk changed.
func cardsSignature() string {
	matches, _ := findCardFiles()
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
	topicStyle    = lipgloss.NewStyle().Bold(true).Underline(true).Foreground(lipgloss.Color("110"))
)

func loadCards() ([]card, error) {
	if err := os.MkdirAll(cardsDir, 0o755); err != nil {
		return nil, err
	}
	matches, err := findCardFiles()
	if err != nil {
		return nil, err
	}
	cards := make([]card, 0, len(matches))
	for _, p := range matches {
		cards = append(cards, card{path: p, title: extractTitle(p), topic: topicOf(p)})
	}
	// Group by topic; cards without a topic come first (they get no header).
	sort.SliceStable(cards, func(i, j int) bool { return cards[i].topic < cards[j].topic })
	return cards, nil
}

// findCardFiles returns all *.md files below cardsDir, including
// subdirectories, sorted by path (which groups them by topic).
func findCardFiles() ([]string, error) {
	var files []string
	err := filepath.WalkDir(cardsDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && p != cardsDir && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir // skip hidden directories like .git
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			files = append(files, p)
		}
		return nil
	})
	sort.Strings(files)
	return files, err
}

// topicOf returns the directory of a card relative to cardsDir, "" if the
// card lies directly in cardsDir.
func topicOf(path string) string {
	rel, err := filepath.Rel(cardsDir, filepath.Dir(path))
	if err != nil || rel == "." {
		return ""
	}
	return filepath.ToSlash(rel)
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

// newCard creates a card in the given topic directory ("" = cardsDir).
func newCard(topic string) (string, error) {
	name := time.Now().Format("20060102-150405") + ".md"
	path := filepath.Join(cardsDir, filepath.FromSlash(topic), name)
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
	pw := m.width - m.listWidth() - 2 // preview border
	ph := m.height - 4                // border + help line
	if m.learn {
		pw = m.width - 2  // no list
		ph = m.height - 5 // plus header line
	}
	if pw < 10 {
		pw = 10
	}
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

const allLearnedMsg = "\n  Herzlichen Glückwunsch! Du hast alles gelernt."

func (m *model) refreshPreview() {
	if m.learn && m.learnPath == "" {
		m.preview.SetContent(allLearnedMsg)
		return
	}
	if len(m.cards) == 0 {
		m.preview.SetContent("\n  No cards yet. Press 'a' to create one.")
		return
	}
	data, err := os.ReadFile(m.currentPath())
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
	if m.learn {
		return m.learnPath
	}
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
	if m.learn && m.learnPath != "" && !m.hasCard(m.learnPath) {
		m.pickNext() // shown card was deleted or renamed
		return
	}
	m.refreshPreview()
}

func (m *model) hasCard(path string) bool {
	for _, c := range m.cards {
		if c.path == path {
			return true
		}
	}
	return false
}

// learnNames returns the file names of the cards directly in learnDir.
func (m *model) learnNames() []string {
	var names []string
	for _, c := range m.cards {
		if filepath.Dir(c.path) == m.learnDir {
			names = append(names, filepath.Base(c.path))
		}
	}
	return names
}

// startLearn enters learn mode for the directory of the selected card.
func (m *model) startLearn() {
	if len(m.cards) == 0 {
		m.status = "No cards to learn"
		return
	}
	m.learn = true
	m.learnDir = filepath.Dir(m.cards[m.cursor].path)
	m.layout()
	m.pickNext()
}

// stopLearn returns to the card list with the last shown card selected.
func (m *model) stopLearn() {
	if m.learnPath != "" {
		for i, c := range m.cards {
			if c.path == m.learnPath {
				m.cursor = i
			}
		}
	}
	m.learn, m.revealed, m.learnPath = false, false, ""
	m.layout()
}

// pickNext shows a random due card of learnDir, or the "all learned" message.
func (m *model) pickNext() {
	m.revealed = false
	m.learnPath, m.dueCount, m.curInterval = "", 0, ""
	d, err := loadDeck(m.learnDir)
	if err != nil {
		m.status = "Error: " + err.Error()
		m.refreshPreview()
		return
	}
	names := m.learnNames()
	now := time.Now()
	m.dueCount = len(d.dueCards(names, now))
	if n := d.pickDue(names, now); n != "" {
		m.learnPath = filepath.Join(m.learnDir, n)
		m.curInterval = d.States[n].Interval
	}
	m.refreshPreview()
}

// rate sets the next interval of the shown card and moves on.
func (m *model) rate(i int) {
	d, err := loadDeck(m.learnDir)
	if err == nil {
		d.States[filepath.Base(m.learnPath)] = cardState{Interval: intervals[i].label, Last: time.Now()}
		err = d.save(m.learnNames())
	}
	if err != nil {
		m.status = "Error: " + err.Error()
		return
	}
	m.pickNext()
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
		if m.learn && m.learnPath == "" {
			m.pickNext() // a card may have become due meanwhile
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
			if !m.learn {
				m.revealed = false
			}
			m.reload("") // cursor stays on the same index -> next card
			m.status = "Deleted: " + filepath.Base(path)
			return m, nil
		}
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			if !m.learn && m.cursor > 0 {
				m.cursor--
				m.revealed = false
				m.refreshPreview()
			}
			return m, nil
		case "down", "j":
			if !m.learn && m.cursor < len(m.cards)-1 {
				m.cursor++
				m.revealed = false
				m.refreshPreview()
			}
			return m, nil
		case "tab":
			if m.learn {
				m.stopLearn()
			} else {
				m.startLearn()
			}
			return m, nil
		case " ":
			if m.learn && m.learnPath != "" {
				m.revealed = !m.revealed
				m.refreshPreview()
				return m, nil
			}
		case "1", "2", "3", "4":
			if m.learn && m.revealed && m.learnPath != "" {
				m.rate(int(msg.String()[0] - '1'))
			}
			return m, nil
		case "e":
			if p := m.currentPath(); p != "" {
				return m, editorCmd(p)
			}
			return m, nil
		case "d":
			if m.currentPath() == "" {
				return m, nil
			}
			m.delPath = m.currentPath()
			m.status = "Delete " + filepath.Base(m.delPath) + "? d = yes, any other key = no"
			return m, nil
		case "a":
			topic := ""
			if m.learn {
				topic = topicOf(filepath.Join(m.learnDir, "_"))
			} else if len(m.cards) > 0 {
				topic = m.cards[m.cursor].topic // new card goes into the current topic
			}
			path, err := newCard(topic)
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
	if m.learn {
		return m.learnView()
	}
	lw := m.listWidth()
	inner := lw - 2 // padding
	var b strings.Builder
	b.WriteString(headerStyle.Render(fmt.Sprintf("Cards (%d)", len(m.cards))))
	b.WriteString("  " + helpStyle.Render("EDIT"))
	b.WriteString("\n\n")
	for i, c := range m.cards {
		if c.topic != "" && (i == 0 || c.topic != m.cards[i-1].topic) {
			if i > 0 {
				b.WriteString("\n")
			}
			b.WriteString(topicStyle.Render(truncate(c.topic, inner)) + "\n")
		}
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

	help := "↑/↓ select · e edit · a new · d delete · Tab learn this topic · PgUp/PgDn ←/→ scroll · q quit"
	if m.status != "" {
		help = m.status + "  ·  " + help
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, left, right) + "\n" + helpStyle.Render(help)
}

func (m model) learnView() string {
	name := topicOf(filepath.Join(m.learnDir, "_"))
	if name == "" {
		name = filepath.Base(m.learnDir)
	}
	header := learnStyle.Render("LEARN") + "  " + headerStyle.Render(name) +
		helpStyle.Render(fmt.Sprintf("  ·  %d due", m.dueCount))
	if m.learnPath != "" {
		iv := m.curInterval
		if iv == "" {
			iv = "new"
		}
		header += helpStyle.Render("  ·  interval: " + iv)
	}
	help := "Tab back to list · q quit"
	switch {
	case m.learnPath != "" && !m.revealed:
		help = "Space show answer · e edit · d delete · Tab back to list · q quit"
	case m.learnPath != "":
		help = "next in: 1 = 10m · 2 = 1d · 3 = 4d · 4 = 8d  ·  Space hide · e edit · PgUp/PgDn scroll · Tab back to list"
	}
	if m.status != "" {
		help = m.status + "  ·  " + help
	}
	return header + "\n" + previewStyle.Render(m.preview.View()) + "\n" + helpStyle.Render(help)
}

func main() {
	flag.StringVar(&cardsDir, "cards", cardsDir, "directory containing the cards (subdirectories are topics)")
	exportPath := flag.String("export-mochi", "", "export all cards as a Mochi import `file` (.mochi) and exit")
	ankiPath := flag.String("export-anki", "", "export cards as an Anki text import `file` (.txt) and exit")
	topic := flag.String("topic", "", "with -export-anki: export only this `topic`")
	flag.Parse()
	cardsDir = filepath.Clean(cardsDir)

	if *ankiPath != "" {
		n, err := exportAnkiFile(*ankiPath, *topic)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		fmt.Printf("Exported %d cards to %s\n", n, *ankiPath)
		return
	}

	if *exportPath != "" {
		n, err := exportMochiFile(*exportPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		fmt.Printf("Exported %d cards to %s\n", n, *exportPath)
		return
	}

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
