package ui

import (
	"path/filepath"
	"strings"
	"testing"
)

// lowerLargeArchive makes small test archives count as large.
func lowerLargeArchive(t *testing.T) {
	t.Helper()
	old := largeArchive
	largeArchive = 1
	t.Cleanup(func() { largeArchive = old })
}

func TestLargeArchiveIsNotListedUntilRequested(t *testing.T) {
	lowerLargeArchive(t)
	dir := fixture(t)
	run(t, dir, "tar", "-czf", "pack.tar.gz", "src")
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	press(m, "G")
	if cursorName(m) != "pack.tar.gz" {
		press(m, "k")
	}
	pump(m, m.cursorChanged())
	if m.pv.kind != pvLarge || len(m.pv.entries) != 0 {
		t.Fatalf("large archive was listed automatically: kind=%v entries=%d", m.pv.kind, len(m.pv.entries))
	}
	v := m.View()
	if !strings.Contains(v, "Large archive") || !strings.Contains(v, "Press p") {
		t.Errorf("large-archive note missing:\n%s", v)
	}
}

func TestLargeArchiveListsOnP(t *testing.T) {
	lowerLargeArchive(t)
	dir := fixture(t)
	run(t, dir, "tar", "-czf", "pack.tar.gz", "src")
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	press(m, "G")
	if cursorName(m) != "pack.tar.gz" {
		press(m, "k")
	}
	pump(m, m.cursorChanged())
	press(m, "p")
	pump(m, m.cursorChanged())
	pump(m, m.maybeBrowse())
	if m.pv.kind != pvArchive || m.brActive() == false {
		t.Fatalf("p did not list and open the archive: kind=%v browsing=%v", m.pv.kind, m.brActive())
	}
	if m.br.path != filepath.Join(dir, "pack.tar.gz") {
		t.Errorf("browsing %q", m.br.path)
	}
}

func TestLargeArchiveSearchRequestsListing(t *testing.T) {
	lowerLargeArchive(t)
	dir := fixture(t)
	run(t, dir, "tar", "-czf", "pack.tar.gz", "src")
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	press(m, "G")
	if cursorName(m) != "pack.tar.gz" {
		press(m, "k")
	}
	pump(m, m.cursorChanged())
	press(m, "p", "/")
	pump(m, m.cursorChanged())
	pump(m, m.maybeBrowse())
	if m.pv.kind != pvArchive {
		t.Fatalf("/ did not list the large archive: kind=%v", m.pv.kind)
	}
}

func TestSmallArchiveStillListsAutomatically(t *testing.T) {
	dir := fixture(t)
	run(t, dir, "tar", "-czf", "pack.tar.gz", "src")
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	press(m, "G")
	if cursorName(m) != "pack.tar.gz" {
		press(m, "k")
	}
	pump(m, m.cursorChanged())
	if m.pv.kind != pvArchive {
		t.Fatalf("small archive not listed: kind=%v", m.pv.kind)
	}
}
