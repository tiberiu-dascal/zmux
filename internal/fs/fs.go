// Package fs provides the explorer's view of a directory tree behind a Source
// interface, so other sources (e.g. archives) can be added later.
package fs

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Entry is one item shown in the explorer.
type Entry struct {
	Name    string
	Path    string
	IsDir   bool
	IsLink  bool
	Size    int64
	Mode    fs.FileMode
	ModTime time.Time
}

// Source lists directories and navigates upward.
type Source interface {
	List(dir string) ([]Entry, error)
	Parent(dir string) string
}

// Local is the real filesystem.
type Local struct{}

// List returns the entries of dir, directories first, then by name.
func (Local) List(dir string) ([]Entry, error) {
	des, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(des))
	for _, de := range des {
		info, err := de.Info()
		if err != nil {
			continue // vanished between readdir and stat
		}
		e := Entry{
			Name:    de.Name(),
			Path:    filepath.Join(dir, de.Name()),
			IsDir:   info.IsDir(),
			IsLink:  info.Mode()&fs.ModeSymlink != 0,
			Size:    info.Size(),
			Mode:    info.Mode(),
			ModTime: info.ModTime(),
		}
		if e.IsLink {
			if st, err := os.Stat(e.Path); err == nil {
				e.IsDir = st.IsDir()
				e.Size = st.Size()
			}
		}
		out = append(out, e)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].IsDir != out[j].IsDir {
			return out[i].IsDir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}

// Parent returns the parent directory of dir.
func (Local) Parent(dir string) string { return filepath.Dir(dir) }
