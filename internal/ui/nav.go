package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/fs"
	"zmux/internal/keymap"
)

const maxHistory = 100

// histEntry is a folder visited in this session and the entry that had the
// cursor when it was left.
type histEntry struct {
	dir string
	sel string
}

// navState holds the listing options and the folder history. The options last
// for the session and apply to every folder.
type navState struct {
	hideDot bool
	sortKey fs.SortKey
	sortRev bool
	hist    []histEntry
	pos     int
}

func (m *Model) currentName() string {
	if e, ok := m.current(); ok {
		return e.Name
	}
	return ""
}

// visit lists dir like load and records it in the history. Reloading the
// folder that is already shown does not add an entry.
func (m *Model) visit(dir, selectName string) error {
	from, fromSel := m.cwd, m.currentName()
	if err := m.load(dir, selectName); err != nil {
		return err
	}
	if dir == from {
		return nil
	}
	n := &m.nav
	n.hist = append(n.hist[:n.pos+1], histEntry{dir: dir})
	n.hist[n.pos].sel = fromSel
	if len(n.hist) > maxHistory {
		n.hist = n.hist[len(n.hist)-maxHistory:]
	}
	n.pos = len(n.hist) - 1
	return nil
}

// history moves back (-1) or forward (+1) through the visited folders.
func (m *Model) history(step int) tea.Cmd {
	n := &m.nav
	to := n.pos + step
	if to < 0 || to >= len(n.hist) {
		return nil
	}
	n.hist[n.pos].sel = m.currentName()
	if err := m.load(n.hist[to].dir, n.hist[to].sel); err != nil {
		m.showErr("Cannot open folder", err.Error())
		return nil
	}
	n.pos = to
	return m.cursorChanged()
}

// changeListing applies a hidden-file or sort action and keeps the cursor on
// the same entry, or on the nearest one when it is no longer listed.
func (m *Model) changeListing(a keymap.Action) tea.Cmd {
	n := &m.nav
	switch a {
	case keymap.ToggleHidden:
		n.hideDot = !n.hideDot
	case keymap.Sort:
		n.sortKey = (n.sortKey + 1) % fs.SortKeys
	case keymap.SortReverse:
		n.sortRev = !n.sortRev
	}
	idx := m.cursor
	var keep string
	if e, ok := m.current(); ok {
		keep = e.Path
	}
	cmd := m.applyFilter(m.ex.filter)
	if e, ok := m.current(); !ok || e.Path != keep {
		m.cursor = max(0, min(idx, len(m.entries)-1))
		m.ensureVisible()
		cmd = m.cursorChanged()
	}
	return cmd
}

// listingTag describes the listing options that differ from the defaults.
func (m *Model) listingTag() string {
	n := m.nav
	var parts []string
	if n.sortKey != fs.SortName || n.sortRev {
		arrow := "↑"
		if (n.sortKey == fs.SortName) == n.sortRev {
			arrow = "↓"
		}
		parts = append(parts, n.sortKey.String()+" "+arrow)
	}
	if n.hideDot {
		parts = append(parts, "no hidden")
	}
	if len(parts) == 0 {
		return ""
	}
	return "[" + strings.Join(parts, " · ") + "]"
}
