package archive

import (
	"archive/tar"
	"archive/zip"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestListTarReportsExactNames(t *testing.T) {
	dir := t.TempDir()
	ap := filepath.Join(dir, "names.tar")
	writeTarLinks(t, ap,
		&tar.Header{Name: "d/", Typeflag: tar.TypeDir, Mode: 0o755},
		// A name the old text parser split at " -> ".
		&tar.Header{Name: "a -> b", Typeflag: tar.TypeSymlink, Linkname: "../../etc", Mode: 0o777},
		&tar.Header{Name: "d/with space.txt", Typeflag: tar.TypeReg, Mode: 0o644},
		&tar.Header{Name: "h", Typeflag: tar.TypeLink, Linkname: "/etc/passwd", Mode: 0o644},
	)
	res, err := newReg().List(context.Background(), ap, Tar, 100)
	if err != nil {
		t.Fatal(err)
	}
	got := res.Entries
	if len(got) != 4 {
		t.Fatalf("entries = %+v", got)
	}
	if !got[0].IsDir || got[0].Mode[0] != 'd' {
		t.Errorf("dir: %+v", got[0])
	}
	if got[1].Path != "a -> b" || got[1].Link != "../../etc" || got[1].Mode[0] != 'l' {
		t.Errorf("symlink: %+v", got[1])
	}
	if got[2].Path != "d/with space.txt" || got[2].Mode != "-rw-r--r--" {
		t.Errorf("file: %+v", got[2])
	}
	// Hard links keep their raw target, so the absolute path is visible.
	if got[3].Link != "/etc/passwd" || got[3].Mode[0] != 'h' || !unsafeLink(got[3]) {
		t.Errorf("hard link: %+v", got[3])
	}
}

func TestListTarGzTruncates(t *testing.T) {
	needTool(t, "gzip")
	root := benchTree(t, 30, 0)
	p := filepath.Join(t.TempDir(), "x.tar.gz")
	benchTar(t, root, p, true)
	res, err := newReg().List(context.Background(), p, TarGz, 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 5 || !res.Truncated {
		t.Errorf("truncated listing: %d entries, truncated=%v", len(res.Entries), res.Truncated)
	}
}

func TestListTarGzCorruptIsAnError(t *testing.T) {
	needTool(t, "gzip")
	p := filepath.Join(t.TempDir(), "bad.tar.gz")
	os.WriteFile(p, []byte("not gzip at all"), 0o644)
	if _, err := newReg().List(context.Background(), p, TarGz, 100); err == nil {
		t.Error("corrupt archive listed without error")
	}
}

func TestListZipReadsSymlinkTargets(t *testing.T) {
	dir := t.TempDir()
	zp := filepath.Join(dir, "links.zip")
	zf, _ := os.Create(zp)
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("sub/f.txt")
	w.Write([]byte("x"))
	h := &zip.FileHeader{Name: "l", Method: zip.Store}
	h.SetMode(fs.ModeSymlink | 0o777)
	lw, _ := zw.CreateHeader(h)
	lw.Write([]byte("sub/f.txt"))
	zw.Close()
	zf.Close()

	res, err := listZip(zp, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Entries) != 2 {
		t.Fatalf("entries = %+v", res.Entries)
	}
	link := res.Entries[1]
	if link.Path != "l" || link.Mode[0] != 'l' || link.Link != "sub/f.txt" {
		t.Errorf("symlink entry: %+v", link)
	}
	if unsafeLink(link) {
		t.Error("inside symlink flagged as unsafe")
	}
}
