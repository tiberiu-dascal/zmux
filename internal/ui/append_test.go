package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"zmux/internal/archive"
)

func moveTo(t *testing.T, m *Model, name string) {
	t.Helper()
	for range 30 {
		if cursorName(m) == name {
			return
		}
		press(m, "j")
	}
	t.Fatalf("cursor never reached %q", name)
}

// appendSetup is a folder with notes.txt and a zip holding notes.txt.
func appendSetup(t *testing.T) (*Model, string) {
	dir := fixture(t)
	os.WriteFile(filepath.Join(dir, "extra.txt"), []byte("extra"), 0o644)
	run(t, dir, "zip", "-q", "t.zip", "notes.txt")
	return newTestModel(t, dir, nil, nil), dir
}

func entryNames(t *testing.T, path string) string {
	f, _ := archive.FormatFromName(path)
	res, err := archive.NewRegistry(nil).List(t.Context(), path, f, 100)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range res.Entries {
		names = append(names, e.Path)
	}
	return strings.Join(names, ",")
}

func TestAppendDefaultsToArchiveUnderCursor(t *testing.T) {
	m, _ := appendSetup(t)
	moveTo(t, m, "extra.txt")
	press(m, "space") // marks extra.txt and moves on
	moveTo(t, m, "t.zip")
	press(m, "A")
	if m.mode != modeAppend || m.app.target.Value() != "t.zip" {
		t.Fatalf("mode=%v target=%q", m.mode, m.app.target.Value())
	}
	if !strings.Contains(ansi.Strip(m.View()), "Add to archive") {
		t.Error("prompt not shown")
	}
}

func TestAppendRejectsBadTargets(t *testing.T) {
	m, dir := appendSetup(t)
	os.WriteFile(filepath.Join(dir, "x.rar"), []byte("x"), 0o644)
	moveTo(t, m, "extra.txt")
	press(m, "A")
	for target, want := range map[string]string{
		"x.rar":     "rar archives cannot be modified",
		"extra.txt": "not a supported archive",
		"missing":   "file not found",
		"src":       "folder",
	} {
		m.app.target.SetValue(target)
		press(m, "enter")
		if m.mode != modeAppend || !strings.Contains(strings.ToLower(m.app.err), want) {
			t.Errorf("%s: mode=%v err=%q, want %q", target, m.mode, m.app.err, want)
		}
	}
	moveTo(t, m, "extra.txt")
	m.app.target.SetValue("extra.txt")
	press(m, "esc")
	if m.mode != modeNormal {
		t.Error("esc did not close the prompt")
	}
}

func TestAppendSourceCannotBeItsOwnTarget(t *testing.T) {
	m, _ := appendSetup(t)
	moveTo(t, m, "t.zip")
	press(m, "A")
	m.app.target.SetValue("t.zip")
	press(m, "enter")
	if !strings.Contains(m.app.err, "itself") {
		t.Errorf("err = %q", m.app.err)
	}
}

func TestAppendAddsAndClearsMarks(t *testing.T) {
	m, dir := appendSetup(t)
	moveTo(t, m, "extra.txt")
	press(m, "space")
	moveTo(t, m, "t.zip")
	press(m, "A", "enter")
	ackNotice(t, m, "Added to archive")
	if len(m.marks) != 0 {
		t.Error("marks not cleared")
	}
	if got := entryNames(t, filepath.Join(dir, "t.zip")); !strings.Contains(got, "extra.txt") || !strings.Contains(got, "notes.txt") {
		t.Errorf("entries = %s", got)
	}
}

func TestAppendAsksBeforeReplacing(t *testing.T) {
	m, dir := appendSetup(t)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("changed"), 0o644)
	moveTo(t, m, "notes.txt")
	press(m, "space")
	moveTo(t, m, "t.zip")
	press(m, "A", "enter")
	if m.mode != modeConfirm || !strings.Contains(m.confirm.msg, "notes.txt") {
		t.Fatalf("mode=%v confirm=%+v", m.mode, m.confirm)
	}
	before, _ := os.ReadFile(filepath.Join(dir, "t.zip"))
	press(m, "n")
	if after, _ := os.ReadFile(filepath.Join(dir, "t.zip")); string(before) != string(after) || m.mode != modeNormal {
		t.Fatal("declining changed the archive or left the dialog open")
	}
	if len(m.marks) == 0 {
		t.Error("marks lost on decline")
	}
	press(m, "A", "enter", "y")
	ackNotice(t, m, "Added to archive")
	if after, _ := os.ReadFile(filepath.Join(dir, "t.zip")); string(before) == string(after) {
		t.Error("replacement not applied")
	}
}

func TestAppendKeyIsRemappable(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, map[string][]string{"append": {"P"}})
	press(m, "P")
	if m.mode != modeAppend {
		t.Fatalf("mode = %v", m.mode)
	}
}
