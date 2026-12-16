package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"zmux/internal/archive"
	"zmux/internal/config"
	"zmux/internal/keymap"
	"zmux/internal/theme"
	"zmux/internal/tools"
)

func newTestModel(t *testing.T, dir string, reg *archive.Registry, keyOverrides map[string][]string) *Model {
	t.Helper()
	if reg == nil {
		reg = archive.NewRegistry(nil)
	}
	// Trash goes to a folder of the test's own, never to the user's trash.
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	keys, warns := keymap.New(keyOverrides)
	th, _ := theme.Resolve("", nil)
	m := New(Options{StartDir: dir, Registry: reg, Keys: keys, Theme: th, Warnings: warns,
		Config: config.Config{Keys: keyOverrides}, ConfigPath: filepath.Join(t.TempDir(), "zmux", "config.toml")})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	return m
}

func key(s string) tea.KeyMsg {
	switch s {
	case "enter":
		return tea.KeyMsg{Type: tea.KeyEnter}
	case "esc":
		return tea.KeyMsg{Type: tea.KeyEsc}
	case "tab":
		return tea.KeyMsg{Type: tea.KeyTab}
	case "down":
		return tea.KeyMsg{Type: tea.KeyDown}
	case "up":
		return tea.KeyMsg{Type: tea.KeyUp}
	case "space":
		return tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
	case "ctrl+c":
		return tea.KeyMsg{Type: tea.KeyCtrlC}
	case "ctrl+o":
		return tea.KeyMsg{Type: tea.KeyCtrlO}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

// pump executes a command and feeds its results (and follow-ups) back into
// the model, skipping timer-driven spinner ticks.

func pump(m *Model, cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch v := cmd().(type) {
	case tea.BatchMsg:
		for _, c := range v {
			pump(m, c)
		}
	case debounceMsg, previewMsg, opDoneMsg, browseMsg, appendCheckMsg:
		_, next := m.Update(v)
		pump(m, next)
	}
}

func press(m *Model, keys ...string) {
	for _, k := range keys {
		_, cmd := m.Update(key(k))
		pump(m, cmd)
	}
}

// ackNotice checks that a dialog with the given title is open, then closes it.
func ackNotice(t *testing.T, m *Model, title string) notice {
	t.Helper()
	if m.mode != modeNotice || m.notice.title != title {
		t.Fatalf("mode=%v notice=%+v, want dialog %q", m.mode, m.notice, title)
	}
	n := m.notice
	press(m, "enter")
	if m.mode != modeNormal {
		t.Fatalf("dialog did not close: mode=%v", m.mode)
	}
	return n
}

func typeText(m *Model, s string) {
	for _, r := range s {
		m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
}

func run(t *testing.T, dir, name string, args ...string) {
	t.Helper()
	if _, err := exec.LookPath(name); err != nil {
		t.Skipf("%s not installed", name)
	}
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s: %v\n%s", name, err, out)
	}
}

func fixture(t *testing.T) string {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "src", "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "src", "a.txt"), []byte("alpha\nbeta\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "src", "sub", "b.txt"), []byte("b"), 0o644)
	os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("hello notes"), 0o644)
	return dir
}

func cursorName(m *Model) string {
	e, _ := m.current()
	return e.Name
}

func TestLayoutProportionsAndSize(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	lw, rw, pvH, infoH, bodyH := m.dims()
	if lw+rw != 100 || bodyH != 29 || pvH != 23 || infoH != 6 || pvH+infoH != bodyH {
		t.Errorf("dims = %d %d %d %d %d", lw, rw, pvH, infoH, bodyH)
	}
	v := m.View()
	if lipgloss.Height(v) != 30 || lipgloss.Width(v) != 100 {
		t.Errorf("view is %dx%d, want 100x30", lipgloss.Width(v), lipgloss.Height(v))
	}
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	if v := m.View(); lipgloss.Height(v) != 40 || lipgloss.Width(v) != 120 {
		t.Errorf("after resize view is %dx%d", lipgloss.Width(v), lipgloss.Height(v))
	}
}

func TestTooSmallTerminal(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	m.Update(tea.WindowSizeMsg{Width: 30, Height: 8})
	if v := m.View(); !strings.Contains(v, "too small") {
		t.Errorf("view = %q", v)
	}
}

func TestStartsInGivenDirectory(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	if m.cwd != dir || cursorName(m) != "src" {
		t.Errorf("cwd=%s cursor=%s", m.cwd, cursorName(m))
	}
}

func TestNavigation(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, "G")
	if cursorName(m) != "notes.txt" {
		t.Errorf("G -> %s", cursorName(m))
	}
	press(m, "g")
	if cursorName(m) != "src" {
		t.Errorf("g -> %s", cursorName(m))
	}
	press(m, "l")
	if m.cwd != filepath.Join(dir, "src") || cursorName(m) != "sub" {
		t.Errorf("enter: cwd=%s cursor=%s", m.cwd, cursorName(m))
	}
	press(m, "j", "k", "h")
	if m.cwd != dir || cursorName(m) != "src" {
		t.Errorf("parent: cwd=%s cursor=%s", m.cwd, cursorName(m))
	}
}

func TestUnreadableDirectoryKeepsPlace(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	dir := fixture(t)
	os.Mkdir(filepath.Join(dir, "aaa"), 0o000)
	defer os.Chmod(filepath.Join(dir, "aaa"), 0o755)
	m := newTestModel(t, dir, nil, nil)
	press(m, "g", "l")
	if m.mode != modeNotice || !m.notice.err || m.cwd != dir {
		t.Errorf("cwd=%s mode=%v notice=%+v", m.cwd, m.mode, m.notice)
	}
}

func TestMarkingAndStatus(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	press(m, "space", "space")
	if len(m.marks) != 2 {
		t.Fatalf("marks = %v", m.marks)
	}
	if !strings.Contains(m.View(), "2 marked") {
		t.Error("status bar should show the marked count")
	}
	press(m, "g", "space")
	if len(m.marks) != 1 {
		t.Errorf("unmark failed: %v", m.marks)
	}
}

func TestArchivePreviewAndInfo(t *testing.T) {
	dir := fixture(t)
	run(t, dir, "tar", "-czf", "pack.tar.gz", "src")
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	press(m, "j", "j") // src, notes.txt, pack.tar.gz sorted dirs first
	e, _ := m.current()
	if e.Name != "pack.tar.gz" && e.Name != "notes.txt" {
		t.Fatalf("unexpected cursor %s", e.Name)
	}
	press(m, "G")
	if cursorName(m) != "pack.tar.gz" {
		press(m, "k")
	}
	if m.pv.kind != pvArchive || !m.pv.isArchive || m.pv.format != archive.TarGz {
		t.Fatalf("pv = %+v", m.pv)
	}
	v := m.View()
	for _, want := range []string{"src/sub/b.txt", "tar.gz", "Tool:"} {
		if !strings.Contains(v, want) {
			t.Errorf("view missing %q", want)
		}
	}
}

func TestTextAndDirectoryPreview(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	pump(m, m.Init())
	if m.pv.kind != pvDir || !strings.Contains(m.View(), "a.txt") {
		t.Errorf("dir preview: %+v", m.pv.kind)
	}
	press(m, "G")
	if m.pv.kind != pvText || !strings.Contains(m.View(), "hello notes") {
		t.Errorf("text preview: %+v", m.pv.kind)
	}
	bin := filepath.Join(m.cwd, "blob")
	os.WriteFile(bin, []byte{1, 2, 0, 3}, 0o644)
	m.load(m.cwd, "blob")
	pump(m, m.cursorChanged())
	if m.pv.kind != pvNote {
		t.Errorf("binary should have no preview, got %v", m.pv.kind)
	}
}

func TestStalePreviewDropped(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	pump(m, m.Init())
	before := m.pv
	m.cursorChanged()
	m.Update(previewMsg{gen: m.pvGen - 1, pv: preview{path: "x", kind: pvNote, note: "stale"}})
	if m.pv.note == "stale" || before.kind == pvLoading {
		t.Errorf("stale result applied: %+v", m.pv)
	}
}

func TestCreateFlowWithFormatDropdown(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	if !m.reg.Available(archive.TarGz, archive.OpCreate) {
		t.Skip("tar/gzip not installed")
	}
	press(m, "g", "a") // cursor on src
	if m.mode != modeCreate || m.cp.name.Value() != "src.tar.gz" {
		t.Fatalf("mode=%v name=%q", m.mode, m.cp.name.Value())
	}
	press(m, "tab", "enter") // focus format, open drop-down
	if !m.cp.open {
		t.Fatal("drop-down should be open")
	}
	m.cp.ddCursor = 0 // zip
	press(m, "enter")
	if m.cp.open || m.cp.formats[m.cp.sel] != archive.Zip || m.cp.name.Value() != "src.zip" {
		t.Fatalf("after select: open=%v fmt=%v name=%q", m.cp.open, m.cp.formats[m.cp.sel], m.cp.name.Value())
	}
	if !m.reg.Available(archive.Zip, archive.OpCreate) {
		t.Skip("zip not installed")
	}
	press(m, "tab", "tab", "enter") // format -> compress -> destination, then submit
	if n := ackNotice(t, m, "Archive created"); n.body != "src.zip" {
		t.Fatalf("notice %+v (prompt err %q)", n, m.cp.err)
	}
	if _, err := os.Stat(filepath.Join(dir, "src.zip")); err != nil {
		t.Fatal("archive not created")
	}
	if cursorName(m) != "src.zip" {
		t.Errorf("status=%q cursor=%s", m.status, cursorName(m))
	}
}

func TestCreateFromMultipleMarkedAndOverwriteConfirm(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	if !m.reg.Available(archive.TarGz, archive.OpCreate) {
		t.Skip("tar/gzip not installed")
	}
	press(m, "g", "space", "space") // mark src and notes.txt
	press(m, "a")
	if got := m.cp.name.Value(); got != "archive.tar.gz" {
		t.Fatalf("name = %q", got)
	}
	press(m, "enter")
	ackNotice(t, m, "Archive created")
	if _, err := os.Stat(filepath.Join(dir, "archive.tar.gz")); err != nil {
		t.Fatal("archive not created")
	}
	if len(m.marks) != 0 {
		t.Errorf("marks should be cleared after creating, got %v", m.marks)
	}
	res, err := m.reg.List(context.Background(), filepath.Join(dir, "archive.tar.gz"), archive.TarGz, 50)
	if err != nil || len(res.Entries) < 3 {
		t.Fatalf("list: %+v %v", res, err)
	}
	// Same name again requires confirmation.
	press(m, "a", "enter")
	if m.mode != modeConfirm {
		t.Fatalf("mode = %v, want confirm", m.mode)
	}
	press(m, "n")
	if m.mode != modeCreate {
		t.Fatal("n should return to the prompt")
	}
	press(m, "enter", "y")
	ackNotice(t, m, "Archive created")
}

func TestDeleteConfirmButtons(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	selectName(t, m, "notes.txt")
	press(m, "d")
	v := m.View()
	if m.mode != modeConfirm || !strings.Contains(v, "Yes") || !strings.Contains(v, "No") || strings.Contains(v, "(y/n)") {
		t.Fatalf("confirm dialog wrong:\n%s", v)
	}
	press(m, "enter") // No is focused by default
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil || m.mode != modeNormal {
		t.Fatal("default button must not delete")
	}
	press(m, "d", "l", "enter") // move to Yes, activate
	ackNotice(t, m, "Moved to trash")
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); !os.IsNotExist(err) {
		t.Fatal("Yes should delete")
	}
}

func TestCreateDialogIsModalWhileBusy(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	if !m.reg.Available(archive.TarGz, archive.OpCreate) {
		t.Skip("tar/gzip not installed")
	}
	press(m, "g", "a")
	_, cmd := m.Update(key("enter"))
	if m.mode != modeNotice || !m.notice.busy || m.notice.title != "Creating archive" {
		t.Fatalf("mode=%v notice=%+v", m.mode, m.notice)
	}
	if !strings.Contains(m.View(), "Creating") {
		t.Error("dialog not rendered")
	}
	before := m.cursor
	press(m, "j", "enter", "x", "d")
	if m.mode != modeNotice || m.cursor != before || !m.notice.busy {
		t.Fatalf("keys leaked through: mode=%v cursor=%d notice=%+v", m.mode, m.cursor, m.notice)
	}
	pump(m, cmd)
	if m.notice.busy || m.notice.title != "Archive created" {
		t.Fatalf("notice=%+v", m.notice)
	}
	if !strings.Contains(m.View(), "OK") {
		t.Error("OK button missing")
	}
	press(m, "j") // still modal until acknowledged
	if m.mode != modeNotice {
		t.Fatal("dialog closed without acknowledgement")
	}
	ackNotice(t, m, "Archive created")
}

func TestUnavailableFormatsDisabled(t *testing.T) {
	have := map[string]bool{"tar": true, "gzip": true}
	reg := archive.NewRegistry([]string{"debian"})
	reg.Finder = tools.NewFinderWith(func(n string) (string, error) {
		if have[n] {
			return "/bin/" + n, nil
		}
		return "", errors.New("missing")
	})
	m := newTestModel(t, fixture(t), reg, nil)
	press(m, "g", "a")
	p := m.cp
	var sevenZ int
	for i, f := range p.formats {
		if f == archive.SevenZ {
			sevenZ = i
		}
	}
	if !strings.Contains(p.reasons[sevenZ], "apt install p7zip-full") {
		t.Errorf("reason = %q", p.reasons[sevenZ])
	}
	press(m, "tab", "enter")
	m.cp.ddCursor = sevenZ
	press(m, "enter")
	if !m.cp.open || m.cp.formats[m.cp.sel] == archive.SevenZ || m.cp.err == "" {
		t.Error("disabled format must not be selectable")
	}
}

func TestExtractFlow(t *testing.T) {
	dir := fixture(t)
	run(t, dir, "tar", "-czf", "pack.tar.gz", "src")
	m := newTestModel(t, dir, nil, nil)
	press(m, "G")
	for cursorName(m) != "pack.tar.gz" {
		press(m, "k")
	}
	press(m, "x")
	ackNotice(t, m, "Extracted")
	if _, err := os.Stat(filepath.Join(dir, "pack", "src", "sub", "b.txt")); err != nil {
		t.Fatalf("not extracted: %v (%s)", err, m.status)
	}
	if cursorName(m) != "pack" {
		t.Errorf("cursor should land on the extracted folder, got %s", cursorName(m))
	}
	press(m, "G")
	for cursorName(m) != "pack.tar.gz" {
		press(m, "k")
	}
	press(m, "x")
	ackNotice(t, m, "Extracted")
	if _, err := os.Stat(filepath.Join(dir, "pack_1", "src", "a.txt")); err != nil {
		t.Fatalf("second extract should use pack_1: %v", err)
	}
	if m.op != nil {
		t.Error("operation should have finished")
	}
}

func TestExtractNonArchiveRefused(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	press(m, "G", "x") // notes.txt
	if n := ackNotice(t, m, "Extract failed"); !strings.Contains(n.body, "not a recognized archive") {
		t.Errorf("notice = %+v", n)
	}
	ents, _ := os.ReadDir(dir)
	if len(ents) != 2 {
		t.Errorf("files created: %v", ents)
	}
}

func TestSingleOperationGuard(t *testing.T) {
	dir := fixture(t)
	run(t, dir, "tar", "-cf", "p.tar", "src")
	m := newTestModel(t, dir, nil, nil)
	m.op = &operation{kind: "create", label: "x", cancel: func() {}}
	press(m, "G", "x")
	if !strings.Contains(m.status, "already in progress") {
		t.Errorf("status = %q", m.status)
	}
	if !strings.Contains(m.View(), "to cancel") {
		t.Error("status bar should mention cancellation while running")
	}
}

func TestCancelAndQuitWhileRunning(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	cancelled := 0
	m.op = &operation{kind: "extract", label: "x", cancel: func() { cancelled++ }}
	press(m, "ctrl+c")
	if cancelled != 1 || m.op == nil {
		t.Fatalf("cancelled=%d op=%v", cancelled, m.op)
	}
	_, cmd := m.Update(opDoneMsg{kind: "extract", err: context.Canceled})
	if cmd == nil {
		t.Fatal("cmd should be a follow-up preview refresh, not nil")
	}
	if !strings.Contains(m.status, "partial output was removed") || m.op != nil {
		t.Errorf("status=%q op=%v", m.status, m.op)
	}

	// Quit while running cancels first and exits only after cleanup.
	m.op = &operation{kind: "extract", label: "x", cancel: func() { cancelled++ }}
	_, cmd = m.Update(key("q"))
	if cancelled != 2 || cmd != nil || !m.quitAfterOp {
		t.Fatalf("cancelled=%d cmd=%v quitAfter=%v", cancelled, cmd, m.quitAfterOp)
	}
	_, cmd = m.Update(opDoneMsg{kind: "extract", err: context.Canceled})
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("expected quit after the cancelled operation finished")
	}
}

func TestQuitWhenIdle(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	_, cmd := m.Update(key("q"))
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("q should quit")
	}
}

func TestRemappedKeyAndHelp(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, map[string][]string{"extract": {"e"}, "quit": {"x"}})
	press(m, "?")
	if m.mode != modeHelp {
		t.Fatal("help not shown")
	}
	v := m.View()
	if !strings.Contains(v, "e ") || !strings.Contains(v, "extract archive") {
		t.Errorf("help should list remapped key:\n%s", v)
	}
	press(m, "space") // any key closes
	if m.mode != modeNormal {
		t.Fatal("help not closed")
	}
	_, cmd := m.Update(key("x")) // now quit
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Error("x should quit after remap")
	}
}

func TestConfigWarningsShownInHelp(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, map[string][]string{"teleport": {"t"}})
	if !strings.Contains(m.status, "config warning") {
		t.Errorf("status = %q", m.status)
	}
	press(m, "?")
	if !strings.Contains(m.View(), "teleport") {
		t.Error("help should list warnings")
	}
}

func TestTransparentByDefault(t *testing.T) {
	old := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(old)
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x"), 0o644)
	m := newTestModel(t, dir, archive.NewRegistry(nil), nil)
	m.w, m.h = 80, 24
	// Rows below the selected one must not paint a background.
	body := strings.Join(strings.Split(m.View(), "\n")[3:8], "\n")
	if regexp.MustCompile(`\x1b\[[0-9;]*48;`).MatchString(body) {
		t.Errorf("default view paints a background: %q", body)
	}
}

func TestCreateNameFromArchiveSourceStripsExtension(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "pack.tar.gz"), []byte("x"), 0o644)
	m := newTestModel(t, dir, archive.NewRegistry(nil), nil)
	if !m.reg.Available(archive.TarGz, archive.OpCreate) {
		t.Skip("tar/gzip not installed")
	}
	press(m, "a")
	press(m, "tab", "enter", "j", "enter") // switch format
	if got := m.cp.name.Value(); strings.Count(got, ".tar") > 1 || !strings.HasPrefix(got, "pack.") {
		t.Errorf("name = %q", got)
	}
}

func TestDeleteAsksThenRemoves(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.txt", "b.txt"} {
		os.WriteFile(filepath.Join(dir, n), []byte("x"), 0o644)
	}
	os.MkdirAll(filepath.Join(dir, "sub", "deep"), 0o755)
	m := newTestModel(t, dir, archive.NewRegistry(nil), nil)
	// entries: sub/, a.txt, b.txt; delete a.txt but decline first
	press(m, "j", "d")
	if m.mode != modeConfirm {
		t.Fatal("delete must ask for confirmation")
	}
	press(m, "n")
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); err != nil {
		t.Fatal("declined delete removed the file")
	}
	press(m, "d", "y")
	ackNotice(t, m, "Moved to trash")
	if _, err := os.Stat(filepath.Join(dir, "a.txt")); !os.IsNotExist(err) {
		t.Fatal("a.txt should be deleted")
	}
	if cursorName(m) != "b.txt" {
		t.Errorf("cursor = %s, want b.txt", cursorName(m))
	}
	// marked directory tree is removed as a unit
	press(m, "k", " ", "d", "y")
	ackNotice(t, m, "Moved to trash")
	if _, err := os.Stat(filepath.Join(dir, "sub")); !os.IsNotExist(err) {
		t.Fatal("marked dir should be deleted")
	}
	if len(m.marks) != 0 {
		t.Error("marks must be cleared for deleted paths")
	}
}

func TestDeleteRefusesAncestorOfCwd(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "sub")
	os.MkdirAll(sub, 0o755)
	m := newTestModel(t, dir, archive.NewRegistry(nil), nil)
	press(m, " ") // mark sub
	press(m, "l") // enter it
	press(m, "d")
	if m.mode == modeConfirm {
		t.Fatal("must refuse to delete a directory containing the cwd")
	}
	if _, err := os.Stat(sub); err != nil {
		t.Fatal("dir vanished")
	}
}

func TestPreviewFocusScrollsAndReturns(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 0; i < 100; i++ {
		sb.WriteString("line\n")
	}
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte(sb.String()), 0o644)
	m := newTestModel(t, dir, archive.NewRegistry(nil), nil)
	m.w, m.h = 100, 30
	pump(m, m.Init())
	press(m, "p")
	if !m.pvFocus {
		t.Fatal("p should focus preview")
	}
	press(m, "j", "j", "j")
	if m.pvScroll != 3 || m.cursor != 0 {
		t.Errorf("scroll=%d cursor=%d", m.pvScroll, m.cursor)
	}
	press(m, "G")
	if m.pvScroll == 0 {
		t.Error("G should scroll to the end")
	}
	press(m, "e", "k")
	if m.pvFocus {
		t.Error("e should focus the explorer")
	}
}

func TestMarksDoNotFollowNavigation(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	press(m, "space") // mark src/
	if len(m.marks) != 1 {
		t.Fatalf("marks = %v", m.marks)
	}
	press(m, "k", "enter") // open src/
	if len(m.marks) != 0 {
		t.Fatalf("marks survived navigation into another folder: %v", m.marks)
	}
	press(m, "space") // mark a.txt in src/
	press(m, "h")     // back to the parent
	if len(m.marks) != 0 {
		t.Fatalf("marks survived navigation to the parent: %v", m.marks)
	}
}

func TestDeleteDialogsSayWhatHappens(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	selectName(t, m, "notes.txt")

	press(m, "d")
	if v := m.View(); !strings.Contains(v, "Move to trash") || !strings.Contains(v, `Move "notes.txt" to the trash`) || strings.Contains(v, "cannot be undone") {
		t.Fatalf("trash dialog wrong:\n%s", v)
	}
	press(m, "n") // "n" answers No
	if m.mode != modeNormal {
		t.Fatalf("n should close the dialog, mode=%v", m.mode)
	}

	press(m, "D")
	v := m.View()
	if m.confirm.permanent != true || !strings.Contains(v, "Delete permanently") || !strings.Contains(v, `Permanently delete "notes.txt"? This cannot be undone.`) {
		t.Fatalf("permanent dialog wrong:\n%s", v)
	}
	press(m, "enter") // No is the default
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil {
		t.Fatal("default button must not delete permanently")
	}
	press(m, "D", "l", "enter") // Yes
	ackNotice(t, m, "Deleted permanently")
	if _, err := os.Stat(filepath.Join(dir, "notes.txt")); !os.IsNotExist(err) {
		t.Fatal("Yes should delete permanently")
	}
}

func TestPermanentDeleteOfFolderNamesItsContents(t *testing.T) {
	dir := fixture(t)
	m := newTestModel(t, dir, nil, nil)
	selectName(t, m, "src")
	press(m, "D")
	if !strings.Contains(m.confirm.msg, `the folder "src" and everything inside it`) {
		t.Fatalf("folder dialog does not name its contents: %q", m.confirm.msg)
	}
	press(m, "D", "l", "enter")
	ackNotice(t, m, "Deleted permanently")
	if _, err := os.Stat(filepath.Join(dir, "src")); !os.IsNotExist(err) {
		t.Fatal("folder should be gone")
	}
}

func TestDescribeItemsCountsFolders(t *testing.T) {
	dir := fixture(t)
	got := describeItems([]string{filepath.Join(dir, "src"), filepath.Join(dir, "notes.txt")})
	if want := "2 items (src, notes.txt), including 1 folder(s) with their contents"; got != want {
		t.Errorf("describeItems = %q, want %q", got, want)
	}
}

func TestStatusBarFitsAnyWidth(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	for _, w := range []int{40, 60, 80, 100, 120} {
		m.Update(tea.WindowSizeMsg{Width: w, Height: 30})
		lines := strings.Split(m.View(), "\n")
		if len(lines) != 30 {
			t.Errorf("w=%d: view is %d lines, want 30", w, len(lines))
		}
		bar := ansi.Strip(lines[len(lines)-1])
		if lipgloss.Width(bar) > w {
			t.Errorf("w=%d: status bar is %d cells wide", w, lipgloss.Width(bar))
		}
		if w >= 80 && !strings.Contains(bar, "help") {
			t.Errorf("w=%d: help hint missing: %q", w, bar)
		}
		if w >= 100 && !strings.Contains(bar, "quit") {
			t.Errorf("w=%d: quit hint missing: %q", w, bar)
		}
	}
}

func TestMultiLineStatusKeepsLayout(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	m.setErr("tar: first line\ntar: second line")
	lines := strings.Split(m.View(), "\n")
	if len(lines) != 30 {
		t.Fatalf("view is %d lines, want 30", len(lines))
	}
	if !strings.Contains(ansi.Strip(lines[len(lines)-1]), "tar: first line tar: second line") {
		t.Errorf("status = %q", ansi.Strip(lines[len(lines)-1]))
	}
}

func TestBurstOfKeysIsHandledKeyByKey(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 20; i++ {
		os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%02d", i)), []byte("x"), 0o644)
	}
	m := newTestModel(t, dir, nil, nil)
	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("jjjj")})
	if m.cursor != 4 {
		t.Fatalf("cursor = %d after four keys in one message, want 4", m.cursor)
	}
}

func TestControlCharactersAreShownNotSent(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "log.txt"), []byte("ok\n\x1b[2J\x1b[Hbad\n"), 0o644)
	m := newTestModel(t, dir, nil, nil)
	pump(m, m.Init())
	pump(m, m.maybeBrowse())
	v := m.View()
	if strings.Contains(v, "\x1b[2J") || strings.Contains(v, "\x1b[H") {
		t.Fatal("raw escape sequence from a file reached the screen")
	}
	if !strings.Contains(v, "^[[2J") {
		t.Error("escape should be shown visibly")
	}
}

func TestFrameNeverTallerThanTerminal(t *testing.T) {
	in := strings.Repeat("row\n", 40) + "STATUS"
	out := clampFrame(in, 10, 12)
	lines := strings.Split(out, "\n")
	if len(lines) != 12 || lines[len(lines)-1] != "STATUS" {
		t.Fatalf("got %d lines, last %q; want 12 lines ending with the status bar", len(lines), lines[len(lines)-1])
	}
}

func TestCellWidthFollowsTerminalForIndicText(t *testing.T) {
	// Thai text: the grapheme-based width of ansi.StringWidth is one cell short here.
	const line = "Comment[th]=โปรแกรมสำหรับจัดการและเล่นเกมบน Steam"
	if got := cellWidth(line); got != 46 {
		t.Fatalf("cellWidth = %d, want 46 (per character, as terminals count)", got)
	}
	for _, w := range []int{10, 30, 46} {
		if got := cellWidth(truncateCells(line, w, "…")); got > w {
			t.Errorf("truncateCells to %d gave %d cells", w, got)
		}
	}
	frame := clampFrame(strings.Repeat(line+"\n", 3)+"STATUS", 40, 4)
	for _, l := range strings.Split(frame, "\n") {
		if cellWidth(l) > 40 {
			t.Fatalf("frame line is %d cells, terminal is 40", cellWidth(l))
		}
	}
}

func TestMismatchedLinesBecomeSafeAscii(t *testing.T) {
	const thai = "Comment[th]=โปรแกรมสำหรับจัดการ"
	got := printable(thai)
	if strings.ContainsFunc(got, func(r rune) bool { return r > 0x7e }) {
		t.Fatalf("line still has non-ASCII: %q", got)
	}
	if ansi.StringWidth(got) != cellWidth(got) {
		t.Errorf("escaped line still disagrees: %d vs %d", ansi.StringWidth(got), cellWidth(got))
	}
	// Scripts that the two widths agree on are shown as they are.
	const cjk = "Comment[zh_TW]=管理並執行遊戲"
	if printable(cjk) != cjk {
		t.Errorf("CJK line changed: %q", printable(cjk))
	}
}

// Every line of every frame must measure the same to the layout as to the
// terminal, and fit the window; otherwise a row wraps and the screen breaks.
func TestEveryFrameLineMeasuresTheSameAsTheTerminal(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "steam.desktop"), []byte(
		"[Desktop Entry]\nComment[th]=โปรแกรมสำหรับจัดการและเล่นเกมบน Steam\nComment[zh_TW]=管理並執行遊戲\nComment[ru]=Приложение\nName=🚀 emoji 👨‍👩‍👧 ❤️\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "ทดสอบ.txt"), []byte("สำหรับ\n"), 0o644)
	for _, sz := range [][2]int{{120, 40}, {80, 24}} {
		m := newTestModel(t, dir, nil, nil)
		m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
		for i := 0; i < 4; i++ {
			pump(m, m.Init())
			pump(m, m.maybeBrowse())
			for n, l := range strings.Split(m.View(), "\n") {
				if a, c := ansi.StringWidth(l), cellWidth(l); a != c || c > sz[0] {
					t.Fatalf("size %v line %d: layout width %d, terminal width %d, window %d: %q", sz, n, a, c, sz[0], ansi.Strip(l))
				}
			}
			press(m, "j")
		}
	}
}

func TestStatusBarShowsSettingsKey(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	if got := ansi.Strip(m.hints(100)); !strings.Contains(got, ", settings") {
		t.Errorf("explorer bar = %q", got)
	}
	m.pvFocus = true
	if got := ansi.Strip(m.hints(100)); !strings.Contains(got, ", settings") {
		t.Errorf("preview bar = %q", got)
	}
	m = newTestModel(t, fixture(t), nil, map[string][]string{"settings": {"ctrl+o"}})
	if got := ansi.Strip(m.hints(100)); !strings.Contains(got, "ctrl+o settings") {
		t.Errorf("rebound bar = %q", got)
	}
}

func TestPanesShowTheirNames(t *testing.T) {
	m := newTestModel(t, fixture(t), nil, nil)
	v := ansi.Strip(m.View())
	for _, name := range []string{"Explorer", "Preview", "Info"} {
		if !strings.Contains(v, "─ "+name+" ─") {
			t.Errorf("pane %q has no title in its border:\n%s", name, v)
		}
	}
	for i, l := range strings.Split(m.View(), "\n") {
		if w := cellWidth(l); w > m.w {
			t.Errorf("line %d is %d cells wide, terminal is %d", i, w, m.w)
		}
	}
}
