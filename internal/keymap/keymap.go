// Package keymap defines zmux's actions, default vim-style bindings, and key
// parsing. Only single key presses (with optional modifiers) are supported.
package keymap

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"
)

// Action is a named user-level command.
type Action string

const (
	MoveDown      Action = "move_down"
	MoveUp        Action = "move_up"
	Parent        Action = "parent"
	Enter         Action = "enter"
	First         Action = "first"
	Last          Action = "last"
	HalfDown      Action = "half_page_down"
	HalfUp        Action = "half_page_up"
	ToggleMark    Action = "toggle_mark"
	Create        Action = "create"
	Append        Action = "append"
	Extract       Action = "extract"
	Delete        Action = "delete"
	DeletePerm    Action = "delete_permanent"
	FocusExplorer Action = "focus_explorer"
	FocusPreview  Action = "focus_preview"
	Quit          Action = "quit"
	Help          Action = "help"
	Cancel        Action = "cancel"
	Settings      Action = "settings"
	Search        Action = "search"
	ToggleHidden  Action = "toggle_hidden"
	Sort          Action = "sort"
	SortReverse   Action = "sort_reverse"
	Goto          Action = "goto"
	BookmarkAdd   Action = "bookmark_add"
	Bookmarks     Action = "bookmarks"
	Back          Action = "back"
	Forward       Action = "forward"
)

// Actions lists every action in help-display order.
var Actions = []Action{MoveDown, MoveUp, Parent, Enter, First, Last, HalfDown, HalfUp, ToggleMark, Create, Append, Extract, Delete, DeletePerm, FocusExplorer, FocusPreview, Search, ToggleHidden, Sort, SortReverse, Goto, BookmarkAdd, Bookmarks, Back, Forward, Cancel, Help, Settings, Quit}

// Defaults are the built-in bindings.
var Defaults = map[Action][]string{
	MoveDown:      {"j", "down"},
	MoveUp:        {"k", "up"},
	Parent:        {"h", "left"},
	Enter:         {"l", "right", "enter"},
	First:         {"g", "home"},
	Last:          {"G", "end"},
	HalfDown:      {"ctrl+d"},
	HalfUp:        {"ctrl+u"},
	ToggleMark:    {" "},
	Create:        {"a"},
	Append:        {"A"},
	Extract:       {"x"},
	Delete:        {"d"},
	DeletePerm:    {"D"},
	FocusExplorer: {"e"},
	FocusPreview:  {"p"},
	Search:        {"/"},
	ToggleHidden:  {"."},
	Sort:          {"s"},
	SortReverse:   {"S"},
	Goto:          {"~"},
	BookmarkAdd:   {"m"},
	Bookmarks:     {"'"},
	Back:          {"ctrl+o"},
	Forward:       {"tab"}, // terminals send ctrl+i as tab
	Quit:          {"q"},
	Help:          {"?"},
	Settings:      {","},
	Cancel:        {"ctrl+c"},
}

var named = map[string]string{
	"enter": "enter", "tab": "tab", "esc": "esc", "escape": "esc",
	"up": "up", "down": "down", "left": "left", "right": "right",
	"home": "home", "end": "end", "pgup": "pgup", "pgdown": "pgdown",
	"backspace": "backspace", "delete": "delete", "space": " ",
}

// Normalize validates a key spec and returns the canonical form matching
// Bubble Tea's key strings. Multi-key sequences such as "gg" are rejected.
func Normalize(spec string) (string, error) {
	if spec == "" {
		return "", fmt.Errorf("empty key")
	}
	if spec == " " {
		return " ", nil
	}
	if utf8.RuneCountInString(spec) == 1 {
		return spec, nil
	}
	lower := strings.ToLower(spec)
	if n, ok := named[lower]; ok {
		return n, nil
	}
	mod, rest, ok := strings.Cut(lower, "+")
	if !ok || rest == "" {
		return "", fmt.Errorf("invalid key %q (key sequences are not supported)", spec)
	}
	switch mod {
	case "ctrl", "alt":
		inner := spec[len(mod)+1:]
		if strings.Contains(inner, "+") && utf8.RuneCountInString(inner) > 1 {
			return "", fmt.Errorf("invalid key %q (only one modifier is supported)", spec)
		}
		base, err := Normalize(inner)
		if err != nil {
			return "", fmt.Errorf("invalid key %q", spec)
		}
		if utf8.RuneCountInString(base) == 1 {
			base = strings.ToLower(base)
		}
		return mod + "+" + base, nil
	case "shift":
		if utf8.RuneCountInString(rest) == 1 {
			return strings.ToUpper(rest), nil
		}
		if n, ok := named[rest]; ok && n != " " {
			return "shift+" + n, nil
		}
	}
	return "", fmt.Errorf("invalid key %q", spec)
}

// Map resolves key presses to actions.
type Map struct {
	byKey    map[string]Action
	byAction map[Action][]string
}

// New builds a Map from defaults plus overrides. An override replaces all
// keys of its action. Problems are returned as warnings; the Map is always
// usable.
func New(overrides map[string][]string) (*Map, []string) {
	var warns []string
	eff := map[Action][]string{}
	for a, ks := range Defaults {
		eff[a] = append([]string(nil), ks...)
	}
	valid := map[Action]bool{}
	for _, a := range Actions {
		valid[a] = true
	}

	names := make([]string, 0, len(overrides))
	for n := range overrides {
		names = append(names, n)
	}
	sort.Strings(names)

	overridden := map[Action]bool{}
	var unbound []string
	for _, name := range names {
		a := Action(name)
		if !valid[a] {
			warns = append(warns, fmt.Sprintf("config: unknown action %q ignored", name))
			continue
		}
		if len(overrides[name]) == 0 && overrides[name] != nil {
			eff[a] = nil
			overridden[a] = true
			unbound = append(unbound, name)
			continue
		}
		var keys []string
		for _, k := range overrides[name] {
			nk, err := Normalize(k)
			if err != nil {
				warns = append(warns, fmt.Sprintf("config: action %q: %v (ignored)", name, err))
				continue
			}
			keys = append(keys, nk)
		}
		if len(keys) == 0 {
			warns = append(warns, fmt.Sprintf("config: action %q has no valid keys; keeping defaults", name))
			continue
		}
		eff[a] = keys
		overridden[a] = true
	}

	m := &Map{byKey: map[string]Action{}, byAction: eff}
	claim := func(a Action, k string) {
		if prev, dup := m.byKey[k]; dup && prev != a {
			warns = append(warns, fmt.Sprintf("config: key %q is bound to both %q and %q; using %q",
				displayKey(k), prev, a, a))
		}
		m.byKey[k] = a
	}
	// Defaults first, then user-overridden actions win conflicts.
	for _, a := range Actions {
		if !overridden[a] {
			for _, k := range eff[a] {
				claim(a, k)
			}
		}
	}
	for _, a := range Actions {
		if overridden[a] {
			for _, k := range eff[a] {
				claim(a, k)
			}
		}
	}
	for _, n := range unbound {
		warns = append(warns, fmt.Sprintf("config: action %q is unbound", n))
	}
	// The settings menu must stay reachable.
	if len(m.Keys(Settings)) == 0 {
		fb := Defaults[Settings][0]
		warns = append(warns, fmt.Sprintf("config: settings has no usable key; using %q", fb))
		m.byAction[Settings] = []string{fb}
		m.byKey[fb] = Settings
	}
	return m, warns
}

// DefaultKeys returns the default keys of an action in display form.
func DefaultKeys(a Action) []string {
	out := make([]string, 0, len(Defaults[a]))
	for _, k := range Defaults[a] {
		out = append(out, displayKey(k))
	}
	return out
}

// Display converts a normalized key into the form used in config files and UI.
func Display(k string) string { return displayKey(k) }

// Lookup returns the action bound to a Bubble Tea key string.
func (m *Map) Lookup(key string) (Action, bool) {
	a, ok := m.byKey[key]
	return a, ok
}

// Keys returns the effective keys bound to an action (those that still win
// their binding), in display form.
func (m *Map) Keys(a Action) []string {
	var out []string
	for _, k := range m.byAction[a] {
		if m.byKey[k] == a {
			out = append(out, displayKey(k))
		}
	}
	return out
}

func displayKey(k string) string {
	if k == " " {
		return "space"
	}
	return k
}
