package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// compressible content, so that a compressed archive is clearly smaller.
var storeText = bytes.Repeat([]byte("zmux store test line\n"), 5000)

func storeSource(t *testing.T) string {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "src", "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "src", "sub", "a.txt"), storeText, 0o644)
	return filepath.Join(dir, "src")
}

func TestZipStoreHasNoCompression(t *testing.T) {
	needTool(t, "zip")
	src := storeSource(t)
	dest := t.TempDir()
	r := newReg()
	out, err := r.Create(context.Background(), CreateOpts{Sources: []string{src}, DestDir: dest, Name: "s", Format: Zip, Store: true})
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	found := false
	for _, f := range zr.File {
		if strings.HasSuffix(f.Name, "a.txt") {
			found = true
			if f.Method != zip.Store {
				t.Errorf("method = %d, want stored", f.Method)
			}
		}
	}
	if !found {
		t.Fatal("a.txt missing from archive")
	}
}

func TestSevenZipStoreHasNoCompression(t *testing.T) {
	needTool(t, "7z")
	src := storeSource(t)
	out, err := newReg().Create(context.Background(), CreateOpts{Sources: []string{src}, DestDir: t.TempDir(), Name: "s", Format: SevenZ, Store: true})
	if err != nil {
		t.Fatal(err)
	}
	list, _ := execOutput(t, "7z", "l", "-slt", out)
	if !strings.Contains(list, "Method = Copy") {
		t.Errorf("7z listing does not show Copy method:\n%s", list)
	}
}

func TestStoreIsLargerThanCompressed(t *testing.T) {
	needTool(t, "zip")
	src := storeSource(t)
	r := newReg()
	stored, err := r.Create(context.Background(), CreateOpts{Sources: []string{src}, DestDir: t.TempDir(), Name: "s", Format: Zip, Store: true})
	if err != nil {
		t.Fatal(err)
	}
	packed, err := r.Create(context.Background(), CreateOpts{Sources: []string{src}, DestDir: t.TempDir(), Name: "c", Format: Zip})
	if err != nil {
		t.Fatal(err)
	}
	si, _ := os.Stat(stored)
	pi, _ := os.Stat(packed)
	if si.Size() <= pi.Size() || si.Size() < int64(len(storeText)) {
		t.Errorf("stored %d bytes, compressed %d bytes; stored should hold the full %d", si.Size(), pi.Size(), len(storeText))
	}
}

func TestOnOutputReportsWorkFolder(t *testing.T) {
	needTool(t, "zip")
	dest := t.TempDir()
	var seen string
	var isDir bool
	_, err := newReg().Create(context.Background(), CreateOpts{
		Sources: []string{storeSource(t)}, DestDir: dest, Name: "o", Format: Zip,
		OnOutput: func(p string) {
			seen = p
			fi, err := os.Stat(p) // checked while the operation runs
			isDir = err == nil && fi.IsDir()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !isDir || !strings.HasPrefix(seen, filepath.Join(dest, ".zmux-")) {
		t.Errorf("OnOutput path = %q (dir=%v), want the private work folder under %s", seen, isDir, dest)
	}
}

func execOutput(t *testing.T, name string, args ...string) (string, error) {
	t.Helper()
	out, err := exec.Command(name, args...).CombinedOutput()
	return string(out), err
}
