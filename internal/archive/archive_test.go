package archive

import (
	"archive/tar"
	"archive/zip"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func newReg() *Registry { return NewRegistry(nil) }

func needTool(t *testing.T, names ...string) {
	t.Helper()
	for _, n := range names {
		if _, err := exec.LookPath(n); err != nil {
			t.Skipf("%s not installed", n)
		}
	}
}

func sh(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s %v: %v\n%s", name, args, err, out)
	}
}

// fixtureTree creates dir/src with a nested file and returns dir.
func fixtureTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "src", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(dir, "src", "a.txt"), []byte("hello"), 0o644)
	os.WriteFile(filepath.Join(dir, "src", "sub", "b.txt"), []byte("world"), 0o644)
	return dir
}

func TestDetectFormats(t *testing.T) {
	needTool(t, "tar", "gzip", "bzip2", "xz", "zip")
	dir := fixtureTree(t)
	sh(t, dir, "tar", "-cf", "plain.tar", "src")
	sh(t, dir, "tar", "-czf", "x.tar.gz", "src")
	sh(t, dir, "tar", "-cjf", "x.tar.bz2", "src")
	sh(t, dir, "tar", "-cJf", "x.tar.xz", "src")
	sh(t, dir, "zip", "-qr", "x.zip", "src")
	sh(t, dir, "gzip", "-k", "src/a.txt")
	if _, err := exec.LookPath("7z"); err == nil {
		sh(t, dir, "7z", "a", "-bd", "x.7z", "src")
	}
	if _, err := exec.LookPath("zstd"); err == nil {
		sh(t, dir, "tar", "--zstd", "-cf", "x.tar.zst", "src")
	}
	// Misnamed: zip content, .bin name.
	sh(t, dir, "cp", "x.zip", "data.bin")
	// Compressed tar without a helpful extension.
	sh(t, dir, "cp", "x.tar.gz", "noext")
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("just text"), 0o644)

	cases := map[string]Format{
		"plain.tar": Tar, "x.tar.gz": TarGz, "x.tar.bz2": TarBz2, "x.tar.xz": TarXz,
		"x.zip": Zip, "src/a.txt.gz": Gz, "data.bin": Zip, "noext": TarGz,
	}
	if _, err := os.Stat(filepath.Join(dir, "x.7z")); err == nil {
		cases["x.7z"] = SevenZ
	}
	if _, err := os.Stat(filepath.Join(dir, "x.tar.zst")); err == nil {
		cases["x.tar.zst"] = TarZst
	}
	r := newReg()
	for name, want := range cases {
		got, ok := r.Detect(filepath.Join(dir, name))
		if !ok || got != want {
			t.Errorf("Detect(%s) = %q,%v want %q", name, got, ok, want)
		}
	}
	if f, ok := r.Detect(filepath.Join(dir, "notes.txt")); ok {
		t.Errorf("text file detected as %q", f)
	}
}

func TestDetectRarSignatureAndExtensionFallback(t *testing.T) {
	dir := t.TempDir()
	rar := filepath.Join(dir, "r.dat")
	os.WriteFile(rar, []byte("Rar!\x1a\x07\x00rest"), 0o644)
	if f, ok := newReg().Detect(rar); !ok || f != Rar {
		t.Errorf("rar: %q %v", f, ok)
	}
	// Truncated/odd content with a .tar name falls back to the extension.
	odd := filepath.Join(dir, "weird.tar")
	os.WriteFile(odd, []byte("not really"), 0o644)
	if f, ok := newReg().Detect(odd); !ok || f != Tar {
		t.Errorf("ext fallback: %q %v", f, ok)
	}
	// Names alone never make a file an archive unless it is plain .tar.
	zipName := filepath.Join(dir, "fake.zip")
	os.WriteFile(zipName, []byte("not a zip"), 0o644)
	if f, ok := newReg().Detect(zipName); ok {
		t.Errorf("fake.zip detected as %q", f)
	}
}

func TestDetectReadsBoundedPrefix(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "big")
	fh, _ := os.Create(p)
	fh.Truncate(8 << 30) // sparse 8 GiB file
	fh.Close()
	start := time.Now()
	newReg().Detect(p)
	if time.Since(start) > 2*time.Second {
		t.Fatal("detection took too long on a large file")
	}
}

func TestStripExt(t *testing.T) {
	for in, want := range map[string]string{
		"a.tar.zst": "a", "a.tgz": "a", "a.zip": "a", "plain": "plain", "a.b.tar.gz": "a.b", ".zip": ".zip",
	} {
		if got := StripAllExt(in); got != want {
			t.Errorf("StripAllExt(%q) = %q want %q", in, got, want)
		}
	}
}

func TestUniqueDir(t *testing.T) {
	dir := t.TempDir()
	mk := func(names ...string) {
		for _, n := range names {
			os.Mkdir(filepath.Join(dir, n), 0o755)
		}
	}
	got, err := UniqueDir(dir, "a")
	if err != nil || filepath.Base(got) != "a" {
		t.Fatalf("first: %q %v", got, err)
	}
	got, _ = UniqueDir(dir, "a")
	if filepath.Base(got) != "a_1" {
		t.Fatalf("collision: %q", got)
	}
	mk("a_3")
	got, _ = UniqueDir(dir, "a")
	if filepath.Base(got) != "a_4" {
		t.Fatalf("gap: %q", got)
	}
	// a_N siblings do not matter when the base is free.
	mk("b_7")
	got, _ = UniqueDir(dir, "b")
	if filepath.Base(got) != "b" {
		t.Fatalf("free base: %q", got)
	}
}

func TestUnsafeEntry(t *testing.T) {
	for p, want := range map[string]bool{
		"a/b": false, "a/../b": true, "../x": true, "/etc/passwd": true, "a..b/c": false, "..\\x": true,
	} {
		if UnsafeEntry(p) != want {
			t.Errorf("UnsafeEntry(%q) != %v", p, want)
		}
	}
}

func TestParsers(t *testing.T) {
	collect := func(parse func(r *strings.Reader, e emitFunc) error, in string) []Entry {
		var out []Entry
		parse(strings.NewReader(in), func(e Entry) bool { out = append(out, e); return true })
		return out
	}
	gnu := collect(func(r *strings.Reader, e emitFunc) error { return parseGNUTar(r, e) }, `drwxr-xr-x me/me 0 2026-12-09 10:30 d/
lrwxrwxrwx me/me 0 2026-12-09 10:30 d/l -> a.txt
-rw-r--r-- me/me 1234 2026-12-09 10:30 d/with space.txt
`)
	if len(gnu) != 3 || !gnu[0].IsDir || gnu[1].Link != "a.txt" || gnu[1].Path != "d/l" || gnu[2].Path != "d/with space.txt" || gnu[2].Size != 1234 {
		t.Errorf("gnu: %+v", gnu)
	}
	bsd := collect(func(r *strings.Reader, e emitFunc) error { return parseBSDTar(r, e) },
		"-rw-r--r--  0 me     staff     42 Dec  9 10:30 dir/file name\n")
	if len(bsd) != 1 || bsd[0].Path != "dir/file name" || bsd[0].Size != 42 {
		t.Errorf("bsd: %+v", bsd)
	}
	zi := collect(func(r *strings.Reader, e emitFunc) error { return parseZipInfo(r, e) }, `Archive:  z.zip
Zip file size: 436 bytes, number of entries: 2
drwxr-xr-x  3.0 unx        0 bx        0 stor 26-Dec-09 10:30 d/
-rw-r--r--  3.0 unx        3 tx        3 stor 26-Dec-09 10:30 d/a b.txt
2 files, 3 bytes uncompressed, 3 bytes compressed:  0.0%
`)
	if len(zi) != 2 || !zi[0].IsDir || zi[1].Path != "d/a b.txt" || zi[1].Size != 3 || zi[1].ModTime.Year() != 2026 {
		t.Errorf("zipinfo: %+v", zi)
	}
	sz := collect(func(r *strings.Reader, e emitFunc) error { return parse7z(r, e) }, `7-Zip 23.01

Listing archive: z.zip

--
Path = z.zip
Type = zip

----------
Path = d
Folder = +
Size = 0
Modified = 2026-12-09 10:30:59
Attributes = D drwxr-xr-x

Path = d/a.txt
Folder = -
Size = 3
Attributes = A -rw-r--r--
`)
	if len(sz) != 2 || !sz[0].IsDir || sz[1].Path != "d/a.txt" || sz[1].Size != 3 || sz[1].Mode != "-rw-r--r--" {
		t.Errorf("7z: %+v", sz)
	}
	// Unparseable lines degrade to path-only entries.
	odd := collect(func(r *strings.Reader, e emitFunc) error { return parseGNUTar(r, e) }, "weird line\n")
	if len(odd) != 1 || odd[0].Path != "weird line" {
		t.Errorf("fallback: %+v", odd)
	}
}

func TestListTruncatesAndFailsCleanly(t *testing.T) {
	needTool(t, "tar")
	dir := t.TempDir()
	for i := 0; i < 30; i++ {
		os.WriteFile(filepath.Join(dir, "f"+string(rune('a'+i%26))+string(rune('a'+i/26))), []byte("x"), 0o644)
	}
	sh(t, dir, "tar", "-cf", "/dev/null", ".") // sanity
	out := filepath.Join(t.TempDir(), "t.tar")
	sh(t, dir, "tar", "-cf", out, ".")
	r := newReg()
	res, err := r.List(context.Background(), out, Tar, 5)
	if err != nil || !res.Truncated || len(res.Entries) != 5 {
		t.Fatalf("truncate: %+v %v", res, err)
	}
	bad := filepath.Join(t.TempDir(), "bad.tar")
	os.WriteFile(bad, []byte(strings.Repeat("garbage", 200)), 0o644)
	if _, err := r.List(context.Background(), bad, Tar, 100); err == nil {
		t.Fatal("expected error for corrupt archive")
	}
}

func TestRoundTripAllFormats(t *testing.T) {
	needTool(t, "tar")
	r := newReg()
	for _, f := range CreatableFormats {
		f := f
		t.Run(string(f), func(t *testing.T) {
			if !r.Available(f, OpCreate) || !r.Available(f, OpExtract) {
				t.Skipf("tools for %s unavailable", f)
			}
			dir := fixtureTree(t)
			dest := t.TempDir()
			out, err := r.Create(context.Background(), CreateOpts{
				Sources: []string{filepath.Join(dir, "src")}, DestDir: dest, Name: "pack", Format: f,
			})
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Base(out) != "pack"+f.Ext() {
				t.Fatalf("name = %s", out)
			}
			if got, ok := r.Detect(out); !ok || got != f {
				t.Fatalf("detect = %q %v", got, ok)
			}
			res, err := r.List(context.Background(), out, f, 100)
			if err != nil || !hasPath(res.Entries, "src/sub/b.txt") {
				t.Fatalf("list: %+v %v", res, err)
			}
			target, err := r.Extract(context.Background(), out, f)
			if err != nil {
				t.Fatal(err)
			}
			if filepath.Base(target) != "pack" {
				t.Fatalf("target = %s", target)
			}
			b, err := os.ReadFile(filepath.Join(target, "src", "sub", "b.txt"))
			if err != nil || string(b) != "world" {
				t.Fatalf("content: %q %v", b, err)
			}
			// Leftovers: only the archive and the extracted folder.
			ents, _ := os.ReadDir(dest)
			if len(ents) != 2 {
				t.Fatalf("unexpected files in dest: %v", ents)
			}
		})
	}
}

func hasPath(es []Entry, p string) bool {
	for _, e := range es {
		if strings.TrimSuffix(e.Path, "/") == p {
			return true
		}
	}
	return false
}

func TestCreateGuards(t *testing.T) {
	needTool(t, "tar")
	r := newReg()
	dir := fixtureTree(t)
	src := filepath.Join(dir, "src")
	if _, err := r.Create(context.Background(), CreateOpts{Sources: []string{src}, DestDir: src, Name: "x", Format: Tar}); err == nil {
		t.Error("destination inside source must be rejected")
	}
	o := CreateOpts{Sources: []string{src}, DestDir: dir, Name: "x", Format: Tar}
	if _, err := r.Create(context.Background(), o); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Create(context.Background(), o); err != ErrExists {
		t.Errorf("second create: %v, want ErrExists", err)
	}
	o.Overwrite = true
	if _, err := r.Create(context.Background(), o); err != nil {
		t.Errorf("overwrite: %v", err)
	}
}

func TestExtractRejectsTraversal(t *testing.T) {
	needTool(t, "tar", "unzip")
	r := newReg()
	dir := t.TempDir()

	zp := filepath.Join(dir, "evil.zip")
	zf, _ := os.Create(zp)
	zw := zip.NewWriter(zf)
	w, _ := zw.Create("../../escape.txt")
	w.Write([]byte("x"))
	zw.Close()
	zf.Close()

	tp := filepath.Join(dir, "evil.tar")
	tf, _ := os.Create(tp)
	tw := tar.NewWriter(tf)
	tw.WriteHeader(&tar.Header{Name: "../escape.txt", Mode: 0o644, Size: 1, Typeflag: tar.TypeReg})
	tw.Write([]byte("x"))
	tw.Close()
	tf.Close()

	for _, c := range []struct {
		p string
		f Format
	}{{zp, Zip}, {tp, Tar}} {
		_, err := r.Extract(context.Background(), c.p, c.f)
		if err == nil || !strings.Contains(err.Error(), "unsafe") {
			t.Errorf("%s: err = %v, want unsafe path error", c.p, err)
		}
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 2 {
		t.Errorf("rejected archives left files behind: %v", ents)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(dir), "escape.txt")); err == nil {
		t.Error("file escaped target")
	}
}

func TestExtractFailureCleansUp(t *testing.T) {
	needTool(t, "tar", "gzip")
	dir := t.TempDir()
	// Valid gzip magic but corrupt body, named .tar.gz.
	p := filepath.Join(dir, "bad.tar.gz")
	os.WriteFile(p, append([]byte{0x1f, 0x8b, 8, 0}, []byte(strings.Repeat("junk", 100))...), 0o644)
	if _, err := newReg().Extract(context.Background(), p, TarGz); err == nil {
		t.Fatal("expected error")
	}
	if _, err := os.Stat(filepath.Join(dir, "bad")); err == nil {
		t.Error("target folder not removed after failure")
	}
}

func TestCancelKillsProcessGroup(t *testing.T) {
	needTool(t, "sh", "sleep")
	ctx, cancel := context.WithCancel(context.Background())
	marker := filepath.Join(t.TempDir(), "m")
	done := make(chan error, 1)
	go func() {
		// The shell spawns a background child that would create marker later.
		done <- runGroup(ctx, "", nil, "sh", "-c", "(sleep 1; touch "+marker+") & wait")
	}()
	time.Sleep(200 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runGroup did not return after cancel")
	}
	time.Sleep(1500 * time.Millisecond)
	if _, err := os.Stat(marker); err == nil {
		t.Fatal("child process survived cancellation")
	}
}

func TestCancelledCreateLeavesNothing(t *testing.T) {
	needTool(t, "tar")
	dir := fixtureTree(t)
	dest := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := newReg().Create(ctx, CreateOpts{Sources: []string{filepath.Join(dir, "src")}, DestDir: dest, Name: "p", Format: TarGz})
	if err == nil {
		t.Fatal("expected cancellation error")
	}
	if ents, _ := os.ReadDir(dest); len(ents) != 0 {
		t.Fatalf("leftovers: %v", ents)
	}
}

func TestResolveMissingTool(t *testing.T) {
	r := newReg()
	r.OSIDs = []string{"debian"}
	empty := t.TempDir()
	t.Setenv("PATH", empty)
	_, err := r.Resolve(Rar, OpExtract)
	var m *MissingToolError
	if !errorsAs(err, &m) || m.Tool != "unrar" || !strings.Contains(m.Hint, "apt install unrar") {
		t.Fatalf("err = %v", err)
	}
}

func errorsAs(err error, target **MissingToolError) bool {
	m, ok := err.(*MissingToolError)
	if ok {
		*target = m
	}
	return ok
}
