package archive

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// appendFixture creates files a.txt and b/c.txt in a folder and returns it.
func appendFixture(t *testing.T) string {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "b"), 0o755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644)
	os.WriteFile(filepath.Join(dir, "b", "c.txt"), []byte("c"), 0o644)
	os.WriteFile(filepath.Join(dir, "new.txt"), []byte("new"), 0o644)
	return dir
}

func rootNames(t *testing.T, path string) []string {
	f, _ := FormatFromName(path)
	res, err := newReg().List(context.Background(), path, f, 1000)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range res.Entries {
		out = append(out, strings.TrimSuffix(strings.TrimPrefix(e.Path, "./"), "/"))
	}
	sort.Strings(out)
	return out
}

func TestAppendFormats(t *testing.T) {
	for _, c := range []struct {
		f    Format
		need []string
	}{{Zip, []string{"zip"}}, {SevenZ, []string{"7z"}}, {Tar, []string{"tar"}},
		{TarGz, []string{"tar", "gzip"}}, {TarBz2, []string{"tar", "bzip2"}},
		{TarXz, []string{"tar", "xz"}}, {TarZst, []string{"tar", "zstd"}}} {
		t.Run(string(c.f), func(t *testing.T) {
			for _, n := range c.need {
				needTool(t, n)
			}
			dir := appendFixture(t)
			reg := newReg()
			ctx := context.Background()
			out, err := reg.Create(ctx, CreateOpts{Sources: []string{filepath.Join(dir, "a.txt")}, DestDir: dir, Name: "t", Format: c.f})
			if err != nil {
				t.Fatal(err)
			}
			var added []string
			err = reg.Append(ctx, AppendOpts{Target: out,
				Sources: []string{filepath.Join(dir, "new.txt"), filepath.Join(dir, "b")},
				OnEntry: func(p string) { added = append(added, p) }})
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Join(rootNames(t, out), ",")
			for _, want := range []string{"a.txt", "new.txt", "b/c.txt"} {
				if !strings.Contains(got, want) {
					t.Errorf("%s missing from %s", want, got)
				}
			}
			if len(added) == 0 {
				t.Error("no entries reported")
			}
			if left, _ := filepath.Glob(filepath.Join(dir, ".zmux-*")); len(left) > 0 {
				t.Errorf("temp files left: %v", left)
			}
		})
	}
}

func TestAppendReplacesZipEntry(t *testing.T) {
	needTool(t, "zip")
	dir := appendFixture(t)
	reg := newReg()
	ctx := context.Background()
	out, _ := reg.Create(ctx, CreateOpts{Sources: []string{filepath.Join(dir, "a.txt")}, DestDir: dir, Name: "t", Format: Zip})
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("changed"), 0o644)
	if err := reg.Append(ctx, AppendOpts{Target: out, Sources: []string{filepath.Join(dir, "a.txt")}}); err != nil {
		t.Fatal(err)
	}
	if n := rootNames(t, out); len(n) != 1 || n[0] != "a.txt" {
		t.Fatalf("entries = %v, want one a.txt", n)
	}
	x := t.TempDir()
	if _, err := reg.Extract(ctx, out, Zip); err != nil {
		t.Fatal(err)
	}
	_ = x
}

func TestAppendFailureLeavesArchiveUntouched(t *testing.T) {
	needTool(t, "zip")
	dir := appendFixture(t)
	reg := newReg()
	out, _ := reg.Create(context.Background(), CreateOpts{Sources: []string{filepath.Join(dir, "a.txt")}, DestDir: dir, Name: "t", Format: Zip})
	before, _ := os.ReadFile(out)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := reg.Append(ctx, AppendOpts{Target: out, Sources: []string{filepath.Join(dir, "new.txt")}})
	if err == nil {
		t.Fatal("expected an error")
	}
	after, _ := os.ReadFile(out)
	if string(before) != string(after) {
		t.Error("archive changed")
	}
	if left, _ := filepath.Glob(filepath.Join(dir, ".zmux-*")); len(left) > 0 {
		t.Errorf("temp files left: %v", left)
	}
}

func TestAppendRefusals(t *testing.T) {
	dir := appendFixture(t)
	reg := newReg()
	ctx := context.Background()
	rar := filepath.Join(dir, "x.rar")
	os.WriteFile(rar, []byte("x"), 0o644)
	if err := reg.Append(ctx, AppendOpts{Target: rar, Sources: []string{filepath.Join(dir, "a.txt")}}); err == nil || !strings.Contains(err.Error(), "rar") {
		t.Errorf("rar: err = %v", err)
	}
	gz := filepath.Join(dir, "x.gz")
	os.WriteFile(gz, []byte("x"), 0o644)
	if err := reg.Append(ctx, AppendOpts{Target: gz, Sources: []string{filepath.Join(dir, "a.txt")}}); err == nil {
		t.Error("gz accepted")
	}
	zp := filepath.Join(dir, "x.zip")
	os.WriteFile(zp, []byte("x"), 0o644)
	if err := reg.Append(ctx, AppendOpts{Target: zp, Sources: []string{zp}}); err == nil || !strings.Contains(err.Error(), "itself") {
		t.Errorf("self: err = %v", err)
	}
	if err := reg.Append(ctx, AppendOpts{Target: zp, Sources: []string{dir}}); err == nil || !strings.Contains(err.Error(), "inside") {
		t.Errorf("inside source: err = %v", err)
	}
}

func TestAppendEncryptedZip(t *testing.T) {
	needTool(t, "zip")
	needTool(t, "unzip")
	dir := appendFixture(t)
	reg := newReg()
	ctx := context.Background()
	out, err := reg.Create(ctx, CreateOpts{Sources: []string{filepath.Join(dir, "a.txt")}, DestDir: dir, Name: "t", Format: Zip, Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	src := []string{filepath.Join(dir, "new.txt")}
	before, _ := os.ReadFile(out)
	if err := reg.Append(ctx, AppendOpts{Target: out, Sources: src, Password: "wrong"}); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("wrong password: err = %v", err)
	}
	if after, _ := os.ReadFile(out); string(after) != string(before) {
		t.Error("archive changed on wrong password")
	}
	if err := reg.Append(ctx, AppendOpts{Target: out, Sources: src, Password: "secret"}); err != nil {
		t.Fatal(err)
	}
	if err := runGroup(ctx, "", nil, "7z", "t", "-psecret", out); err != nil {
		t.Errorf("archive does not test clean with the password: %v", err)
	}
}

func TestRootConflicts(t *testing.T) {
	needTool(t, "zip")
	dir := appendFixture(t)
	reg := newReg()
	out, _ := reg.Create(context.Background(), CreateOpts{Sources: []string{filepath.Join(dir, "a.txt"), filepath.Join(dir, "b")}, DestDir: dir, Name: "t", Format: Zip})
	got, err := reg.RootConflicts(context.Background(), out, []string{"a.txt", "b", "new.txt"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "a.txt,b" {
		t.Errorf("conflicts = %v", got)
	}
}

func TestAppendEncryptedSevenZip(t *testing.T) {
	needTool(t, "7z")
	dir := appendFixture(t)
	reg := newReg()
	ctx := context.Background()
	out, err := reg.Create(ctx, CreateOpts{Sources: []string{filepath.Join(dir, "a.txt")}, DestDir: dir, Name: "t", Format: SevenZ, Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	src := []string{filepath.Join(dir, "new.txt")}
	if _, err := reg.RootConflicts(ctx, out, []string{"a.txt"}, ""); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("no password: err = %v", err)
	}
	if err := reg.Append(ctx, AppendOpts{Target: out, Sources: src, Password: "wrong"}); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("wrong password: err = %v", err)
	}
	if err := reg.Append(ctx, AppendOpts{Target: out, Sources: src, Password: "secret"}); err != nil {
		t.Fatal(err)
	}
	got, err := reg.RootConflicts(ctx, out, []string{"a.txt", "new.txt"}, "secret")
	if err != nil || len(got) != 2 {
		t.Fatalf("conflicts = %v, err = %v", got, err)
	}
}
