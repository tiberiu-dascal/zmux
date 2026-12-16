package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseValid(t *testing.T) {
	cfg, warns := Parse(`
theme = "gruvbox"

[keys]
quit = ["q", "ctrl+q"]
extract = "e"

[theme_overrides]
accent = "#ff8800"
`)
	if len(warns) != 0 {
		t.Fatalf("warns: %v", warns)
	}
	if cfg.Theme != "gruvbox" || len(cfg.Keys["quit"]) != 2 || cfg.Keys["extract"][0] != "e" || cfg.ThemeOverrides["accent"] != "#ff8800" {
		t.Errorf("cfg = %+v", cfg)
	}
}

func TestParseEmptyAndMissing(t *testing.T) {
	if _, warns := Parse(""); len(warns) != 0 {
		t.Errorf("empty: %v", warns)
	}
	if cfg, warns := Load(filepath.Join(t.TempDir(), "none.toml")); len(warns) != 0 || cfg.Theme != "" {
		t.Errorf("missing file: %+v %v", cfg, warns)
	}
}

func TestParseProblemsDegradeGracefully(t *testing.T) {
	cfg, warns := Parse(`
theme = 5
bogus = 1

[keys]
quit = 7
create = ["a"]
`)
	joined := strings.Join(warns, "\n")
	for _, want := range []string{`"theme"`, `"bogus"`, "keys.quit"} {
		if !strings.Contains(joined, want) {
			t.Errorf("missing warning for %s in:\n%s", want, joined)
		}
	}
	if cfg.Keys["create"][0] != "a" {
		t.Error("valid entries must survive")
	}
}

func TestParseSyntaxErrorReportsLine(t *testing.T) {
	_, warns := Parse("theme = \"x\"\n[keys\nquit = \"q\"\n")
	if len(warns) != 1 || !strings.Contains(warns[0], "line ") {
		t.Errorf("warns = %v", warns)
	}
}

func TestPathHonorsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/x/cfg")
	if got := Path(); got != "/x/cfg/zmux/config.toml" {
		t.Errorf("Path = %s", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/u")
	if got := Path(); got != "/home/u/.config/zmux/config.toml" {
		t.Errorf("Path = %s", got)
	}
}

func TestSaveRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "config.toml")
	in := Config{
		Theme:          "gruvbox",
		Opaque:         true,
		Keys:           map[string][]string{"quit": {"q", "ctrl+q"}, "extract": {}},
		ThemeOverrides: map[string]string{"accent": "#ff8800"},
	}
	if err := Save(path, in); err != nil {
		t.Fatal(err)
	}
	out, warns := Load(path)
	if len(warns) != 0 {
		t.Fatalf("warnings: %v", warns)
	}
	if out.Theme != in.Theme || out.Opaque != in.Opaque || out.ThemeOverrides["accent"] != "#ff8800" ||
		len(out.Keys["quit"]) != 2 || len(out.Keys["extract"]) != 0 {
		t.Errorf("round trip mismatch: %+v", out)
	}
	if _, ok := out.Keys["extract"]; !ok {
		t.Error("explicitly unbound action must survive")
	}
}

func TestSaveBackupOncePerSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	os.WriteFile(path, []byte("# my comment\ntheme = \"rose-pine\"\n"), 0o644)
	Save(path, Config{Theme: "gruvbox"})
	Save(path, Config{Theme: "rose-pine"})
	bak, err := os.ReadFile(path + ".bak")
	if err != nil || !strings.Contains(string(bak), "my comment") {
		t.Fatalf("backup = %q, %v", bak, err)
	}
}

func TestSaveReadOnlyDir(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	dir := t.TempDir()
	os.Chmod(dir, 0o500)
	defer os.Chmod(dir, 0o700)
	if err := Save(filepath.Join(dir, "config.toml"), Config{Theme: "gruvbox"}); err == nil {
		t.Fatal("expected an error")
	}
}

func TestUnknownSettingsReported(t *testing.T) {
	cfg, _ := Parse("theme = \"gruvbox\"\nfuture = 1\n")
	if len(cfg.Unknown) != 1 || cfg.Unknown[0] != "future" {
		t.Errorf("Unknown = %v", cfg.Unknown)
	}
}

func TestBookmarksParseAndRoundTrip(t *testing.T) {
	cfg, warns := Parse("bookmarks = [\"/a/b\", \"rel\", \"/a/b/\", \"/c\"]\n")
	if len(cfg.Bookmarks) != 2 || cfg.Bookmarks[0] != "/a/b" || cfg.Bookmarks[1] != "/c" {
		t.Errorf("bookmarks %v", cfg.Bookmarks)
	}
	if len(warns) != 1 {
		t.Errorf("warnings %v, want one for the relative path", warns)
	}
	if _, warns := Parse("bookmarks = 3\n"); len(warns) != 1 {
		t.Errorf("non-list value: warnings %v", warns)
	}
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := Save(path, Config{Theme: "gruvbox", Bookmarks: cfg.Bookmarks}); err != nil {
		t.Fatal(err)
	}
	out, warns := Load(path)
	if len(warns) != 0 || len(out.Bookmarks) != 2 || out.Theme != "gruvbox" {
		t.Errorf("round trip: %+v %v", out, warns)
	}
	if err := Save(path, Config{}); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); strings.Contains(string(data), "bookmarks") {
		t.Error("bookmarks must not be written when empty")
	}
}
