package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/fs"
)

// exSearch is the name filter of the explorer's current folder.
type exSearch struct {
	searching bool
	filter    string
	input     textinput.Model
}

// exHeader is the number of extra lines the search line takes in the explorer.
func (m *Model) exHeader() int {
	if m.ex.searching || m.ex.filter != "" {
		return 1
	}
	return 0
}

// applyFilter rebuilds m.entries from m.all. The cursor stays on the same
// entry when it is still listed, otherwise it moves to the first one.
func (m *Model) applyFilter(filter string) tea.Cmd {
	var keep string
	if e, ok := m.current(); ok {
		keep = e.Path
	}
	m.ex.filter = filter
	if filter == "" {
		m.entries = m.all
	} else {
		f := strings.ToLower(filter)
		m.entries = make([]fs.Entry, 0, len(m.all))
		for _, e := range m.all {
			if strings.Contains(strings.ToLower(e.Name), f) {
				m.entries = append(m.entries, e)
			}
		}
	}
	m.cursor, m.offset = 0, 0
	for i, e := range m.entries {
		if e.Path == keep {
			m.cursor = i
			break
		}
	}
	m.ensureVisible()
	return m.cursorChanged()
}

func (m *Model) startExplorerSearch() {
	in := textinput.New()
	in.Prompt = "/ "
	in.CharLimit = 128
	in.SetValue(m.ex.filter)
	in.Focus()
	m.ex.input = in
	m.ex.searching = true
	m.ensureVisible()
}

func (m *Model) clearExplorerSearch() tea.Cmd {
	m.ex.searching = false
	return m.applyFilter("")
}

func (m *Model) updateExplorerSearch(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		return m.clearExplorerSearch()
	case "enter":
		m.ex.searching = false
		if m.ex.filter == "" {
			m.ensureVisible()
		}
		return nil
	case "down", "ctrl+n":
		return m.moveCursor(1)
	case "up", "ctrl+p":
		return m.moveCursor(-1)
	}
	var cmd tea.Cmd
	m.ex.input, cmd = m.ex.input.Update(msg)
	return tea.Batch(cmd, m.applyFilter(m.ex.input.Value()))
}

func (m *Model) explorerSearchLine() string {
	if m.ex.searching {
		return m.st.accent.Render(m.ex.input.View()) +
			m.st.dim.Render(fmt.Sprintf("  %d match(es)", len(m.entries)))
	}
	return m.st.accent.Render("/ "+m.ex.filter) +
		m.st.dim.Render(fmt.Sprintf("  %d match(es)", len(m.entries)))
}
