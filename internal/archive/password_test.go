package archive

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"zmux/internal/tools"
)

// without hides the named tools from the registry.
func without(hidden ...string) *Registry {
	return &Registry{Finder: tools.NewFinderWith(func(n string) (string, error) {
		for _, h := range hidden {
			if n == h {
				return "", exec.ErrNotFound
			}
		}
		return exec.LookPath(n)
	})}
}

func protected(t *testing.T, r *Registry, f Format, pw string) string {
	t.Helper()
	dir := fixtureTree(t)
	out, err := r.Create(context.Background(), CreateOpts{
		Sources: []string{filepath.Join(dir, "src")}, DestDir: t.TempDir(), Name: "sec", Format: f, Password: pw,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	return out
}

func TestProtectedRoundTrip(t *testing.T) {
	needTool(t, "7z")
	for _, f := range []Format{SevenZ, Zip} {
		f := f
		t.Run(string(f), func(t *testing.T) {
			r := newReg()
			out := protected(t, r, f, "s3cret")
			ctx := context.Background()

			// 7z encrypts file names too, so listing already needs the password.
			if f == SevenZ {
				if _, err := r.List(ctx, out, f, 100); !errors.Is(err, ErrPasswordRequired) {
					t.Fatalf("list without password: %v", err)
				}
				if _, err := r.ListPassword(ctx, out, f, 100, "nope"); !errors.Is(err, ErrBadPassword) {
					t.Fatalf("list wrong password: %v", err)
				}
				res, err := r.ListPassword(ctx, out, f, 100, "s3cret")
				if err != nil || !hasPath(res.Entries, "src/sub/b.txt") {
					t.Fatalf("list right password: %+v %v", res, err)
				}
			}

			if _, err := r.Extract(ctx, out, f); !errors.Is(err, ErrPasswordRequired) {
				t.Fatalf("extract without password: %v", err)
			}
			if _, err := r.ExtractPassword(ctx, out, f, "nope"); !errors.Is(err, ErrBadPassword) {
				t.Fatalf("extract wrong password: %v", err)
			}
			if es, _ := filepath.Glob(filepath.Join(filepath.Dir(out), "sec*")); len(es) != 1 {
				t.Fatalf("failed extractions left output behind: %v", es)
			}
			dir, err := r.ExtractPassword(ctx, out, f, "s3cret")
			if err != nil {
				t.Fatal(err)
			}
			b, err := os.ReadFile(filepath.Join(dir, "src", "sub", "b.txt"))
			if err != nil || string(b) != "world" {
				t.Fatalf("content %q %v", b, err)
			}
		})
	}
}

func TestPasswordNotOnCommandLine(t *testing.T) {
	needTool(t, "7z")
	r := newReg()
	if w := r.PasswordWarning(Zip, OpCreate); w != "" {
		t.Errorf("7z available, got warning %q", w)
	}
	b, _ := r.resolve(Zip, OpCreate, true)
	if b.Kind != "7z" || stdinFor(b, "pw", true) != "pw\npw\n" {
		t.Errorf("backend %+v", b)
	}
}

func TestZipFallbackWithoutSevenZip(t *testing.T) {
	needTool(t, "zip", "unzip", "7z")
	r := without("7z", "7za", "7zz", "7zr")
	if w := r.PasswordWarning(Zip, OpCreate); !strings.Contains(w, "command line") {
		t.Fatalf("warning = %q", w)
	}
	out := protected(t, r, Zip, "s3cret")
	ctx := context.Background()
	if _, err := r.Extract(ctx, out, Zip); !errors.Is(err, ErrPasswordRequired) {
		t.Fatalf("no password: %v", err)
	}
	if _, err := r.ExtractPassword(ctx, out, Zip, "nope"); !errors.Is(err, ErrBadPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	if _, err := r.ExtractPassword(ctx, out, Zip, "s3cret"); err != nil {
		t.Fatal(err)
	}
}

func TestPasswordRejectedForUnsupportedFormat(t *testing.T) {
	needTool(t, "tar")
	_, err := newReg().Create(context.Background(), CreateOpts{
		Sources: []string{t.TempDir()}, DestDir: t.TempDir(), Name: "x", Format: Tar, Password: "pw",
	})
	if err == nil || !strings.Contains(err.Error(), "cannot be password protected") {
		t.Fatalf("err = %v", err)
	}
}

func TestRedact(t *testing.T) {
	err := redact(&ToolError{Tool: "t", Err: errors.New("x"), Stderr: "bad pw hunter2 here"}, "hunter2")
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("password leaked: %v", err)
	}
}

func TestZipEncrypted(t *testing.T) {
	needTool(t, "7z")
	r := newReg()
	if !ZipEncrypted(protected(t, r, Zip, "pw")) {
		t.Error("protected zip not detected")
	}
	dir := fixtureTree(t)
	out, err := r.Create(context.Background(), CreateOpts{Sources: []string{filepath.Join(dir, "src")}, DestDir: t.TempDir(), Name: "plain", Format: Zip})
	if err != nil {
		t.Skip("cannot create plain zip:", err)
	}
	if ZipEncrypted(out) {
		t.Error("plain zip reported encrypted")
	}
}
