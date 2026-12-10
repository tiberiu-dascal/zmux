package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
)

// appendPrompt asks which archive the entries are added to.
type appendPrompt struct {
	target  textinput.Model
	sources []string
	err     string
}

// appendFlow is an append that has left the prompt: it may still ask for a
// password and confirm replacements before it runs.
type appendFlow struct {
	target  string
	format  archive.Format
	sources []string
	pw      string
	tries   int // wrong passwords so far
	names   []string
}

// appendCheckMsg is the result of looking for names that already exist in the
// target archive.
type appendCheckMsg struct {
	conflicts []string
	err       error
}

func (m *Model) openAppend() tea.Cmd {
	src := m.sources()
	if len(src) == 0 {
		m.setErr("Nothing to add")
		return nil
	}
	p := appendPrompt{sources: src}
	p.target = textinput.New()
	p.target.CharLimit = 1024
	p.target.Placeholder = "archive to add to"
	// With nothing marked the entry under the cursor is the source, so it
	// cannot also be the target.
	if e, ok := m.current(); ok && !e.IsDir && len(m.marks) > 0 {
		if _, err := archive.AppendFormat(e.Path); err == nil && !m.marks[e.Path] {
			p.target.SetValue(e.Name)
		}
	}
	p.target.CursorEnd()
	p.target.Focus()
	m.app = p
	m.mode = modeAppend
	return textinput.Blink
}

func (m *Model) updateAppend(msg tea.KeyMsg) tea.Cmd {
	p := &m.app
	p.err = ""
	switch msg.String() {
	case "esc", "ctrl+c":
		m.mode = modeNormal
		return nil
	case "enter":
		return m.submitAppend()
	}
	var cmd tea.Cmd
	p.target, cmd = p.target.Update(msg)
	return cmd
}

func (m *Model) submitAppend() tea.Cmd {
	p := &m.app
	if strings.TrimSpace(p.target.Value()) == "" {
		p.err = "Enter the archive to add to"
		return nil
	}
	target := expandPath(p.target.Value(), m.cwd)
	st, err := os.Stat(target)
	switch {
	case err != nil:
		p.err = "File not found"
		return nil
	case st.IsDir():
		p.err = "That is a folder, not an archive"
		return nil
	}
	f, err := archive.AppendFormat(target)
	if err != nil {
		p.err = capitalize(err.Error())
		return nil
	}
	if _, err := m.reg.Resolve(f, archive.OpCreate); err != nil {
		p.err = err.Error()
		var mt *archive.MissingToolError
		if errors.As(err, &mt) {
			p.err = "No tool to modify " + string(f) + " archives: " + mt.Hint
		}
		return nil
	}
	real := evalPath(target)
	names := make([]string, len(p.sources))
	parent := archive.CommonParent(p.sources)
	for i, s := range p.sources {
		if s == target || evalPath(s) == real {
			p.err = "An archive cannot be added to itself"
			return nil
		}
		if strings.HasPrefix(real+"/", evalPath(s)+"/") {
			p.err = "The archive is inside " + filepath.Base(s)
			return nil
		}
		names[i], _ = filepath.Rel(parent, s)
	}
	m.ap = appendFlow{target: target, format: f, sources: p.sources, names: names}
	m.mode = modeNormal
	return m.checkAppend("", 0)
}

func evalPath(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// checkAppend asks for a password if the archive needs one, then looks for
// entries that would be replaced.
func (m *Model) checkAppend(pw string, tries int) tea.Cmd {
	a := &m.ap
	a.pw, a.tries = pw, tries
	if pw == "" && a.format == archive.Zip && archive.ZipEncrypted(a.target) {
		return m.openPassword("append", a.target, a.format, tries, "")
	}
	ctx, ok := m.beginOp("append", filepath.Base(a.target))
	if !ok {
		return nil
	}
	m.notice.body = "Checking " + filepath.Base(a.target) + " …"
	reg, target, names := m.reg, a.target, a.names
	run := func() tea.Msg {
		c, err := reg.RootConflicts(ctx, target, names, pw)
		return appendCheckMsg{conflicts: c, err: err}
	}
	return tea.Batch(m.spin.Tick, run)
}

// appendChecked continues an append once the target has been checked.
func (m *Model) appendChecked(msg appendCheckMsg) tea.Cmd {
	m.op = nil
	m.closeBusyNotice()
	if m.quitAfterOp {
		m.cancelPreview()
		return tea.Quit
	}
	switch {
	case errors.Is(msg.err, context.Canceled):
		m.setStatus("Cancelled")
		return nil
	case errors.Is(msg.err, archive.ErrPasswordRequired), errors.Is(msg.err, archive.ErrBadPassword):
		return m.askAppendPassword(msg.err)
	case msg.err != nil:
		m.showErr("Append failed", msg.err.Error())
		return nil
	case len(msg.conflicts) > 0:
		a := m.ap
		m.confirm = confirmState{title: "Replace entries", msg: replaceMessage(a, msg.conflicts), app: &a}
		m.mode = modeConfirm
		return nil
	}
	return m.startAppend()
}

func replaceMessage(a appendFlow, names []string) string {
	list := strings.Join(names, ", ")
	if len(names) > 3 {
		list = fmt.Sprintf("%s, … (%d items)", strings.Join(names[:3], ", "), len(names))
	}
	msg := fmt.Sprintf("%s already has %s. Replace?", filepath.Base(a.target), list)
	if a.format.IsTar() {
		msg += " A newer copy is added; it wins when extracting."
	}
	return msg
}

// askAppendPassword reopens the password prompt after a missing or wrong one.
func (m *Model) askAppendPassword(err error) tea.Cmd {
	a := &m.ap
	if errors.Is(err, archive.ErrPasswordRequired) {
		return m.openPassword("append", a.target, a.format, 0, "")
	}
	a.tries++
	if a.tries >= maxPasswordTries {
		m.showErr("Append failed", fmt.Sprintf("Incorrect password (%d attempts)", a.tries))
		m.ap = appendFlow{}
		return nil
	}
	msg := fmt.Sprintf("Incorrect password (%d attempt(s) left)", maxPasswordTries-a.tries)
	return m.openPassword("append", a.target, a.format, a.tries, msg)
}

// appendPasswordResult reacts to an append that failed on the password.
func (m *Model) appendPasswordResult(d opDoneMsg) (tea.Cmd, bool) {
	if errors.Is(d.err, archive.ErrPasswordRequired) || errors.Is(d.err, archive.ErrBadPassword) {
		m.op = nil
		m.closeBusyNotice()
		return m.askAppendPassword(d.err), true
	}
	return nil, false
}

func (m *Model) startAppend() tea.Cmd {
	a := m.ap
	m.ap.pw = ""
	ctx, ok := m.beginOp("append", filepath.Base(a.target))
	if !ok {
		return nil
	}
	prog := newOpProgress(false)
	m.op.prog = prog
	o := archive.AppendOpts{Target: a.target, Sources: a.sources, Password: a.pw, OnOutput: prog.setOutput}
	parent := archive.CommonParent(a.sources)
	o.OnEntry = func(p string) {
		prog.entry(p, strings.HasSuffix(p, "/") || isDirAt(parent, p))
	}
	reg := m.reg
	folders := reg.ReportsFolders(a.format, a.pw)
	run := func() tea.Msg {
		go func() {
			t, err := archive.Scan(ctx, o.Sources)
			if err != nil {
				prog.scanFailed()
				return
			}
			prog.setTotals(t.Bytes, t.Entries(folders))
		}()
		err := reg.Append(ctx, o)
		return opDoneMsg{kind: "append", path: o.Target, err: err}
	}
	return tea.Batch(m.spin.Tick, run, progressTick(m.op))
}

func (m *Model) appendBox() string {
	p := m.app
	lines := []string{
		m.st.accent.Render("Add to archive"),
		m.st.dim.Render("Adding: " + sourceSummary(p.sources)),
		"",
		m.st.accent.Render("Archive: ") + p.target.View(),
		"",
		m.st.dim.Render("Entries are added at the top level of the archive"),
	}
	if f, err := archive.AppendFormat(expandPath(p.target.Value(), m.cwd)); err == nil && f.IsTar() && f != archive.Tar {
		lines = append(lines, m.st.err.Render("The whole archive is rewritten; large ones are slow"))
	}
	if p.err != "" {
		lines = append(lines, "", m.st.err.Render(p.err))
	}
	lines = append(lines, "", m.st.dim.Render("enter add · esc cancel"))
	return m.st.modal.Render(strings.Join(lines, "\n"))
}
