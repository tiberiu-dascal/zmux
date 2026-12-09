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
	case modePassword:
		body = m.centered(m.passwordBox())
	case modeNotice:
		body = m.centered(m.noticeBox())
	case modeConfirm:
		body = m.centered(m.confirmBox())
	default:
		lw, rw, pvH, infoH, bodyH := m.dims()
		left := m.pane(m.explorerLines(lw-2, bodyH-2), lw, bodyH, !m.pvFocus)
		right := lipgloss.JoinVertical(lipgloss.Left,
			m.pane(m.previewLines(rw-2, pvH-2), rw, pvH, m.pvFocus),
			m.pane(m.infoLines(rw-2, infoH-2), rw, infoH, false),
		)
		body = lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	}
	return lipgloss.JoinVertical(lipgloss.Left, body, status)
}

func (m *Model) centered(box string) string {
	if !m.opaque {
		return lipgloss.Place(m.w, m.h-1, lipgloss.Center, lipgloss.Center, box)
	}
	return lipgloss.Place(m.w, m.h-1, lipgloss.Center, lipgloss.Center, box,
		lipgloss.WithWhitespaceBackground(m.th.Color("background")))
}

func (m *Model) pane(lines []string, outerW, outerH int, focused bool) string {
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
	return st.Render(strings.Join(lines, "\n"))
}

func borderRole(focused bool) string {
	if focused {
		return "accent"
	}
	return "border"
}

func (m *Model) explorerLines(iw, ih int) []string {
	lines := []string{m.st.accent.Render(fitLeft(m.cwd, iw))}
	if len(m.entries) == 0 {
		return append(lines, m.st.dim.Render("(empty)"))
	}
	rows := ih - 1
	for i := m.offset; i < len(m.entries) && i < m.offset+rows; i++ {
		e := m.entries[i]
		marker := "  "
		if m.marks[e.Path] {
			marker = "● "
		}
		name := e.Name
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
		return []string{dim.Render("Loading…")}
	case pvNote:
		return []string{dim.Render(pv.note)}
	case pvErr:
		return []string{m.st.err.Render(pv.note)}
	case pvProtected:
		return m.protectedNote(pv)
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
				out = append(out, m.st.dir.Render(e.Name+"/"))
			} else {
				out = append(out, m.st.base.Render(e.Name))
			}
		}
		return capNote(out, len(pv.dirs), pv.truncated, dim)
	case pvArchive:
		var out []string
		if pv.locked {
			out = append(out, m.st.err.Render("🔒 Protected: names are visible, contents need a password"), "")
		}
		for _, e := range pv.entries {
			name := e.Path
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
		m.st.accent.Render(e.Name),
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
	var left string
	switch {
	case m.op != nil:
		verb := map[string]string{"extract": "Extracting", "create": "Creating", "delete": "Deleting"}[m.op.kind]
		left = fmt.Sprintf(" %s %s %s  (%s to cancel)", m.spin.View(), verb, m.op.label, m.keyHint(keymap.Cancel))
	case m.status != "":
		st := m.st.barKey
		if m.statusErr {
			st = st.Foreground(m.th.Color("error"))
		}
		left = m.st.bar.Render(" ") + st.Render(m.status)
	default:
		left = m.st.bar.Render(" ") + m.hints()
	}
	right := ""
	if n := len(m.marks); n > 0 {
		right = fmt.Sprintf("%d marked ", n)
	}
	gap := m.w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		left = fit(left, m.w-lipgloss.Width(right)-1)
		gap = m.w - lipgloss.Width(left) - lipgloss.Width(right)
		if gap < 0 {
			gap = 0
		}
	}
	text := left + m.st.bar.Render(strings.Repeat(" ", gap)) + right
	style := m.st.bar
	return style.Width(m.w).Render(text)
}

func (m *Model) hints() string {
	if m.pvFocus && m.brActive() && m.br.tr != nil {
		if m.br.searching {
			return m.barKeys("enter", "jump") + "  " + m.barKeys("esc", "clear") + "  " + m.barKeys("↑/↓", "move")
		}
		return m.barKeys(m.keyHint(keymap.MoveDown)+"/"+m.keyHint(keymap.MoveUp), "move") + "  " +
			m.barKeys(m.keyHint(keymap.Enter), "expand") + "  " +
			m.barKeys(m.keyHint(keymap.Parent), "collapse") + "  " +
			m.barKeys(m.keyHint(keymap.Search), "search") + "  " +
			m.barKeys(m.keyHint(keymap.Extract), "extract entry") + "  " +
			m.barKeys(m.keyHint(keymap.FocusExplorer), "explorer") + "  " +
			m.barKeys(m.keyHint(keymap.Help), "help")
	}
	if m.pvFocus {
		return m.barKeys(m.keyHint(keymap.MoveDown)+"/"+m.keyHint(keymap.MoveUp), "scroll") + "  " +
			m.barKeys(m.keyHint(keymap.FocusExplorer), "explorer") + "  " +
			m.barKeys(m.keyHint(keymap.Help), "help") + "  " + m.barKeys(m.keyHint(keymap.Quit), "quit")
	}
	var parts []string
	for _, h := range []struct {
		a    keymap.Action
		text string
	}{
		{keymap.MoveDown, "down"}, {keymap.Enter, "open"}, {keymap.Parent, "back"},
		{keymap.ToggleMark, "mark"}, {keymap.Create, "create"}, {keymap.Extract, "extract"}, {keymap.Delete, "delete"},
		{keymap.FocusPreview, "preview"},
		{keymap.Settings, "settings"}, {keymap.Help, "help"}, {keymap.Quit, "quit"},
	} {
		if ks := m.keys.Keys(h.a); len(ks) > 0 {
			parts = append(parts, m.barKeys(ks[0], h.text))
		}
	}
	return strings.Join(parts, m.st.bar.Render("  "))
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
		keymap.Create: "create archive", keymap.Extract: "extract archive / selected entry", keymap.Delete: "delete (permanent)",
		keymap.FocusExplorer: "focus explorer", keymap.FocusPreview: "focus preview (browse archive)", keymap.Search: "search inside archive", keymap.Cancel: "cancel operation",
		keymap.Help: "this help", keymap.Settings: "settings menu", keymap.Quit: "quit",
	}
	lines := []string{m.st.accent.Render("zmux - key bindings"), ""}
	for _, a := range keymap.Actions {
		keys := strings.Join(m.keys.Keys(a), ", ")
		if keys == "" {
			keys = "(unbound)"
		}
		lines = append(lines, fmt.Sprintf("%-22s %s", keys, desc[a]))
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
	lines := []string{
		m.st.accent.Render("Create archive"),
		m.st.dim.Render("Sources: " + sourceSummary(p.sources)),
		"",
		field("Name:", p.focus == 0, p.name.View()),
	}
	cur := p.formats[p.sel]
	dd := fmt.Sprintf("[ %-8s v ]", cur)
	if p.focus == 1 {
		dd = m.st.sel.Render(dd)
	}
	lines = append(lines, field("Format:", p.focus == 1, dd))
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
	lines = append(lines, field("Dest:", p.focus == 2, p.dest.View()))
	if archive.SupportsPassword(cur) {
		lines = append(lines,
			field("Pass:", p.focus == 3, p.pw.View()),
			field("Again:", p.focus == 4, p.pw2.View()),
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
