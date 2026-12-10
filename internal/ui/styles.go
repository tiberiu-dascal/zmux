package ui

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/mattn/go-runewidth"

	"zmux/internal/theme"
)

type styles struct {
	base, dim, accent, dir, archive, marked, err, sel lipgloss.Style
	border                                            lipgloss.Style
	bar, barKey                                       lipgloss.Style
	modal                                             lipgloss.Style
	// progress dialog text; each carries the dialog background so that a
	// reset inside a line does not leave the rest of it unpainted
	pFill, pDim, pText, pDir, pArch, pDone lipgloss.Style
}

// withBg paints the theme background unless the terminal's own should show.
func withBg(s lipgloss.Style, t theme.Theme, opaque bool) lipgloss.Style {
	if opaque {
		return s.Background(t.Color("background"))
	}
	return s
}

func newStyles(t theme.Theme, opaque bool) styles {
	bg := t.Color("background")
	mk := func(role string) lipgloss.Style {
		return withBg(lipgloss.NewStyle(), t, opaque).Foreground(t.Color(role))
	}
	s := styles{
		base:    mk("foreground"),
		dim:     mk("muted"),
		accent:  mk("accent").Bold(true),
		dir:     mk("directory").Bold(true),
		archive: mk("archive"),
		marked:  mk("marked").Bold(true),
		err:     mk("error").Bold(true),
		sel:     lipgloss.NewStyle().Background(t.Color("selection")).Foreground(t.Color("selection_text")).Bold(true),
	}
	s.border = withBg(lipgloss.NewStyle(), t, opaque).Foreground(t.Color("border"))
	s.bar = lipgloss.NewStyle().Background(t.Color("border")).Foreground(t.Color("foreground"))
	s.barKey = s.bar.Foreground(t.Color("accent")).Bold(true)
	s.modal = lipgloss.NewStyle().
		Background(bg).Foreground(t.Color("foreground")).
		Border(lipgloss.RoundedBorder()).BorderForeground(t.Color("accent")).BorderBackground(bg).
		Padding(0, 1)
	pm := func(role string) lipgloss.Style {
		return lipgloss.NewStyle().Background(bg).Foreground(t.Color(role))
	}
	s.pFill, s.pDim, s.pText = pm("accent").Bold(true), pm("muted"), pm("foreground")
	s.pDir, s.pArch, s.pDone = pm("directory").Bold(true), pm("archive"), pm("marked").Bold(true)
	return s
}

// fit truncates s to w cells.
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return truncateCells(s, w, "…")
}

// fitLeft keeps the tail of plain text s within w cells.
func fitLeft(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if cellWidth(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && cellWidth("…"+string(r)) > w {
		r = r[1:]
	}
	return "…" + string(r)
}

// cellRune is the number of terminal cells a character takes, as terminals
// count them: combining marks and joiners take none, and the rest follow the
// usual East Asian widths.
func cellRune(r rune) int {
	if unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf) {
		return 0
	}
	return runewidth.RuneWidth(r)
}

// cellWidth is the width of s in terminal cells, ignoring escape sequences.
//
// Layout must use this rather than the grapheme-based width of ansi.StringWidth
// or lipgloss.Width: for some scripts, Thai for one, the two disagree by a cell.
// A line that is one cell wider in the terminal than the layout expects wraps,
// which pushes the status bar off the screen and leaves stale rows behind.
func cellWidth(s string) int {
	n := 0
	for _, r := range ansi.Strip(s) {
		n += cellRune(r)
	}
	return n
}

// truncateCells cuts s to at most w terminal cells, adding tail (which counts
// towards w) when it cuts. Escape sequences are kept, and a reset is added
// after a cut so that styles do not run on.
func truncateCells(s string, w int, tail string) string {
	if cellWidth(s) <= w {
		return s
	}
	limit := w - cellWidth(tail)
	var b strings.Builder
	used := 0
	styled := false
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			_, _, n, _ := ansi.DecodeSequence(s[i:], 0, nil)
			if n <= 0 {
				n = 1
			}
			b.WriteString(s[i : i+n])
			styled = true
			i += n
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		cw := cellRune(r)
		if used+cw > limit {
			break
		}
		b.WriteString(s[i : i+size])
		used += cw
		i += size
	}
	if styled {
		b.WriteString("\x1b[0m")
	}
	b.WriteString(tail)
	return b.String()
}

func humanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	v := float64(n) / float64(div)
	return fmt.Sprintf("%.1f %ciB", v, "KMGTPE"[exp])
}

// printable makes display text safe to lay out. Control characters are shown
// as visible text (^[ for ESC), so they cannot reach the terminal. A line whose
// width is counted differently by the layout (its grapheme-based width) and by
// the terminal (cellWidth) gets its non-ASCII characters escaped as \uXXXX;
// ASCII always measures the same, so the line can then be laid out exactly.
// Other lines are left as they are.
func printable(s string) string {
	mismatch := ansi.StringWidth(s) != cellWidth(s)
	if !mismatch && !strings.ContainsFunc(s, unicode.IsControl) {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == 0x7f:
			b.WriteString("^?")
		case r < 0x20:
			b.WriteByte('^')
			b.WriteByte(byte(r + '@'))
		case unicode.IsControl(r):
			fmt.Fprintf(&b, "\\u%04x", r)
		case mismatch && r > 0x7e:
			fmt.Fprintf(&b, "\\u%04x", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
