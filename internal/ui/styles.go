package ui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"zmux/internal/theme"
)

type styles struct {
	base, dim, accent, dir, archive, marked, err, sel lipgloss.Style
	border                                            lipgloss.Style
	bar, barKey                                       lipgloss.Style
	modal                                             lipgloss.Style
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
	return s
}

// fit truncates s to w cells.
func fit(s string, w int) string {
	if w <= 0 {
		return ""
	}
	return ansi.Truncate(s, w, "…")
}

// fitLeft keeps the tail of plain text s within w cells.
func fitLeft(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if ansi.StringWidth(s) <= w {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && ansi.StringWidth("…"+string(r)) > w {
		r = r[1:]
	}
	return "…" + string(r)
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
