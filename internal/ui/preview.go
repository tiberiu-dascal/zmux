package ui

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
	"zmux/internal/fs"
)

const (
	previewEntryCap = 1000
	previewTextCap  = 200
)

type pvKind int

const (
	pvEmpty pvKind = iota
	pvLoading
	pvArchive
	pvDir
	pvText
	pvNote
	pvErr
	pvProtected
	pvLarge // an archive too big to list without a long wait; listed on request
)

// largeArchive is the size from which an archive is listed only on request.
// Listing a compressed archive reads all of it, which can take minutes and
// keeps the CPU busy while the cursor rests on the file. A variable so that
// tests can lower it.
var largeArchive int64 = 200 << 20

type preview struct {
	path      string
	size      int64 // size of the file, for the large-archive note
	kind      pvKind
	entries   []archive.Entry
	dirs      []fs.Entry
	lines     []string
	note      string
	truncated bool

	isArchive bool
	format    archive.Format
	tool      string // tool used to extract
	toolErr   error
	bad       bool // protected, and the password given was wrong
	locked    bool // zip with encrypted contents (names still listed)
}

type previewMsg struct {
	gen int
	pv  preview
}

func (m *Model) cancelPreview() {
	if m.pvCancel != nil {
		m.pvCancel()
		m.pvCancel = nil
	}
}

// cursorChanged invalidates the current preview and schedules a new one after
// a short debounce, so fast scrolling does not spawn a process per row.
func (m *Model) cursorChanged() tea.Cmd {
	m.cancelPreview()
	m.pvGen++
	e, ok := m.current()
	if !ok || e.Path != m.listAnyway {
		m.listAnyway = "" // a listing requested for one archive does not carry over
	}
	if !ok || e.Path != m.br.path {
		m.cancelBrowse()
		m.br, m.wantSearch = browse{}, false
		m.pvScroll = 0
	}
	if !ok {
		m.pv = preview{kind: pvEmpty}
		return nil
	}
	if m.pvPW.path != e.Path {
		m.pvPW = pvPassword{}
	}
	m.pv = preview{path: e.Path, kind: pvLoading}
	return debounce(m.pvGen)
}

// startPreview runs the preview for generation gen if it is still current.
func (m *Model) startPreview(gen int) tea.Cmd {
	if gen != m.pvGen {
		return nil
	}
	e, ok := m.current()
	if !ok || e.Path != m.pv.path {
		return nil
	}
	ctx, cancel := context.WithCancel(context.Background())
	m.pvCancel = cancel
	reg, src := m.reg, m.src
	list := m.listAnyway == e.Path
	pw := ""
	if m.pvPW.path == e.Path {
		pw = m.pvPW.pw
	}
	run := func() tea.Msg {
		return previewMsg{gen: gen, pv: buildPreview(ctx, reg, src, e, pw, list)}
	}
	return tea.Batch(m.lspin.Tick, run)
}

// listingPending reports whether the preview pane is waiting for a listing.
func (m *Model) listingPending() bool {
	return m.pv.kind == pvLoading || m.br.loading
}

// loadingLine is text with the listing spinner in front of it.
func (m *Model) loadingLine(text string) string {
	return m.st.accent.Render(m.lspin.View()) + " " + m.st.dim.Render(text)
}

func buildPreview(ctx context.Context, reg *archive.Registry, src fs.Source, e fs.Entry, pw string, list bool) preview {
	pv := preview{path: e.Path, size: e.Size}
	if e.IsDir {
		es, err := src.List(e.Path)
		if err != nil {
			pv.kind, pv.note = pvErr, err.Error()
			return pv
		}
		pv.kind = pvDir
		if len(es) > previewEntryCap {
			es, pv.truncated = es[:previewEntryCap], true
		}
		pv.dirs = es
		return pv
	}

	if f, ok := reg.Detect(e.Path); ok {
		pv.isArchive, pv.format = true, f
		if b, err := reg.Resolve(f, archive.OpExtract); err != nil {
			pv.toolErr = err
		} else {
			pv.tool = b.Tool
		}
		if !list && e.Size > largeArchive {
			pv.kind = pvLarge
			return pv
		}
		res, err := reg.ListPassword(ctx, e.Path, f, previewEntryCap, pw)
		switch {
		case ctx.Err() != nil:
			pv.kind = pvEmpty
		case errors.Is(err, archive.ErrPasswordRequired), errors.Is(err, archive.ErrBadPassword):
			pv.kind, pv.bad = pvProtected, errors.Is(err, archive.ErrBadPassword)
		case err != nil:
			pv.kind, pv.note = pvErr, err.Error()
		default:
			pv.kind, pv.entries, pv.truncated = pvArchive, res.Entries, res.Truncated
			pv.locked = f == archive.Zip && archive.ZipEncrypted(e.Path)
		}
		return pv
	}

	lines, ok := readTextLines(e.Path)
	if !ok {
		pv.kind, pv.note = pvNote, "No preview available"
		return pv
	}
	pv.kind, pv.lines = pvText, lines
	return pv
}

func readTextLines(path string) ([]string, bool) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer fh.Close()
	buf := make([]byte, 64*1024)
	n, err := io.ReadFull(fh, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, false
	}
	buf = buf[:n]
	if bytes.IndexByte(buf, 0) >= 0 || !utf8.Valid(trimPartialRune(buf)) {
		return nil, false
	}
	var out []string
	for _, l := range strings.Split(string(buf), "\n") {
		out = append(out, printable(strings.ReplaceAll(strings.TrimRight(l, "\r"), "\t", "    ")))
		if len(out) >= previewTextCap {
			break
		}
	}
	return out, true
}

// trimPartialRune drops an incomplete trailing UTF-8 sequence caused by the
// read buffer boundary.
func trimPartialRune(b []byte) []byte {
	for i := 1; i <= 3 && i <= len(b); i++ {
		if utf8.RuneStart(b[len(b)-i]) {
			if !utf8.FullRune(b[len(b)-i:]) {
				return b[:len(b)-i]
			}
			break
		}
	}
	return b
}
