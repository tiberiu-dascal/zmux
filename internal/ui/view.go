package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"

	"zmux/internal/archive"
	"zmux/internal/keymap"
)

// dims returns pane sizes: explorer width, right column width, preview
// height, info height, and body height (everything above the status bar).
func (m *Model) dims() (lw, rw, pvH, infoH, bodyH int) {
	bodyH = m.h - 1
	lw = m.w * 2 / 5
	if lw < 20 {
		lw = 20
	}
	rw = m.w - lw
	pvH = bodyH * 80 / 100
	infoH = bodyH - pvH
	return
}

// View renders the UI.
func (m *Model) View() string {
	if m.w == 0 || m.h == 0 {
		return ""
	}
	if m.w < minWidth || m.h < minHeight {
		return fmt.Sprintf("Terminal too small (%dx%d). zmux needs at least %dx%d.", m.w, m.h, minWidth, minHeight)
	}
	status := m.statusBar()
	var body string
	switch m.mode {
	case modeSettings:
		body = m.settingsView()
		if m.set.pending != nil {
			body = m.centered(m.confirmBox())
		}
	case modeHelp:
		body = m.centered(m.helpBox())
	case modeCreate:
		body = m.centered(m.createBox())
	case modeAppend:
		body = m.centered(m.appendBox())
	case modePassword:
		body = m.centered(m.passwordBox())
	case modeNotice:
		body = m.centered(m.noticeBox())
	case modeGoto:
		body = m.centered(m.gotoBox())
	case modeBookmarks:
		body = m.centered(m.bookmarksBox())
	case modeConfirm:
		body = m.centered(m.confirmBox())
	default:
		lw, rw, pvH, infoH, bodyH := m.dims()
		left := m.pane("Explorer", m.explorerLines(lw-2, bodyH-2), lw, bodyH, !m.pvFocus)
		right := lipgloss.JoinVertical(lipgloss.Left,
			m.pane("Preview", m.previewLines(rw-2, pvH-2), rw, pvH, m.pvFocus),
			m.pane("Info", m.infoLines(rw-2, infoH-2), rw, infoH, false),
		)
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	}
	return clampFrame(lipgloss.JoinVertical(lipgloss.Left, body, status), m.w, m.h)
}

// clampFrame keeps a frame within the terminal: every line at most w cells
// wide, and at most h lines, with the last line (the status bar) kept. A frame
// taller than the terminal scrolls the terminal and leaves stale rows behind.
func clampFrame(s string, w, h int) string {
	lines := strings.Split(s, "\n")
	if len(lines) > h && h > 0 {
		lines = append(lines[:h-1], lines[len(lines)-1])
	}
	for i, l := range lines {
		lines[i] = truncateCells(l, w, "")
	}
	return strings.Join(lines, "\n")
}

func (m *Model) centered(box string) string {
	if !m.opaque {
		return lipgloss.Place(m.w, m.h-1, lipgloss.Center, lipgloss.Center, box)
	}
	return lipgloss.Place(m.w, m.h-1, lipgloss.Center, lipgloss.Center, box,
		lipgloss.WithWhitespaceBackground(m.th.Color("background")))
}

// pane draws lines in a rounded frame with title set into the top border.
func (m *Model) pane(title string, lines []string, outerW, outerH int, focused bool) string {
	iw, ih := outerW-2, outerH-2
	if len(lines) > ih {
		lines = lines[:ih]
	}
	for i := range lines {
		lines[i] = fit(lines[i], iw)
	}
	st := withBg(lipgloss.NewStyle(), m.th, m.opaque).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(m.th.Color(borderRole(focused))).
		Width(iw).Height(ih)
	if m.opaque {
		st = st.BorderBackground(m.th.Color("background"))
	}
	out := st.Render(strings.Join(lines, "\n"))
	return m.titleTop(out, title, outerW, focused)
}

// titleTop replaces the top border line of a framed pane with one that carries
// title. A pane too narrow for the title keeps its plain border.
func (m *Model) titleTop(framed, title string, outerW int, focused bool) string {
	label := " " + title + " "
	if cellWidth(label) > outerW-4 {
		return framed
	}
	border := withBg(lipgloss.NewStyle(), m.th, m.opaque).Foreground(m.th.Color(borderRole(focused)))
	name := m.st.dim
	if focused {
		name = m.st.accent
	}
	top := border.Render("╭─") + name.Render(label) +
		border.Render(strings.Repeat("─", outerW-3-cellWidth(label))+"╮")
	_, rest, _ := strings.Cut(framed, "\n")
	return top + "\n" + rest
}

func borderRole(focused bool) string {
	if focused {
		return "accent"
	}
	return "border"
}

func (m *Model) explorerLines(iw, ih int) []string {
	head := m.st.accent.Render(fitLeft(printable(m.cwd), iw))
	if tag := m.listingTag(); tag != "" {
		head = m.st.accent.Render(fitLeft(printable(m.cwd), max(1, iw-cellWidth(tag)-1))) + " " + m.st.dim.Render(tag)
	}
	lines := []string{head}
	if m.exHeader() > 0 {
		lines = append(lines, m.explorerSearchLine())
	}
	if len(m.entries) == 0 {
		if len(m.all) > 0 && m.ex.filter == "" && !m.ex.searching {
			return append(lines, m.st.dim.Render("No visible entries (hidden files are hidden)"))
		}
		if len(m.all) > 0 {
			return append(lines, m.st.dim.Render("No matches"))
		}
		return append(lines, m.st.dim.Render("(empty)"))
	}
	rows := ih - 1 - m.exHeader()
	for i := m.offset; i < len(m.entries) && i < m.offset+rows; i++ {
		e := m.entries[i]
		marker := "  "
		if m.marks[e.Path] {
			marker = "● "
		}
		name := printable(e.Name)
		if e.IsDir {
			name += "/"
		}
		style := m.st.base
		switch {
		case e.IsDir:
			style = m.st.dir
		case isArchiveName(e.Name):
			style = m.st.archive
		}
		if m.marks[e.Path] {
			style = m.st.marked
		}
		if i == m.cursor {
			lines = append(lines, m.st.sel.Width(iw).Render(fit(marker+name, iw)))
		} else {
			lines = append(lines, style.Render(fit(marker+name, iw)))
		}
	}
	return lines
}

func isArchiveName(name string) bool {
	_, ok := archive.FormatFromName(name)
	return ok
}

// previewLines returns the visible window of the preview, scrolled by pvScroll.
func (m *Model) previewLines(iw, ih int) []string {
	all := m.previewContent()
	if ih < 1 {
		return nil
	}
	start := clampScroll(m.pvScroll, len(all), ih)
	end := start + ih
	if end > len(all) {
		end = len(all)
	}
	return all[start:end]
}

func clampScroll(scroll, total, ih int) int {
	if max := total - ih; scroll > max {
		scroll = max
	}
	if scroll < 0 {
		scroll = 0
	}
	return scroll
}

// previewContent returns every preview line, unscrolled.
func (m *Model) previewContent() []string {
	if m.brActive() {
		return m.treeContent()
	}
	pv := m.pv
	dim := m.st.dim
	switch pv.kind {
	case pvEmpty:
		return []string{dim.Render("Nothing selected")}
	case pvLoading:
		return []string{m.loadingLine("Loading…")}
	case pvNote:
		return []string{dim.Render(pv.note)}
	case pvErr:
		return []string{m.st.err.Render(pv.note)}
	case pvProtected:
		return m.protectedNote(pv)
	case pvLarge:
		return []string{
			m.st.err.Render(fmt.Sprintf("Large archive (%s)", humanSize(pv.size))),
			"",
			"Listing it reads the whole file, which can take a long time",
			"and keeps the CPU busy.",
			"",
			"Press " + m.keyHint(keymap.FocusPreview) + " to list its contents,",
			"then " + m.keyHint(keymap.Search) + " to search them.",
		}
	case pvText:
		out := make([]string, 0, len(pv.lines))
		for _, l := range pv.lines {
			out = append(out, m.st.base.Render(l))
		}
		return out
	case pvDir:
		if len(pv.dirs) == 0 {
			return []string{dim.Render("(empty directory)")}
		}
		var out []string
		for _, e := range pv.dirs {
			if e.IsDir {
				out = append(out, m.st.dir.Render(printable(e.Name)+"/"))
			} else {
				out = append(out, m.st.base.Render(printable(e.Name)))
			}
		}
		return capNote(out, len(pv.dirs), pv.truncated, dim)
	case pvArchive:
		var out []string
		if pv.locked {
			out = append(out, m.st.err.Render("🔒 Protected: names are visible, contents need a password"), "")
		}
		for _, e := range pv.entries {
			name := printable(e.Path)
			size := ""
			style := m.st.base
			if e.IsDir {
				style = m.st.dir
			} else {
				size = humanSize(e.Size)
			}
			line := fmt.Sprintf("%9s  ", size)
			out = append(out, dim.Render(line)+style.Render(name))
		}
		if len(out) == 0 {
			return []string{dim.Render("(empty archive)")}
		}
		return capNote(out, len(pv.entries), pv.truncated, dim)
	}
	return nil
}

// capNote appends a note when the listing was capped.
func capNote(lines []string, total int, capped bool, dim lipgloss.Style) []string {
	if capped {
		lines = append(lines, dim.Render(fmt.Sprintf("(listing truncated at %d entries)", total)))
	}
	return lines
}

func (m *Model) infoLines(iw, ih int) []string {
	e, ok := m.current()
	if !ok {
		return []string{m.st.dim.Render("No item")}
	}
	kind := "file"
	if e.IsDir {
		kind = "directory"
	}
	if e.IsLink {
		kind += " (symlink)"
	}
	label := func(k, v string) string { return m.st.dim.Render(k+" ") + m.st.base.Render(v) }
	lines := []string{
		m.st.accent.Render(printable(e.Name)),
		label("Type:", kind) + m.st.dim.Render("  ") + label("Size:", humanSize(e.Size)) + m.st.dim.Render("  ") + label("Perms:", e.Mode.String()),
		label("Modified:", e.ModTime.Format("2006-01-02 15:04")),
	}
	pv := m.pv
	if pv.path == e.Path && pv.isArchive {
		line := label("Format:", string(pv.format))
		switch {
		case pv.toolErr != nil:
			lines = append(lines, line, m.st.err.Render(pv.toolErr.Error()))
		default:
			lines = append(lines, line+m.st.dim.Render("  ")+label("Tool:", pv.tool))
		}
	} else if pv.path == e.Path && pv.kind == pvLoading && !e.IsDir {
		lines = append(lines, m.st.dim.Render("Detecting…"))
	}
	return lines
}

func (m *Model) statusBar() string {
	right := ""
	if n := len(m.marks); n > 0 {
		right = fmt.Sprintf("%d marked ", n)
	}
	var left string
	switch {
	case m.op != nil:
		verb := map[string]string{"extract": "Extracting", "create": "Creating", "append": "Adding to", "delete": "Deleting"}[m.op.kind]
		left = fmt.Sprintf(" %s %s %s  (%s to cancel)", m.spin.View(), verb, m.op.label, m.keyHint(keymap.Cancel))
	case m.status != "":
		st := m.st.barKey
		if m.statusErr {
			st = st.Foreground(m.th.Color("error"))
		}
		left = m.st.bar.Render(" ") + st.Render(m.status)
	default:
		left = m.st.bar.Render(" ") + m.hints(m.w-cellWidth(right)-1)
	}
	gap := m.w - cellWidth(left) - cellWidth(right)
	if gap < 1 {
		left = fit(left, m.w-cellWidth(right)-1)
		gap = m.w - cellWidth(left) - cellWidth(right)
		if gap < 0 {
			gap = 0
		}
	}
	text := left + m.st.bar.Render(strings.Repeat(" ", gap)) + right
	style := m.st.bar
	return style.Width(m.w).Render(text)
}

// hints lists the keys worth showing in the status bar and keeps as many as
// fit in w cells. Settings, help and quit are kept, at the end; the editing keys
// before them are dropped first when space runs out.
func (m *Model) hints(w int) string {
	var parts, tail []string
	add := func(key, text string) { parts = append(parts, m.barKeys(key, text)) }
	if m.pvFocus && m.brActive() && m.br.tr != nil {
		if m.br.searching {
			add("enter", "jump")
			add("esc", "clear")
			add("↑/↓", "move")
		} else {
			add(m.keyHint(keymap.MoveDown)+"/"+m.keyHint(keymap.MoveUp), "move")
			add(m.keyHint(keymap.Enter), "expand")
			add(m.keyHint(keymap.Parent), "collapse")
			add(m.keyHint(keymap.Search), "search")
			add(m.keyHint(keymap.Extract), "extract entry")
			add(m.keyHint(keymap.FocusExplorer), "explorer")
			add(m.keyHint(keymap.Help), "help")
		}
	} else if m.ex.searching && !m.pvFocus {
		add("enter", "keep")
		add("esc", "clear")
		add("↑/↓", "move")
	} else if m.pvFocus {
		add(m.keyHint(keymap.MoveDown)+"/"+m.keyHint(keymap.MoveUp), "scroll")
		add(m.keyHint(keymap.FocusExplorer), "explorer")
		tail = m.tailHints()
	} else {
		for _, h := range []struct {
			a    keymap.Action
			text string
		}{
			{keymap.MoveDown, "down"}, {keymap.Enter, "open"}, {keymap.Parent, "back"},
			{keymap.ToggleMark, "mark"}, {keymap.Create, "create"}, {keymap.Append, "append"}, {keymap.Extract, "extract"},
			{keymap.Delete, "delete"}, {keymap.FocusPreview, "preview"},
		} {
			if ks := m.keys.Keys(h.a); len(ks) > 0 {
				add(ks[0], h.text)
			}
		}
		tail = m.tailHints()
	}
	return m.joinFit(parts, tail, w)
}

// tailHints are the hints kept at the end of the bar: settings, help and quit.
func (m *Model) tailHints() []string {
	var tail []string
	for _, h := range []struct {
		a    keymap.Action
		text string
	}{{keymap.Settings, "settings"}, {keymap.Help, "help"}, {keymap.Quit, "quit"}} {
		if ks := m.keys.Keys(h.a); len(ks) > 0 {
			tail = append(tail, m.barKeys(ks[0], h.text))
		}
	}
	return tail
}

// joinFit joins the parts, followed by the tail, with the status bar's
// separator. It drops parts from the end until the result fits in w cells;
// if even the tail does not fit, it drops tail items from the end.
func (m *Model) joinFit(parts, tail []string, w int) string {
	sep := m.st.bar.Render("  ")
	for t := len(tail); t >= 0; t-- {
		for n := len(parts); n >= 0; n-- {
			all := append(append([]string(nil), parts[:n]...), tail[:t]...)
			s := strings.Join(all, sep)
			if cellWidth(s) <= w {
				return s
			}
			if n == 0 && t == 0 {
				return ""
			}
		}
	}
	return ""
}

// barKeys renders a status-bar hint with the key in the accent colour.
func (m *Model) barKeys(key, text string) string {
	return m.st.barKey.Render(key) + m.st.bar.Render(" "+text)
}

func (m *Model) helpBox() string {
	desc := map[keymap.Action]string{
		keymap.MoveDown: "move down", keymap.MoveUp: "move up", keymap.Parent: "parent directory",
		keymap.Enter: "enter directory", keymap.First: "first entry", keymap.Last: "last entry",
		keymap.HalfDown: "half page down", keymap.HalfUp: "half page up", keymap.ToggleMark: "toggle mark",
		keymap.Create: "create archive", keymap.Append: "add marked files to an existing archive", keymap.Extract: "extract archive / selected entry", keymap.Delete: "move to trash", keymap.DeletePerm: "delete permanently",
		keymap.FocusExplorer: "focus explorer", keymap.FocusPreview: "focus preview (browse archive)", keymap.Search: "search the focused pane", keymap.Cancel: "cancel operation",
		keymap.ToggleHidden: "show or hide hidden files", keymap.Sort: "cycle sort: name, size, time", keymap.SortReverse: "reverse the sort order",
		keymap.Goto: "go to a path", keymap.BookmarkAdd: "bookmark this folder", keymap.Bookmarks: "open bookmarks",
		keymap.Back: "previous folder", keymap.Forward: "next folder",
		keymap.Help: "this help", keymap.Settings: "settings menu", keymap.Quit: "quit",
	}
	lines := []string{m.st.accent.Render("zmux - key bindings"), ""}
	var rows []string
	for _, a := range keymap.Actions {
		keys := strings.Join(m.keys.Keys(a), ", ")
		if keys == "" {
			keys = "(unbound)"
		}
		rows = append(rows, fmt.Sprintf("%-16s %s", keys, desc[a]))
	}
	extra := 3 + 2 // title and spacer, footer and its spacer, modal borders
	if len(m.warnings) > 0 {
		extra += 2 + len(m.warnings)
	}
	if len(rows)+extra+2 <= m.h {
		lines = append(lines, rows...)
	} else {
		// Too tall for the terminal: two columns, each cut to fit.
		half := (len(rows) + 1) / 2
		cw := max(10, (m.w-10)/2)
		for i := 0; i < half; i++ {
			l := fit(rows[i], cw)
			l += strings.Repeat(" ", max(0, cw-cellWidth(l)))
			if i+half < len(rows) {
				l += "  " + fit(rows[i+half], cw)
			}
			lines = append(lines, l)
		}
	}
	if len(m.warnings) > 0 {
		lines = append(lines, "", m.st.err.Render("Config warnings:"))
		for _, w := range m.warnings {
			lines = append(lines, fit(w, m.w-8))
		}
	}
	lines = append(lines, "", m.st.dim.Render("press any key to close"))
	return m.st.modal.Render(strings.Join(lines, "\n"))
}

func (m *Model) createBox() string {
	p := m.cp
	field := func(label string, focused bool, body string) string {
		l := m.st.dim.Render(fmt.Sprintf("%-8s", label))
		if focused {
			l = m.st.accent.Render(fmt.Sprintf("%-8s", label))
		}
		return l + body
	}
	row := p.row()
	lines := []string{
		m.st.accent.Render("Create archive"),
		m.st.dim.Render("Sources: " + sourceSummary(p.sources)),
		"",
		field("Name:", row == rowName, p.name.View()),
	}
	cur := p.formats[p.sel]
	dd := fmt.Sprintf("[ %-8s v ]", cur)
	if row == rowFormat {
		dd = m.st.sel.Render(dd)
	}
	lines = append(lines, field("Format:", row == rowFormat, dd))
	if p.open {
		for i, f := range p.formats {
			row := "  " + string(f)
			style := m.st.base
			if p.reasons[i] != "" {
				row += "  (" + p.reasons[i] + ")"
				style = m.st.dim
			}
			if i == p.ddCursor {
				row = "> " + row[2:]
				style = m.st.sel
			}
			lines = append(lines, "         "+style.Render(row))
		}
	}
	if archive.SupportsStore(cur) {
		state, note := "[ on ]", "compressed (smaller, slower)"
		if p.store {
			state, note = "[ off ]", "stored without compression (faster, larger)"
		}
		if row == rowCompress {
			state = m.st.sel.Render(state)
		}
		lines = append(lines, field("Compress:", row == rowCompress, state+"  "+m.st.dim.Render(note)))
	}
	lines = append(lines, field("Dest:", row == rowDest, p.dest.View()))
	if archive.SupportsPassword(cur) {
		lines = append(lines,
			field("Pass:", row == rowPass, p.pw.View()),
			field("Again:", row == rowAgain, p.pw2.View()),
		)
		if p.pw.Value() != "" {
			if w := m.reg.PasswordWarning(cur, archive.OpCreate); w != "" {
				lines = append(lines, m.st.err.Render(capitalize(w)))
			} else if cur == archive.Zip {
				lines = append(lines, m.st.dim.Render("Zip uses AES-256; very old extractors may not open it"))
			} else {
				lines = append(lines, m.st.dim.Render("File names are encrypted too"))
			}
		} else {
			lines = append(lines, m.st.dim.Render("Leave the password empty for no protection"))
		}
	}
	if p.err != "" {
		lines = append(lines, "", m.st.err.Render(p.err))
	}
	lines = append(lines, "", m.st.dim.Render("enter create/select · tab next · esc cancel"))
	return m.st.modal.Render(strings.Join(lines, "\n"))
}
