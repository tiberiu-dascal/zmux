package ui

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/config"
	"zmux/internal/keymap"
)

type bookmarkList struct{ cursor int }

func (m *Model) saveConfig() error { return config.Save(m.cfgPath, m.cfg) }

func (m *Model) addBookmark() {
	if slices.Contains(m.cfg.Bookmarks, m.cwd) {
		m.setStatus("Already bookmarked: " + m.cwd)
		return
	}
	m.cfg.Bookmarks = append(m.cfg.Bookmarks, m.cwd)
	if err := m.saveConfig(); err != nil {
		m.setErr("Bookmarked, but the config was not saved: " + err.Error())
		return
	}
	m.setStatus("Bookmarked " + m.cwd)
}

func (m *Model) openBookmarks() {
	m.bm = bookmarkList{}
	m.mode = modeBookmarks
}

func (m *Model) updateBookmarks(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	action, _ := m.keys.Lookup(key)
	list := m.cfg.Bookmarks
	switch {
	case key == "esc" || key == "ctrl+c" || action == keymap.Bookmarks || action == keymap.Quit:
		m.mode = modeNormal
	case action == keymap.MoveDown && m.bm.cursor < len(list)-1:
		m.bm.cursor++
	case action == keymap.MoveUp && m.bm.cursor > 0:
		m.bm.cursor--
	case action == keymap.First:
		m.bm.cursor = 0
	case action == keymap.Last:
		m.bm.cursor = max(0, len(list)-1)
	case key == "enter" || action == keymap.Enter:
		if len(list) == 0 {
			return nil
		}
		m.mode = modeNormal
		if err := m.visit(list[m.bm.cursor], ""); err != nil {
			m.showErr("Cannot open folder", err.Error())
			return nil
		}
		return m.cursorChanged()
	case key == "d" || action == keymap.Delete:
		if len(list) == 0 {
			return nil
		}
		m.cfg.Bookmarks = slices.Delete(slices.Clone(list), m.bm.cursor, m.bm.cursor+1)
		m.bm.cursor = max(0, min(m.bm.cursor, len(m.cfg.Bookmarks)-1))
		if err := m.saveConfig(); err != nil {
			m.setErr("Removed, but the config was not saved: " + err.Error())
		}
	}
	return nil
}

func (m *Model) bookmarksBox() string {
	w := min(60, m.w-8)
	cw := w - 2 // the modal's horizontal padding is inside its width
	lines := []string{m.st.accent.Render("Bookmarks"), ""}
	list := m.cfg.Bookmarks
	if len(list) == 0 {
		lines = append(lines, m.st.dim.Render("No bookmarks. Press "+m.keyHint(keymap.BookmarkAdd)+" in a folder to add one."))
	}
	for i, b := range list {
		s := fit(printable(b), cw)
		if i == m.bm.cursor {
			lines = append(lines, m.st.sel.Width(cw).Render(s))
		} else {
			lines = append(lines, m.st.base.Render(s))
		}
	}
	lines = append(lines, "", m.st.dim.Render("enter go · d remove · esc close"))
	return m.st.modal.Width(w).Render(strings.Join(lines, "\n"))
}
