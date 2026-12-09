package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
	"zmux/internal/config"
	"zmux/internal/fs"
	"zmux/internal/keymap"
	"zmux/internal/theme"
	"zmux/internal/tools"
	"zmux/internal/ui"
)

func main() {
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "usage: zmux   (no arguments; starts in the current directory)")
		os.Exit(2)
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, "zmux:", err)
		os.Exit(1)
	}

	cfg, warns := config.Load(config.Path())
	keys, w := keymap.New(cfg.Keys)
	warns = append(warns, w...)
	th, w := theme.Resolve(cfg.Theme, cfg.ThemeOverrides)
	warns = append(warns, w...)

	osr, _ := os.ReadFile("/etc/os-release")
	reg := archive.NewRegistry(tools.ParseOSRelease(string(osr)))

	m := ui.New(ui.Options{
		StartDir: cwd, Source: fs.Local{}, Registry: reg, Keys: keys, Theme: th, Opaque: cfg.Opaque, Warnings: warns,
		Config: cfg, ConfigPath: config.Path(),
	})
	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "zmux:", err)
		os.Exit(1)
	}
}
