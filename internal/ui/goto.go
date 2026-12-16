package ui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type gotoPrompt struct {
	in  textinput.Model
	err string
}

func (m *Model) openGoto() {
	in := textinput.New()
	in.Prompt = "> "
	in.CharLimit = 4096
	in.Focus()
	m.gt = gotoPrompt{in: in}
	m.mode = modeGoto
}

// resolvePath expands a leading ~ and resolves relative paths against the
// current folder.
func (m *Model) resolvePath(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if s == "~" || strings.HasPrefix(s, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			s = filepath.Join(home, s[1:])
		}
	}
	if !filepath.IsAbs(s) {
		s = filepath.Join(m.cwd, s)
	}
	return filepath.Clean(s)
}

func (m *Model) updateGoto(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "esc", "ctrl+c":
		m.mode = modeNormal
		return nil
	case "enter":
		p := m.resolvePath(m.gt.in.Value())
		if p == "" {
			return nil
		}
		st, err := os.Stat(p)
		if err != nil {
			m.gt.err = err.Error()
			return nil
		}
		dir, sel := p, ""
		if !st.IsDir() {
			dir, sel = filepath.Dir(p), filepath.Base(p)
			if strings.HasPrefix(sel, ".") {
				m.nav.hideDot = false
			}
		}
		if err := m.visit(dir, sel); err != nil {
			m.gt.err = err.Error()
			return nil
		}
		m.mode = modeNormal
		return m.cursorChanged()
	}
	var cmd tea.Cmd
	m.gt.in, cmd = m.gt.in.Update(msg)
	m.gt.err = ""
	return cmd
}

func (m *Model) gotoBox() string {
	w := min(60, m.w-8)
	m.gt.in.Width = w - 6
	lines := []string{m.st.accent.Render("Go to path"), "", m.gt.in.View(), ""}
	if m.gt.err != "" {
		lines[3] = m.st.err.Render(fit(oneLine(m.gt.err), w-2))
	} else {
		lines[3] = m.st.dim.Render("enter go · esc cancel")
	}
	return m.st.modal.Width(w).Render(strings.Join(lines, "\n"))
}
