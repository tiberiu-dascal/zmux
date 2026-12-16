package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"zmux/internal/config"
)

func navFixture(t *testing.T) string {
	dir := fixture(t)
	os.WriteFile(filepath.Join(dir, ".hidden"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "big.bin"), make([]byte, 5000), 0o644)
	return dir
}

func TestToggleHidden(t *testing.T) {
	m := newTestModel(t, navFixture(t), nil, nil)
	if !strings.Contains(strings.Join(listed(m), " "), ".hidden") {
		t.Fatal("hidden files are shown by default")
	}
	selectName(t, m, ".hidden")
	press(m, "space") // marked, then hidden
	selectName(t, m, "notes.txt")
	press(m, ".")
	if strings.Contains(strings.Join(listed(m), " "), ".hidden") || cursorName(m) != "notes.txt" {
		t.Fatalf("entries %v cursor %q", listed(m), cursorName(m))
	}
	if !strings.Contains(m.View(), "no hidden") {
		t.Error("header should say hidden files are hidden")
	}
	if !m.marks[filepath.Join(m.cwd, ".hidden")] {
		t.Error("mark lost while hidden")
	}
	press(m, ".")
	if len(m.entries) != len(m.all) {
		t.Error("second toggle should show everything")
	}
}

func TestToggleHiddenMovesCursorOffHiddenEntry(t *testing.T) {
	m := newTestModel(t, navFixture(t), nil, nil)
	selectName(t, m, ".hidden")
	press(m, ".")
	if _, ok := m.current(); !ok || strings.HasPrefix(cursorName(m), ".") {
		t.Errorf("cursor on %q", cursorName(m))
	}
}

func TestSortCycleReverseAndPersistence(t *testing.T) {
	m := newTestModel(t, navFixture(t), nil, nil)
	press(m, "s")
	if got := listed(m); got[0] != "src" || got[1] != "big.bin" {
		t.Fatalf("size sort: %v", got)
	}
	if !strings.Contains(m.View(), "size ↓") {
		t.Error("header should show the sort")
	}
	press(m, "S")
	if got := listed(m); got[len(got)-1] != "big.bin" {
		t.Fatalf("reversed: %v", got)
	}
	press(m, "enter") // into src: the sort stays
	if m.nav.sortKey == 0 || !m.nav.sortRev {
		t.Error("sort should persist across folders")
	}
	press(m, "s", "s")
	if m.nav.sortKey != 0 {
		t.Errorf("sort should wrap to name, got %v", m.nav.sortKey)
	}
}

func TestGotoPath(t *testing.T) {
	dir := navFixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, "~")
	if m.mode != modeGoto {
		t.Fatal("~ should open the prompt")
	}
	typeText(m, "q") // typed, not run
	press(m, "esc")
	if m.mode != modeNormal || m.cwd != dir {
		t.Fatal("esc should cancel")
	}

	goTo := func(p string) {
		press(m, "~")
		typeText(m, p)
		press(m, "enter")
	}
	goTo("src")
	if m.cwd != filepath.Join(dir, "src") {
		t.Fatalf("relative: %s", m.cwd)
	}
	goTo("../notes.txt")
	if m.cwd != dir || cursorName(m) != "notes.txt" {
		t.Fatalf("file: %s %q", m.cwd, cursorName(m))
	}
	goTo("nope")
	if m.mode != modeGoto || m.gt.err == "" || m.cwd != dir {
		t.Fatal("a missing path should leave the prompt open with an error")
	}
	press(m, "esc")

	home := t.TempDir()
	t.Setenv("HOME", home)
	goTo("~/")
	if m.cwd != home {
		t.Fatalf("home: %s", m.cwd)
	}
	goTo(dir)
	if m.cwd != dir {
		t.Fatalf("absolute: %s", m.cwd)
	}
}

func TestGotoHiddenFileShowsIt(t *testing.T) {
	dir := navFixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, ".", "~")
	typeText(m, filepath.Join(dir, ".hidden"))
	press(m, "enter")
	if cursorName(m) != ".hidden" {
		t.Errorf("cursor on %q", cursorName(m))
	}
}

func TestHistoryBackAndForward(t *testing.T) {
	dir := navFixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, "ctrl+o")
	if m.cwd != dir {
		t.Fatal("nothing to go back to")
	}
	selectName(t, m, "src")
	press(m, "enter")
	press(m, "ctrl+o")
	if m.cwd != dir || cursorName(m) != "src" {
		t.Fatalf("back: %s %q", m.cwd, cursorName(m))
	}
	press(m, "tab")
	if m.cwd != filepath.Join(dir, "src") {
		t.Fatalf("forward: %s", m.cwd)
	}
	press(m, "ctrl+o")
	selectName(t, m, "notes.txt")
	m.load(dir, "") // a reload is not a visit
	press(m, "enter")
	press(m, "ctrl+o", "tab")
	if m.cwd == dir {
		t.Error("forward should still work after a reload")
	}
	press(m, "ctrl+o")
	selectName(t, m, "src")
	press(m, "enter", "h", "tab")
	if m.cwd != dir {
		t.Errorf("forward history should be discarded, cwd %s", m.cwd)
	}
}

func TestBookmarks(t *testing.T) {
	dir := navFixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, "'")
	if !strings.Contains(m.View(), "No bookmarks") {
		t.Error("empty list message")
	}
	press(m, "esc", "m")
	press(m, "m")
	if len(m.cfg.Bookmarks) != 1 || !strings.Contains(m.status, "Already") {
		t.Fatalf("bookmarks %v status %q", m.cfg.Bookmarks, m.status)
	}
	if cfg, _ := config.Load(m.cfgPath); len(cfg.Bookmarks) != 1 {
		t.Error("bookmark not saved")
	}
	selectName(t, m, "src")
	press(m, "enter", "m")
	if len(m.cfg.Bookmarks) != 2 {
		t.Fatal("second bookmark")
	}
	press(m, "'", "k", "enter") // cursor starts on the first: go to dir
	if m.cwd != dir {
		t.Fatalf("jump: %s", m.cwd)
	}
	press(m, "'", "j", "d")
	if len(m.cfg.Bookmarks) != 1 || m.cfg.Bookmarks[0] != dir {
		t.Fatalf("remove: %v", m.cfg.Bookmarks)
	}
	if cfg, _ := config.Load(m.cfgPath); len(cfg.Bookmarks) != 1 {
		t.Error("removal not saved")
	}
	press(m, "esc")

	m.cfg.Bookmarks = []string{filepath.Join(dir, "gone")}
	press(m, "'", "enter")
	if m.mode != modeNotice || m.cwd != dir {
		t.Errorf("missing folder: mode %v cwd %s", m.mode, m.cwd)
	}
}
