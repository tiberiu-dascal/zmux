package theme

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

func TestBuiltinThemesDefineAllRoles(t *testing.T) {
	want := []string{"catppuccin-macchiato", "catppuccin-mocha", "gruvbox", "rose-pine"}
	if got := strings.Join(Names(), ","); got != strings.Join(want, ",") {
		t.Fatalf("themes = %s", got)
	}
	for _, n := range want {
		th, warns := Resolve(n, nil)
		if len(warns) != 0 {
			t.Errorf("%s: %v", n, warns)
		}
		for _, r := range Roles {
			if !hexRe.MatchString(th.Colors[r]) {
				t.Errorf("%s: role %s = %q", n, r, th.Colors[r])
			}
		}
	}
}

func TestResolveDefaultsAndUnknown(t *testing.T) {
	th, warns := Resolve("", nil)
	if th.Name != DefaultName || len(warns) != 0 {
		t.Errorf("default: %s %v", th.Name, warns)
	}
	th, warns = Resolve("nope", nil)
	if th.Name != DefaultName || len(warns) != 1 || !strings.Contains(warns[0], `"nope"`) {
		t.Errorf("unknown: %s %v", th.Name, warns)
	}
}

func TestOverrides(t *testing.T) {
	th, warns := Resolve("gruvbox", map[string]string{
		"accent": "#ff8800", "error": "red", "sparkle": "#000000",
	})
	if th.Colors["accent"] != "#ff8800" {
		t.Error("accent override not applied")
	}
	base, _ := Resolve("gruvbox", nil)
	if th.Colors["error"] != base.Colors["error"] || th.Colors["background"] != base.Colors["background"] {
		t.Error("invalid or untouched roles must keep theme colors")
	}
	if len(warns) != 2 {
		t.Errorf("warnings = %v", warns)
	}
}

func TestColorDepthFallback(t *testing.T) {
	th, _ := Resolve("rose-pine", nil)
	render := func(p termenv.Profile) string {
		old := lipgloss.ColorProfile()
		lipgloss.SetColorProfile(p)
		defer lipgloss.SetColorProfile(old)
		return lipgloss.NewStyle().Foreground(th.Color("accent")).Render("x")
	}
	if !strings.Contains(render(termenv.TrueColor), "38;2;") {
		t.Error("truecolor should emit 24-bit color")
	}
	for _, p := range []termenv.Profile{termenv.ANSI256, termenv.ANSI} {
		out := render(p)
		if strings.Contains(out, "38;2;") || !strings.Contains(out, "\x1b[") {
			t.Errorf("profile %v: expected downgraded color, got %q", p, out)
		}
	}
}
