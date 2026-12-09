package keymap

import (
	"strings"
	"testing"
)

func TestNormalize(t *testing.T) {
	good := map[string]string{
		"j": "j", "G": "G", "ctrl+d": "ctrl+d", "Ctrl+D": "ctrl+d", "alt+x": "alt+x",
		"space": " ", " ": " ", "enter": "enter", "shift+g": "G", "shift+tab": "shift+tab",
		"ESC": "esc", "?": "?", "+": "+", "ctrl+up": "ctrl+up",
	}
	for in, want := range good {
		got, err := Normalize(in)
		if err != nil || got != want {
			t.Errorf("Normalize(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", "gg", "ctrl+", "ctrl+dd", "foo+x", "ctrl+shift+x"} {
		if _, err := Normalize(bad); err == nil {
			t.Errorf("Normalize(%q) should fail", bad)
		}
	}
}

func TestDefaultsHaveNoWarningsAndVimKeys(t *testing.T) {
	m, warns := New(nil)
	if len(warns) != 0 {
		t.Fatalf("default keymap warnings: %v", warns)
	}
	for key, want := range map[string]Action{
		"j": MoveDown, "k": MoveUp, "h": Parent, "l": Enter, "g": First, "G": Last,
		" ": ToggleMark, "a": Create, "x": Extract, "q": Quit, "?": Help, "ctrl+d": HalfDown, "ctrl+c": Cancel,
	} {
		if got, ok := m.Lookup(key); !ok || got != want {
			t.Errorf("key %q -> %q, want %q", key, got, want)
		}
	}
}

func TestOverrideReplacesOnlyThatAction(t *testing.T) {
	m, warns := New(map[string][]string{"quit": {"ctrl+q", "Q"}})
	if len(warns) != 0 {
		t.Fatalf("warns: %v", warns)
	}
	if _, ok := m.Lookup("q"); ok {
		t.Error("default q should be replaced")
	}
	for _, k := range []string{"ctrl+q", "Q"} {
		if a, _ := m.Lookup(k); a != Quit {
			t.Errorf("%q not bound to quit", k)
		}
	}
	if a, _ := m.Lookup("x"); a != Extract {
		t.Error("other defaults must stay")
	}
}

func TestConflictAndInvalidEntriesWarn(t *testing.T) {
	m, warns := New(map[string][]string{
		"create":   {"x"},  // conflicts with default extract
		"teleport": {"t"},  // unknown action
		"quit":     {"gg"}, // sequence
	})
	joined := strings.Join(warns, "\n")
	for _, want := range []string{`"teleport"`, `"gg"`, `"create"`, `"extract"`} {
		if !strings.Contains(joined, want) {
			t.Errorf("warnings missing %s:\n%s", want, joined)
		}
	}
	if a, _ := m.Lookup("x"); a != Create {
		t.Error("user override should win the conflict")
	}
	if a, _ := m.Lookup("q"); a != Quit {
		t.Error("quit keeps defaults when its override is invalid")
	}
	if keys := m.Keys(Extract); len(keys) != 0 {
		t.Errorf("extract lost its only key, got %v", keys)
	}
}

func TestExplicitEmptyOverrideUnbinds(t *testing.T) {
	m, warns := New(map[string][]string{"extract": {}})
	if len(m.Keys(Extract)) != 0 {
		t.Errorf("extract keys = %v", m.Keys(Extract))
	}
	if _, ok := m.Lookup("x"); ok {
		t.Error("x must be free")
	}
	if len(warns) != 1 {
		t.Errorf("warns = %v", warns)
	}
}

func TestSettingsAlwaysReachable(t *testing.T) {
	for name, ov := range map[string]map[string][]string{
		"unbound": {"settings": {}},
		"stolen":  {"quit": {","}},
	} {
		m, _ := New(ov)
		if len(m.Keys(Settings)) == 0 {
			t.Errorf("%s: settings unreachable", name)
		}
		if a, ok := m.Lookup(m.Keys(Settings)[0]); !ok || a != Settings {
			t.Errorf("%s: key does not resolve to settings", name)
		}
	}
}

func TestDefaultKeysDisplay(t *testing.T) {
	if got := DefaultKeys(ToggleMark); len(got) != 1 || got[0] != "space" {
		t.Errorf("got %v", got)
	}
}
