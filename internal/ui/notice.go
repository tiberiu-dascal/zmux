package ui

import (
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/keymap"
)

// notice is a centred dialog that must be acknowledged. While busy it shows a
// spinner and blocks everything except cancelling.
type notice struct {
	title string
	body  string
	err   bool
	busy  bool
}

// showNotice opens the dialog unless the user is in the middle of another
// dialog, in which case it falls back to the status bar.
func (m *Model) showNotice(n notice) {
	if m.mode != modeNormal && m.mode != modeHelp && m.mode != modeNotice {
		if n.err {
			m.setErr(n.body)
		} else {
			m.setStatus(n.body)
		}
		return
	}
	m.notice = n
	m.mode = modeNotice
}

func (m *Model) showErr(title, body string) {
	m.showNotice(notice{title: title, body: body, err: true})
}

func (m *Model) updateNotice(msg tea.KeyMsg) tea.Cmd {
	key := msg.String()
	if m.notice.busy {
		if m.op == nil {
			m.notice.busy = false
			return nil
		}
		action, _ := m.keys.Lookup(key)
		switch {
		case action == keymap.Cancel || key == "esc":
			m.op.cancel()
			m.notice.body = "Cancelling…"
		case action == keymap.Quit:
			m.quitAfterOp = true
			m.op.cancel()
			m.notice.body = "Cancelling before exit…"
		}
		return nil
	}
	switch key {
	case "enter", "esc", "space", " ", "o", "O", "q", "ctrl+c":
		m.mode = modeNormal
		m.notice = notice{}
	}
	return nil
}

// dialogBox lays out a title, wrapped body text and a centred last row.
func (m *Model) dialogBox(title, body string, isErr bool, last string) string {
	w := min(60, m.w-8)
	bg := m.th.Color("background")
	titleSt := m.st.accent
	if isErr {
		titleSt = m.st.err
	}
	text := lipgloss.NewStyle().Background(bg).Width(w).Render(ansi.Hardwrap(ansi.Wordwrap(body, w, ""), w, true))
	row := lipgloss.PlaceHorizontal(w, lipgloss.Center, last, lipgloss.WithWhitespaceBackground(bg))
	return m.st.modal.Render(strings.Join([]string{titleSt.Render(title), "", text, "", row}, "\n"))
}

func (m *Model) noticeBox() string {
	n := m.notice
	body := n.body
	if n.busy && m.op != nil && m.op.prog != nil {
		body += "\n\n" + strings.Join(m.op.prog.lines(time.Now(), m.st, min(60, m.w-8)), "\n")
	}
	var last string
	if n.busy {
		last = m.spin.View() + " " + m.st.dim.Render(m.keyHint(keymap.Cancel)+" cancel")
	} else {
		last = m.st.sel.Render("  OK  ")
	}
	return m.dialogBox(n.title, body, n.err, last)
}

func (m *Model) confirmBox() string {
	c := m.confirm
	plain := lipgloss.NewStyle().Background(m.th.Color("background")).Foreground(m.th.Color("foreground"))
	btn := func(label string, focused bool) string {
		if focused {
			return m.st.sel.Render(" " + label + " ")
		}
		return plain.Render(" " + label + " ")
	}
	gap := plain.Render("   ")
	last := btn("Yes", c.yes) + gap + btn("No", !c.yes)
	return m.dialogBox(c.title, c.msg, true, last)
}
