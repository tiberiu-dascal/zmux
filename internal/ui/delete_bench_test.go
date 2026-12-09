package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"zmux/internal/fs"
)

// makeTree creates a folder with n small files under dir and returns it.
func makeTree(b *testing.B, dir string, n int) string {
	b.Helper()
	root := filepath.Join(dir, "tree")
	for i := 0; i < n; i++ {
		d := filepath.Join(root, fmt.Sprintf("d%02d", i%50))
		if err := os.MkdirAll(d, 0o755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, fmt.Sprintf("f%05d.txt", i)), make([]byte, 1024), 0o644); err != nil {
			b.Fatal(err)
		}
	}
	return root
}

// BenchmarkDeleteTree measures the d key on a 2,000-file folder.
func BenchmarkDeleteTree(b *testing.B) {
	base := b.TempDir()
	b.Setenv("XDG_DATA_HOME", filepath.Join(base, "data"))
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		root := makeTree(b, filepath.Join(base, fmt.Sprint("run", i)), 2000)
		b.StartTimer()
		if _, err := fs.Trash(context.Background(), []string{root}); err != nil {
			b.Fatal(err)
		}
	}
}
