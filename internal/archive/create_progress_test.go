package archive

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"testing"
)

func TestParseEntryLine(t *testing.T) {
	tests := []struct {
		kind string
		bsd  bool
		line string
		want string
		ok   bool
	}{
		{"zip", false, "  adding: src/a b.txt (deflated 12%)", "src/a b.txt", true},
		{"zip", false, "  adding: src/dir/ (stored 0%)", "src/dir/", true},
		{"zip", false, "  adding: odd (name) (stored 0%)", "odd (name)", true},
		{"zip", false, "zip warning: name not matched: x", "", false},
		{"7z", false, "+ src/a.txt", "src/a.txt", true},
		{"7z", false, "Scanning the drive:", "", false},
		{"tar", false, "src/a.txt", "src/a.txt", true},
		{"tar", false, "tar: src: file changed as we read it", "", false},
		{"tar", true, "a src/a.txt", "src/a.txt", true},
		{"tar", true, "bsdtar: Error", "", false},
	}
	for _, tc := range tests {
		got, ok := parseEntryLine(tc.kind, tc.bsd, tc.line)
		if got != tc.want || ok != tc.ok {
			t.Errorf("%s %q = %q, %v; want %q, %v", tc.kind, tc.line, got, ok, tc.want, tc.ok)
		}
	}
}

func TestLineWriterSplitsAcrossWrites(t *testing.T) {
	var got []string
	w := &lineWriter{fn: func(l string) { got = append(got, l) }}
	w.Write([]byte("one\ntw"))
	w.Write([]byte("o\r\nthr"))
	w.Write([]byte("ee"))
	w.flush()
	if len(got) != 3 || got[0] != "one" || got[1] != "two" || got[2] != "three" {
		t.Fatalf("lines = %q", got)
	}
}

func TestScanCountsEntries(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "d", "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "d", "a"), make([]byte, 100), 0o644)
	os.WriteFile(filepath.Join(dir, "d", "sub", "b"), make([]byte, 23), 0o644)
	os.WriteFile(filepath.Join(dir, "f"), make([]byte, 7), 0o644)
	got, err := Scan(context.Background(), []string{filepath.Join(dir, "d"), filepath.Join(dir, "f")})
	if want := (Totals{Bytes: 130, Files: 3, Dirs: 2}); err != nil || got != want {
		t.Fatalf("Scan = %+v, %v; want %+v", got, err, want)
	}
}

// Every tool reports each entry once, and the count matches what Scan says.
func TestCreateReportsEntries(t *testing.T) {
	src := t.TempDir()
	root := filepath.Join(src, "proj")
	os.MkdirAll(filepath.Join(root, "sub dir"), 0o755)
	os.WriteFile(filepath.Join(root, "a.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(root, "sub dir", "b c.txt"), []byte("b"), 0o644)
	totals, err := Scan(context.Background(), []string{root})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []Format{Zip, SevenZ, Tar, TarGz} {
		f := f
		t.Run(string(f), func(t *testing.T) {
			r := newReg()
			if !r.Available(f, OpCreate) {
				t.Skip("no tool to create " + string(f))
			}
			want := totals.Entries(r.ReportsFolders(f, ""))
			var mu sync.Mutex
			var seen []string
			_, err := r.Create(context.Background(), CreateOpts{
				Sources: []string{root}, DestDir: t.TempDir(), Name: "out", Format: f,
				OnEntry: func(p string) { mu.Lock(); seen = append(seen, p); mu.Unlock() },
			})
			if err != nil {
				t.Fatal(err)
			}
			sort.Strings(seen)
			if int64(len(seen)) != want {
				t.Errorf("saw %d entries %q; want %d", len(seen), seen, want)
			}
		})
	}
}
