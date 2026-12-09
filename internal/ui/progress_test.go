package ui

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"zmux/internal/archive"
)

func TestProgressStoreShowsPercentAndETA(t *testing.T) {
	p := newOpProgress(true)
	p.setTotal(1000)
	work := workFolder(t, 250)
	p.setOutput(work)
	now := time.Now()
	p.sample(now)
	os.WriteFile(filepath.Join(work, "ziXYZ"), make([]byte, 500), 0o644)
	p.sample(now.Add(time.Second)) // 250 bytes/s
	lines := p.lines(now)
	if len(lines) != 2 || !strings.Contains(lines[0], " 50%") {
		t.Fatalf("lines = %q", lines)
	}
	if !strings.Contains(lines[1], "ETA 0:02") {
		t.Errorf("ETA line = %q", lines[1])
	}
}

func TestProgressScanningBeforeTotalIsKnown(t *testing.T) {
	p := newOpProgress(true)
	if got := p.lines(time.Now()); len(got) != 1 || !strings.Contains(got[0], "Scanning") {
		t.Errorf("lines = %q", got)
	}
}

func TestProgressCompressedHasNoPercent(t *testing.T) {
	p := newOpProgress(false)
	p.setOutput(workFolder(t, 2048))
	p.sample(time.Now())
	got := p.lines(time.Now())
	if len(got) != 1 || strings.Contains(got[0], "%") || !strings.Contains(got[0], "2.0 KiB written") {
		t.Errorf("lines = %q", got)
	}
}

func TestFormatDurationAndBar(t *testing.T) {
	if got := formatDuration(65 * time.Second); got != "1:05" {
		t.Errorf("65s = %q", got)
	}
	if got := formatDuration(3725 * time.Second); got != "1:02:05" {
		t.Errorf("3725s = %q", got)
	}
	if got := progressBar(0.5, 10); got != "[█████░░░░░]" {
		t.Errorf("bar = %q", got)
	}
}

func TestCreateDialogStoreToggle(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, "g", "a")
	if m.cp.formats[m.cp.sel] != archive.TarGz {
		t.Fatalf("default format = %v", m.cp.formats[m.cp.sel])
	}
	for _, r := range m.cp.rows() {
		if r == rowCompress {
			t.Fatal("tar.gz should not offer a compression toggle")
		}
	}

	if !m.reg.Available(archive.Zip, archive.OpCreate) {
		t.Skip("zip not installed")
	}
	m.cp.setFormat(indexOf(m.cp.formats, archive.Zip))
	press(m, "tab", "tab") // format -> compress
	if m.cp.row() != rowCompress || !strings.Contains(m.View(), "[ on ]") {
		t.Fatalf("compress row missing or wrong: row=%d", m.cp.row())
	}
	press(m, "space")
	if !m.cp.store || !strings.Contains(m.View(), "[ off ]") {
		t.Fatal("space should switch compression off")
	}
	press(m, "tab", "tab", "enter") // to destination, then create
	ackNotice(t, m, "Archive created")

	zr, err := zip.OpenReader(filepath.Join(dir, "src.zip"))
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if !f.FileInfo().IsDir() && f.Method != zip.Store {
			t.Errorf("%s was compressed; the toggle was off", f.Name)
		}
	}
}

func indexOf(fs []archive.Format, f archive.Format) int {
	for i, x := range fs {
		if x == f {
			return i
		}
	}
	return -1
}

func TestBusyDialogShowsProgress(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	p := newOpProgress(true)
	p.setTotal(1000)
	p.setOutput(workFolder(t, 500))
	p.sample(time.Now())
	m.op = &operation{kind: "create", label: "x.zip", prog: p}
	m.showNotice(notice{title: "Creating archive", body: "Creating archive: x.zip …", busy: true})
	if v := m.View(); !strings.Contains(v, " 50%") || !strings.Contains(v, "ETA") {
		t.Fatalf("busy dialog has no progress:\n%s", v)
	}
	m.op = nil
}

// workFolder makes a folder holding one file of n bytes, like the private
// folder an archive tool writes in.
func workFolder(t *testing.T, n int) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ziXYZ"), make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}
