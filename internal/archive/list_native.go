package archive

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// maxLinkTarget bounds how much of a zip symlink's content is read as its target.
const maxLinkTarget = 4096

// tarStream is an open tar archive. Compressed archives are read through
// their own decompressor, so the bytes are the same ones tar would see.
type tarStream struct {
	r      io.Reader
	fh     *os.File // plain tar
	cmd    *exec.Cmd
	stderr *cappedBuffer
	comp   string
	cancel context.CancelFunc
}

// openTar opens the tar stream of path. Close it with finish.
func openTar(ctx context.Context, path string, f Format) (*tarStream, error) {
	ctx, cancel := context.WithCancel(ctx)
	s := &tarStream{cancel: cancel}
	if comp := f.Compressor(); comp != "" {
		cmd, stderr := newCmd(ctx, "", comp, "-dc", "--", path)
		out, err := cmd.StdoutPipe()
		if err != nil {
			cancel()
			return nil, err
		}
		if err := cmd.Start(); err != nil {
			cancel()
			return nil, err
		}
		// The tar reader makes many small reads; a pipe would turn each into a
		// system call, so compressed streams get a buffer. Plain files are not
		// wrapped, so tar can still skip file data by seeking.
		s.r, s.cmd, s.stderr, s.comp = bufio.NewReaderSize(out, 256<<10), cmd, stderr, comp
		return s, nil
	}
	fh, err := os.Open(path)
	if err != nil {
		cancel()
		return nil, err
	}
	s.r, s.fh = fh, fh
	return s, nil
}

// finish releases the stream. When stopped is false the stream was read to its
// end, and finish returns the decompressor's failure, if any. When stopped is
// true the decompressor is killed and its exit status is ignored.
func (s *tarStream) finish(stopped bool) error {
	defer s.cancel()
	if s.fh != nil {
		return s.fh.Close()
	}
	if stopped {
		s.cancel()
	}
	err := s.cmd.Wait()
	if stopped || err == nil {
		return nil
	}
	return toolError(s.comp, err, s.stderr)
}

// listTar lists a tar archive by reading its headers with archive/tar, so
// names and link targets come back exactly as stored, not as a tool prints
// them.
func listTar(ctx context.Context, path string, f Format, max int) (ListResult, error) {
	s, err := openTar(ctx, path, f)
	if err != nil {
		return ListResult{}, err
	}
	var res ListResult
	tr := tar.NewReader(s.r)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			s.finish(true)
			if ctx.Err() != nil {
				return res, ctx.Err()
			}
			return res, fmt.Errorf("tar: %w", err)
		}
		if len(res.Entries) >= max {
			res.Truncated = true
			break
		}
		res.Entries = append(res.Entries, tarEntry(h))
	}
	if res.Truncated {
		s.finish(true) // the decompressor's status no longer matters
		return res, nil
	}
	if err := s.finish(false); err != nil {
		return res, err
	}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	return res, nil
}

// tarEntry converts a tar header to an Entry. Mode is ls-style: a type letter
// (d directory, l symlink, h hard link, - file) followed by nine permission
// characters, so the link checks can rely on its first character.
func tarEntry(h *tar.Header) Entry {
	e := Entry{Path: h.Name, Size: h.Size, ModTime: h.ModTime}
	kind := byte('-')
	switch h.Typeflag {
	case tar.TypeDir:
		kind = 'd'
	case tar.TypeSymlink:
		kind, e.Link = 'l', h.Linkname
	case tar.TypeLink:
		kind, e.Link = 'h', h.Linkname
	case tar.TypeChar:
		kind = 'c'
	case tar.TypeBlock:
		kind = 'b'
	case tar.TypeFifo:
		kind = 'p'
	}
	e.IsDir = kind == 'd' || (kind == '-' && strings.HasSuffix(h.Name, "/"))
	e.Mode = string(kind) + permString(h.Mode)
	return e
}

// permString renders the nine permission characters of a Unix mode.
func permString(mode int64) string {
	const rwx = "rwxrwxrwx"
	b := []byte(rwx)
	for i := range b {
		if mode&(1<<(8-i)) == 0 {
			b[i] = '-'
		}
	}
	return string(b)
}

// listZip lists a zip archive with archive/zip, which needs no tool. A
// symlink's target is the content of its entry, read here so that it can be
// checked before anything is extracted. Encrypted content cannot be read, so
// such a link keeps an empty Link and is refused by extract.
func listZip(path string, max int) (ListResult, error) {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return ListResult{}, fmt.Errorf("zip: %w", err)
	}
	defer zr.Close()

	var res ListResult
	for _, f := range zr.File {
		if len(res.Entries) >= max {
			res.Truncated = true
			break
		}
		res.Entries = append(res.Entries, zipEntry(f))
	}
	return res, nil
}

// zipEntry converts a zip member to an Entry. A symlink's target is read from
// its content, and is "" when that content cannot be read.
func zipEntry(f *zip.File) Entry {
	fi := f.FileInfo()
	kind := byte('-')
	switch {
	case fi.IsDir():
		kind = 'd'
	case fi.Mode()&os.ModeSymlink != 0:
		kind = 'l'
	}
	e := Entry{
		Path:    f.Name,
		Size:    int64(f.UncompressedSize64),
		ModTime: f.Modified,
		IsDir:   kind == 'd' || strings.HasSuffix(f.Name, "/"),
		Mode:    string(kind) + permString(int64(fi.Mode().Perm())),
	}
	if kind == 'l' {
		e.Link = zipLinkTarget(f)
	}
	return e
}

// zipLinkTarget returns the target stored in a symlink entry, or "" when it
// cannot be read.
func zipLinkTarget(f *zip.File) string {
	rc, err := f.Open()
	if err != nil {
		return ""
	}
	defer rc.Close()
	data, err := io.ReadAll(io.LimitReader(rc, maxLinkTarget+1))
	if err != nil || len(data) == 0 || len(data) > maxLinkTarget {
		return ""
	}
	return string(data)
}
