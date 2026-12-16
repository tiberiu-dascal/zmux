// Package config loads zmux's TOML configuration. Loading never fails hard:
// problems are returned as warnings and defaults apply.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"sync"

	"github.com/BurntSushi/toml"
)

// Config holds raw user settings; validation of actions and colors happens in
// the keymap and theme packages.
type Config struct {
	Theme          string
	Keys           map[string][]string
	ThemeOverrides map[string]string
	// Opaque paints the theme background; by default the terminal's own
	// background (and any transparency) shows through.
	Opaque bool
	// Bookmarks are absolute folder paths, in the order they were added.
	Bookmarks []string
	// Unknown lists top-level settings zmux does not understand; they are
	// dropped when settings are saved.
	Unknown []string
}

// Path returns the config file location.
func Path() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "zmux", "config.toml")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "zmux", "config.toml")
}

// Load reads the config file at path. A missing file is not an error.
func Load(path string) (Config, []string) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || path == "" {
			return Config{}, nil
		}
		return Config{}, []string{fmt.Sprintf("config: cannot read %s: %v", path, err)}
	}
	return Parse(string(data))
}

// Parse parses TOML config text.
func Parse(text string) (Config, []string) {
	var warns []string
	var raw map[string]any
	if _, err := toml.Decode(text, &raw); err != nil {
		var pe toml.ParseError
		if errors.As(err, &pe) {
			return Config{}, []string{fmt.Sprintf("config: line %d: %s; using defaults", pe.Position.Line, pe.Message)}
		}
		return Config{}, []string{fmt.Sprintf("config: %v; using defaults", err)}
	}

	cfg := Config{Keys: map[string][]string{}, ThemeOverrides: map[string]string{}}
	for _, k := range sortedKeys(raw) {
		switch k {
		case "theme":
			if s, ok := raw[k].(string); ok {
				cfg.Theme = s
			} else {
				warns = append(warns, "config: \"theme\" must be a string; ignored")
			}
		case "transparent_background":
			if b, ok := raw[k].(bool); ok {
				cfg.Opaque = !b
			} else {
				warns = append(warns, "config: \"transparent_background\" must be true or false; ignored")
			}
		case "bookmarks":
			list, err := stringList(raw[k])
			if err != nil {
				warns = append(warns, fmt.Sprintf("config: \"bookmarks\": %v; ignored", err))
				continue
			}
			for _, b := range list {
				switch {
				case !filepath.IsAbs(b):
					warns = append(warns, fmt.Sprintf("config: bookmark %q is not an absolute path; ignored", b))
				case slices.Contains(cfg.Bookmarks, filepath.Clean(b)):
				default:
					cfg.Bookmarks = append(cfg.Bookmarks, filepath.Clean(b))
				}
			}
		case "keys":
			tbl, ok := raw[k].(map[string]any)
			if !ok {
				warns = append(warns, "config: [keys] must be a table; ignored")
				continue
			}
			for _, action := range sortedKeys(tbl) {
				keys, err := stringList(tbl[action])
				if err != nil {
					warns = append(warns, fmt.Sprintf("config: keys.%s: %v; ignored", action, err))
					continue
				}
				cfg.Keys[action] = keys
			}
		case "theme_overrides":
			tbl, ok := raw[k].(map[string]any)
			if !ok {
				warns = append(warns, "config: [theme_overrides] must be a table; ignored")
				continue
			}
			for _, role := range sortedKeys(tbl) {
				if s, ok := tbl[role].(string); ok {
					cfg.ThemeOverrides[role] = s
				} else {
					warns = append(warns, fmt.Sprintf("config: theme_overrides.%s must be a string; ignored", role))
				}
			}
		default:
			cfg.Unknown = append(cfg.Unknown, k)
			warns = append(warns, fmt.Sprintf("config: unknown setting %q ignored", k))
		}
	}
	return cfg, warns
}

func stringList(v any) ([]string, error) {
	switch x := v.(type) {
	case string:
		return []string{x}, nil
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			s, ok := e.(string)
			if !ok {
				return nil, errors.New("must be a string or list of strings")
			}
			out = append(out, s)
		}
		return out, nil
	}
	return nil, errors.New("must be a string or list of strings")
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

type fileFormat struct {
	Theme       string            `toml:"theme,omitempty"`
	Bookmarks   []string          `toml:"bookmarks,omitempty"`
	Transparent bool              `toml:"transparent_background"`
	Keys        map[string]any    `toml:"keys,omitempty"`
	Overrides   map[string]string `toml:"theme_overrides,omitempty"`
}

var (
	backupMu  sync.Mutex
	backedUp  = map[string]bool{}
	errNoPath = errors.New("no config location available")
)

// Save writes cfg to path atomically. Before the first write of a session
// an existing file is copied to path+".bak". Comments and unknown settings
// in the old file are not preserved.
func Save(path string, cfg Config) error {
	if path == "" {
		return errNoPath
	}
	f := fileFormat{Theme: cfg.Theme, Transparent: !cfg.Opaque, Overrides: cfg.ThemeOverrides, Bookmarks: cfg.Bookmarks}
	if len(cfg.Keys) > 0 {
		f.Keys = map[string]any{}
		for a, ks := range cfg.Keys {
			f.Keys[a] = append([]string{}, ks...)
		}
	}
	var buf bytes.Buffer
	if err := toml.NewEncoder(&buf).Encode(f); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	backupMu.Lock()
	if !backedUp[path] {
		if old, err := os.ReadFile(path); err == nil {
			if err := os.WriteFile(path+".bak", old, 0o644); err != nil {
				backupMu.Unlock()
				return fmt.Errorf("cannot write backup: %w", err)
			}
		}
		backedUp[path] = true
	}
	backupMu.Unlock()

	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(buf.Bytes()); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
