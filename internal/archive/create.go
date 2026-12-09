package archive

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
)

// ErrExists is returned when the destination archive already exists and
// overwriting was not requested.
var ErrExists = errors.New("destination already exists")

// CreateOpts describes an archive to create.
type CreateOpts struct {
	Sources   []string // absolute paths
	DestDir   string
	Name      string // file name, with or without the format's extension
	Format    Format
	Overwrite bool
	Password  string // zip and 7z only
	// Store writes entries without compression (zip and 7z only).
	Store bool
	// OnOutput, when set, is called with the private folder the archive is
	// written in, before the tool starts. The tool may write a temporary file
	// there before renaming it, so the folder's total size is what grows.
	OnOutput func(workDir string)
}

// SupportsStore reports whether zmux can create f without compression.
func SupportsStore(f Format) bool { return f == Zip || f == SevenZ }

// FinalName returns Name with the format's extension ensured.
func (o CreateOpts) FinalName() string {
	if f, ok := FormatFromName(o.Name); ok && f == o.Format {
		return o.Name
	}
	return o.Name + o.Format.Ext()
}

// CommonParent returns the deepest directory containing all paths.
func CommonParent(paths []string) string {
	if len(paths) == 0 {
		return "/"
	}
	parent := filepath.Dir(paths[0])
	for _, p := range paths[1:] {
		d := filepath.Dir(p)
		for parent != "/" && d != parent && !strings.HasPrefix(d+"/", parent+"/") {
			parent = filepath.Dir(parent)
		}
	}
	return parent
}

// Create builds an archive and returns its final path. Output is written to
// a private temporary directory and renamed into place on success, so a
// failed or cancelled run leaves nothing behind.
func (r *Registry) Create(ctx context.Context, o CreateOpts) (string, error) {
	if len(o.Sources) == 0 {
		return "", errors.New("nothing to archive")
	}
	if o.Name == "" || strings.ContainsRune(o.Name, '/') {
		return "", errors.New("invalid archive name")
	}
	if o.Password != "" && !SupportsPassword(o.Format) {
		return "", fmt.Errorf("%s archives cannot be password protected", o.Format)
	}
	b, err := r.resolve(o.Format, OpCreate, o.Password != "")
	if err != nil {
		return "", err
	}
	dest, err := filepath.Abs(o.DestDir)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(dest); err != nil || !st.IsDir() {
		return "", fmt.Errorf("destination %q is not a directory", o.DestDir)
	}
	realDest := evalOr(dest)
	for _, s := range o.Sources {
		if dest == s || strings.HasPrefix(dest+"/", s+"/") ||
			(isSymlinkDir(s) && strings.HasPrefix(realDest+"/", evalOr(s)+"/")) {
			return "", fmt.Errorf("destination is inside the source %q", s)
		}
	}
	final := filepath.Join(dest, o.FinalName())
	if _, err := os.Lstat(final); err == nil && !o.Overwrite {
		return "", ErrExists
	}

	parent := CommonParent(o.Sources)
	names := make([]string, len(o.Sources))
	for i, s := range o.Sources {
		rel, err := filepath.Rel(parent, s)
		if err != nil {
			return "", err
		}
		names[i] = rel
	}

	work, err := os.MkdirTemp(dest, ".zmux-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	tmp := filepath.Join(work, o.FinalName())
	if o.OnOutput != nil {
		o.OnOutput(work)
	}

	var args []string
	stdin := stdinFor(b, o.Password, true)
	switch b.Kind {
	case "zip":
		// zip stores a folder symlink as a bare link, and refuses "link/",
		// so the contents of linked folders are passed as a file list.
		plain, list, err := zipLinkedSources(o.Sources, names)
		if err != nil {
			return "", err
		}
		names = plain
		if list != "" {
			stdin = list
		}
		head := []string{"-q", "-r", "-y", "-b", work}
		if o.Store {
			head = append(head, "-0")
		}
		if list != "" {
			head = append(head, "-@")
		}
		if o.Password != "" {
			head = append(head, "-P", o.Password)
		}
		args = append(append(head, tmp, "--"), names...)
	case "7z":
		names = followLinkedDirs(o.Sources, names)
		head := []string{"a", "-y", "-bd"}
		if o.Store {
			head = append(head, "-mx=0")
		}
		if o.Password != "" {
			head = append(head, "-p")
			if o.Format == SevenZ {
				head = append(head, "-mhe=on")
			} else {
				head = append(head, "-tzip", "-mem=AES256")
			}
		}
		args = append(append(head, tmp, "--"), names...)
	case "tar":
		flag := map[Format]string{Tar: "-cf", TarGz: "-czf", TarBz2: "-cjf", TarXz: "-cJf"}[o.Format]
		head := []string{flag, tmp}
		if o.Format == TarZst {
			head = []string{"--zstd", "-cf", tmp}
		}
		var tail []string
		var err error
		if head, tail, err = tarSources(b.Tool, head, parent, o.Sources, names); err != nil {
			return "", err
		}
		args = append(head, tail...)
	default:
		return "", fmt.Errorf("cannot create %s with %s", o.Format, b.Tool)
	}
	if err := runGroupIn(ctx, parent, stdin, nil, b.Tool, args...); err != nil {
		return "", redact(err, o.Password)
	}
	if err := os.Rename(tmp, final); err != nil {
		return "", err
	}
	return final, nil
}

func isSymlinkDir(p string) bool {
	if li, err := os.Lstat(p); err != nil || li.Mode()&os.ModeSymlink == 0 {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func evalOr(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}

// zipLinkedSources splits the sources into plain names and a newline separated
// list of every entry under linked folders, named after the link.
func zipLinkedSources(sources, names []string) ([]string, string, error) {
	var plain []string
	var list strings.Builder
	for i, s := range sources {
		if !isSymlinkDir(s) {
			plain = append(plain, names[i])
			continue
		}
		root := evalOr(s)
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil || p == root {
				return err
			}
			rel, _ := filepath.Rel(root, p)
			name := filepath.Join(names[i], rel)
			if strings.ContainsRune(name, '\n') {
				return fmt.Errorf("cannot archive %q: file name contains a newline", name)
			}
			if d.IsDir() {
				name += "/"
			}
			list.WriteString(name + "\n")
			return nil
		})
		if err != nil {
			return nil, "", err
		}
	}
	return plain, list.String(), nil
}

// followLinkedDirs appends a slash to sources that are symlinks to folders so
// that 7z archives the folder's contents instead of the bare link.
func followLinkedDirs(sources, names []string) []string {
	out := append([]string(nil), names...)
	for i, s := range sources {
		if isSymlinkDir(s) {
			out[i] += "/"
		}
	}
	return out
}

var bsdtarFlavor sync.Map

func isBsdtar(tool string) bool {
	if v, ok := bsdtarFlavor.Load(tool); ok {
		return v.(bool)
	}
	out, _ := exec.Command(tool, "--version").CombinedOutput()
	bsd := strings.Contains(string(out), "bsdtar")
	bsdtarFlavor.Store(tool, bsd)
	return bsd
}

// tarSources returns the tar arguments for the sources. A source that is a
// symlink to a folder would otherwise be stored as a bare link, so its target
// is archived under the link's name. Links inside folders stay links.
func tarSources(tool string, head []string, parent string, sources, names []string) ([]string, []string, error) {
	linked := false
	for _, s := range sources {
		linked = linked || isSymlinkDir(s)
	}
	tail := []string{"-C", parent, "--"}
	if !linked {
		return head, append(tail, names...), nil
	}
	if isBsdtar(tool) {
		return append(head, "-H"), append(tail, names...), nil
	}
	taken := map[string]bool{}
	for _, n := range names {
		taken[n] = true
	}
	var plain []string
	var linkedArgs []string
	for i, s := range sources {
		if !isSymlinkDir(s) {
			plain = append(plain, names[i])
			continue
		}
		target := evalOr(s)
		base := filepath.Base(target)
		if base != names[i] {
			if taken[base] {
				return nil, nil, fmt.Errorf("cannot archive link %q: its target name %q clashes with another source", names[i], base)
			}
			taken[base] = true
			head = append(head,
				"--transform=s,^"+sedPattern(base)+"$,"+sedReplacement(names[i])+",",
				"--transform=s,^"+sedPattern(base)+"/,"+sedReplacement(names[i])+"/,")
		}
		// Later -C options cannot follow "--", so guard a leading dash instead.
		if strings.HasPrefix(base, "-") {
			base = "./" + base
		}
		linkedArgs = append(linkedArgs, "-C", filepath.Dir(target), base)
	}
	tail = tail[:0]
	if len(plain) > 0 {
		tail = append(tail, "-C", parent)
		for _, n := range plain {
			if strings.HasPrefix(n, "-") {
				n = "./" + n
			}
			tail = append(tail, n)
		}
	}
	return head, append(tail, linkedArgs...), nil
}

func sedPattern(s string) string {
	return strings.NewReplacer(`\`, `\\`, ".", `\.`, "[", `\[`, "]", `\]`, "*", `\*`, "^", `\^`, "$", `\$`, ",", `\,`).Replace(s)
}

func sedReplacement(s string) string {
	return strings.NewReplacer(`\`, `\\`, "&", `\&`, ",", `\,`).Replace(s)
}

// SourceSize returns the total size of the regular files that an archive of
// sources would contain. Folders reached through a symlinked source are
// followed, as Create does; links inside folders are not counted.
func SourceSize(ctx context.Context, sources []string) (int64, error) {
	var total int64
	for _, s := range sources {
		root := s
		if isSymlinkDir(s) {
			root = evalOr(s)
		}
		fi, err := os.Stat(root)
		if err != nil {
			return 0, err
		}
		if !fi.IsDir() {
			total += fi.Size()
			continue
		}
		err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if err := ctx.Err(); err != nil {
				return err
			}
			if d.Type().IsRegular() {
				fi, err := d.Info()
				if err != nil {
					return err
				}
				total += fi.Size()
			}
			return nil
		})
		if err != nil {
			return 0, err
		}
	}
	return total, nil
}
