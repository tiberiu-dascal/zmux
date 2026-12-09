package fs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// crossDeviceTools move a file to the trash when a plain rename cannot, because
// the file is on another filesystem. Each entry is a command and the arguments
// that come before the path.
var crossDeviceTools = [][]string{
	{"gio", "trash", "--"},
	{"trash-put", "--"},
}

// trashRoot returns the freedesktop trash directory for the user, honouring
// XDG_DATA_HOME.
func trashRoot() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(d) {
		return filepath.Join(d, "Trash"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "Trash"), nil
}

// Trash moves each path into the user's trash and returns how many were moved
// before an error or cancellation. Files on the same filesystem as the trash
// are renamed into it with a .trashinfo record, as the freedesktop trash spec
// describes. Files on another filesystem go through gio or trash-put. Paths
// must be absolute so that they cannot be read as options.
func Trash(ctx context.Context, paths []string) (int, error) {
	for n, p := range paths {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		abs, err := filepath.Abs(p)
		if err != nil {
			return n, err
		}
		err = trashOne(abs)
		if errors.Is(err, syscall.EXDEV) {
			err = trashWithTool(ctx, abs)
		}
		if err != nil {
			if ctx.Err() != nil {
				return n, ctx.Err()
			}
			return n, err
		}
	}
	return len(paths), nil
}

// trashOne renames p into the trash. It fails with EXDEV when p is on another
// filesystem, and nothing is changed in that case.
func trashOne(p string) error {
	root, err := trashRoot()
	if err != nil {
		return err
	}
	files, info := filepath.Join(root, "files"), filepath.Join(root, "info")
	for _, d := range []string{files, info} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}
	base := filepath.Base(p)
	for i := 0; ; i++ {
		name := base
		if i > 0 {
			name = fmt.Sprintf("%s.%d", base, i)
		}
		infoPath := filepath.Join(info, name+".trashinfo")
		// Claim the name exclusively: the .trashinfo file is the reservation.
		f, err := os.OpenFile(infoPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		dest := filepath.Join(files, name)
		if _, err := os.Lstat(dest); err == nil {
			f.Close()
			os.Remove(infoPath)
			continue
		}
		record := "[Trash Info]\nPath=" + escapeTrashPath(p) +
			"\nDeletionDate=" + time.Now().Format("2006-01-02T15:04:05") + "\n"
		if _, err := f.WriteString(record); err != nil {
			f.Close()
			os.Remove(infoPath)
			return err
		}
		f.Close()
		if err := os.Rename(p, dest); err != nil {
			os.Remove(infoPath)
			return err
		}
		return nil
	}
}

// escapeTrashPath percent-encodes an absolute path for a .trashinfo Path line,
// leaving "/" and unreserved characters as they are.
func escapeTrashPath(p string) string {
	var b strings.Builder
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			strings.IndexByte("/-_.~", c) >= 0:
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// trashWithTool moves p to the trash with the first installed cross-device tool.
func trashWithTool(ctx context.Context, p string) error {
	for _, t := range crossDeviceTools {
		if _, err := exec.LookPath(t[0]); err != nil {
			continue
		}
		args := append(append([]string(nil), t[1:]...), p)
		out, err := exec.CommandContext(ctx, t[0], args...).CombinedOutput()
		if err != nil {
			return errors.New(t[0] + ": " + firstLine(string(out), err))
		}
		return nil
	}
	return fmt.Errorf("%s is on another filesystem and no trash tool is installed (install glib2 for gio, or trash-cli)", p)
}

// firstLine returns the first non-empty line of out, or err's text if out is empty.
func firstLine(out string, err error) string {
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return err.Error()
}
