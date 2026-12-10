package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func listed(m *Model) []string {
	var out []string
	for _, e := range m.entries {
		out = append(out, e.Name)
	}
	return out
}

func TestExplorerSearchFiltersWhileTyping(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	press(m, "/")
	if !m.ex.searching {
		t.Fatal("/ should open the explorer search")
	}
	// letters bound to actions are typed, not run
	typeText(m, "no")
	if got := listed(m); len(got) != 1 || got[0] != "notes.txt" || cursorName(m) != "notes.txt" {
		t.Fatalf("entries %v cursor %q", got, cursorName(m))
	}
	if !strings.Contains(m.View(), "1 match(es)") {
		t.Error("missing match count")
	}
	press(m, "enter")
	if m.ex.searching || m.ex.filter != "no" || len(m.entries) != 1 {
		t.Fatal("enter should keep the filter")
	}
	press(m, "esc")
	if m.ex.filter != "" || len(m.entries) != len(m.all) || len(m.all) < 2 {
		t.Fatal("esc should clear the filter")
	}
}

func TestExplorerSearchNoMatchesAndMove(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	press(m, "/")
	typeText(m, "zzz")
	if !strings.Contains(m.View(), "No matches") {
		t.Error("expected a no-matches message")
	}
	press(m, "esc")
	press(m, "/", "down")
	if m.cursor != 1 {
		t.Errorf("down while typing: cursor %d", m.cursor)
	}
}

func TestExplorerSearchKeepsCursorEntry(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	selectName(t, m, "notes.txt")
	press(m, "/")
	typeText(m, "s") // src and notes.txt both match
	if cursorName(m) != "notes.txt" {
		t.Errorf("cursor moved to %q", cursorName(m))
	}
}

func TestExplorerSearchClearedOnFolderChangeAndKeepsMarks(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	selectName(t, m, "notes.txt")
	press(m, "space")
	press(m, "/")
	typeText(m, "src")
	press(m, "enter")
	if !m.marks[filepath.Join(m.cwd, "notes.txt")] {
		t.Error("mark lost while filtered")
	}
	press(m, "enter") // into src
	if m.ex.filter != "" || m.ex.searching {
		t.Error("filter should clear on folder change")
	}
}

func TestExplorerSearchReloadClears(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, "/")
	typeText(m, "src")
	press(m, "enter")
	os.WriteFile(filepath.Join(dir, "new.txt"), nil, 0o644)
	if err := m.load(dir, ""); err != nil {
		t.Fatal(err)
	}
	if m.ex.filter != "" || len(m.entries) != len(m.all) {
		t.Error("reload should clear the filter")
	}
}
