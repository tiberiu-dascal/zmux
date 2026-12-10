package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
	"zmux/internal/keymap"
)

// browse is the tree view of the archive under the cursor.
type browse struct {
	path      string
	format    archive.Format
	loading   bool
	err       string
	tr        *tree
	truncated bool
	searching bool
	input     textinput.Model
}

type browseMsg struct {
	gen       int
	res       archive.ListResult
	err       error
	truncated bool
}

func (m *Model) cancelBrowse() {
	if m.brCancel != nil {
		m.brCancel()
		m.brCancel = nil
	}
}

// brActive reports whether the tree belongs to the item under the cursor.
func (m *Model) brActive() bool { return m.br.path != "" && m.br.path == m.pv.path }

// maybeBrowse loads the full listing when the preview is focused on a
// listed archive, and opens a pending search once it is ready.
func (m *Model) maybeBrowse() tea.Cmd {
	if m.brActive() {
		if m.br.tr != nil && m.wantSearch {
			m.startSearch()
		}
		return nil
	}
	if m.pv.kind != pvArchive {
		return nil
	}
	m.cancelBrowse()
	m.brGen++
	m.br = browse{path: m.pv.path, format: m.pv.format, loading: true}
	ctx, cancel := context.WithCancel(context.Background())
	m.brCancel = cancel
	gen, reg, path, f := m.brGen, m.reg, m.pv.path, m.pv.format
	pw := ""
	if m.pvPW.path == path {
		pw = m.pvPW.pw
	}
	run := func() tea.Msg {
		res, err := reg.ListPassword(ctx, path, f, archive.MaxBrowseEntries, pw)
		return browseMsg{gen: gen, res: res, err: err}
	}
	return tea.Batch(m.lspin.Tick, run)
}

func (m *Model) browseLoaded(msg browseMsg) {
	if msg.gen != m.brGen {
		return
	}
	m.br.loading = false
	if msg.err != nil {
		m.br.err = msg.err.Error()
		m.wantSearch = false
		return
	}
	m.br.tr = buildTree(msg.res.Entries)
	m.br.truncated = msg.res.Truncated
	if m.wantSearch {
		m.startSearch()
	}
}

func (m *Model) startSearch() {
	m.wantSearch = false
	in := textinput.New()
	in.Prompt = "/ "
	in.CharLimit = 128
	in.SetValue(m.br.tr.filter)
	in.Focus()
	m.br.input = in
	m.br.searching = true
	m.treeScroll()
}

// browseKey handles a key while the tree is focused; it reports whether it did.
func (m *Model) browseKey(key string) (tea.Cmd, bool) {
	b := &m.br
	if key == "esc" {
		if b.tr != nil && b.tr.filter != "" {
			b.tr.setFilter("")
			m.treeScroll()
		} else {
			m.pvFocus = false
		}
		return nil, true
	}
	action, ok := m.keys.Lookup(key)
	if !ok {
		return nil, false
	}
	if action == keymap.Help {
		m.mode = modeHelp
		return nil, true
	}
	if b.tr == nil {
		return nil, false
	}
	_, _, pvH, _, _ := m.dims()
	half := (pvH - 2) / 2
	switch action {
	case keymap.MoveDown:
		b.tr.move(1)
	case keymap.MoveUp:
		b.tr.move(-1)
	case keymap.HalfDown:
		b.tr.move(half)
	case keymap.HalfUp:
		b.tr.move(-half)
	case keymap.First:
		b.tr.move(-len(b.tr.rows))
	case keymap.Last:
		b.tr.move(len(b.tr.rows))
	case keymap.Enter:
		b.tr.expand()
	case keymap.Parent:
		b.tr.collapse()
	case keymap.Search:
		m.startSearch()
		return nil, true
	case keymap.Extract:
		return m.extractSelected(), true
	default:
		return nil, false
	}
	m.treeScroll()
	return nil, true
}

func (m *Model) updateSearch(msg tea.KeyMsg) tea.Cmd {
	b := &m.br
	switch msg.String() {
	case "esc":
		b.searching = false
		b.tr.setFilter("")
	case "enter":
		b.searching = false
		b.tr.firstMatch()
	case "down", "ctrl+n":
		b.tr.move(1)
	case "up", "ctrl+p":
		b.tr.move(-1)
	default:
		var cmd tea.Cmd
		b.input, cmd = b.input.Update(msg)
		b.tr.setFilter(b.input.Value())
		m.treeScroll()
		return cmd
	}
	m.treeScroll()
	return nil
}

// extractSelected extracts the entry under the tree cursor.
func (m *Model) extractSelected() tea.Cmd {
	n := m.br.tr.selected()
	if n == nil {
		m.setErr("Nothing selected")
		return nil
	}
	pw := ""
	if m.pvPW.path == m.br.path {
		pw = m.pvPW.pw
	}
	return m.runExtract(m.br.path, m.br.format, pw, 0, n.path)
}

func (m *Model) treeHeader() int {
	if m.br.tr != nil && (m.br.searching || m.br.tr.filter != "") {
		return 1
	}
	return 0
}

// treeScroll keeps the tree cursor inside the preview window.
func (m *Model) treeScroll() {
	if m.br.tr == nil {
		return
	}
	_, _, pvH, _, _ := m.dims()
	ih := pvH - 2
	line := m.treeHeader() + m.br.tr.cur
	if m.br.tr.cur == 0 {
		m.pvScroll = 0
	}
	if line < m.pvScroll {
		m.pvScroll = line
	}
	if ih > 0 && line >= m.pvScroll+ih {
		m.pvScroll = line - ih + 1
	}
}

// treeContent renders every line of the tree view.
func (m *Model) treeContent() []string {
	b := m.br
	dim := m.st.dim
	switch {
	case b.loading:
		return []string{m.loadingLine("Loading full listing…")}
	case b.err != "":
		return []string{m.st.err.Render(b.err)}
	case b.tr == nil:
		return nil
	}
	var out []string
	switch {
	case b.searching:
		out = append(out, m.st.accent.Render(b.input.View()))
	case b.tr.filter != "":
		out = append(out, m.st.accent.Render("/ "+b.tr.filter)+dim.Render(fmt.Sprintf("  %d match(es)", b.tr.matches())))
	}
	if len(b.tr.rows) == 0 {
		if b.tr.filter != "" {
			return append(out, dim.Render("No matches"))
		}
		return append(out, dim.Render("(empty archive)"))
	}
	for i, r := range b.tr.rows {
		n := r.n
		marker, label, style := "  ", printable(n.name), m.st.base
		if n.dir {
			marker, label, style = "▸ ", printable(n.name)+"/", m.st.dir
			if n.open || b.tr.filter != "" {
				marker = "▾ "
			}
		}
		if n.match {
			style = m.st.accent
		}
		line := strings.Repeat("  ", r.depth) + marker + label
		if i == b.tr.cur && m.pvFocus {
			out = append(out, m.st.sel.Render(line))
			continue
		}
		text := style.Render(line)
		if !n.dir {
			text += dim.Render("  " + humanSize(n.size))
		}
		out = append(out, text)
	}
	if b.truncated {
		out = append(out, dim.Render(fmt.Sprintf("… listing truncated at %d entries", archive.MaxBrowseEntries)))
	}
	return out
}
