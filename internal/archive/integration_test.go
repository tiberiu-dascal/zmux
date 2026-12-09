package archive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// only returns a registry that can see just the named tools (plus the
// compressors a tar needs), so a specific backend is exercised.
func only(names ...string) *Registry {
	hidden := []string{"tar", "unzip", "zip", "7z", "7za", "7zz", "7zr", "bsdtar", "unrar"}
	var h []string
outer:
	for _, n := range hidden {
		for _, k := range names {
			if n == k {
				continue outer
			}
		}
		h = append(h, n)
	}
	return without(h...)
}

func TestRarWithEachBackend(t *testing.T) {
	for _, tool := range []string{"unrar", "7z", "bsdtar"} {
		tool := tool
		t.Run(tool, func(t *testing.T) {
			needTool(t, tool)
			if tool == "unrar" && isUnrarFree(tool) {
				t.Skip("unrar-free is not supported")
			}
			r := only(tool)
			sample, _ := filepath.Abs("testdata/sample.rar")
			if f, ok := r.Detect(sample); !ok || f != Rar {
				t.Fatalf("detect = %q %v", f, ok)
			}
			res, err := r.List(context.Background(), sample, Rar, 100)
			if err != nil || !hasPath(res.Entries, "a.txt") || !hasPath(res.Entries, "sub/b.txt") {
				t.Fatalf("list: %+v %v", res, err)
			}
			work := t.TempDir()
			cp := filepath.Join(work, "sample.rar")
			data, _ := os.ReadFile(sample)
			os.WriteFile(cp, data, 0o644)
			dir, err := r.Extract(context.Background(), cp, Rar)
			if err != nil {
				t.Fatal(err)
			}
			if b, err := os.ReadFile(filepath.Join(dir, "sub", "b.txt")); err != nil || string(b) != "world" {
				t.Fatalf("content %q %v", b, err)
			}
		})
	}
}

func TestZstdFormats(t *testing.T) {
	needTool(t, "zstd", "tar")
	dir := fixtureTree(t)
	r := newReg()

	sh(t, dir, "tar", "--zstd", "-cf", "x.tar.zst", "src")
	if f, ok := r.Detect(filepath.Join(dir, "x.tar.zst")); !ok || f != TarZst {
		t.Fatalf("detect tar.zst = %q %v", f, ok)
	}
	res, err := r.List(context.Background(), filepath.Join(dir, "x.tar.zst"), TarZst, 100)
	if err != nil || !hasPath(res.Entries, "src/sub/b.txt") {
		t.Fatalf("list tar.zst: %+v %v", res, err)
	}
	out, err := r.Extract(context.Background(), filepath.Join(dir, "x.tar.zst"), TarZst)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(out, "src", "a.txt")); err != nil || string(b) != "hello" {
		t.Fatalf("tar.zst content %q %v", b, err)
	}

	sh(t, dir, "zstd", "-q", "src/a.txt")
	f, ok := r.Detect(filepath.Join(dir, "src", "a.txt.zst"))
	if !ok || f != Zst {
		t.Fatalf("detect .zst = %q %v", f, ok)
	}
	out, err = r.Extract(context.Background(), filepath.Join(dir, "src", "a.txt.zst"), Zst)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(out, "a.txt")); err != nil || string(b) != "hello" {
		t.Fatalf(".zst content %q %v", b, err)
	}
}

func TestBsdtarBackend(t *testing.T) {
	needTool(t, "bsdtar", "tar", "gzip", "zip", "7z")
	dir := fixtureTree(t)
	sh(t, dir, "tar", "-cf", "p.tar", "src")
	sh(t, dir, "tar", "-czf", "p.tar.gz", "src")
	sh(t, dir, "zip", "-qr", "p.zip", "src")
	sh(t, dir, "7z", "a", "-bd", "p.7z", "src")
	r := only("bsdtar")
	for name, f := range map[string]Format{"p.tar": Tar, "p.tar.gz": TarGz, "p.zip": Zip, "p.7z": SevenZ} {
		name, f := name, f
		t.Run(name, func(t *testing.T) {
			b, err := r.Resolve(f, OpList)
			if err != nil || b.Kind != "bsdtar" {
				t.Fatalf("backend %+v %v", b, err)
			}
			path := filepath.Join(dir, name)
			res, err := r.List(context.Background(), path, f, 100)
			if err != nil || !hasPath(res.Entries, "src/sub/b.txt") {
				t.Fatalf("list: %+v %v", res, err)
			}
			out, err := r.Extract(context.Background(), path, f)
			if err != nil {
				t.Fatal(err)
			}
			if b, err := os.ReadFile(filepath.Join(out, "src", "sub", "b.txt")); err != nil || string(b) != "world" {
				t.Fatalf("content %q %v", b, err)
			}
		})
	}
}

func TestUnrarFreeIsNotUsed(t *testing.T) {
	needTool(t, "unrar-free")
	// Only meaningful when the unrar on PATH is unrar-free (no nonfree installed).
	if !isUnrarFree("unrar") {
		t.Skip("unrar on PATH is not unrar-free")
	}
	r := only("unrar")
	if _, err := r.Resolve(Rar, OpList); err == nil {
		t.Fatal("unrar-free must not be selected for rar")
	}
}
