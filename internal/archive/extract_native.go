package archive

import (
	"archive/tar"
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// sink writes archive entries into a folder. Each entry is checked as it is
// read, before anything for it is written, so an unsafe entry stops the
// extraction at that point. The caller removes the folder on failure.
type sink struct {
	root  string
	only  string          // extract only this entry and what is below it; "" for all
	found bool            // whether only was seen in the archive
	buf   []byte          // copy buffer shared by all files, so each file allocates nothing
	dirs  map[string]bool // folders already created, to skip repeated checks
}

// ensureDir creates dir and its parents once; later calls for it are free.
func (s *sink) ensureDir(dir string) error {
	if s.dirs == nil {
		s.dirs = map[string]bool{}
	}
	if s.dirs[dir] {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	s.dirs[dir] = true
	return nil
}

// create makes a new entry at dest with fn, which must fail with an
// os.IsExist error when dest is taken. An existing non-folder is replaced, so
// that a later entry never writes through a link an earlier one created. A
// folder is not replaced.
func create(dest string, fn func() error) error {
	err := fn()
	if !os.IsExist(err) {
		return err
	}
	fi, lerr := os.Lstat(dest)
	if lerr != nil {
		return lerr
	}
	if fi.IsDir() {
		return fmt.Errorf("cannot replace folder %q with an entry of the same name", dest)
	}
	if err := os.Remove(dest); err != nil {
		return err
	}
	return fn()
}

// add checks one entry and, when it is selected, writes it. body yields the
// content of a regular file.
func (s *sink) add(e Entry, body io.Reader) error {
	if UnsafeEntry(e.Path) {
		return fmt.Errorf("%w: %q (archive rejected, nothing extracted)", ErrUnsafePath, e.Path)
	}
	if unsafeLink(e) {
		return fmt.Errorf("%w: link %q -> %q (archive rejected, nothing extracted)", ErrUnsafePath, e.Path, e.Link)
	}
	if e.Link == "" && isSymlinkMode(e.Mode) {
		return fmt.Errorf("%w: symbolic link %q has no target in the listing, so zmux cannot check it (archive rejected, nothing extracted)", ErrUnsafePath, e.Path)
	}
	p := strings.TrimSuffix(e.Path, "/")
	if s.only != "" {
		if p != s.only && !strings.HasPrefix(p, s.only+"/") {
			return nil
		}
		s.found = true
	}
	dest := filepath.Join(s.root, filepath.FromSlash(p))
	mode := e.Mode
	if mode == "" {
		mode = "-"
	}
	switch mode[0] {
	case 'd':
		return mkdirEntry(dest, modeBits(mode))
	case 'l':
		if err := s.ensureDir(filepath.Dir(dest)); err != nil {
			return err
		}
		return create(dest, func() error { return os.Symlink(e.Link, dest) })
	case 'h':
		if err := s.ensureDir(filepath.Dir(dest)); err != nil {
			return err
		}
		target := filepath.Join(s.root, filepath.FromSlash(e.Link))
		return create(dest, func() error { return os.Link(target, dest) })
	case '-':
		if body == nil {
			body = strings.NewReader("")
		}
		return s.writeFile(dest, modeBits(mode), e.ModTime, body)
	}
	return fmt.Errorf("%w: %q is not a file, folder or link", ErrUnsafePath, e.Path)
}

// modeBits returns the permission bits of an ls-style mode string.
func modeBits(mode string) fs.FileMode {
	var m fs.FileMode
	if len(mode) < 10 {
		return 0o644
	}
	for i, c := range mode[1:10] {
		if c != '-' {
			m |= 1 << (8 - i)
		}
	}
	return m
}

func mkdirEntry(dest string, perm fs.FileMode) error {
	if fi, err := os.Lstat(dest); err == nil && !fi.IsDir() {
		if err := os.Remove(dest); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(dest, 0o700); err != nil {
		return err
	}
	return os.Chmod(dest, perm|0o700)
}

func (s *sink) writeFile(dest string, perm fs.FileMode, mtime time.Time, body io.Reader) error {
	if s.buf == nil {
		s.buf = make([]byte, 64*1024)
	}
	if err := s.ensureDir(filepath.Dir(dest)); err != nil {
		return err
	}
	var f *os.File
	err := create(dest, func() error {
		var err error
		// The permissions are given at creation, so no chmod is needed.
		f, err = os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm|0o400)
		return err
	})
	if err != nil {
		return err
	}
	// Wrapping hides os.File.ReadFrom, which would allocate its own buffer
	// for every file; the shared one is used instead.
	if _, err := io.CopyBuffer(struct{ io.Writer }{f}, body, s.buf); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if !mtime.IsZero() {
		os.Chtimes(dest, mtime, mtime)
	}
	return nil
}

// extractNative extracts the tar or zip archive at path into target in one
// pass. Entries are checked as they are read; see sink.add.
func extractNative(ctx context.Context, path string, f Format, entry, target string) error {
	s := &sink{root: target, only: entry}
	var err error
	if f == Zip {
		err = extractZipNative(ctx, path, s)
	} else {
		err = extractTarNative(ctx, path, f, s)
	}
	if err != nil {
		return err
	}
	if entry != "" && !s.found {
		return fmt.Errorf("%q is not in the archive", entry)
	}
	return nil
}

func extractTarNative(ctx context.Context, path string, f Format, s *sink) error {
	st, err := openTar(ctx, path, f)
	if err != nil {
		return err
	}
	tr := tar.NewReader(st.r)
	for {
		if err := ctx.Err(); err != nil {
			st.finish(true)
			return err
		}
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			st.finish(true)
			return fmt.Errorf("tar: %w", err)
		}
		if err := s.add(tarEntry(h), tr); err != nil {
			st.finish(true)
			return err
		}
	}
	return st.finish(false)
}

func extractZipNative(ctx context.Context, path string, s *sink) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return fmt.Errorf("zip: %w", err)
	}
	defer zr.Close()
	for _, zf := range zr.File {
		if err := ctx.Err(); err != nil {
			return err
		}
		e := zipEntry(zf)
		if e.Mode == "" || e.Mode[0] != '-' {
			if err := s.add(e, nil); err != nil {
				return err
			}
			continue
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		err = s.add(e, rc)
		rc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}
