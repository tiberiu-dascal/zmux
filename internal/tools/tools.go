// Package tools locates external archive tools on PATH and produces
// distribution-aware install hints.
package tools

import (
	"os/exec"
	"strings"
)

// Lookup resolves a tool name to an executable path.
type Lookup func(name string) (string, error)

// Finder probes for executables.
type Finder struct {
	lookup Lookup
}

// NewFinder returns a Finder that searches $PATH.
func NewFinder() *Finder { return &Finder{lookup: exec.LookPath} }

// NewFinderWith returns a Finder using a custom lookup (for tests).
func NewFinderWith(l Lookup) *Finder { return &Finder{lookup: l} }

// Has reports whether name is available.
func (f *Finder) Has(name string) bool {
	_, err := f.lookup(name)
	return err == nil
}

// First returns the first available tool among candidates.
func (f *Finder) First(candidates ...string) (string, bool) {
	for _, c := range candidates {
		if f.Has(c) {
			return c, true
		}
	}
	return "", false
}

// Package maps a tool to a distro package name per package-manager family.
var packages = map[string]map[string]string{
	"tar":    {"apt": "tar", "dnf": "tar", "pacman": "tar", "zypper": "tar", "apk": "tar"},
	"gzip":   {"apt": "gzip", "dnf": "gzip", "pacman": "gzip", "zypper": "gzip", "apk": "gzip"},
	"bzip2":  {"apt": "bzip2", "dnf": "bzip2", "pacman": "bzip2", "zypper": "bzip2", "apk": "bzip2"},
	"xz":     {"apt": "xz-utils", "dnf": "xz", "pacman": "xz", "zypper": "xz", "apk": "xz"},
	"zstd":   {"apt": "zstd", "dnf": "zstd", "pacman": "zstd", "zypper": "zstd", "apk": "zstd"},
	"zip":    {"apt": "zip", "dnf": "zip", "pacman": "zip", "zypper": "zip", "apk": "zip"},
	"unzip":  {"apt": "unzip", "dnf": "unzip", "pacman": "unzip", "zypper": "unzip", "apk": "unzip"},
	"7z":     {"apt": "p7zip-full", "dnf": "p7zip-plugins", "pacman": "p7zip", "zypper": "7zip", "apk": "7zip"},
	"unrar":  {"apt": "unrar", "dnf": "unrar", "pacman": "unrar", "zypper": "unrar", "apk": "unrar"},
	"bsdtar": {"apt": "libarchive-tools", "dnf": "bsdtar", "pacman": "libarchive", "zypper": "bsdtar", "apk": "libarchive-tools"},
}

// ParseOSRelease extracts ID and ID_LIKE values (lowercased) from
// /etc/os-release content.
func ParseOSRelease(content string) []string {
	var ids []string
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		k, v, ok := strings.Cut(line, "=")
		if !ok || (k != "ID" && k != "ID_LIKE") {
			continue
		}
		v = strings.Trim(v, `"'`)
		for _, f := range strings.Fields(strings.ToLower(v)) {
			ids = append(ids, f)
		}
	}
	return ids
}

func managerFor(ids []string) (manager, installCmd string) {
	for _, id := range ids {
		switch id {
		case "debian", "ubuntu", "linuxmint", "pop", "raspbian":
			return "apt", "sudo apt install "
		case "fedora", "rhel", "centos", "rocky", "almalinux", "ol":
			return "dnf", "sudo dnf install "
		case "arch", "manjaro", "endeavouros":
			return "pacman", "sudo pacman -S "
		case "opensuse", "opensuse-leap", "opensuse-tumbleweed", "suse", "sles":
			return "zypper", "sudo zypper install "
		case "alpine":
			return "apk", "sudo apk add "
		}
	}
	return "", ""
}

// InstallHint describes how to obtain tool. ids come from ParseOSRelease; when
// the distribution is unknown the hint only names the tool.
func InstallHint(ids []string, tool string) string {
	base := "install '" + tool + "'"
	mgr, cmd := managerFor(ids)
	if mgr == "" {
		return base
	}
	pkg, ok := packages[tool][mgr]
	if !ok {
		return base
	}
	return base + ": " + cmd + pkg
}
