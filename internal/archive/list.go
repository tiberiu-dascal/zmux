package archive

import (
	"bufio"
	"context"
	"io"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Entry is one item inside an archive.
type Entry struct {
	Path    string
	Size    int64
	ModTime time.Time
	Mode    string
	IsDir   bool
	Link    string
}

// ListResult is the (possibly truncated) listing of an archive.
type ListResult struct {
	Entries   []Entry
	Truncated bool
}

type emitFunc func(Entry) bool

// List lists up to max entries of the archive at path using an available tool.
func (r *Registry) List(ctx context.Context, path string, f Format, max int) (ListResult, error) {
	return r.ListPassword(ctx, path, f, max, "")
}

// ListPassword is List for a protected archive. It returns ErrPasswordRequired
// or ErrBadPassword when the password is the problem.
func (r *Registry) ListPassword(ctx context.Context, path string, f Format, max int, pw string) (ListResult, error) {
	b, err := r.resolve(f, OpList, pw != "")
	if err != nil {
		return ListResult{}, err
	}
	if b.Kind == "stream" {
		name := StripExt(filepath.Base(path))
		return ListResult{Entries: []Entry{{Path: name}}}, nil
	}

	var args []string
	var parse func(io.Reader, emitFunc) error
	switch b.Kind {
	case "tar":
		args, parse = []string{"-tvf", path, "--quoting-style=literal"}, parseGNUTar
	case "bsdtar":
		args, parse = []string{"-tvf", path}, parseBSDTar
	case "unzip":
		args, parse = []string{"-Z", "-l", path}, parseZipInfo
	case "7z":
		args, parse = []string{"l", "-slt", "--", path}, parse7z
	case "unrar":
		args, parse = []string{"lb", passArg(pw), "--", path}, parseNames
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	cmd, stderr := newCmd(ctx, "", b.Tool, args...)
	if in := stdinFor(b, pw, false); in != "" {
		cmd.Stdin = strings.NewReader(in)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return ListResult{}, err
	}
	if err := cmd.Start(); err != nil {
		return ListResult{}, err
	}

	// 7z prints its password prompt and errors on stdout.
	text := &cappedBuffer{n: 4096}
	var res ListResult
	perr := parse(io.TeeReader(out, text), func(e Entry) bool {
		if len(res.Entries) >= max {
			res.Truncated = true
			return false
		}
		res.Entries = append(res.Entries, e)
		return true
	})
	if res.Truncated {
		cancel()
		io.Copy(io.Discard, out)
	}
	werr := cmd.Wait()
	if res.Truncated {
		return res, nil
	}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	if werr != nil {
		terr := toolError(b.Tool, werr, stderr)
		return res, redact(classifyPassword(b, pw, terr, stderr.buf.String()+text.buf.String()), pw)
	}
	return res, perr
}

func newScanner(r io.Reader) *bufio.Scanner {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 64*1024), 1024*1024)
	return s
}

var gnuTarRe = regexp.MustCompile(`^(\S{10})\s+(\S+)\s+(\S+)\s+(\d{4}-\d{2}-\d{2})\s+(\d{2}:\d{2})(?::\d{2})?\s(.*)$`)

func parseGNUTar(r io.Reader, emit emitFunc) error {
	sc := newScanner(r)
	for sc.Scan() {
		line := sc.Text()
		m := gnuTarRe.FindStringSubmatch(line)
		if m == nil {
			if line != "" && !emit(Entry{Path: line, IsDir: strings.HasSuffix(line, "/")}) {
				return nil
			}
			continue
		}
		size, _ := strconv.ParseInt(m[3], 10, 64)
		t, _ := time.Parse("2006-01-02 15:04", m[4]+" "+m[5])
		path, link := splitLink(m[6], m[1][0])
		e := Entry{Path: path, Size: size, ModTime: t, Mode: m[1], IsDir: m[1][0] == 'd', Link: link}
		if !emit(e) {
			return nil
		}
	}
	return sc.Err()
}

func splitLink(rest string, kind byte) (path, link string) {
	switch kind {
	case 'l':
		if p, l, ok := strings.Cut(rest, " -> "); ok {
			return p, l
		}
	case 'h':
		if p, l, ok := strings.Cut(rest, " link to "); ok {
			return p, l
		}
	}
	return rest, ""
}

var bsdTarRe = regexp.MustCompile(`^(\S{10})\s+\d+\s+\S+\s+\S+\s+(\d+)\s+(\w{3}\s+\d+\s+(?:\d{2}:\d{2}|\d{4}))\s(.*)$`)

func parseBSDTar(r io.Reader, emit emitFunc) error {
	sc := newScanner(r)
	for sc.Scan() {
		line := sc.Text()
		m := bsdTarRe.FindStringSubmatch(line)
		if m == nil {
			if line != "" && !emit(Entry{Path: line, IsDir: strings.HasSuffix(line, "/")}) {
				return nil
			}
			continue
		}
		size, _ := strconv.ParseInt(m[2], 10, 64)
		path, link := splitLink(m[4], m[1][0])
		if !emit(Entry{Path: path, Size: size, Mode: m[1], IsDir: m[1][0] == 'd', Link: link}) {
			return nil
		}
	}
	return sc.Err()
}

var zipInfoRe = regexp.MustCompile(`^(\S+)\s+\S+\s+\S+\s+(\d+)\s+\S+\s+\d+\s+\S+\s+(\S+)\s+(\d{2}:\d{2})\s(.*)$`)

var zipInfoSkipRe = regexp.MustCompile(`^(Archive:|Zip file size:|Empty zipfile|\d+ files?, )`)

func parseZipInfo(r io.Reader, emit emitFunc) error {
	sc := newScanner(r)
	for sc.Scan() {
		line := sc.Text()
		m := zipInfoRe.FindStringSubmatch(line)
		if m == nil {
			// Unknown rows are kept as raw entries so path validation still
			// sees them; only known header/footer lines are dropped.
			if line != "" && !zipInfoSkipRe.MatchString(line) && !emit(Entry{Path: line}) {
				return nil
			}
			continue
		}
		size, _ := strconv.ParseInt(m[2], 10, 64)
		t, _ := time.Parse("06-Jan-02 15:04", m[3]+" "+m[4])
		if !emit(Entry{Path: m[5], Size: size, ModTime: t, Mode: m[1], IsDir: m[1][0] == 'd' || strings.HasSuffix(m[5], "/")}) {
			return nil
		}
	}
	return sc.Err()
}

func parse7z(r io.Reader, emit emitFunc) error {
	sc := newScanner(r)
	inBody := false
	var cur *Entry
	flush := func() bool {
		if cur == nil {
			return true
		}
		e := *cur
		cur = nil
		return emit(e)
	}
	for sc.Scan() {
		line := sc.Text()
		if !inBody {
			if line == "----------" {
				inBody = true
			}
			continue
		}
		k, v, ok := strings.Cut(line, " = ")
		if !ok {
			continue
		}
		switch k {
		case "Path":
			if !flush() {
				return nil
			}
			cur = &Entry{Path: v}
		case "Folder":
			if cur != nil && v == "+" {
				cur.IsDir = true
			}
		case "Size":
			if cur != nil {
				cur.Size, _ = strconv.ParseInt(v, 10, 64)
			}
		case "Modified":
			if cur != nil {
				cur.ModTime, _ = time.Parse("2006-01-02 15:04:05", v)
			}
		case "Attributes":
			if cur != nil {
				fields := strings.Fields(v)
				if len(fields) > 0 && fields[0] == "D" {
					cur.IsDir = true
				}
				if n := len(fields); n > 0 && len(fields[n-1]) == 10 {
					cur.Mode = fields[n-1]
				}
			}
		}
	}
	flush()
	return sc.Err()
}

func parseNames(r io.Reader, emit emitFunc) error {
	sc := newScanner(r)
	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			continue
		}
		if !emit(Entry{Path: line, IsDir: strings.HasSuffix(line, "/")}) {
			return nil
		}
	}
	return sc.Err()
}
