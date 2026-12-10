package ui

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const progressEvery = 500 * time.Millisecond

// opProgress follows an archive being written. Its output is the private
// folder the archive tool writes in; the sample is the size of its files. The
// tool's own output tells which entry it is on and how many it has added. For
// store-only archives the percentage follows bytes, as the total size is known
// in advance; compressed output cannot be sized, so it follows entries added.
type opProgress struct {
	mu       sync.Mutex
	store    bool   // store-only: the percentage follows bytes
	scanning bool   // the sources are still being counted
	total    int64  // bytes to archive; -1 when unknown
	entries  int64  // entries to add; -1 when unknown
	output   string // private work folder of the archive being written
	started  time.Time

	added      int64
	current    string
	currentDir bool

	written    int64
	rate       float64 // bytes per second, from the last two samples
	sampledAt  time.Time
	sampledLen int64
}

func newOpProgress(store bool) *opProgress {
	return &opProgress{store: store, scanning: true, total: -1, entries: -1, started: time.Now()}
}

// setTotals records the size and entry count to archive.
func (p *opProgress) setTotals(bytes, entries int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.total, p.entries, p.scanning = bytes, entries, false
}

// scanFailed records that the sources could not be counted.
func (p *opProgress) scanFailed() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.scanning = false
}

// entry records that the tool has started adding path.
func (p *opProgress) entry(path string, isDir bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.added++
	p.current, p.currentDir = path, isDir
}

func (p *opProgress) setOutput(path string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.output = path
}

// sample reads the output size and updates the speed estimate.
func (p *opProgress) sample(now time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.output == "" {
		return
	}
	ents, err := os.ReadDir(p.output)
	if err != nil {
		return
	}
	var size int64
	for _, e := range ents {
		if fi, err := e.Info(); err == nil && fi.Mode().IsRegular() {
			size += fi.Size()
		}
	}
	p.written = size
	if !p.sampledAt.IsZero() {
		if dt := now.Sub(p.sampledAt).Seconds(); dt > 0 {
			p.rate = float64(p.written-p.sampledLen) / dt
		}
	}
	p.sampledAt, p.sampledLen = now, p.written
}

// fraction returns how far along the archive is, and whether that is known.
func (p *opProgress) fraction() (float64, bool) {
	var f float64
	switch {
	case p.store && p.total >= 0:
		if p.total > 0 {
			f = float64(p.written) / float64(p.total)
		}
	case !p.store && p.entries >= 0:
		if p.entries > 0 {
			f = float64(p.added) / float64(p.entries)
		}
	default:
		return 0, false
	}
	return min(max(f, 0), 1), true
}

// lines returns the text under the spinner, drawn in the theme's colours and
// no wider than width cells: a bar with a percentage, the entry counts, the
// entry being added, and the amount written with speed and time.
func (p *opProgress) lines(now time.Time, st styles, width int) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	var out []string

	pct, known := p.fraction()
	switch {
	case known:
		out = append(out, st.pFill.Render(progressBar(pct, min(24, max(width-8, 4))))+
			st.pText.Render(" ")+st.pFill.Render(fmt.Sprintf("%3.0f%%", pct*100)))
	case p.scanning:
		out = append(out, st.pDim.Render("Scanning files…"))
	}

	if p.entries >= 0 {
		added := min(p.added, p.entries)
		out = append(out, st.pText.Render(commas(added))+st.pDim.Render(" / "+commas(p.entries)+" entries added · ")+
			st.pText.Render(commas(p.entries-added))+st.pDim.Render(" left"))
	} else {
		out = append(out, st.pText.Render(commas(p.added))+st.pDim.Render(" entries added"))
	}

	if p.current != "" {
		cur := fitMiddle(printable(p.current), max(width-2, 1))
		style := st.pArch
		if p.currentDir {
			style = st.pDir
		}
		out = append(out, st.pDim.Render("▸ ")+style.Render(cur))
	}

	speed := humanSize(int64(p.rate)) + "/s"
	if p.store && p.total >= 0 {
		of := " of " + humanSize(p.total) + " · " + speed + " · "
		tail := st.pDim.Render("ETA --")
		switch {
		case p.rate > 0 && p.written < p.total:
			eta := time.Duration(float64(p.total-p.written) / p.rate * float64(time.Second))
			tail = st.pDim.Render("ETA " + formatDuration(eta))
		case p.written >= p.total && p.total > 0:
			tail = st.pDone.Render("done")
		}
		return append(out, st.pText.Render(humanSize(p.written))+st.pDim.Render(of)+tail)
	}
	return append(out, st.pText.Render(humanSize(p.written))+
		st.pDim.Render(" written · "+speed+" · "+formatDuration(now.Sub(p.started))+" elapsed"))
}

// commas writes n with a thousands separator.
func commas(n int64) string {
	s := fmt.Sprintf("%d", max(n, 0))
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// fitMiddle shortens plain text s to w cells by cutting out its middle, so the
// start of the path and the file name at its end both stay visible.
func fitMiddle(s string, w int) string {
	if cellWidth(s) <= w {
		return s
	}
	if w <= 1 {
		return fit(s, w)
	}
	r := []rune(s)
	tailW := (w - 1) * 2 / 3
	headW := w - 1 - tailW
	var head, tail []rune
	used := 0
	for _, c := range r {
		if used+cellRune(c) > headW {
			break
		}
		head = append(head, c)
		used += cellRune(c)
	}
	used = 0
	for i := len(r) - 1; i >= len(head); i-- {
		if used+cellRune(r[i]) > tailW {
			break
		}
		tail = append([]rune{r[i]}, tail...)
		used += cellRune(r[i])
	}
	return string(head) + "…" + string(tail)
}

// progressBar draws a bar of width cells filled to fraction f.
func progressBar(f float64, width int) string {
	filled := int(f*float64(width) + 0.5)
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]"
}

// formatDuration renders d as m:ss, or h:mm:ss from one hour on.
func formatDuration(d time.Duration) string {
	s := int(d.Round(time.Second).Seconds())
	if s < 0 {
		s = 0
	}
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// progressTickMsg asks for a new sample of the operation it was started for.
type progressTickMsg struct{ op *operation }

func progressTick(op *operation) tea.Cmd {
	return tea.Tick(progressEvery, func(time.Time) tea.Msg { return progressTickMsg{op} })
}
