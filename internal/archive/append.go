package archive

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// AppendOpts describes files to add to an existing archive.
type AppendOpts struct {
	Target   string   // path of the archive to modify
	Sources  []string // absolute paths, stored at the archive's root
	Password string   // zip and 7z only; applied to the added entries
	// OnOutput is called with the private folder the updated copy is written
	// in, before the tool starts.
	OnOutput func(workDir string)
	// OnEntry is called with the path of each entry as the tool adds it.
	OnEntry func(path string)
}

// AppendFormat returns the format of the archive at path if zmux can add
// files to it, or an error saying why not.
func AppendFormat(path string) (Format, error) {
	f, ok := FormatFromName(filepath.Base(path))
	switch {
	case !ok:
		return "", errors.New("not a supported archive")
	case f == Zip || f == SevenZ || f.IsTar():
		return f, nil
	case f == Rar:
		return "", errors.New("rar archives cannot be modified")
	}
	return "", fmt.Errorf("%s files hold a single file and cannot be added to", f)
}

// Append adds the sources to the root of an existing archive. The work is done
// on a copy that replaces the archive only after the tool succeeds, so a
// failed or cancelled run leaves the archive as it was.
func (r *Registry) Append(ctx context.Context, o AppendOpts) error {
	if len(o.Sources) == 0 {
		return errors.New("nothing to add")
	}
	f, err := AppendFormat(o.Target)
	if err != nil {
		return err
	}
	if o.Password != "" && !SupportsPassword(f) {
		return fmt.Errorf("%s archives cannot be password protected", f)
	}
	target := evalOr(o.Target)
	if _, err := os.Stat(target); err != nil {
		return err
	}
	for _, s := range o.Sources {
		if s == o.Target || s == target {
			return errors.New("an archive cannot be added to itself")
		}
		if strings.HasPrefix(target+"/", evalOr(s)+"/") {
			return fmt.Errorf("the archive is inside the source %q", s)
		}
	}
	b, err := r.resolve(f, OpCreate, o.Password != "")
	if err != nil {
		return err
	}
	if f.IsTar() && f != Tar {
		if _, err := exec.LookPath(f.Compressor()); err != nil {
			return &MissingToolError{Format: f, Op: OpCreate, Tool: f.Compressor(), Hint: "install " + f.Compressor()}
		}
	}
	if f == Zip && o.Password != "" {
		if err := verifyZipPassword(ctx, b, target, o.Password); err != nil {
			return err
		}
	}

	parent := CommonParent(o.Sources)
	names := make([]string, len(o.Sources))
	for i, s := range o.Sources {
		if names[i], err = filepath.Rel(parent, s); err != nil {
			return err
		}
	}

	work, err := os.MkdirTemp(filepath.Dir(target), ".zmux-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	tmp := filepath.Join(work, filepath.Base(target))
	if o.OnOutput != nil {
		o.OnOutput(work)
	}

	var onLine func(string)
	if o.OnEntry != nil {
		bsd := b.Kind == "tar" && isBsdtar(b.Tool)
		kind := b.Kind
		onLine = func(line string) {
			if p, ok := parseEntryLine(kind, bsd, line); ok {
				o.OnEntry(p)
			}
		}
	}

	if f.IsTar() {
		err = appendTar(ctx, b, f, target, tmp, work, parent, o.Sources, names, onLine)
	} else {
		if err = copyFile(ctx, target, tmp); err != nil {
			return err
		}
		var args []string
		stdin := stdinFor(b, o.Password, true)
		if b.Kind == "zip" {
			var list string
			args, list, err = zipArgs(work, tmp, o.Password, false, o.Sources, names)
			if err != nil {
				return err
			}
			if list != "" {
				stdin = list
			}
		} else {
			args = sevenArgs(f, tmp, o.Password, false, o.Sources, names)
		}
		err = runGroupLines(ctx, parent, stdin, onLine, b.Tool, args...)
		if err != nil && b.Kind == "7z" {
			var te *ToolError
			text := ""
			if errors.As(err, &te) {
				text = te.Stderr + te.Output
			}
			err = classifyPassword(b, o.Password, err, text)
		}
	}
	if err != nil {
		return redact(err, o.Password)
	}
	return os.Rename(tmp, target)
}

// appendTar adds to a tar archive. Compressed tars cannot be appended to, so
// they are decompressed to a temporary tar and compressed again afterwards.
func appendTar(ctx context.Context, b Backend, f Format, target, tmp, work, parent string, sources, names []string, onLine func(string)) error {
	plain := tmp
	comp := f.Compressor()
	if comp == "" {
		if err := copyFile(ctx, target, tmp); err != nil {
			return err
		}
	} else {
		plain = filepath.Join(work, "plain.tar")
		if err := pipeTo(ctx, work, plain, comp, "-dc", "--", target); err != nil {
			return err
		}
	}
	head, tail, err := tarSources(b.Tool, []string{"-rvf", plain}, parent, sources, names)
	if err != nil {
		return err
	}
	if err := runGroupLines(ctx, parent, "", onLine, b.Tool, append(head, tail...)...); err != nil {
		return err
	}
	if comp == "" {
		return nil
	}
	if err := pipeTo(ctx, work, tmp, comp, "-c", "--", plain); err != nil {
		return err
	}
	return os.Remove(plain)
}

// pipeTo runs a tool whose standard output is written to the file out.
func pipeTo(ctx context.Context, dir, out, tool string, args ...string) error {
	fh, err := os.Create(out)
	if err != nil {
		return err
	}
	defer fh.Close()
	if err := runGroup(ctx, dir, fh, tool, args...); err != nil {
		return err
	}
	return fh.Close()
}

type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// copyFile copies src to dst with src's permissions, stopping on cancellation.
func copyFile(ctx context.Context, src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, st.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, ctxReader{ctx, in}); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// verifyZipPassword checks pw against the first encrypted entry of the zip,
// because zip would otherwise accept a wrong password and add the new entries
// under it. Without unzip the check is skipped.
func verifyZipPassword(ctx context.Context, b Backend, path, pw string) error {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return nil
	}
	name := ""
	for _, f := range zr.File {
		if f.Flags&0x1 != 0 && !strings.HasSuffix(f.Name, "/") {
			name = f.Name
			break
		}
	}
	zr.Close()
	if name == "" {
		return nil
	}
	// zip cannot read AES entries, and 7z is the tool used with passwords.
	test := func() error {
		if b.Kind == "7z" {
			return runGroupIn(ctx, "", pw+"\n", io.Discard, b.Tool, "t", "-y", "-bd", "--", path, name)
		}
		unzip, err := exec.LookPath("unzip")
		if err != nil {
			return nil
		}
		return runGroup(ctx, "", io.Discard, unzip, "-tqq", "-P", pw, "--", path, globEscape(name))
	}
	if err := test(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return ErrBadPassword
	}
	return nil
}

// RootConflicts returns which of names already exist at the root of the
// archive. A protected archive may return ErrPasswordRequired or
// ErrBadPassword.
func (r *Registry) RootConflicts(ctx context.Context, target string, names []string, pw string) ([]string, error) {
	f, err := AppendFormat(target)
	if err != nil {
		return nil, err
	}
	res, err := r.ListPassword(ctx, target, f, math.MaxInt32, pw)
	if err != nil {
		return nil, err
	}
	root := map[string]bool{}
	for _, e := range res.Entries {
		p := strings.TrimPrefix(e.Path, "./")
		if i := strings.IndexByte(p, '/'); i >= 0 {
			p = p[:i]
		}
		root[p] = true
	}
	var out []string
	for _, n := range names {
		if root[n] {
			out = append(out, n)
		}
	}
	return out, nil
}
