package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/x/ansi"

	"zmux/internal/archive"
)

func browseFixture(t *testing.T) *Model {
	t.Helper()
	dir := fixture(t)
	run(t, dir, "tar", "-czf", "pack.tar.gz", "src")
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	selectName(t, m, "pack.tar.gz")
	pump(m, m.cursorChanged())
	return m
}

func TestBrowseNestedTree(t *testing.T) {
	m := browseFixture(t)
	press(m, "p")
	if m.br.tr == nil {
		t.Fatalf("tree not loaded: %+v", m.br)
	}
	view := m.View()
	if !strings.Contains(view, "src/") || strings.Contains(view, "b.txt") {
		t.Fatalf("collapsed view wrong:\n%s", view)
	}
	press(m, "l", "j", "l") // open src, move to sub, open sub
	if v := m.View(); !strings.Contains(v, "b.txt") || !strings.Contains(v, "a.txt") {
		t.Errorf("nested entries missing:\n%s", v)
	}
	press(m, "h") // collapse sub
	if strings.Contains(m.View(), "b.txt") {
		t.Error("collapse should hide children")
	}
}

func TestBrowseSearchAndExtractEntry(t *testing.T) {
	m := browseFixture(t)
	press(m, "p", "/")
	if !m.br.searching {
		t.Fatal("search input did not open")
	}
	typeText(m, "B.TXT")
	v := m.View()
	if !strings.Contains(v, "b.txt") || strings.Contains(v, "a.txt") {
		t.Fatalf("filter wrong:\n%s", v)
	}
	press(m, "enter")
	if m.br.searching || m.br.tr.selected().path != "src/sub/b.txt" {
		t.Fatalf("jump failed: searching=%v sel=%v", m.br.searching, m.br.tr.selected())
	}

	press(m, "x")
	ackNotice(t, m, "Extracted")
	out := filepath.Join(m.cwd, "pack")
	if b, err := os.ReadFile(filepath.Join(out, "src", "sub", "b.txt")); err != nil || string(b) != "b" {
		t.Fatalf("entry not extracted: %v", err)
	}
	if _, err := os.Stat(filepath.Join(out, "src", "a.txt")); err == nil {
		t.Error("other entries must not be extracted")
	}
	if !m.brActive() || m.br.tr == nil {
		t.Error("tree should stay open after extracting an entry")
	}

	press(m, "esc")
	if m.br.tr.filter != "" || !strings.Contains(m.View(), "src/") {
		t.Error("esc should clear the filter")
	}
}

func TestBrowseSearchNoMatchesAndFromExplorer(t *testing.T) {
	m := browseFixture(t)
	press(m, "p", "/") // focus the preview, load, open the input
	if !m.pvFocus || !m.br.searching {
		t.Fatalf("search from explorer: focus=%v searching=%v", m.pvFocus, m.br.searching)
	}
	typeText(m, "zzz")
	if !strings.Contains(m.View(), "No matches") {
		t.Error("expected a no-matches message")
	}
}

func TestSearchOutsideArchiveSaysSo(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	selectName(t, m, "notes.txt")
	pump(m, m.cursorChanged())
	press(m, "p", "/")
	if !m.pvFocus || !strings.Contains(m.status, "inside an archive") {
		t.Errorf("status %q focus %v", m.status, m.pvFocus)
	}
}

func TestBrowseProtectedReusesPassword(t *testing.T) {
	dir := protectedFixture(t, archive.SevenZ)
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	selectName(t, m, "secret.7z")
	pump(m, m.cursorChanged())
	press(m, "enter")
	typeText(m, "s3cret")
	press(m, "enter", "p")
	if m.mode != modeNormal || m.br.tr == nil {
		t.Fatalf("mode=%v br=%+v", m.mode, m.br)
	}
	press(m, "l", "x") // extract the first entry with the remembered password
	if m.mode == modePassword {
		t.Error("password should be reused for entry extraction")
	}
}

func TestListingSpinnerAnimatesOnlyWhileLoading(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	tick := m.lspin.Tick().(spinner.TickMsg)

	m.pv = preview{path: "x", kind: pvLoading}
	if !strings.Contains(ansi.Strip(m.View()), "Loading…") {
		t.Fatalf("loading line missing:\n%s", m.View())
	}
	before := m.lspin.View()
	if _, cmd := m.Update(tick); cmd == nil || m.lspin.View() == before {
		t.Fatal("tick while loading should advance the frame and re-arm")
	}

	m.pv = preview{path: "x", kind: pvNote, note: "n"}
	tick = m.lspin.Tick().(spinner.TickMsg)
	if _, cmd := m.Update(tick); cmd != nil {
		t.Fatal("tick after loading ended should stop the chain")
	}
}

func TestFullListingLoadingShowsSpinner(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	m.br = browse{path: "x", loading: true}
	m.pv = preview{path: "x", kind: pvArchive}
	if got := strings.Join(m.treeContent(), "\n"); !strings.Contains(ansi.Strip(got), "Loading full listing…") || !strings.Contains(got, m.lspin.View()) {
		t.Fatalf("tree loading line = %q", got)
	}
	if !m.listingPending() {
		t.Fatal("browse loading should count as pending")
	}
}

func TestOperationSpinnerStillTicks(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	m.op = &operation{kind: "create"}
	tick := m.spin.Tick().(spinner.TickMsg)
	if _, cmd := m.Update(tick); cmd == nil {
		t.Fatal("operation spinner chain should continue")
	}
	m.op = nil
}
