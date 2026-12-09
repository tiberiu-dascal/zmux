package archive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSourceSizeWalksFolders(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "d", "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "d", "a"), make([]byte, 100), 0o644)
	os.WriteFile(filepath.Join(dir, "d", "sub", "b"), make([]byte, 23), 0o644)
	os.WriteFile(filepath.Join(dir, "f"), make([]byte, 7), 0o644)
	got, err := SourceSize(context.Background(), []string{filepath.Join(dir, "d"), filepath.Join(dir, "f")})
	if err != nil || got != 130 {
		t.Fatalf("SourceSize = %d, %v; want 130", got, err)
	}
}

func TestSourceSizeHonoursCancel(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "f"), []byte("x"), 0o644)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := SourceSize(ctx, []string{dir}); err == nil {
		t.Error("cancelled scan returned no error")
	}
}
