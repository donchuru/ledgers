package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/donchuru/ledgers/internal/header"
	"github.com/donchuru/ledgers/internal/web"
	"github.com/sahilm/fuzzy"
)

var location string

// boilerplate for table view
var baseStyle = lipgloss.NewStyle().BorderStyle(lipgloss.NormalBorder()).BorderForeground(lipgloss.Color("240"))
var helpStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

// the search box takes every typed character, so the table only moves with keys that can't be typed
var tableKeys = table.KeyMap{
	LineUp:   key.NewBinding(key.WithKeys("up")),
	LineDown: key.NewBinding(key.WithKeys("down")),
	PageUp:   key.NewBinding(key.WithKeys("pgup")),
	PageDown: key.NewBinding(key.WithKeys("pgdown")),
}

type model struct {
	table    table.Model
	search   textinput.Model
	journals []FileDetail // every journal in display order; the table shows the ones matching the search
}

func newModel(journals []FileDetail) model {
	columns := []table.Column{
		{Title: "Date", Width: 15},
		{Title: "Journals", Width: 30},
		{Title: "Tags", Width: 20},
	}

	// initialize table, style it and populate it
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(toRows(journals)),
		table.WithFocused(true),
		table.WithHeight(7),
		table.WithKeyMap(tableKeys),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	search := textinput.New()
	search.Prompt = "> "
	search.Placeholder = "Search journals"
	search.Focus()

	return model{table: t, search: search, journals: journals}
}

func (m model) Init() tea.Cmd { return textinput.Blink }

// editorClosedMsg arrives when $VISUAL or $EDITOR exits and gives the terminal back
type editorClosedMsg struct{ err error }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if msg, ok := msg.(editorClosedMsg); ok {
		if msg.err != nil {
			return m, tea.Printf("Error: %s", msg.err)
		}
		return m, nil
	}
	if msg, ok := msg.(tea.KeyMsg); ok {
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "esc":
			if m.search.Value() == "" {
				return m, tea.Quit
			}
			m.search.Reset()
			m.applyFilter()
			return m, nil
		case "enter":
			row := m.table.SelectedRow()
			if row == nil { // nothing matches the search
				return m, nil
			}
			cmd, inTerminal, err := editorCommand(filepath.Join(location, row[1]))
			if err != nil {
				return m, tea.Printf("Error: %s", err)
			}
			if inTerminal { // hand it the terminal until it exits
				return m, tea.ExecProcess(cmd, func(err error) tea.Msg { return editorClosedMsg{err} })
			}
			if err := cmd.Start(); err != nil {
				return m, tea.Printf("Error: %s", err)
			}
			return m, tea.Printf("Opening up '%s' in TextEdit...", row[1])
		case "tab":
			row := m.table.SelectedRow()
			if row == nil {
				return m, nil
			}
			if err := web.Open(filepath.Join(location, row[1])); err != nil {
				return m, tea.Printf("Error: %s", err)
			}
			return m, tea.Printf("Opening up '%s' in your browser...", row[1])
		}
	}

	// both get every message: the table only reacts to navigation keys, the search box to typing
	query := m.search.Value()
	var tableCmd, searchCmd tea.Cmd
	m.table, tableCmd = m.table.Update(msg)
	m.search, searchCmd = m.search.Update(msg)
	if m.search.Value() != query {
		m.applyFilter()
	}
	return m, tea.Batch(tableCmd, searchCmd)
}

// applyFilter shows the journals matching the search and selects the best match
func (m *model) applyFilter() {
	m.table.SetRows(toRows(filterJournals(m.journals, m.search.Value())))
	m.table.SetCursor(0)
}

func (m model) View() string {
	return baseStyle.Render(m.search.View()+"\n"+m.table.View()) + "\n" +
		helpStyle.Render("↑/↓ move · enter open · tab open in browser · esc clear/quit · ctrl+c quit") + "\n"
}

type FileDetail struct {
	Name         string
	LastModified string
	Tags         string
}

const usage = `Ledgers: plain-text journals you write and search from the terminal.

Usage:
  ledgers                  browse and fuzzy-search your journals
  ledgers -m               same, most recently modified first
  ledgers write [title]    add a dated entry, creating the journal if needed
      -t tag ...           tag it (put -t last; quote multi-word tags)
      -web                 write in a browser window
  ledgers config           set your name and journals folder

With no title, write uses today's date. Journals open in $VISUAL or
$EDITOR if set, otherwise TextEdit on macOS and nano (or vi) elsewhere.
`

func main() {
	web.ServeIfRequested()

	if err := run(os.Args[1:]); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "-h", "--help", "help":
		fmt.Print(usage)
		return nil
	case "config":
		return configure(os.Stdin)
	case "", "-m", "write":
	default:
		return fmt.Errorf("unknown command %q\n\n%s", cmd, usage)
	}

	var err error
	if location, err = journalsDir(); err != nil {
		return err
	}
	if cmd == "write" {
		return write(args[1:])
	}
	return browse(cmd == "-m")
}

// browse lists every journal, alphabetically or most recently modified first
func browse(byModified bool) error {
	fileDetails, err := loadJournals(location)
	if err != nil {
		return err
	}

	if byModified {
		sort.Slice(fileDetails[:], func(i, j int) bool {
			ti, _ := time.Parse("2006-01-02", fileDetails[i].LastModified)
			tj, _ := time.Parse("2006-01-02", fileDetails[j].LastModified)
			return ti.After(tj)
		})
	}

	_, err = tea.NewProgram(newModel(fileDetails)).Run()
	return err
}

// helper functions

// loadJournals reads the journals in dir, skipping folders and hidden files like .DS_Store
func loadJournals(dir string) ([]FileDetail, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var journals []FileDetail
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			fmt.Printf("Error getting info for file %s: %s\n", e.Name(), err)
			continue
		}
		journals = append(journals, FileDetail{
			Name:         e.Name(),
			LastModified: info.ModTime().Format("2006-01-02"),
			Tags:         extractTags(e.Name(), dir+"//"),
		})
	}
	return journals, nil
}

func toRows(journals []FileDetail) []table.Row {
	rows := make([]table.Row, 0, len(journals))
	for _, j := range journals {
		tags := j.Tags
		if tags == "" {
			tags = "No Tags"
		}
		rows = append(rows, table.Row{j.LastModified, j.Name, tags})
	}
	return rows
}

// filterJournals returns the journals whose title or tags fuzzy-match query, best match first.
// An empty query returns journals in their original order.
func filterJournals(journals []FileDetail, query string) []FileDetail {
	if query == "" {
		return journals
	}
	// titles fill [0, n) and tags fill [n, 2n); matches come best first, so a journal's first match is its best
	n := len(journals)
	targets := make([]string, 2*n)
	for i, j := range journals {
		targets[i], targets[n+i] = j.Name, j.Tags
	}
	seen := make(map[int]bool)
	var matched []FileDetail
	for _, match := range fuzzy.Find(query, targets) {
		if i := match.Index % n; !seen[i] {
			seen[i] = true
			matched = append(matched, journals[i])
		}
	}
	return matched
}

// extractTags returns the journal's tags comma-separated, or "" if it has none
func extractTags(filename string, location_appendage string) string {
	// logic for extracting tags from the file itself
	fileIO, err := os.OpenFile(location_appendage+filename, os.O_RDONLY, 0600)
	if err != nil {
		panic(err)
	}
	defer fileIO.Close()
	rawBytes, err := io.ReadAll(fileIO)
	if err != nil {
		panic(err)
	}
	h, _, ok := header.Parse(string(rawBytes))
	if !ok || len(h.Tags) == 0 {
		return ""
	}
	return strings.Join(h.Tags, ", ")
}
