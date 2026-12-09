package ui

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"zmux/internal/archive"
)

// protectedFixture returns a directory holding secret.<fmt> protected by "s3cret".
func protectedFixture(t *testing.T, f archive.Format) string {
	t.Helper()
	dir := fixture(t)
	reg := archive.NewRegistry(nil)
	if _, err := exec7z(); err != nil {
		t.Skip("7z not installed")
	}
	_, err := reg.Create(context.Background(), archive.CreateOpts{
		Sources: []string{filepath.Join(dir, "src")}, DestDir: dir, Name: "secret", Format: f, Password: "s3cret",
	})
	if err != nil {
		t.Fatal(err)
	}
	return dir
}

func selectName(t *testing.T, m *Model, name string) {
	t.Helper()
	for i, e := range m.entries {
		if e.Name == name {
			m.cursor = i
			return
		}
	}
	t.Fatalf("%s not listed", name)
}

func TestExtractAsksForPasswordAndRetries(t *testing.T) {
	dir := protectedFixture(t, archive.Zip)
	m := newTestModel(t, dir, nil, nil)
	selectName(t, m, "secret.zip")
	press(m, "x")
	if m.mode != modePassword {
		t.Fatalf("mode = %v, status %q", m.mode, m.status)
	}
	typeText(m, "wrong")
	press(m, "enter")
	if m.mode != modePassword || !strings.Contains(m.pw.msg, "Incorrect password") {
		t.Fatalf("mode=%v msg=%q", m.mode, m.pw.msg)
	}
	if strings.Contains(m.View(), "wrong") {
		t.Error("typed password must be masked")
	}
	typeText(m, "s3cret")
	press(m, "enter")
	if n := ackNotice(t, m, "Extracted"); n.body != "Extracted to secret/" {
		t.Fatalf("notice=%+v", n)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "secret", "src", "a.txt")); err != nil || !strings.HasPrefix(string(b), "alpha") {
		t.Fatalf("extracted file: %q %v", b, err)
	}
}

func TestExtractGivesUpAfterThreeWrongPasswords(t *testing.T) {
	dir := protectedFixture(t, archive.SevenZ)
	m := newTestModel(t, dir, nil, nil)
	selectName(t, m, "secret.7z")
	press(m, "x")
	for i := 0; i < maxPasswordTries; i++ {
		if m.mode != modePassword {
			t.Fatalf("attempt %d: mode %v status %q", i, m.mode, m.status)
		}
		typeText(m, "bad")
		press(m, "enter")
	}
	if n := ackNotice(t, m, "Extract failed"); !n.err || !strings.Contains(n.body, "ncorrect password") {
		t.Fatalf("notice=%+v", n)
	}
	if _, err := os.Stat(filepath.Join(dir, "secret")); err == nil {
		t.Error("failed extraction left a folder behind")
	}
}

func TestPasswordPromptCancel(t *testing.T) {
	dir := protectedFixture(t, archive.Zip)
	m := newTestModel(t, dir, nil, nil)
	selectName(t, m, "secret.zip")
	press(m, "x")
	typeText(m, "abc")
	press(m, "esc")
	if m.mode != modeNormal || m.op != nil || m.pw.input.Value() != "" {
		t.Fatalf("mode=%v op=%v", m.mode, m.op)
	}
	if _, err := os.Stat(filepath.Join(dir, "secret")); err == nil {
		t.Error("cancelled extraction created a folder")
	}
}

func TestProtectedPreviewUnlocks(t *testing.T) {
	dir := protectedFixture(t, archive.SevenZ)
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	selectName(t, m, "secret.7z")
	pump(m, m.cursorChanged())
	if m.pv.kind != pvProtected {
		t.Fatalf("preview kind %v note %q", m.pv.kind, m.pv.note)
	}
	if !strings.Contains(strings.Join(m.previewContent(), "\n"), "Password protected") {
		t.Error("preview should say the archive is protected")
	}
	press(m, "enter")
	if m.mode != modePassword || m.pw.purpose != "preview" {
		t.Fatalf("mode=%v", m.mode)
	}
	typeText(m, "s3cret")
	press(m, "enter")
	if m.pv.kind != pvArchive {
		t.Fatalf("preview kind %v", m.pv.kind)
	}
	// The password does not outlive the preview.
	selectName(t, m, "notes.txt")
	pump(m, m.cursorChanged())
	if m.pvPW.pw != "" {
		t.Error("password kept after leaving the archive")
	}
}

func TestCreateProtectedArchive(t *testing.T) {
	if _, err := exec7z(); err != nil {
		t.Skip("7z not installed")
	}
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	selectName(t, m, "src")
	press(m, "a")
	press(m, "tab", "enter") // format drop-down
	for i, f := range m.cp.formats {
		if f == archive.SevenZ {
			m.cp.ddCursor = i
		}
	}
	press(m, "enter")
	// Rows for 7z: name, format, compress, dest, password, again.
	if m.cp.fields() != 6 {
		t.Fatal("password fields should appear for 7z")
	}
	press(m, "tab", "tab", "tab") // format -> compress -> dest -> password
	typeText(m, "s3cret")
	press(m, "tab")
	typeText(m, "different")
	press(m, "enter")
	if m.mode != modeCreate || !strings.Contains(m.cp.err, "do not match") {
		t.Fatalf("mode=%v err=%q", m.mode, m.cp.err)
	}
	m.cp.pw2.SetValue("s3cret")
	press(m, "enter")
	ackNotice(t, m, "Archive created")
	if _, err := archive.NewRegistry(nil).List(context.Background(), filepath.Join(dir, "src.7z"), archive.SevenZ, 10); err == nil {
		t.Error("archive is not protected")
	}
	if m.cp.pw.Value() != "" || m.cp.pw2.Value() != "" {
		t.Error("typed passwords should be cleared")
	}
}

func TestCreateHidesPasswordForTar(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	if !m.reg.Available(archive.TarGz, archive.OpCreate) {
		t.Skip("tar/gzip not installed")
	}
	selectName(t, m, "src")
	press(m, "a")
	if m.cp.fields() != 3 || strings.Contains(m.View(), "Pass:") {
		t.Error("tar.gz must not offer a password")
	}
}

func exec7z() (string, error) { return exec.LookPath("7z") }
