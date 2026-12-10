package ui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/config"
	"zmux/internal/keymap"
	"zmux/internal/theme"
)

type settingsScreen int

const (
	scrSections settingsScreen = iota
	scrTheme
	scrAppearance
	scrKeys
)

type captureMode int

const (
	capNone captureMode = iota
	capRebind
	capAdd
	capRemove
)

var sectionNames = []string{"Theme", "Appearance", "Key bindings"}

type settingsState struct {
	screen settingsScreen
	cursor int
	themes []string

	capture captureMode

	// pending is a key assignment waiting for conflict confirmation.
	pending *keyAssign
}

type keyAssign struct {
	action keymap.Action
	key    string // normalized
	mode   captureMode
	owner  keymap.Action
}

func (m *Model) openSettings() tea.Cmd {
	m.set = settingsState{themes: theme.Names()}
	m.mode = modeSettings
	return nil
}

func (m *Model) closeSettings() {
	m.applyTheme(m.cfg.Theme) // drop any live preview
	m.mode = modeNormal
}

// applyTheme swaps the active theme (also used for live preview).
func (m *Model) applyTheme(name string) {
	th, _ := theme.Resolve(name, m.cfg.ThemeOverrides)
	m.th = th
	m.st = newStyles(th, m.opaque)
}

// applyKeys rebuilds the keymap from the stored overrides.
func (m *Model) applyKeys() {
	keys, kw := keymap.New(m.cfg.Keys)
	_, tw := theme.Resolve(m.cfg.Theme, m.cfg.ThemeOverrides)
	m.keys = keys
	m.warnings = append(kw, tw...)
}

// persist saves the settings; on failure the change stays active for the session.
func (m *Model) persist(what string) {
	if err := config.Save(m.cfgPath, m.cfg); err != nil {
		m.setErr("Not saved: " + err.Error() + " (change applies to this session only)")
		return
	}
	m.setStatus(what + " saved")
}

func (m *Model) updateSettings(msg tea.KeyMsg) tea.Cmd {
	s := msg.String()
	st := &m.set

	if st.pending != nil {
		yes, decided := m.confirmChoice(s)
		switch {
		case !decided:
		case yes:
			a := *st.pending
			st.pending = nil
			m.confirm = confirmState{}
			m.commitKey(a)
		default:
			st.pending = nil
			m.confirm = confirmState{}
			m.setStatus("Cancelled")
		}
		return nil
	}
	if st.capture != capNone {
		return m.captureKey(s)
	}

	action, _ := m.keys.Lookup(s)
	if action == keymap.Settings {
		m.closeSettings()
		return nil
	}
	switch s {
	case "esc", "ctrl+c":
		return m.settingsBack()
	}
	if action == keymap.Parent {
		return m.settingsBack()
	}
	switch action {
	case keymap.MoveDown:
		return m.settingsMove(1)
	case keymap.MoveUp:
		return m.settingsMove(-1)
	case keymap.First:
		return m.settingsMove(-1000)
	case keymap.Last:
		return m.settingsMove(1000)
	}
	switch {
	case s == "down":
		return m.settingsMove(1)
	case s == "up":
		return m.settingsMove(-1)
	case s == "enter" || action == keymap.Enter || (s == " " && st.screen == scrAppearance):
		m.settingsSelect()
	case st.screen == scrKeys:
		m.keysScreenKey(s)
	}
	return nil
}

func (m *Model) settingsBack() tea.Cmd {
	st := &m.set
	if st.screen == scrSections {
		m.closeSettings()
		return nil
	}
	if st.screen == scrTheme {
		m.applyTheme(m.cfg.Theme)
	}
	st.cursor = int(st.screen) - 1
	st.screen = scrSections
	return nil
}

func (m *Model) listLen() int {
	switch m.set.screen {
	case scrSections:
		return len(sectionNames)
	case scrTheme:
		return len(m.set.themes)
	case scrAppearance:
		return 1
	}
	return len(keymap.Actions)
}

func (m *Model) settingsMove(d int) tea.Cmd {
	st := &m.set
	n := st.cursor + d
	if n < 0 {
		n = 0
	}
	if max := m.listLen() - 1; n > max {
		n = max
	}
	st.cursor = n
	if st.screen == scrTheme {
		m.applyTheme(st.themes[n])
	}
	return nil
}

func (m *Model) settingsSelect() {
	st := &m.set
	switch st.screen {
	case scrSections:
		st.screen = settingsScreen(st.cursor + 1)
		st.cursor = 0
		if st.screen == scrTheme {
			resolved, _ := theme.Resolve(m.cfg.Theme, nil)
			for i, n := range st.themes {
				if n == resolved.Name {
					st.cursor = i
				}
			}
			m.applyTheme(st.themes[st.cursor])
		}
	case scrTheme:
		m.cfg.Theme = st.themes[st.cursor]
		m.applyTheme(m.cfg.Theme)
		m.applyKeys()
		m.persist("Theme " + m.cfg.Theme)
	case scrAppearance:
		m.cfg.Opaque = !m.cfg.Opaque
		m.opaque = m.cfg.Opaque
		m.applyTheme(m.cfg.Theme)
		m.persist("Background")
	case scrKeys:
		st.capture = capRebind
		m.setStatus("Press the new key for " + string(keymap.Actions[st.cursor]) + " (esc cancels)")
	}
}

func (m *Model) keysScreenKey(s string) {
	st := &m.set
	a := keymap.Actions[st.cursor]
	switch s {
	case "a":
		st.capture = capAdd
		m.setStatus("Press the key to add to " + string(a) + " (esc cancels)")
	case "x":
		if len(m.keys.Keys(a)) == 0 {
			m.setErr(string(a) + " has no keys")
			return
		}
		st.capture = capRemove
		m.setStatus("Press the key to remove from " + string(a) + " (esc cancels)")
	case "r":
		m.setKeys(a, nil)
		m.persist("Keys for " + string(a))
	}
}

func (m *Model) captureKey(s string) tea.Cmd {
	st := &m.set
	mode := st.capture
	st.capture = capNone
	if s == "esc" || s == "ctrl+c" {
		m.setStatus("Cancelled")
		return nil
	}
	k, err := keymap.Normalize(s)
	if err != nil {
		m.setErr("That key cannot be used: " + err.Error())
		return nil
	}
	a := keymap.Actions[st.cursor]
	if mode == capRemove {
		m.removeKey(a, k)
		return nil
	}
	if owner, ok := m.keys.Lookup(k); ok && owner != a {
		st.pending = &keyAssign{action: a, key: k, mode: mode, owner: owner}
		m.confirm = confirmState{
			title: "Key already in use",
			msg:   fmt.Sprintf("%q is bound to %s. Reassign it to %s?", keymap.Display(k), owner, a),
		}
		return nil
	}
	m.commitKey(keyAssign{action: a, key: k, mode: mode})
	return nil
}

func (m *Model) commitKey(a keyAssign) {
	if a.owner != "" {
		rest := []string{}
		for _, k := range m.keys.Keys(a.owner) {
			if k != keymap.Display(a.key) {
				rest = append(rest, k)
			}
		}
		if a.owner == keymap.Settings && len(rest) == 0 {
			m.setErr("Cannot take the last key of settings: the menu would become unreachable")
			return
		}
		m.setKeys(a.owner, rest)
	}
	cur := m.keys.Keys(a.action)
	if a.mode == capAdd {
		for _, k := range cur {
			if k == keymap.Display(a.key) {
				m.setStatus("Already bound")
				return
			}
		}
		m.setKeys(a.action, append(cur, keymap.Display(a.key)))
	} else {
		m.setKeys(a.action, []string{keymap.Display(a.key)})
	}
	msg := fmt.Sprintf("%s: %s", a.action, strings.Join(m.keys.Keys(a.action), ", "))
	if a.owner != "" && len(m.keys.Keys(a.owner)) == 0 {
		msg += fmt.Sprintf("  (%s is now unbound)", a.owner)
	}
	m.persist(msg)
}

func (m *Model) removeKey(a keymap.Action, k string) {
	d := keymap.Display(k)
	rest := []string{}
	found := false
	for _, e := range m.keys.Keys(a) {
		if e == d {
			found = true
			continue
		}
		rest = append(rest, e)
	}
	switch {
	case !found:
		m.setErr(fmt.Sprintf("%q is not bound to %s", d, a))
	case a == keymap.Settings && len(rest) == 0:
		m.setErr("Cannot remove the last key of settings: the menu would become unreachable")
	default:
		m.setKeys(a, rest)
		m.persist(fmt.Sprintf("%s: %s", a, joinOrUnbound(m.keys.Keys(a))))
	}
}

func joinOrUnbound(ks []string) string {
	if len(ks) == 0 {
		return "unbound"
	}
	return strings.Join(ks, ", ")
}

// setKeys stores keys as the override for a, or drops the override when it
// equals the defaults (or when keys is nil, meaning reset).
func (m *Model) setKeys(a keymap.Action, keys []string) {
	if m.cfg.Keys == nil {
		m.cfg.Keys = map[string][]string{}
	}
	if keys == nil || sameKeys(keys, keymap.DefaultKeys(a)) {
		delete(m.cfg.Keys, string(a))
	} else {
		m.cfg.Keys[string(a)] = keys
	}
	m.applyKeys()
}

func sameKeys(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (m *Model) settingsView() string {
	st := m.set
	var lines []string
	title := m.st.accent.Render("Settings")
	switch st.screen {
	case scrSections:
		lines = append(lines, title, "")
		for i, n := range sectionNames {
			lines = append(lines, m.row(i == st.cursor, n))
		}
	case scrTheme:
		lines = append(lines, title+m.st.dim.Render(" / Theme (live preview)"), "")
		active, _ := theme.Resolve(m.cfg.Theme, nil)
		for i, n := range st.themes {
			mark := "  "
			if n == active.Name {
				mark = "* "
			}
			lines = append(lines, m.row(i == st.cursor, mark+n))
		}
	case scrAppearance:
		lines = append(lines, title+m.st.dim.Render(" / Appearance"), "")
		state := "on (terminal background shows through)"
		if m.cfg.Opaque {
			state = "off (theme background is painted)"
		}
		lines = append(lines, m.row(true, "Transparent background: "+state))
	case scrKeys:
		lines = append(lines, title+m.st.dim.Render(" / Key bindings"), "")
		for i, a := range keymap.Actions {
			mark := " "
			if _, ok := m.cfg.Keys[string(a)]; ok {
				mark = "*"
			}
			lines = append(lines, m.row(i == st.cursor, fmt.Sprintf("%s %-16s %s", mark, a, joinOrUnbound(m.keys.Keys(a)))))
		}
	}
	lines = append(lines, "")
	lines = append(lines, m.st.dim.Render(m.settingsHint()))
	lines = append(lines, m.st.dim.Render("Saving rewrites config.toml: comments are not kept (backup: config.toml.bak)."))
	if len(m.cfg.Unknown) > 0 {
		lines = append(lines, m.st.err.Render("Unknown settings will be dropped on save: "+strings.Join(m.cfg.Unknown, ", ")))
	}
	_, _, _, _, bodyH := m.dims()
	return m.pane("Settings", lines, m.w, bodyH, true)
}

func (m *Model) row(selected bool, text string) string {
	if selected {
		return m.st.sel.Render("> " + text)
	}
	return m.st.base.Render("  " + text)
}

func (m *Model) settingsHint() string {
	st := m.set
	switch {
	case st.pending != nil:
		return "y/n answer  h/l switch  enter confirm"
	case st.capture != capNone:
		return "press a key  esc cancel"
	case st.screen == scrKeys:
		return "enter rebind  a add key  x remove key  r reset  esc back  " + m.keyHint(keymap.Settings) + " close"
	case st.screen == scrTheme:
		return "j/k preview  enter apply+save  esc restore"
	case st.screen == scrAppearance:
		return "enter/space toggle  esc back"
	}
	return "j/k move  enter open  esc close"
}

func keymapActions() []keymap.Action { return keymap.Actions }
