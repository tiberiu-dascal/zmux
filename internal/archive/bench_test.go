package archive

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// benchTree writes a tree of nFiles small files spread over folders, plus
// nLinks relative symlinks inside it, and returns its root.
func benchTree(tb testing.TB, nFiles, nLinks int) string {
	tb.Helper()
	root := filepath.Join(tb.TempDir(), "src")
	payload := make([]byte, 1024)
	for i := range payload {
		payload[i] = byte('a' + i%26)
	}
	for i := 0; i < nFiles; i++ {
		dir := filepath.Join(root, fmt.Sprintf("d%02d", i%50))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%05d.txt", i)), payload, 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	for i := 0; i < nLinks; i++ {
		dir := filepath.Join(root, fmt.Sprintf("d%02d", i%50))
		if err := os.Symlink(fmt.Sprintf("f%05d.txt", i), filepath.Join(dir, fmt.Sprintf("l%03d", i))); err != nil {
			tb.Fatal(err)
		}
	}
	return root
}

// benchTar writes the tree under root as a tar (gzip-compressed when gz).
func benchTar(tb testing.TB, root, out string, gz bool) {
	tb.Helper()
	f, err := os.Create(out)
	if err != nil {
		tb.Fatal(err)
	}
	defer f.Close()
	var w interface{ Write([]byte) (int, error) } = f
	var gzw *gzip.Writer
	if gz {
		gzw = gzip.NewWriter(f)
		w = gzw
	}
	tw := tar.NewWriter(w)
	err = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if rel == "." {
			return nil
		}
		h, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		h.Name = filepath.ToSlash(rel)
		if info.Mode()&os.ModeSymlink != 0 {
			if h.Linkname, err = os.Readlink(p); err != nil {
				return err
			}
		}
		if info.IsDir() {
			h.Name += "/"
		}
		if err := tw.WriteHeader(h); err != nil {
			return err
		}
		if info.Mode().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			_, err = tw.Write(data)
			return err
		}
		return nil
	})
	if err != nil {
		tb.Fatal(err)
	}
	tw.Close()
	if gzw != nil {
		gzw.Close()
	}
}

// benchZip writes the tree under root as a zip archive.
func benchZip(tb testing.TB, root, out string) {
	tb.Helper()
	f, err := os.Create(out)
	if err != nil {
		tb.Fatal(err)
	}
	defer f.Close()
	zw := zip.NewWriter(f)
	err = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil || !info.Mode().IsRegular() {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		w, err := zw.Create(filepath.ToSlash(rel))
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	zw.Close()
}

// benchExtract extracts archive path once per iteration. The extracted folder
// is removed with the timer stopped so every iteration starts the same way.
func benchExtract(b *testing.B, path string, f Format) {
	b.Helper()
	r := newReg()
	if _, err := r.Resolve(f, OpExtract); err != nil {
		b.Skip(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out, err := r.Extract(context.Background(), path, f)
		if err != nil {
			b.Fatal(err)
		}
		b.StopTimer()
		os.RemoveAll(out)
		b.StartTimer()
	}
}

func BenchmarkExtractTar(b *testing.B) {
	root := benchTree(b, 2000, 50)
	p := filepath.Join(b.TempDir(), "bench.tar")
	benchTar(b, root, p, false)
	benchExtract(b, p, Tar)
}

func BenchmarkExtractTarGz(b *testing.B) {
	root := benchTree(b, 2000, 50)
	p := filepath.Join(b.TempDir(), "bench.tar.gz")
	benchTar(b, root, p, true)
	benchExtract(b, p, TarGz)
}

func BenchmarkExtractZip(b *testing.B) {
	root := benchTree(b, 2000, 0) // benchZip skips symlinks, so this archive has none
	p := filepath.Join(b.TempDir(), "bench.zip")
	benchZip(b, root, p)
	benchExtract(b, p, Zip)
}

func BenchmarkListTar(b *testing.B) {
	root := benchTree(b, 2000, 50)
	p := filepath.Join(b.TempDir(), "bench.tar")
	benchTar(b, root, p, false)
	r := newReg()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := r.List(context.Background(), p, Tar, MaxBrowseEntries); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkListTarGz(b *testing.B) {
	root := benchTree(b, 2000, 50)
	p := filepath.Join(b.TempDir(), "bench.tar.gz")
	benchTar(b, root, p, true)
	r := newReg()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := r.List(context.Background(), p, TarGz, MaxBrowseEntries); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkListZip(b *testing.B) {
	root := benchTree(b, 2000, 0)
	p := filepath.Join(b.TempDir(), "bench.zip")
	benchZip(b, root, p)
	r := newReg()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := r.List(context.Background(), p, Zip, MaxBrowseEntries); err != nil {
			b.Fatal(err)
		}
	}
}
