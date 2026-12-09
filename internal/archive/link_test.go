package archive

import (
	"archive/tar"
	"archive/zip"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// writeTarLinks writes a tar archive whose members are given by hdrs.
func writeTarLinks(t *testing.T, path string, hdrs ...*tar.Header) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	tw := tar.NewWriter(f)
	for _, h := range hdrs {
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestExtractRejectsUnsafeLinks(t *testing.T) {
	needTool(t, "tar")
	cases := map[string][]*tar.Header{
		"absolute symlink": {
			{Name: "l", Typeflag: tar.TypeSymlink, Linkname: "/etc/passwd", Mode: 0o777},
		},
		"symlink escaping by ..": {
			{Name: "d/", Typeflag: tar.TypeDir, Mode: 0o755},
			{Name: "d/l", Typeflag: tar.TypeSymlink, Linkname: "../../outside", Mode: 0o777},
		},
		"symlink escaping from the top": {
			{Name: "l", Typeflag: tar.TypeSymlink, Linkname: "../outside", Mode: 0o777},
		},
	}
	for name, hdrs := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			ap := filepath.Join(dir, "evil.tar")
			writeTarLinks(t, ap, hdrs...)
			_, err := newReg().Extract(context.Background(), ap, Tar)
			if !errors.Is(err, ErrUnsafePath) {
				t.Fatalf("err = %v, want ErrUnsafePath", err)
			}
			if ents, _ := os.ReadDir(dir); len(ents) != 1 {
				t.Errorf("rejected archive left files behind: %v", ents)
			}
		})
	}
}

// Hard links are checked from the raw header, so a target that GNU tar would
// strip ("/" or "../") is still refused before anything is extracted.
func TestExtractHardLinkEscapeIsRefused(t *testing.T) {
	for _, target := range []string{"/etc/passwd", "../../etc/passwd"} {
		dir := t.TempDir()
		ap := filepath.Join(dir, "evil.tar")
		writeTarLinks(t, ap, &tar.Header{Name: "h", Typeflag: tar.TypeLink, Linkname: target, Mode: 0o644})
		if _, err := newReg().Extract(context.Background(), ap, Tar); !errors.Is(err, ErrUnsafePath) {
			t.Errorf("hard link to %q: err = %v, want ErrUnsafePath", target, err)
		}
		if ents, _ := os.ReadDir(dir); len(ents) != 1 {
			t.Errorf("hard link to %q left files behind: %v", target, ents)
		}
	}
}

func TestUnsafeLink(t *testing.T) {
	cases := []struct {
		e    Entry
		want bool
	}{
		{Entry{Path: "h", Mode: "hrw-r--r--", Link: "/etc/passwd"}, true},
		{Entry{Path: "h", Mode: "hrw-r--r--", Link: "../x"}, true},
		{Entry{Path: "h", Mode: "hrw-r--r--", Link: "d/f.txt"}, false},
		{Entry{Path: "d/l", Mode: "lrwxrwxrwx", Link: "/etc"}, true},
		{Entry{Path: "d/l", Mode: "lrwxrwxrwx", Link: "../../x"}, true},
		{Entry{Path: "d/l", Mode: "lrwxrwxrwx", Link: "../f.txt"}, false},
		{Entry{Path: "d/l", Mode: "lrwxrwxrwx", Link: "f.txt"}, false},
		{Entry{Path: "l", Mode: "lrwxrwxrwx", Link: "x/../../y"}, true},
		{Entry{Path: "f", Mode: "-rw-r--r--"}, false},
	}
	for _, c := range cases {
		if got := unsafeLink(c.e); got != c.want {
			t.Errorf("unsafeLink(%+v) = %v, want %v", c.e, got, c.want)
		}
	}
}

func TestExtractKeepsInsideLinks(t *testing.T) {
	needTool(t, "tar")
	dir := t.TempDir()
	ap := filepath.Join(dir, "ok.tar")
	writeTarLinks(t, ap,
		&tar.Header{Name: "d/", Typeflag: tar.TypeDir, Mode: 0o755},
		&tar.Header{Name: "d/f.txt", Typeflag: tar.TypeReg, Mode: 0o644},
		&tar.Header{Name: "d/l", Typeflag: tar.TypeSymlink, Linkname: "f.txt", Mode: 0o777},
		&tar.Header{Name: "d/up", Typeflag: tar.TypeSymlink, Linkname: "../d/f.txt", Mode: 0o777},
		&tar.Header{Name: "h", Typeflag: tar.TypeLink, Linkname: "d/f.txt", Mode: 0o644},
	)
	out, err := newReg().Extract(context.Background(), ap, Tar)
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if target, err := os.Readlink(filepath.Join(out, "d", "l")); err != nil || target != "f.txt" {
		t.Errorf("inside symlink not kept: %q, %v", target, err)
	}
}

func TestExtractZipSymlinks(t *testing.T) {
	needTool(t, "unzip")
	writeZip := func(t *testing.T, target string) string {
		zp := filepath.Join(t.TempDir(), "links.zip")
		zf, err := os.Create(zp)
		if err != nil {
			t.Fatal(err)
		}
		zw := zip.NewWriter(zf)
		w, _ := zw.Create("f.txt")
		w.Write([]byte("x"))
		hdr := &zip.FileHeader{Name: "l", Method: zip.Store}
		hdr.SetMode(fs.ModeSymlink | 0o777)
		lw, _ := zw.CreateHeader(hdr)
		lw.Write([]byte(target)) // a zip stores the link target as the content
		zw.Close()
		zf.Close()
		return zp
	}

	t.Run("inside link is kept", func(t *testing.T) {
		zp := writeZip(t, "f.txt")
		out, err := newReg().Extract(context.Background(), zp, Zip)
		if err != nil {
			t.Fatalf("extract: %v", err)
		}
		if target, err := os.Readlink(filepath.Join(out, "l")); err != nil || target != "f.txt" {
			t.Errorf("link = %q, %v", target, err)
		}
	})
	t.Run("absolute link is refused", func(t *testing.T) {
		zp := writeZip(t, "/etc/passwd")
		_, err := newReg().Extract(context.Background(), zp, Zip)
		if !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("err = %v, want ErrUnsafePath", err)
		}
		if ents, _ := os.ReadDir(filepath.Dir(zp)); len(ents) != 1 {
			t.Errorf("rejected archive left files behind: %v", ents)
		}
	})
}

func TestCheckLinksOnDisk(t *testing.T) {
	mk := func(t *testing.T) string {
		dir := t.TempDir()
		os.MkdirAll(filepath.Join(dir, "sub"), 0o755)
		os.WriteFile(filepath.Join(dir, "sub", "f.txt"), []byte("x"), 0o644)
		return dir
	}
	t.Run("inside links pass", func(t *testing.T) {
		dir := mk(t)
		os.Symlink("sub/f.txt", filepath.Join(dir, "a"))
		os.Symlink("../sub", filepath.Join(dir, "sub", "back"))
		if err := checkLinksOnDisk(dir); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("absolute link fails", func(t *testing.T) {
		dir := mk(t)
		os.Symlink("/etc", filepath.Join(dir, "a"))
		if err := checkLinksOnDisk(dir); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("escaping link fails", func(t *testing.T) {
		dir := mk(t)
		os.Symlink("../../x", filepath.Join(dir, "sub", "a"))
		if err := checkLinksOnDisk(dir); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("link through another link fails", func(t *testing.T) {
		dir := mk(t)
		outside := t.TempDir()
		// Lexically inside, but its real target is outside the folder.
		os.Symlink(outside, filepath.Join(dir, "out"))
		os.Symlink("out", filepath.Join(dir, "via"))
		if err := checkLinksOnDisk(dir); !errors.Is(err, ErrUnsafePath) {
			t.Fatalf("err = %v", err)
		}
	})
}
