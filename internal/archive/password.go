package archive

import (
	"archive/zip"
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strings"
)

// ErrPasswordRequired means the archive needs a password and none was given.
var ErrPasswordRequired = errors.New("archive is password protected")

// ErrBadPassword means the supplied password was rejected.
var ErrBadPassword = errors.New("incorrect password")

// SupportsPassword reports whether zmux can create f with a password.
func SupportsPassword(f Format) bool { return f == Zip || f == SevenZ }

// preferSevenZip moves 7z backends first so that a password can be sent on
// stdin instead of the command line.
func preferSevenZip(c []candidate) []candidate {
	out := append([]candidate(nil), c...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].kind == "7z" && out[j].kind != "7z" })
	return out
}

// PasswordWarning returns a warning when using a password for f and op would
// put it on a command line, or "" when it is sent safely.
func (r *Registry) PasswordWarning(f Format, op Op) string {
	b, err := r.resolve(f, op, true)
	if err != nil || b.Kind == "7z" || b.Kind == "stream" {
		return ""
	}
	return fmt.Sprintf("7z not found: the password is passed to %s on its command line and may be briefly visible to other local users", b.Tool)
}

// stdinFor returns the stdin text that answers 7z's password prompts.
func stdinFor(b Backend, pw string, confirm bool) string {
	if pw == "" || b.Kind != "7z" {
		return ""
	}
	if confirm {
		return pw + "\n" + pw + "\n"
	}
	return pw + "\n"
}

// classifyPassword maps a failed tool run to ErrPasswordRequired or
// ErrBadPassword when it was caused by the password; otherwise err is returned.
func classifyPassword(b Backend, pw string, err error, text string) error {
	if err == nil {
		return nil
	}
	code := exitCode(err)
	low := strings.ToLower(text)
	pwErr := false
	switch b.Kind {
	case "7z":
		pwErr = strings.Contains(low, "wrong password") || strings.Contains(low, "encrypted archive") ||
			strings.Contains(low, "enter password") || strings.Contains(low, "break signaled")
	case "unzip":
		pwErr = code == 82 || strings.Contains(low, "unable to get password") || strings.Contains(low, "incorrect password")
	case "unrar":
		pwErr = code == 11 || strings.Contains(low, "password")
	case "bsdtar":
		pwErr = strings.Contains(low, "passphrase")
	}
	if !pwErr {
		return err
	}
	if pw == "" {
		return ErrPasswordRequired
	}
	return ErrBadPassword
}

// redact removes pw from the text of a tool error.
func redact(err error, pw string) error {
	var te *ToolError
	if pw != "" && errors.As(err, &te) {
		te.Stderr = strings.ReplaceAll(te.Stderr, pw, "***")
	}
	return err
}

// passArg is unrar's password switch: -p<pw>, or -p- to never prompt.
func passArg(pw string) string {
	if pw == "" {
		return "-p-"
	}
	return "-p" + pw
}

// exitCode returns the tool's exit status inside err, or -1.
func exitCode(err error) int {
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	return -1
}

// ZipEncrypted reports whether any entry of the zip at path has its contents
// encrypted. Zip leaves file names readable, so this is not visible in a listing.
func ZipEncrypted(path string) bool {
	zr, err := zip.OpenReader(path)
	if err != nil {
		return false
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Flags&0x1 != 0 {
			return true
		}
	}
	return false
}
