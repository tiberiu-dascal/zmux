package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
)

type opDoneMsg struct {
	kind string
	path string
	err  error

	src    string         // extract: the archive
	format archive.Format // extract: its format
	tries  int            // extract: wrong passwords so far
	entry  string         // extract: a single entry, or "" for everything

	count int      // delete: items removed
	paths []string // delete: requested paths
}

func (m *Model) beginOp(kind, label string) (context.Context, bool) {
	if m.op != nil {
		m.setErr("An operation is already in progress")
		return nil, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.op = &operation{kind: kind, label: label, cancel: cancel}
	m.status = ""
	titles := map[string]string{"create": "Creating archive", "extract": "Extracting archive", "delete": "Deleting"}
	m.showNotice(notice{title: titles[kind], body: titles[kind] + ": " + label + " …", busy: true})
	return ctx, true
}

// closeBusyNotice drops the progress dialog of a finished operation.
func (m *Model) closeBusyNotice() {
	if m.mode == modeNotice && m.notice.busy {
		m.mode, m.notice = modeNormal, notice{}
	}
}

func (m *Model) startExtract() tea.Cmd {
	e, ok := m.current()
	if !ok || e.IsDir {
		m.setErr("Select an archive file to extract")
		return nil
	}
	return m.runExtract(e.Path, "", "", 0, "")
}

func (m *Model) startCreate(o archive.CreateOpts) tea.Cmd {
	ctx, ok := m.beginOp("create", o.FinalName())
	if !ok {
		return nil
	}
	reg := m.reg
	run := func() tea.Msg {
		out, err := reg.Create(ctx, o)
		return opDoneMsg{kind: "create", path: out, err: err}
	}
	return tea.Batch(m.spin.Tick, run)
}

func (m *Model) askDelete() tea.Cmd {
	paths := m.sources()
	if len(paths) == 0 {
		m.setErr("Nothing to delete")
		return nil
	}
	for _, p := range paths {
		if reason := unsafeDelete(p, m.cwd); reason != "" {
			m.setErr("Refusing to delete " + filepath.Base(p) + ": " + reason)
			return nil
		}
	}
	msg := "Permanently delete " + sourceSummary(paths) + "?"
	m.confirm = confirmState{title: "Delete", msg: msg, del: paths}
	m.mode = modeConfirm
	return nil
}

// unsafeDelete reports why path must not be deleted from cwd, or "".
func unsafeDelete(path, cwd string) string {
	home, _ := os.UserHomeDir()
	switch {
	case path == "/" || (home != "" && path == home):
		return "protected directory"
	case path == cwd || strings.HasPrefix(cwd+"/", path+"/"):
		return "it contains the current directory"
	}
	return ""
}

func (m *Model) startDelete(paths []string) tea.Cmd {
	ctx, ok := m.beginOp("delete", sourceSummary(paths))
	if !ok {
		return nil
	}
	run := func() tea.Msg {
		n := 0
		for _, p := range paths {
			if ctx.Err() != nil {
				return opDoneMsg{kind: "delete", count: n, err: ctx.Err()}
			}
			if err := os.RemoveAll(p); err != nil {
				return opDoneMsg{kind: "delete", count: n, err: err}
			}
			n++
		}
		return opDoneMsg{kind: "delete", count: n, paths: paths}
	}
	return tea.Batch(m.spin.Tick, run)
}

func (m *Model) finishOp(d opDoneMsg) tea.Cmd {
	if cmd, ok := m.handlePasswordResult(d); ok {
		return cmd
	}
	m.op = nil
	cancelled := errors.Is(d.err, context.Canceled)
	switch {
	case cancelled && d.kind == "delete":
		m.closeBusyNotice()
		m.setStatus(fmt.Sprintf("Cancelled; %d item(s) already deleted", d.count))
	case cancelled:
		m.closeBusyNotice()
		m.setStatus("Cancelled; partial output was removed")
	case d.err != nil:
		m.showErr(capitalize(d.kind)+" failed", d.err.Error())
	case d.kind == "delete":
		m.showNotice(notice{title: "Deleted", body: fmt.Sprintf("Deleted %d item(s)", d.count)})
	case d.kind == "extract":
		m.showNotice(notice{title: "Extracted", body: "Extracted to " + filepath.Base(d.path) + "/"})
	default:
		m.showNotice(notice{title: "Archive created", body: filepath.Base(d.path)})
		clear(m.marks)
	}
	if m.quitAfterOp {
		m.cancelPreview()
		return tea.Quit
	}
	if d.kind == "delete" {
		return m.reloadAfterDelete()
	}
	// Refresh the listing and keep the cursor on the new output.
	sel := ""
	if d.entry != "" {
		// Stay on the archive so the tree keeps its place.
		sel = filepath.Base(d.src)
	} else if d.path != "" && filepath.Dir(d.path) == m.cwd {
		sel = filepath.Base(d.path)
	} else if e, ok := m.current(); ok {
		sel = e.Name
	}
	if _, err := os.Stat(m.cwd); err == nil {
		if err := m.load(m.cwd, sel); err != nil {
			m.setErr(err.Error())
		}
	}
	return m.cursorChanged()
}

// reloadAfterDelete drops stale marks and keeps the cursor near its old row.
func (m *Model) reloadAfterDelete() tea.Cmd {
	idx := m.cursor
	for p := range m.marks {
		if _, err := os.Lstat(p); err != nil {
			delete(m.marks, p)
		}
	}
	if err := m.load(m.cwd, ""); err != nil {
		m.setErr(err.Error())
		return nil
	}
	if idx >= len(m.entries) {
		idx = len(m.entries) - 1
	}
	if idx < 0 {
		idx = 0
	}
	m.cursor = idx
	m.ensureVisible()
	return m.cursorChanged()
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return string(s[0]-32) + s[1:]
}
