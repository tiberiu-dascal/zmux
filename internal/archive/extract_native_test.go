package archive

import (
	"archive/tar"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNativeFileReplacesEarlierSymlink(t *testing.T) {
	dir := t.TempDir()
	ap := filepath.Join(dir, "x.tar")
	writeTarBodies(t, ap, map[string]string{"l/f.txt": "hi"},
		&tar.Header{Name: "sub/", Typeflag: tar.TypeDir, Mode: 0o755},
		&tar.Header{Name: "l", Typeflag: tar.TypeSymlink, Linkname: "sub", Mode: 0o777},
	)
	out, err := newReg().Extract(context.Background(), ap, Tar)
	if err != nil {
		t.Fatal(err)
	}
	// Written through the link, so it lands inside sub/ and the link is kept.
	if b, err := os.ReadFile(filepath.Join(out, "sub", "f.txt")); err != nil || string(b) != "hi" {
		t.Errorf("file through link: %q, %v", b, err)
	}
	if _, err := os.Readlink(filepath.Join(out, "l")); err != nil {
		t.Errorf("link should be kept: %v", err)
	}
}

func TestNativeKeepsModesAndTimes(t *testing.T) {
	dir := t.TempDir()
	ap := filepath.Join(dir, "m.tar")
	when := time.Date(2020, 5, 6, 7, 8, 9, 0, time.UTC)
	writeTarBodies(t, ap, map[string]string{"d/ro.txt": "x"},
		&tar.Header{Name: "d/", Typeflag: tar.TypeDir, Mode: 0o750},
		&tar.Header{Name: "d/ro.txt", Typeflag: tar.TypeReg, Mode: 0o440, ModTime: when},
	)
	out, err := newReg().Extract(context.Background(), ap, Tar)
	if err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(out, "d", "ro.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode().Perm() != 0o440 {
		t.Errorf("mode = %v, want 0440", fi.Mode().Perm())
	}
	if !fi.ModTime().Equal(when) {
		t.Errorf("mtime = %v, want %v", fi.ModTime(), when)
	}
}

func TestNativeRefusesDeviceEntries(t *testing.T) {
	dir := t.TempDir()
	ap := filepath.Join(dir, "dev.tar")
	writeTarLinks(t, ap, &tar.Header{Name: "null", Typeflag: tar.TypeChar, Mode: 0o666})
	_, err := newReg().Extract(context.Background(), ap, Tar)
	if !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("err = %v, want refusal", err)
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Errorf("refused archive left files behind: %v", ents)
	}
}

func TestNativeEntrySelectsOnlyItsSubtree(t *testing.T) {
	dir := t.TempDir()
	ap := filepath.Join(dir, "pick.tar")
	writeTarBodies(t, ap, map[string]string{"a/x.txt": "1", "ab/y.txt": "2", "a/sub/z.txt": "3"},
		&tar.Header{Name: "a/", Typeflag: tar.TypeDir, Mode: 0o755},
		&tar.Header{Name: "ab/", Typeflag: tar.TypeDir, Mode: 0o755},
		&tar.Header{Name: "a/sub/", Typeflag: tar.TypeDir, Mode: 0o755},
	)
	out, err := newReg().ExtractEntry(context.Background(), ap, Tar, "", "a")
	if err != nil {
		t.Fatal(err)
	}
	got := listAll(t, out)
	if !got["a/x.txt"] || !got["a/sub/z.txt"] || got["ab/y.txt"] {
		t.Errorf("extracted %v, want only the a/ subtree", got)
	}
}

func TestNativeEntryMissingIsReported(t *testing.T) {
	dir := t.TempDir()
	ap := filepath.Join(dir, "one.tar")
	writeTarBodies(t, ap, map[string]string{"f.txt": "1"})
	_, err := newReg().ExtractEntry(context.Background(), ap, Tar, "", "nope")
	if err == nil {
		t.Fatal("missing entry extracted without error")
	}
	if ents, _ := os.ReadDir(dir); len(ents) != 1 {
		t.Errorf("failed extraction left files behind: %v", ents)
	}
}

// writeTarBodies writes a tar archive. The headers come first, as given. Each
// key of bodies with no header gets a regular file with that content, and
// every regular file's size is set from its content.
func writeTarBodies(t *testing.T, path string, bodies map[string]string, hdrs ...*tar.Header) {
	t.Helper()
	covered := map[string]bool{}
	for _, h := range hdrs {
		covered[h.Name] = true
	}
	for name := range bodies {
		if !covered[name] {
			hdrs = append(hdrs, &tar.Header{Name: name, Typeflag: tar.TypeReg, Mode: 0o644})
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tw := tar.NewWriter(f)
	for _, h := range hdrs {
		body := bodies[h.Name]
		if h.Typeflag == tar.TypeReg {
			h.Size = int64(len(body))
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Typeflag == tar.TypeReg {
			tw.Write([]byte(body))
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
}
