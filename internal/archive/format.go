// Package archive detects archive formats and drives external tools to list,
// create, and extract them.
package archive

import (
	"fmt"
	"os/exec"
	"strings"
	"sync"

	"zmux/internal/tools"
)

// Format identifies an archive format.
type Format string

const (
	Zip    Format = "zip"
	Tar    Format = "tar"
	TarGz  Format = "tar.gz"
	TarBz2 Format = "tar.bz2"
	TarXz  Format = "tar.xz"
	TarZst Format = "tar.zst"
	SevenZ Format = "7z"
	Rar    Format = "rar"
	Gz     Format = "gz"
	Bz2    Format = "bz2"
	Xz     Format = "xz"
	Zst    Format = "zst"
)

// CreatableFormats are offered in the create prompt, in display order.
var CreatableFormats = []Format{Zip, Tar, TarGz, TarBz2, TarXz, TarZst, SevenZ}

// extensions maps each format to its primary extension and aliases.
// Longer extensions must be matched first.
var extensions = []struct {
	ext string
	fmt Format
}{
	{".tar.gz", TarGz}, {".tgz", TarGz},
	{".tar.bz2", TarBz2}, {".tbz2", TarBz2}, {".tbz", TarBz2},
	{".tar.xz", TarXz}, {".txz", TarXz},
	{".tar.zst", TarZst}, {".tzst", TarZst},
	{".tar", Tar}, {".zip", Zip}, {".7z", SevenZ}, {".rar", Rar},
	{".gz", Gz}, {".bz2", Bz2}, {".xz", Xz}, {".zst", Zst},
}

// Ext returns the primary extension (with dot) for f.
func (f Format) Ext() string { return "." + string(f) }

// IsTar reports whether f is a tar archive, possibly compressed.
func (f Format) IsTar() bool {
	switch f {
	case Tar, TarGz, TarBz2, TarXz, TarZst:
		return true
	}
	return false
}

// Compressor returns the compressor tool for compressed formats, or "".
func (f Format) Compressor() string {
	switch f {
	case TarGz, Gz:
		return "gzip"
	case TarBz2, Bz2:
		return "bzip2"
	case TarXz, Xz:
		return "xz"
	case TarZst, Zst:
		return "zstd"
	}
	return ""
}

// FormatFromName returns the format implied by a file name's extension.
func FormatFromName(name string) (Format, bool) {
	l := strings.ToLower(name)
	for _, e := range extensions {
		if strings.HasSuffix(l, e.ext) {
			return e.fmt, true
		}
	}
	return "", false
}

// StripExt removes a recognized archive extension from name.
func StripExt(name string) string {
	l := strings.ToLower(name)
	for _, e := range extensions {
		if strings.HasSuffix(l, e.ext) {
			return name[:len(name)-len(e.ext)]
		}
	}
	return name
}

// StripAllExt removes all trailing recognized archive extensions, e.g.
// "a.tar.zst" -> "a". It never returns an empty string.
func StripAllExt(name string) string {
	out := name
	for {
		s := StripExt(out)
		if s == out || s == "" {
			break
		}
		out = s
	}
	return out
}

// Op is an operation performed with an external tool.
type Op int

const (
	OpList Op = iota
	OpCreate
	OpExtract
)

func (o Op) String() string {
	return [...]string{"list", "create", "extract"}[o]
}

// Backend is a resolved tool for one format and operation.
type Backend struct {
	Tool   string   // executable name (e.g. "7z")
	Kind   string   // argument/parser family: tar, zip, unzip, 7z, bsdtar, unrar, stream
	Extras []string // additional required tools (e.g. compressors)
}

// Registry resolves formats and operations to available tools.
type Registry struct {
	Finder *tools.Finder
	OSIDs  []string // from /etc/os-release, for install hints
}

// NewRegistry builds a Registry that probes $PATH.
func NewRegistry(osIDs []string) *Registry {
	return &Registry{Finder: tools.NewFinder(), OSIDs: osIDs}
}

type candidate struct {
	tool, kind string
}

var sevenZip = []string{"7z", "7zz", "7za", "7zr"}

func candidates(f Format, op Op) []candidate {
	var c []candidate
	add := func(kind string, names ...string) {
		for _, n := range names {
			c = append(c, candidate{n, kind})
		}
	}
	switch {
	case f == Zip:
		switch op {
		case OpList:
			add("unzip", "unzip")
			add("7z", sevenZip...)
			add("bsdtar", "bsdtar")
		case OpCreate:
			add("zip", "zip")
			add("7z", sevenZip...)
		case OpExtract:
			add("unzip", "unzip")
			add("7z", sevenZip...)
			add("bsdtar", "bsdtar")
		}
	case f.IsTar():
		add("tar", "tar")
		if op != OpCreate {
			add("bsdtar", "bsdtar")
		}
	case f == SevenZ:
		add("7z", sevenZip...)
		if op != OpCreate {
			add("bsdtar", "bsdtar")
		}
	case f == Rar:
		if op != OpCreate {
			add("unrar", "unrar")
			add("7z", sevenZip...)
			add("bsdtar", "bsdtar")
		}
	case f == Gz || f == Bz2 || f == Xz || f == Zst:
		if op != OpCreate {
			add("stream", f.Compressor())
		}
	}
	return c
}

// NeededTool names the tool to suggest installing when none is available.
func NeededTool(f Format, op Op) string {
	switch {
	case f == Zip && op == OpCreate:
		return "zip"
	case f == Zip:
		return "unzip"
	case f.IsTar():
		return "tar"
	case f == SevenZ:
		return "7z"
	case f == Rar:
		return "unrar"
	}
	return f.Compressor()
}

// Resolve returns the first usable backend for f and op, or an error that
// names the missing tool and, where possible, how to install it.
func (r *Registry) Resolve(f Format, op Op) (Backend, error) { return r.resolve(f, op, false) }

// resolve is Resolve; withPassword prefers 7z, which takes passwords on stdin.
func (r *Registry) resolve(f Format, op Op, withPassword bool) (Backend, error) {
	cands := candidates(f, op)
	if withPassword {
		cands = preferSevenZip(cands)
	}
	if len(cands) == 0 {
		return Backend{}, fmt.Errorf("%s is not supported for %s", op, f)
	}
	var extras []string
	if f.IsTar() && f.Compressor() != "" {
		extras = []string{f.Compressor()}
	}
	for _, c := range cands {
		if !r.Finder.Has(c.tool) {
			continue
		}
		if c.kind == "unrar" && isUnrarFree(c.tool) {
			continue
		}
		// Compressed tar needs its compressor for GNU tar; bsdtar is
		// self-contained for most formats.
		if c.kind == "tar" {
			missing := ""
			for _, e := range extras {
				if !r.Finder.Has(e) {
					missing = e
					break
				}
			}
			if missing != "" {
				continue
			}
		}
		b := Backend{Tool: c.tool, Kind: c.kind}
		if c.kind == "tar" {
			b.Extras = extras
		}
		return b, nil
	}
	need := NeededTool(f, op)
	if f.IsTar() && r.Finder.Has("tar") {
		for _, e := range extras {
			if !r.Finder.Has(e) {
				need = e
			}
		}
	}
	return Backend{}, &MissingToolError{Format: f, Op: op, Tool: need, Hint: tools.InstallHint(r.OSIDs, need)}
}

// Available reports whether f can be used for op.
func (r *Registry) Available(f Format, op Op) bool {
	_, err := r.Resolve(f, op)
	return err == nil
}

// MissingToolError is returned when no tool can handle a format.
type MissingToolError struct {
	Format Format
	Op     Op
	Tool   string
	Hint   string
}

func (e *MissingToolError) Error() string {
	return fmt.Sprintf("no tool available to %s %s: %s", e.Op, e.Format, e.Hint)
}

// isUnrarFree reports whether the unrar on PATH is the unrar-free clone, which
// lacks "lb" listing (it prints a partial listing and succeeds) and the -p<pw>
// form, so zmux prefers 7z/bsdtar over it.
func isUnrarFree(tool string) bool {
	if v, ok := unrarFree.Load(tool); ok {
		return v.(bool)
	}
	out, _ := exec.Command(tool).CombinedOutput()
	free := strings.Contains(string(out), "unrar-free")
	unrarFree.Store(tool, free)
	return free
}

var unrarFree sync.Map
