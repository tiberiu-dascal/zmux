package fs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTrashMovesIntoSpecLayout(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	src := filepath.Join(t.TempDir(), "my file.txt")
	os.WriteFile(src, []byte("x"), 0o644)

	n, err := Trash(context.Background(), []string{src})
	if err != nil || n != 1 {
		t.Fatalf("Trash = %d, %v", n, err)
	}
	if _, err := os.Lstat(src); !os.IsNotExist(err) {
		t.Fatal("original still exists")
	}
	root := filepath.Join(data, "Trash")
	if _, err := os.Stat(filepath.Join(root, "files", "my file.txt")); err != nil {
		t.Fatalf("not in files/: %v", err)
	}
	info, err := os.ReadFile(filepath.Join(root, "info", "my file.txt.trashinfo"))
	if err != nil {
		t.Fatalf("no trashinfo: %v", err)
	}
	s := string(info)
	if !strings.HasPrefix(s, "[Trash Info]\nPath="+escapeTrashPath(src)+"\nDeletionDate=") {
		t.Errorf("trashinfo = %q", s)
	}
}

func TestTrashKeepsBothOnNameClash(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	dir := t.TempDir()
	for i := 0; i < 2; i++ {
		p := filepath.Join(dir, "a.txt")
		os.WriteFile(p, []byte{byte('0' + i)}, 0o644)
		if _, err := Trash(context.Background(), []string{p}); err != nil {
			t.Fatal(err)
		}
	}
	files, _ := os.ReadDir(filepath.Join(os.Getenv("XDG_DATA_HOME"), "Trash", "files"))
	if len(files) != 2 {
		t.Errorf("trash files = %v, want two distinct names", files)
	}
}

func TestTrashSymlinkIsTrashedAsLink(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	os.MkdirAll(target, 0o755)
	link := filepath.Join(dir, "link")
	os.Symlink(target, link)

	if _, err := Trash(context.Background(), []string{link}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Error("the link's target was affected")
	}
	st, err := os.Lstat(filepath.Join(os.Getenv("XDG_DATA_HOME"), "Trash", "files", "link"))
	if err != nil || st.Mode()&os.ModeSymlink == 0 {
		t.Errorf("trashed item is not the link: %v %v", st, err)
	}
}

func TestTrashStopsOnCancel(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	dir := t.TempDir()
	p := filepath.Join(dir, "a")
	os.WriteFile(p, nil, 0o644)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	n, err := Trash(ctx, []string{p})
	if err == nil || n != 0 {
		t.Fatalf("Trash on cancelled context = %d, %v", n, err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Error("file moved despite cancellation")
	}
}

func TestEscapeTrashPath(t *testing.T) {
	if got := escapeTrashPath("/a b/ü.txt"); got != "/a%20b/%C3%BC.txt" {
		t.Errorf("escape = %q", got)
	}
}
