// Package theme provides zmux's built-in color themes.
package theme

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Roles are the semantic color slots every theme defines.
var Roles = []string{
	"background", "foreground", "muted", "border", "selection",
	"selection_text", "directory", "archive", "marked", "error", "accent",
}

// DefaultName is used when no (or an unknown) theme is configured.
const DefaultName = "catppuccin-mocha"

// Theme maps roles to hex colors.
type Theme struct {
	Name   string
	Colors map[string]string
}

// Color returns the lipgloss color for a role. lipgloss downgrades hex colors
// to the terminal's color depth (256 or 16 colors) automatically.
func (t Theme) Color(role string) lipgloss.Color {
	return lipgloss.Color(t.Colors[role])
}

var builtin = map[string]map[string]string{
	"rose-pine": {
		"background": "#191724", "foreground": "#e0def4", "muted": "#6e6a86", "border": "#403d52",
		"selection": "#403d52", "selection_text": "#e0def4", "directory": "#9ccfd8", "archive": "#f6c177",
		"marked": "#eb6f92", "error": "#eb6f92", "accent": "#c4a7e7",
	},
	"catppuccin-mocha": {
		"background": "#1e1e2e", "foreground": "#cdd6f4", "muted": "#6c7086", "border": "#45475a",
		"selection": "#45475a", "selection_text": "#cdd6f4", "directory": "#89b4fa", "archive": "#fab387",
		"marked": "#f9e2af", "error": "#f38ba8", "accent": "#cba6f7",
	},
	"catppuccin-macchiato": {
		"background": "#24273a", "foreground": "#cad3f4", "muted": "#6e738d", "border": "#494d64",
		"selection": "#494d64", "selection_text": "#cad3f4", "directory": "#7dc4e4", "archive": "#f5a97f",
		"marked": "#eed49f", "error": "#ed8796", "accent": "#f5bde6",
	},
	"gruvbox": {
		"background": "#282828", "foreground": "#ebdbb2", "muted": "#928374", "border": "#504945",
		"selection": "#504945", "selection_text": "#ebdbb2", "directory": "#83a598", "archive": "#fe8019",
		"marked": "#fabd2f", "error": "#fb4934", "accent": "#b8bb26",
	},
}

// Names returns the built-in theme names, sorted.
func Names() []string {
	var n []string
	for k := range builtin {
		n = append(n, k)
	}
	sort.Strings(n)
	return n
}

var hexRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Resolve picks the named theme (default when empty or unknown) and applies
// per-role hex overrides. Problems are returned as warnings.
func Resolve(name string, overrides map[string]string) (Theme, []string) {
	var warns []string
	if name == "" {
		name = DefaultName
	} else if _, ok := builtin[strings.ToLower(name)]; !ok {
		warns = append(warns, fmt.Sprintf("config: unknown theme %q; using %s (available: %s)",
			name, DefaultName, strings.Join(Names(), ", ")))
		name = DefaultName
	}
	name = strings.ToLower(name)
	t := Theme{Name: name, Colors: map[string]string{}}
	for r, c := range builtin[name] {
		t.Colors[r] = c
	}

	known := map[string]bool{}
	for _, r := range Roles {
		known[r] = true
	}
	keys := make([]string, 0, len(overrides))
	for k := range overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, role := range keys {
		c := overrides[role]
		switch {
		case !known[role]:
			warns = append(warns, fmt.Sprintf("config: unknown theme role %q ignored", role))
		case !hexRe.MatchString(c):
			warns = append(warns, fmt.Sprintf("config: theme role %q: %q is not a #rrggbb color; ignored", role, c))
		default:
			t.Colors[role] = c
		}
	}
	return t, warns
}
