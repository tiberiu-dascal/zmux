package tools

import (
	"errors"
	"strings"
	"testing"
)

func fake(have ...string) Lookup {
	return func(name string) (string, error) {
		for _, h := range have {
			if h == name {
				return "/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestFirstPrefersOrder(t *testing.T) {
	f := NewFinderWith(fake("7z"))
	got, ok := f.First("unrar", "7z", "bsdtar")
	if !ok || got != "7z" {
		t.Fatalf("got %q %v, want 7z", got, ok)
	}
	if _, ok := NewFinderWith(fake()).First("unrar"); ok {
		t.Fatal("expected none")
	}
}

func TestInstallHint(t *testing.T) {
	cases := []struct {
		osr, tool, want string
	}{
		{"ID=ubuntu\nID_LIKE=debian\n", "unrar", "sudo apt install unrar"},
		{"ID=fedora\n", "7z", "sudo dnf install p7zip-plugins"},
		{"ID=\"arch\"\n", "xz", "sudo pacman -S xz"},
		{"ID=gentoo\n", "unrar", "install 'unrar'"},
		{"ID=linuxmint\nID_LIKE=\"ubuntu debian\"\n", "zip", "sudo apt install zip"},
	}
	for _, c := range cases {
		got := InstallHint(ParseOSRelease(c.osr), c.tool)
		if !strings.Contains(got, c.want) {
			t.Errorf("%q/%s: got %q, want to contain %q", c.osr, c.tool, got, c.want)
		}
	}
	if got := InstallHint(nil, "unrar"); got != "install 'unrar'" {
		t.Errorf("unknown distro hint = %q", got)
	}
}
