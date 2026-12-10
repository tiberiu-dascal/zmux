package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
	"zmux/internal/fs"
)

type opDoneMsg struct {
	kind string
	path string
	err  error

	src    string         // extract: the archive
	format archive.Format // extract: its format
	tries  int            // extract: wrong passwords so far
	entry  string         // extract: a single entry, or "" for everything

	count     int      // delete: items removed or moved to the trash
	paths     []string // delete: requested paths
	permanent bool     // delete: items were removed rather than trashed
}

func (m *Model) beginOp(kind, label string) (context.Context, bool) {
	if m.op != nil {
		m.setErr("An operation is already in progress")
		return nil, false
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.op = &operation{kind: kind, label: label, cancel: cancel}
	m.status = ""
	titles := map[string]string{"create": "Creating archive", "extract": "Extracting archive", "delete": "Deleting", "append": "Adding to archive"}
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
	prog := newOpProgress(o.Store)
	m.op.prog = prog
	o.OnOutput = prog.setOutput
	parent := archive.CommonParent(o.Sources)
	o.OnEntry = func(p string) {
		prog.entry(p, strings.HasSuffix(p, "/") || isDirAt(parent, p))
	}
	reg := m.reg
	folders := reg.ReportsFolders(o.Format, o.Password)
	run := func() tea.Msg {
		// Counting runs beside the tool. If it fails the dialog shows
		// entries added without a total.
		go func() {
			t, err := archive.Scan(ctx, o.Sources)
			if err != nil {
				prog.scanFailed()
				return
			}
			prog.setTotals(t.Bytes, t.Entries(folders))
		}()
		out, err := reg.Create(ctx, o)
		return opDoneMsg{kind: "create", path: out, err: err}
	}
	return tea.Batch(m.spin.Tick, run, progressTick(m.op))
}

// askDelete opens the confirmation for the marked or selected entries. The
// dialog says what will happen: a move to the trash, or a permanent removal.
func (m *Model) askDelete(permanent bool) tea.Cmd {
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
	desc := describeItems(paths)
	c := confirmState{del: paths, permanent: permanent}
	if permanent {
		c.title = "Delete permanently"
		c.msg = fmt.Sprintf("Permanently delete %s? This cannot be undone.", desc)
	} else {
		c.title = "Move to trash"
		c.msg = fmt.Sprintf("Move %s to the trash? Items in the trash can be restored.", desc)
	}
	m.confirm = c
	m.mode = modeConfirm
	return nil
}

// describeItems names what a delete will touch, and says so for folders,
// since their contents go with them.
func describeItems(paths []string) string {
	if len(paths) == 1 {
		name := filepath.Base(paths[0])
		if isDir(paths[0]) {
			return fmt.Sprintf("the folder %q and everything inside it", name)
		}
		return fmt.Sprintf("%q", name)
	}
	dirs := 0
	names := make([]string, 0, 3)
	for i, p := range paths {
		if isDir(p) {
			dirs++
		}
		if i < 3 {
			names = append(names, filepath.Base(p))
		}
	}
	list := strings.Join(names, ", ")
	if len(paths) > 3 {
		list += ", …"
	}
	s := fmt.Sprintf("%d items (%s)", len(paths), list)
	if dirs > 0 {
		s += fmt.Sprintf(", including %d folder(s) with their contents", dirs)
	}
	return s
}

// isDir reports whether p itself is a folder; a symlink to one is not.
func isDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.IsDir()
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

func (m *Model) startDelete(paths []string, permanent bool) tea.Cmd {
	ctx, ok := m.beginOp("delete", sourceSummary(paths))
	if !ok {
		return nil
	}
	run := func() tea.Msg {
		var n int
		var err error
		if permanent {
			n, err = removeAll(ctx, paths)
		} else {
			n, err = fs.Trash(ctx, paths)
		}
		return opDoneMsg{kind: "delete", count: n, err: err, paths: paths, permanent: permanent}
	}
	return tea.Batch(m.spin.Tick, run)
}

// removeAll permanently deletes each path and returns how many were removed
// before an error or cancellation.
func removeAll(ctx context.Context, paths []string) (int, error) {
	for n, p := range paths {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		if err := os.RemoveAll(p); err != nil {
			return n, err
		}
	}
	return len(paths), nil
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
		done := "moved to the trash"
		if d.permanent {
			done = "deleted"
		}
		m.setStatus(fmt.Sprintf("Cancelled; %d item(s) already %s", d.count, done))
	case cancelled && d.kind == "append":
		m.closeBusyNotice()
		m.setStatus("Cancelled; the archive is unchanged")
	case cancelled:
		m.closeBusyNotice()
		m.setStatus("Cancelled; partial output was removed")
	case d.err != nil:
		m.showErr(capitalize(d.kind)+" failed", d.err.Error())
	case d.kind == "delete" && d.permanent:
		m.showNotice(notice{title: "Deleted permanently", body: fmt.Sprintf("Deleted %d item(s) permanently", d.count)})
	case d.kind == "delete":
		m.showNotice(notice{title: "Moved to trash", body: fmt.Sprintf("Moved %d item(s) to the trash", d.count)})
	case d.kind == "extract":
		m.showNotice(notice{title: "Extracted", body: "Extracted to " + filepath.Base(d.path) + "/"})
	case d.kind == "append":
		m.showNotice(notice{title: "Added to archive", body: "Added to " + filepath.Base(d.path)})
		clear(m.marks)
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
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

// isDirAt reports whether rel, as a tool names an entry, is a folder under
// parent. Tools that do not mark folders with a trailing slash need this.
func isDirAt(parent, rel string) bool {
	fi, err := os.Stat(filepath.Join(parent, rel))
	return err == nil && fi.IsDir()
}
