package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"zmux/internal/config"
)

func saved(t *testing.T, m *Model) config.Config {
	t.Helper()
	cfg, warns := config.Load(m.cfgPath)
	if len(warns) != 0 {
		t.Fatalf("saved config has warnings: %v", warns)
	}
	return cfg
}

func TestSettingsOpenCloseKeepsExplorerState(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a"), nil, 0o644)
	os.WriteFile(filepath.Join(dir, "b"), nil, 0o644)
	m := newTestModel(t, dir, nil, nil)
	press(m, "j", " ")
	cur, marks := m.cursor, len(m.marks)
	press(m, ",")
	if m.mode != modeSettings {
		t.Fatal("',' should open settings")
	}
	press(m, "esc")
	if m.mode != modeNormal || m.cursor != cur || len(m.marks) != marks {
		t.Errorf("state changed: mode=%v cursor=%d marks=%d", m.mode, m.cursor, len(m.marks))
	}
	press(m, ",", ",")
	if m.mode != modeNormal {
		t.Error("settings key should close the menu")
	}
}

func TestSettingsKeepsOperationRunning(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	m.op = &operation{kind: "extract", label: "x", cancel: func() {}}
	press(m, ",")
	m.Update(opDoneMsg{kind: "extract", path: "/tmp/x"})
	if m.op != nil || m.mode != modeSettings {
		t.Errorf("op=%v mode=%v", m.op, m.mode)
	}
}

func TestThemePreviewCancelAndConfirm(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	orig := m.th.Name
	press(m, ",", "enter") // Theme section
	press(m, "j")
	if m.th.Name == orig {
		t.Fatal("moving the cursor should preview another theme")
	}
	press(m, "esc")
	if m.th.Name != orig {
		t.Error("esc should restore the theme")
	}
	if _, err := os.Stat(m.cfgPath); err == nil {
		t.Error("cancel must not save")
	}
	press(m, "enter", "j", "enter")
	if saved(t, m).Theme != m.th.Name || m.th.Name == orig {
		t.Errorf("saved theme %q, active %q", saved(t, m).Theme, m.th.Name)
	}
}

func TestBackgroundToggleSaves(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	press(m, ",", "j", "enter", "enter")
	if !m.opaque || !saved(t, m).Opaque {
		t.Errorf("opaque=%v saved=%v", m.opaque, saved(t, m).Opaque)
	}
}

func keysScreen(m *Model, action string) {
	press(m, ",", "j", "j", "enter")
	for m.set.cursor < len(actionNames()) && actionNames()[m.set.cursor] != action {
		press(m, "j")
	}
}

func TestRebindAndCancelCapture(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	keysScreen(m, "delete")
	press(m, "enter", "esc")
	if got := m.keys.Keys("delete"); len(got) != 1 || got[0] != "d" {
		t.Fatalf("cancel changed keys: %v", got)
	}
	press(m, "enter", "T")
	if got := m.keys.Keys("delete"); len(got) != 1 || got[0] != "T" {
		t.Fatalf("keys = %v", got)
	}
	if k := saved(t, m).Keys["delete"]; len(k) != 1 || k[0] != "T" {
		t.Errorf("saved = %v", k)
	}
	press(m, "esc", "esc")
	if a, _ := m.keys.Lookup("T"); a != "delete" {
		t.Error("new key must work immediately")
	}
	if !strings.Contains(m.hints(1000), "T delete") {
		t.Errorf("hints = %q", m.hints(1000))
	}
}

func TestAddRemoveResetKeys(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	keysScreen(m, "quit")
	press(m, "a", "ctrl+q")
	if got := m.keys.Keys("quit"); len(got) != 2 {
		t.Fatalf("add: %v", got)
	}
	press(m, "x", "q")
	if got := m.keys.Keys("quit"); len(got) != 1 || got[0] != "ctrl+q" {
		t.Fatalf("remove: %v", got)
	}
	press(m, "r")
	if got := m.keys.Keys("quit"); len(got) != 1 || got[0] != "q" {
		t.Fatalf("reset: %v", got)
	}
	if _, ok := saved(t, m).Keys["quit"]; ok {
		t.Error("defaults must not be written")
	}
}

func TestLastSettingsKeyProtected(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	keysScreen(m, "settings")
	press(m, "x", ",")
	if got := m.keys.Keys("settings"); len(got) != 1 {
		t.Errorf("settings keys = %v", got)
	}
	if !m.statusErr {
		t.Error("expected an explanation")
	}
}

func TestConflictReassignAndCancel(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	keysScreen(m, "delete")
	press(m, "enter", "x") // x belongs to extract
	if m.set.pending == nil || !strings.Contains(m.confirm.msg, "extract") || !strings.Contains(m.View(), "Yes") {
		t.Fatalf("expected conflict dialog naming extract, confirm=%+v", m.confirm)
	}
	press(m, "n")
	if got := m.keys.Keys("extract"); len(got) != 1 {
		t.Fatalf("cancel changed extract: %v", got)
	}
	press(m, "enter", "x", "y")
	if len(m.keys.Keys("extract")) != 0 {
		t.Error("extract should be unbound")
	}
	if !strings.Contains(m.status, "extract is now unbound") {
		t.Errorf("status = %q", m.status)
	}
	if k, ok := saved(t, m).Keys["extract"]; !ok || len(k) != 0 {
		t.Errorf("saved extract = %v %v", k, ok)
	}
}

func TestSaveFailureKeepsSessionChange(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	m := newTestModel(t, t.TempDir(), nil, nil)
	ro := t.TempDir()
	os.Chmod(ro, 0o500)
	defer os.Chmod(ro, 0o700)
	m.cfgPath = filepath.Join(ro, "zmux", "config.toml")
	orig := m.th.Name
	press(m, ",", "enter", "j", "enter")
	if m.th.Name == orig || !m.statusErr || !strings.Contains(m.status, "Not saved") {
		t.Errorf("theme=%s status=%q", m.th.Name, m.status)
	}
}

func TestSettingsViewNotices(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	m.cfg.Unknown = []string{"future"}
	press(m, ",")
	v := m.View()
	if !strings.Contains(v, "comments are not kept") || !strings.Contains(v, "future") {
		t.Error("missing rewrite/unknown notice")
	}
}

func actionNames() []string {
	var out []string
	for _, a := range keymapActions() {
		out = append(out, string(a))
	}
	return out
}

func TestStatusBarKeysFollowTheme(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)
	m := newTestModel(t, t.TempDir(), nil, nil)
	m.w, m.h = 100, 24
	bar := func() string { l := strings.Split(m.View(), "\n"); return l[len(l)-1] }
	before := bar()
	press(m, ",", "enter", "j") // live preview of the next theme
	after := bar()
	if before == after {
		t.Error("status bar should change as the theme changes")
	}
	if !strings.Contains(after, "38;2;") {
		t.Errorf("hint keys should be coloured: %q", after)
	}
}

func TestStatusMessageClearsOnNextKey(t *testing.T) {
	m := newTestModel(t, t.TempDir(), nil, nil)
	m.setStatus("hello")
	press(m, "j")
	if m.status != "" {
		t.Errorf("status should clear on the next key, got %q", m.status)
	}
}
