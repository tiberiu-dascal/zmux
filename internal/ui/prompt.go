package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
)

type createPrompt struct {
	name, dest textinput.Model
	pw, pw2    textinput.Model // optional password and confirmation (zip, 7z)
	formats    []archive.Format
	reasons    []string // empty when the format is available
	sel        int
	focus      int // 0 name, 1 format, 2 destination, 3 password, 4 confirm
	open       bool
	ddCursor   int
	sources    []string
	err        string
}

type confirmState struct {
	title string
	msg   string
	yes   bool // the Yes button has focus
	opts  archive.CreateOpts
	del   []string // paths to delete; empty for the overwrite confirmation
}

func (m *Model) openCreate() tea.Cmd {
	src := m.sources()
	if len(src) == 0 {
		m.setErr("Nothing to archive")
		return nil
	}
	p := createPrompt{formats: archive.CreatableFormats, sources: src, sel: -1}
	p.reasons = make([]string, len(p.formats))
	for i, f := range p.formats {
		if _, err := m.reg.Resolve(f, archive.OpCreate); err != nil {
			p.reasons[i] = err.Error()
			var mt *archive.MissingToolError
			if errors.As(err, &mt) {
				p.reasons[i] = mt.Hint
			}
		}
	}
	for i, f := range p.formats {
		if p.reasons[i] == "" && (f == archive.TarGz || p.sel < 0) {
			p.sel = i
		}
	}
	if p.sel < 0 {
		m.showErr("Cannot create archives", "No archive-creating tool found ("+p.reasons[0]+")")
		return nil
	}

	base := "archive"
	if len(src) == 1 {
		base = filepath.Base(src[0])
		if _, ok := archive.FormatFromName(base); ok {
			base = archive.StripExt(base)
		}
	}
	p.name = textinput.New()
	p.name.CharLimit = 255
	p.name.SetValue(base + p.formats[p.sel].Ext())
	p.name.Focus()
	p.dest = textinput.New()
	p.dest.CharLimit = 1024
	p.dest.SetValue("./")
	p.pw, p.pw2 = newPasswordInput(), newPasswordInput()
	m.cp = p
	m.mode = modeCreate
	return textinput.Blink
}

// fields is the number of focusable fields; password fields only exist for
// formats that can be protected.
func (p *createPrompt) fields() int {
	if archive.SupportsPassword(p.formats[p.sel]) {
		return 5
	}
	return 3
}

func (p *createPrompt) setFocus(f int) {
	n := p.fields()
	p.focus = (f + n) % n
	p.name.Blur()
	p.dest.Blur()
	p.pw.Blur()
	p.pw2.Blur()
	switch p.focus {
	case 0:
		p.name.Focus()
	case 2:
		p.dest.Focus()
	case 3:
		p.pw.Focus()
	case 4:
		p.pw2.Focus()
	}
}

// setFormat selects format i and swaps the extension in the name.
func (p *createPrompt) setFormat(i int) {
	name := p.name.Value()
	if _, ok := archive.FormatFromName(name); ok {
		name = archive.StripExt(name)
	}
	p.sel = i
	p.name.SetValue(name + p.formats[i].Ext())
	p.name.CursorEnd()
}

func (m *Model) updateCreate(msg tea.KeyMsg) tea.Cmd {
	p := &m.cp
	s := msg.String()
	p.err = ""

	if p.open {
		switch s {
		case "esc", "ctrl+c":
			p.open = false
		case "up", "k":
			if p.ddCursor > 0 {
				p.ddCursor--
			}
		case "down", "j":
			if p.ddCursor < len(p.formats)-1 {
				p.ddCursor++
			}
		case "enter", " ":
			if r := p.reasons[p.ddCursor]; r != "" {
				p.err = "Unavailable: " + r
			} else {
				p.setFormat(p.ddCursor)
				p.open = false
			}
		}
		return nil
	}

	switch s {
	case "esc", "ctrl+c":
		m.mode = modeNormal
		return nil
	case "tab", "down":
		p.setFocus(p.focus + 1)
		return nil
	case "shift+tab", "up":
		p.setFocus(p.focus - 1)
		return nil
	case "enter":
		if p.focus == 1 {
			p.open, p.ddCursor = true, p.sel
			return nil
		}
		return m.submitCreate()
	}

	switch p.focus {
	case 0:
		var cmd tea.Cmd
		p.name, cmd = p.name.Update(msg)
		return cmd
	case 2:
		var cmd tea.Cmd
		p.dest, cmd = p.dest.Update(msg)
		return cmd
	case 3:
		var cmd tea.Cmd
		p.pw, cmd = p.pw.Update(msg)
		return cmd
	case 4:
		var cmd tea.Cmd
		p.pw2, cmd = p.pw2.Update(msg)
		return cmd
	default:
		if s == " " {
			p.open, p.ddCursor = true, p.sel
		}
	}
	return nil
}

func expandPath(p, cwd string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return cwd
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			p = filepath.Join(home, strings.TrimPrefix(p, "~"))
		}
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(cwd, p)
	}
	return filepath.Clean(p)
}

func (m *Model) submitCreate() tea.Cmd {
	p := &m.cp
	name := strings.TrimSpace(p.name.Value())
	if name == "" || strings.Contains(name, "/") {
		p.err = "Enter a file name without slashes"
		return nil
	}
	dest := expandPath(p.dest.Value(), m.cwd)
	if st, err := os.Stat(dest); err != nil || !st.IsDir() {
		p.err = "Destination is not a directory"
		return nil
	}
	o := archive.CreateOpts{Sources: p.sources, DestDir: dest, Name: name, Format: p.formats[p.sel]}
	if archive.SupportsPassword(o.Format) {
		if p.pw.Value() != p.pw2.Value() {
			p.err = "Passwords do not match"
			return nil
		}
		o.Password = p.pw.Value()
	}
	if _, err := os.Lstat(filepath.Join(dest, o.FinalName())); err == nil {
		m.confirm = confirmState{title: "Overwrite", msg: o.FinalName() + " already exists. Overwrite?", opts: o}
		m.mode = modeConfirm
		return nil
	}
	return m.launchCreate(o)
}

// launchCreate starts the operation and forgets the typed passwords.
func (m *Model) launchCreate(o archive.CreateOpts) tea.Cmd {
	m.mode = modeNormal
	m.cp.pw.SetValue("")
	m.cp.pw2.SetValue("")
	return m.startCreate(o)
}

// confirmChoice interprets a key press in a Yes/No dialog. It reports whether
// the user decided and, if so, the answer.
func (m *Model) confirmChoice(key string) (yes, decided bool) {
	switch key {
	case "y", "Y":
		return true, true
	case "enter":
		return m.confirm.yes, true
	case "left", "right", "h", "l", "tab", "shift+tab":
		m.confirm.yes = !m.confirm.yes
	case "n", "N", "esc", "ctrl+c":
		return false, true
	}
	return false, false
}

func (m *Model) updateConfirm(msg tea.KeyMsg) tea.Cmd {
	yes, decided := m.confirmChoice(msg.String())
	if !decided {
		return nil
	}
	if !yes {
		if len(m.confirm.del) > 0 {
			m.mode = modeNormal
			return nil
		}
		m.mode = modeCreate
		return nil
	}
	if len(m.confirm.del) > 0 {
		m.mode = modeNormal
		return m.startDelete(m.confirm.del)
	}
	o := m.confirm.opts
	o.Overwrite = true
	m.confirm = confirmState{}
	return m.launchCreate(o)
}
