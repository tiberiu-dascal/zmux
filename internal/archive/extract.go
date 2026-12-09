package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const maxValidateEntries = 2_000_000

// ErrUnsafePath is returned when an archive entry would escape the target.
var ErrUnsafePath = errors.New("unsafe entry path")

// UnsafeEntry reports whether an entry path is absolute or escapes upward.
func UnsafeEntry(p string) bool {
	p = strings.ReplaceAll(p, "\\", "/")
	if strings.HasPrefix(p, "/") {
		return true
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return true
		}
	}
	return false
}

// UniqueDir creates and returns a new directory in parent named base, or
// base_N where N is one more than the highest existing suffix (1 if none).
func UniqueDir(parent, base string) (string, error) {
	for attempt := 0; attempt < 20; attempt++ {
		first := filepath.Join(parent, base)
		if err := os.Mkdir(first, 0o755); err == nil {
			return first, nil
		} else if !os.IsExist(err) {
			return "", err
		}
		max := 0
		ents, err := os.ReadDir(parent)
		if err != nil {
			return "", err
		}
		for _, e := range ents {
			rest, ok := strings.CutPrefix(e.Name(), base+"_")
			if !ok || rest == "" || strings.Trim(rest, "0123456789") != "" {
				continue
			}
			if n, err := strconv.Atoi(rest); err == nil && n > max {
				max = n
			}
		}
		p := filepath.Join(parent, fmt.Sprintf("%s_%d", base, max+1))
		if err := os.Mkdir(p, 0o755); err == nil {
			return p, nil
		} else if !os.IsExist(err) {
			return "", err
		}
		// Lost a race for the name: rescan.
	}
	return "", errors.New("could not find a free folder name")
}

// Extract extracts the archive at path (of format f) into a new folder next to
// it and returns the folder. The folder is removed on failure or cancellation.
func (r *Registry) Extract(ctx context.Context, path string, f Format) (string, error) {
	return r.ExtractPassword(ctx, path, f, "")
}

// ExtractPassword is Extract for a protected archive. It returns
// ErrPasswordRequired or ErrBadPassword when the password is the problem, and
// leaves nothing behind in that case.
func (r *Registry) ExtractPassword(ctx context.Context, path string, f Format, pw string) (string, error) {
	return r.extract(ctx, path, f, pw, "")
}

// ExtractEntry extracts only the file or folder entry (a folder with
// everything below it) into a new folder next to the archive, keeping its path.
// The entry is matched literally, not as a pattern.
func (r *Registry) ExtractEntry(ctx context.Context, path string, f Format, pw, entry string) (string, error) {
	entry = strings.TrimSuffix(entry, "/")
	if entry == "" || UnsafeEntry(entry) {
		return "", fmt.Errorf("%w: %q", ErrUnsafePath, entry)
	}
	return r.extract(ctx, path, f, pw, entry)
}

func (r *Registry) extract(ctx context.Context, path string, f Format, pw, entry string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	// Zip needs no tool when it is read in-process: unzip is only used for
	// protected archives, which the standard library cannot decrypt.
	if f == Zip && pw == "" && canReadZip(abs) {
		return extractNativeTo(ctx, abs, f, entry)
	}
	b, err := r.resolve(f, OpExtract, pw != "")
	if err != nil {
		return "", err
	}
	if f.IsTar() {
		return extractNativeTo(ctx, abs, f, entry)
	}

	if entry != "" && b.Kind == "stream" {
		return "", errors.New("single-file archives have no entries to pick")
	}

	isDir := false
	// Refuse archives whose entries would land outside the target.
	if b.Kind != "stream" {
		res, err := r.ListPassword(ctx, abs, f, maxValidateEntries, pw)
		if err != nil {
			return "", err
		}
		found := entry == ""
		for _, e := range res.Entries {
			if UnsafeEntry(e.Path) {
				return "", fmt.Errorf("%w: %q (archive rejected, nothing extracted)", ErrUnsafePath, e.Path)
			}
			if unsafeLink(e) {
				return "", fmt.Errorf("%w: link %q -> %q (archive rejected, nothing extracted)", ErrUnsafePath, e.Path, e.Link)
			}
			if e.Link == "" && isSymlinkMode(e.Mode) {
				return "", fmt.Errorf("%w: symbolic link %q has no target in the listing, so zmux cannot check it (archive rejected, nothing extracted)", ErrUnsafePath, e.Path)
			}
			p := strings.TrimSuffix(e.Path, "/")
			if entry != "" && p == entry {
				found = true
				isDir = isDir || e.IsDir
			} else if entry != "" && strings.HasPrefix(p, entry+"/") {
				found, isDir = true, true
			}
		}
		if !found {
			return "", fmt.Errorf("%q is not in the archive", entry)
		}
	}

	base := StripAllExt(filepath.Base(abs))
	target, err := UniqueDir(filepath.Dir(abs), base)
	if err != nil {
		return "", err
	}

	run := func(b Backend) error {
		var runErr error
		switch b.Kind {
		case "tar":
			args := []string{"-xf", abs, "-C", target, "--no-same-owner"}
			if entry != "" {
				args = append(args, "--no-wildcards", "--", entry)
			}
			runErr = runGroup(ctx, target, nil, b.Tool, args...)
		case "bsdtar":
			args := []string{"-xf", abs, "-C", target, "--no-same-owner"}
			if pw != "" {
				args = append(args, "--passphrase", pw)
			}
			if entry != "" {
				args = append(args, "--", globEscape(entry))
			}
			runErr = runGroup(ctx, target, nil, b.Tool, args...)
		case "unzip":
			var args []string
			if pw != "" {
				args = append(args, "-P", pw)
			}
			args = append(args, abs)
			if entry != "" {
				if isDir {
					args = append(args, globEscape(entry)+"/*")
				} else {
					args = append(args, globEscape(entry))
				}
			}
			runErr = runGroup(ctx, target, nil, b.Tool, args...)
		case "7z":
			args := []string{"x", "-y", "-bd", "-o" + target, "--", abs}
			if entry != "" {
				args = []string{"x", "-y", "-bd", "-spd", "-o" + target, "--", abs, entry}
			}
			runErr = runGroupIn(ctx, target, stdinFor(b, pw, false), nil, b.Tool, args...)
		case "unrar":
			args := []string{"x", "-y", passArg(pw), "--", abs}
			if entry != "" {
				args = append(args, entry)
			}
			runErr = runGroup(ctx, target, nil, b.Tool, append(args, target+"/")...)
		case "stream":
			runErr = extractStream(ctx, b.Tool, abs, target, StripExt(filepath.Base(abs)))
		}
		if runErr != nil {
			var te *ToolError
			text := ""
			if errors.As(runErr, &te) {
				text = te.Stderr + te.Output
			}
			runErr = redact(classifyPassword(b, pw, runErr, text), pw)
		}
		return runErr
	}
	runErr := run(b)
	// unzip cannot read AES-encrypted zips (exit 81); 7z can.
	if b.Kind == "unzip" && exitCode(runErr) == 81 {
		if tool, ok := r.Finder.First(sevenZip...); ok {
			runErr = run(Backend{Tool: tool, Kind: "7z"})
		}
	}
	if runErr == nil {
		runErr = checkLinksOnDisk(target)
	}
	if runErr != nil {
		os.RemoveAll(target)
		return "", runErr
	}
	return target, nil
}

func extractStream(ctx context.Context, tool, abs, target, name string) error {
	out, err := os.Create(filepath.Join(target, name))
	if err != nil {
		return err
	}
	defer out.Close()
	return runGroup(ctx, target, out, tool, "-dc", "--", abs)
}

// MaxBrowseEntries bounds the listing loaded for tree browsing and search.
const MaxBrowseEntries = maxValidateEntries

// globEscape backslash-escapes pattern characters for tools that always
// treat their path arguments as patterns.
func globEscape(s string) string {
	var b strings.Builder
	// unzip would read a leading "-" as an option; a character class is a pattern.
	if strings.HasPrefix(s, "-") {
		b.WriteString("[-]")
		s = s[1:]
	}
	for _, r := range s {
		if strings.ContainsRune(`*?[]\`, r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// isSymlinkMode reports whether a listing's permission string is a symlink.
func isSymlinkMode(mode string) bool { return strings.HasPrefix(mode, "l") }

// unsafeLink reports whether a listed link could point outside the target
// folder. A hard link names another member from the archive root, so it must
// be a relative path that stays inside. A symlink is relative to the folder
// that holds it, so its target is resolved from there.
func unsafeLink(e Entry) bool {
	if e.Link == "" {
		return false
	}
	if strings.HasPrefix(e.Link, "/") {
		return true
	}
	if strings.HasPrefix(e.Mode, "h") {
		return UnsafeEntry(e.Link)
	}
	return UnsafeEntry(path.Join(path.Dir(e.Path), e.Link))
}

// checkLinksOnDisk walks an extracted folder and fails if any symlink in it
// points outside the folder, either lexically or once other links are
// followed. It is the last check on the output: a link can be followed while
// extraction runs, so unsafeLink must reject what it can see first.
func checkLinksOnDisk(dir string) error {
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return err
	}
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&fs.ModeSymlink == 0 {
			return nil
		}
		target, err := os.Readlink(p)
		if err != nil {
			return err
		}
		escape := fmt.Errorf("%w: symbolic link %q -> %q points outside the folder (nothing kept)", ErrUnsafePath, p, target)
		if filepath.IsAbs(target) || !within(dir, filepath.Join(filepath.Dir(p), target)) {
			return escape
		}
		if rp, err := filepath.EvalSymlinks(p); err == nil && !within(realDir, rp) {
			return escape
		}
		return nil
	})
}

// within reports whether p is root or lies below it. Both must be cleaned,
// absolute paths.
func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// canReadZip reports whether the standard library can read the zip at path
// and none of its contents are encrypted, so it can be extracted in-process.
func canReadZip(path string) bool {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return false
	}
	zr.Close()
	return !ZipEncrypted(path)
}

// extractNativeTo extracts abs into a new folder next to it in one pass, and
// removes the folder if the archive is refused or fails.
func extractNativeTo(ctx context.Context, abs string, f Format, entry string) (string, error) {
	target, err := UniqueDir(filepath.Dir(abs), StripAllExt(filepath.Base(abs)))
	if err != nil {
		return "", err
	}
	err = extractNative(ctx, abs, f, entry, target)
	if err == nil {
		err = checkLinksOnDisk(target)
	}
	if err != nil {
		os.RemoveAll(target)
		return "", err
	}
	return target, nil
}
