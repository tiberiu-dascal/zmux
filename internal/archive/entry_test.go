package archive

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

var awkward = []string{"a.txt", "docs/x.txt", "docs/sub/y.txt", "[x]*.txt", "-dash.txt", "sp ace.txt", "xa.txt"}

func awkwardTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range awkward {
		p := filepath.Join(dir, "src", n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(n), 0o644)
	}
	return filepath.Join(dir, "src")
}

func listAll(t *testing.T, root string) map[string]bool {
	t.Helper()
	got := map[string]bool{}
	filepath.Walk(root, func(p string, i os.FileInfo, err error) error {
		if err == nil && !i.IsDir() {
			rel, _ := filepath.Rel(root, p)
			got[rel] = true
		}
		return nil
	})
	return got
}

func TestExtractEntry(t *testing.T) {
	type mk struct {
		tool   string
		format Format
		build  func(t *testing.T, src string) string
		via    string
	}
	cases := []mk{
		{"tar", TarGz, func(t *testing.T, src string) string {
			needTool(t, "tar", "gzip")
			sh(t, src, "tar", "-czf", "../a.tar.gz", "--", "a.txt", "docs", "[x]*.txt", "./-dash.txt", "sp ace.txt", "xa.txt")
			return filepath.Join(filepath.Dir(src), "a.tar.gz")
		}, "tar"},
		{"bsdtar", TarGz, nil, "bsdtar"},
		{"unzip", Zip, func(t *testing.T, src string) string {
			needTool(t, "zip", "unzip")
			sh(t, src, "zip", "-qr", "../a.zip", ".")
			return filepath.Join(filepath.Dir(src), "a.zip")
		}, "unzip"},
		{"7z", SevenZ, func(t *testing.T, src string) string {
			needTool(t, "7z")
			sh(t, src, "7z", "a", "-bd", "../a.7z", "*")
			return filepath.Join(filepath.Dir(src), "a.7z")
		}, "7z"},
	}
	for _, c := range cases {
		c := c
		t.Run(c.tool, func(t *testing.T) {
			needTool(t, c.via)
			src := awkwardTree(t)
			var arch string
			if c.build != nil {
				arch = c.build(t, src)
			} else {
				needTool(t, "tar", "gzip")
				sh(t, src, "tar", "-czf", "../a.tar.gz", "a.txt", "docs", "[x]*.txt", "./-dash.txt", "sp ace.txt", "xa.txt")
				arch = filepath.Join(filepath.Dir(src), "a.tar.gz")
			}
			r := only(c.via)
			ctx := context.Background()

			// names as listed by this archive's tool
			res, err := r.List(ctx, arch, c.format, 100)
			if err != nil {
				t.Fatal(err)
			}
			find := func(base string) string {
				for _, e := range res.Entries {
					if filepath.Base(e.Path) == base && !e.IsDir {
						return e.Path
					}
				}
				t.Fatalf("%s not listed: %+v", base, res.Entries)
				return ""
			}

			out, err := r.ExtractEntry(ctx, arch, c.format, "", find("[x]*.txt"))
			if err != nil {
				t.Fatalf("literal entry: %v", err)
			}
			got := listAll(t, out)
			if len(got) != 1 {
				t.Errorf("wildcard name extracted %v", got)
			}

			out, err = r.ExtractEntry(ctx, arch, c.format, "", find("sp ace.txt"))
			if err != nil || len(listAll(t, out)) != 1 {
				t.Errorf("space name: %v %v", err, listAll(t, out))
			}

			out, err = r.ExtractEntry(ctx, arch, c.format, "", find("x.txt"))
			if err != nil || len(listAll(t, out)) != 1 {
				t.Errorf("x.txt: %v %v", err, listAll(t, out))
			}

			out, err = r.ExtractEntry(ctx, arch, c.format, "", find("-dash.txt"))
			if err != nil || len(listAll(t, out)) != 1 {
				t.Errorf("dash name: %v %v", err, listAll(t, out))
			}

			// folder subtree
			dir := filepath.Dir(find("y.txt"))
			out, err = r.ExtractEntry(ctx, arch, c.format, "", dir[:len(dir)-len("/sub")])
			if err != nil {
				t.Fatalf("folder: %v", err)
			}
			got = listAll(t, out)
			if len(got) != 2 {
				t.Errorf("folder extracted %v", got)
			}
		})
	}
}

func TestExtractEntryErrors(t *testing.T) {
	needTool(t, "tar", "gzip")
	src := awkwardTree(t)
	sh(t, src, "tar", "-czf", "../a.tar.gz", "a.txt")
	arch := filepath.Join(filepath.Dir(src), "a.tar.gz")
	r := newReg()
	if _, err := r.ExtractEntry(context.Background(), arch, TarGz, "", "../etc"); err == nil {
		t.Error("unsafe entry accepted")
	}
	if _, err := r.ExtractEntry(context.Background(), arch, TarGz, "", "missing.txt"); err == nil {
		t.Error("missing entry reported success")
	}
	if ents, _ := filepath.Glob(filepath.Join(filepath.Dir(arch), "a*")); len(ents) != 1 {
		t.Errorf("leftovers: %v", ents)
	}
}

func TestExtractEntryRar(t *testing.T) {
	sample, _ := filepath.Abs("testdata/sample.rar")
	for _, tool := range []string{"unrar", "7z", "bsdtar"} {
		tool := tool
		t.Run(tool, func(t *testing.T) {
			needTool(t, tool)
			if tool == "unrar" && isUnrarFree(tool) {
				t.Skip("unrar-free is not supported")
			}
			cp := filepath.Join(t.TempDir(), "s.rar")
			data, _ := os.ReadFile(sample)
			os.WriteFile(cp, data, 0o644)
			r := only(tool)
			out, err := r.ExtractEntry(context.Background(), cp, Rar, "", "sub/b.txt")
			if err != nil {
				t.Fatal(err)
			}
			if got := listAll(t, out); len(got) != 1 || !got["sub/b.txt"] {
				t.Errorf("file: %v", got)
			}
			out, err = r.ExtractEntry(context.Background(), cp, Rar, "", "sub")
			if err != nil {
				t.Fatal(err)
			}
			if got := listAll(t, out); len(got) != 1 || !got["sub/b.txt"] {
				t.Errorf("folder: %v", got)
			}
		})
	}
}

func TestExtractEntryProtected(t *testing.T) {
	needTool(t, "7z")
	for _, f := range []Format{SevenZ, Zip} {
		f := f
		t.Run(string(f), func(t *testing.T) {
			r := newReg()
			arch := protected(t, r, f, "pw")
			ctx := context.Background()
			if _, err := r.ExtractEntry(ctx, arch, f, "wrong", "src/a.txt"); err == nil {
				t.Fatal("wrong password accepted")
			}
			out, err := r.ExtractEntry(ctx, arch, f, "pw", "src/a.txt")
			if err != nil {
				t.Fatal(err)
			}
			if b, _ := os.ReadFile(filepath.Join(out, "src", "a.txt")); string(b) != "hello" {
				t.Errorf("content %q", b)
			}
		})
	}
}

// A source that is a symlink to a folder must be archived with its contents,
// not as a bare link.
func TestCreateFollowsSymlinkedSourceFolder(t *testing.T) {
	needTool(t, "tar", "gzip", "zip", "7z")
	dir := t.TempDir()
	real := filepath.Join(dir, "elsewhere", "real")
	if err := os.MkdirAll(filepath.Join(real, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(real, "sub", "f.txt"), []byte("data"), 0o644)
	os.Symlink("sub/f.txt", filepath.Join(real, "inner-link"))
	work := filepath.Join(dir, "work")
	os.Mkdir(work, 0o755)
	os.WriteFile(filepath.Join(work, "plain.txt"), []byte("p"), 0o644)
	link := filepath.Join(work, "lnk")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	{
		r := NewRegistry(nil)
		for _, f := range []Format{Tar, TarGz, Zip, SevenZ} {
			f := f
			t.Run(string(f), func(t *testing.T) {
				out := t.TempDir()
				path, err := r.Create(context.Background(), CreateOpts{
					Sources: []string{link, filepath.Join(work, "plain.txt")},
					DestDir: out, Name: "x", Format: f,
				})
				if err != nil {
					t.Fatal(err)
				}
				res, err := r.List(context.Background(), path, f, 100)
				if err != nil {
					t.Fatal(err)
				}
				if !hasPath(res.Entries, "lnk/sub/f.txt") || !hasPath(res.Entries, "plain.txt") {
					t.Fatalf("entries: %+v", res.Entries)
				}
				if hasPath(res.Entries, "real/sub/f.txt") {
					t.Error("archive should use the link's name")
				}
			})
		}
	}
}

func TestCreateRejectsDestinationInsideLinkTarget(t *testing.T) {
	needTool(t, "tar", "gzip")
	dir := t.TempDir()
	real := filepath.Join(dir, "real")
	os.Mkdir(real, 0o755)
	link := filepath.Join(dir, "lnk")
	os.Symlink(real, link)
	_, err := NewRegistry(nil).Create(context.Background(), CreateOpts{
		Sources: []string{link}, DestDir: real, Name: "x", Format: TarGz,
	})
	if err == nil {
		t.Fatal("expected an error")
	}
}
