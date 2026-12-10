package ui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
	"zmux/internal/keymap"
)

const maxPasswordTries = 3

// pwPrompt asks for the password of a protected archive.
type pwPrompt struct {
	input   textinput.Model
	purpose string // "extract" or "preview"
	path    string
	format  archive.Format
	tries   int // wrong attempts so far
	msg     string
	entry   string // extract only this entry
}

// pvPassword is the password unlocking the preview of one archive; it is
// dropped as soon as the cursor moves to another entry.
type pvPassword struct {
	path  string
	pw    string
	tries int
}

func newPasswordInput() textinput.Model {
	in := textinput.New()
	in.EchoMode = textinput.EchoPassword
	in.EchoCharacter = '•'
	in.CharLimit = 256
	return in
}

func (m *Model) openPassword(purpose, path string, f archive.Format, tries int, msg string) tea.Cmd {
	in := newPasswordInput()
	in.Focus()
	m.pw = pwPrompt{input: in, purpose: purpose, path: path, format: f, tries: tries, msg: msg}
	m.mode = modePassword
	return textinput.Blink
}

func (m *Model) updatePassword(msg tea.KeyMsg) tea.Cmd {
	p := &m.pw
	switch msg.String() {
	case "esc", "ctrl+c":
		m.mode = modeNormal
		m.pw = pwPrompt{}
		m.setStatus("Cancelled")
		return nil
	case "enter":
		pw := p.input.Value()
		if pw == "" {
			p.msg = "Enter a password"
			return nil
		}
		purpose, path, f, tries, entry := p.purpose, p.path, p.format, p.tries, p.entry
		m.pw = pwPrompt{}
		m.mode = modeNormal
		if purpose == "preview" {
			return m.unlockPreview(path, pw, tries)
		}
		if purpose == "append" {
			return m.checkAppend(pw, tries)
		}
		return m.runExtract(path, f, pw, tries, entry)
	}
	var cmd tea.Cmd
	p.input, cmd = p.input.Update(msg)
	p.msg = ""
	return cmd
}

// unlockPreview lists the archive with pw for this preview only.
func (m *Model) unlockPreview(path, pw string, tries int) tea.Cmd {
	m.pvPW = pvPassword{path: path, pw: pw, tries: tries}
	m.cancelPreview()
	m.pvGen++
	m.pv = preview{path: path, kind: pvLoading}
	return m.startPreview(m.pvGen)
}

// handlePasswordResult reacts to an extract that failed on the password. It
// reports whether it took over the result.
func (m *Model) handlePasswordResult(d opDoneMsg) (tea.Cmd, bool) {
	if d.kind == "append" {
		return m.appendPasswordResult(d)
	}
	switch {
	case errors.Is(d.err, archive.ErrPasswordRequired):
		m.op = nil
		cmd := m.openPassword("extract", d.src, d.format, 0, "")
		m.pw.entry = d.entry
		return cmd, true
	case errors.Is(d.err, archive.ErrBadPassword):
		m.op = nil
		tries := d.tries + 1
		if tries >= maxPasswordTries {
			m.showErr("Extract failed", fmt.Sprintf("Incorrect password (%d attempts)", tries))
			return m.cursorChanged(), true
		}
		msg := fmt.Sprintf("Incorrect password (%d attempt(s) left)", maxPasswordTries-tries)
		cmd := m.openPassword("extract", d.src, d.format, tries, msg)
		m.pw.entry = d.entry
		return cmd, true
	}
	return nil, false
}

// runExtract extracts path, optionally with a password.
func (m *Model) runExtract(path string, f archive.Format, pw string, tries int, entry string) tea.Cmd {
	ctx, ok := m.beginOp("extract", baseName(path))
	if !ok {
		return nil
	}
	return m.extractCmd(ctx, path, f, pw, tries, entry)
}

func (m *Model) extractCmd(ctx context.Context, path string, f archive.Format, pw string, tries int, entry string) tea.Cmd {
	reg := m.reg
	run := func() tea.Msg {
		if f == "" {
			var isArc bool
			if f, isArc = reg.Detect(path); !isArc {
				return opDoneMsg{kind: "extract", err: errNotArchive}
			}
		}
		var target string
		var err error
		if entry != "" {
			target, err = reg.ExtractEntry(ctx, path, f, pw, entry)
		} else {
			target, err = reg.ExtractPassword(ctx, path, f, pw)
		}
		return opDoneMsg{kind: "extract", path: target, err: err, src: path, format: f, tries: tries, entry: entry}
	}
	return tea.Batch(m.spin.Tick, run)
}

func (m *Model) passwordBox() string {
	p := m.pw
	title := "Password required"
	lines := []string{
		m.st.accent.Render(title),
		m.st.dim.Render(baseName(p.path)),
		"",
		m.st.accent.Render("Password: ") + p.input.View(),
	}
	if w := m.reg.PasswordWarning(p.format, archive.OpExtract); w != "" {
		lines = append(lines, "", m.st.err.Render(capitalize(w)))
	}
	if p.msg != "" {
		lines = append(lines, "", m.st.err.Render(p.msg))
	}
	lines = append(lines, "", m.st.dim.Render("enter unlock · esc cancel"))
	return m.st.modal.Render(strings.Join(lines, "\n"))
}

// protectedNote is shown in the preview of a protected archive.
func (m *Model) protectedNote(pv preview) []string {
	lines := []string{m.st.err.Render("Password protected")}
	if pv.bad {
		lines = append(lines, m.st.err.Render("Incorrect password"))
	}
	if m.pvPW.path == pv.path && m.pvPW.tries >= maxPasswordTries {
		return append(lines, m.st.dim.Render(fmt.Sprintf("Too many wrong attempts (%d)", maxPasswordTries)))
	}
	return append(lines, m.st.dim.Render("Press "+m.keyHint(keymap.Enter)+" to enter a password and list the contents"))
}

func baseName(p string) string { return filepath.Base(p) }
