package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListOrdersDirsFirst(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("12345"), 0o644)
	os.WriteFile(filepath.Join(dir, "A.txt"), nil, 0o644)
	os.Mkdir(filepath.Join(dir, "zdir"), 0o755)
	os.Symlink("zdir", filepath.Join(dir, "link"))
	es, err := Local{}.List(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.Name)
	}
	want := []string{"link", "zdir", "A.txt", "b.txt"}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("order = %v, want %v", names, want)
		}
	}
	if !es[0].IsDir || !es[0].IsLink {
		t.Error("symlink to dir should be a link and a dir")
	}
}

func TestListUnreadable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read everything")
	}
	dir := filepath.Join(t.TempDir(), "locked")
	os.Mkdir(dir, 0o000)
	defer os.Chmod(dir, 0o755)
	if _, err := (Local{}).List(dir); err == nil {
		t.Fatal("expected permission error")
	}
}
