package ui

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"zmux/internal/archive"
)

func testStyles(t *testing.T) styles {
	t.Helper()
	m := newTestModel(t, fixture(t), nil, nil)
	return m.st
}

func joined(l []string) string { return ansi.Strip(strings.Join(l, "\n")) }

func TestProgressStoreShowsPercentCountsAndETA(t *testing.T) {
	st := testStyles(t)
	p := newOpProgress(true)
	p.setTotals(1000, 10)
	work := workFolder(t, 250)
	p.setOutput(work)
	now := time.Now()
	p.sample(now)
	os.WriteFile(filepath.Join(work, "ziXYZ"), make([]byte, 500), 0o644)
	p.sample(now.Add(time.Second)) // 250 bytes/s
	p.entry("src/a.go", false)
	got := joined(p.lines(now, st, 50))
	for _, want := range []string{" 50%", "1 / 10 entries added", "9 left", "▸ src/a.go", "ETA 0:02"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestProgressScanningBeforeTotalIsKnown(t *testing.T) {
	p := newOpProgress(false)
	p.entry("a", false)
	got := joined(p.lines(time.Now(), testStyles(t), 50))
	if !strings.Contains(got, "Scanning") || !strings.Contains(got, "1 entries added") || strings.Contains(got, "%") {
		t.Errorf("lines = %q", got)
	}
}

func TestProgressCompressedFollowsEntries(t *testing.T) {
	p := newOpProgress(false)
	p.setTotals(1<<30, 8930)
	p.setOutput(workFolder(t, 2048))
	for range 1204 {
		p.entry("x", false)
	}
	p.sample(time.Now())
	got := joined(p.lines(time.Now(), testStyles(t), 50))
	for _, want := range []string{" 13%", "1,204 / 8,930 entries added", "7,726 left", "2.0 KiB written", "elapsed"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
}

func TestProgressUnknownTotalOmitsPercent(t *testing.T) {
	p := newOpProgress(false)
	p.scanFailed()
	p.entry("a", false)
	got := joined(p.lines(time.Now(), testStyles(t), 50))
	if strings.Contains(got, "%") || strings.Contains(got, "Scanning") || strings.Contains(got, " left") || !strings.Contains(got, "1 entries added") {
		t.Errorf("lines = %q", got)
	}
}

func TestProgressAddedNeverExceedsTotal(t *testing.T) {
	p := newOpProgress(false)
	p.setTotals(0, 2)
	for range 5 {
		p.entry("x", false)
	}
	got := joined(p.lines(time.Now(), testStyles(t), 50))
	if !strings.Contains(got, "2 / 2 entries") || !strings.Contains(got, "100%") {
		t.Errorf("lines = %q", got)
	}
}

func TestProgressCurrentEntryKeepsNameWhenTruncated(t *testing.T) {
	p := newOpProgress(false)
	p.setTotals(0, 1)
	p.entry("very/long/directory/structure/that/goes/on/and/on/final-name.txt", false)
	for _, l := range p.lines(time.Now(), testStyles(t), 30) {
		if w := cellWidth(l); strings.HasPrefix(ansi.Strip(l), "▸") && w > 30 {
			t.Errorf("line is %d cells wide: %q", w, ansi.Strip(l))
		}
	}
	got := joined(p.lines(time.Now(), testStyles(t), 30))
	if !strings.Contains(got, "very/") || !strings.Contains(got, "name.txt") || !strings.Contains(got, "…") {
		t.Errorf("lines = %q", got)
	}
}

func TestCommas(t *testing.T) {
	for n, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567"} {
		if got := commas(n); got != want {
			t.Errorf("commas(%d) = %q, want %q", n, got, want)
		}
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
	p.setTotals(1000, 4)
	p.entry("src/a.txt", false)
	p.setOutput(workFolder(t, 500))
	p.sample(time.Now())
	m.op = &operation{kind: "create", label: "x.zip", prog: p}
	m.showNotice(notice{title: "Creating archive", body: "Creating archive: x.zip …", busy: true})
	if v := m.View(); !strings.Contains(v, " 50%") || !strings.Contains(v, "ETA") || !strings.Contains(v, "src/a.txt") {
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
