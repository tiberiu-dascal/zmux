package main

import (
	"os"
	"regexp"
	"testing"

	"zmux/internal/config"
	"zmux/internal/keymap"
	"zmux/internal/theme"
)

// The sample config in the README must stay valid.
func TestReadmeSampleConfigLoadsWithoutWarnings(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile("(?s)```toml\n(.*?)```").FindSubmatch(data)
	if m == nil {
		t.Fatal("no toml block in README")
	}
	cfg, warns := config.Parse(string(m[1]))
	_, w := keymap.New(cfg.Keys)
	warns = append(warns, w...)
	th, w := theme.Resolve(cfg.Theme, cfg.ThemeOverrides)
	warns = append(warns, w...)
	if len(warns) != 0 {
		t.Fatalf("warnings: %v", warns)
	}
	if th.Name != "gruvbox" || th.Colors["accent"] != "#ff8800" {
		t.Errorf("theme = %+v", th)
	}
}
