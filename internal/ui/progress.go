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
// folder the archive tool writes in; the sample is the size of its files. For store-only archives
// the total is the size of the sources, so a percentage is exact; compressed
// output cannot be sized in advance, so only bytes and speed are shown.
type opProgress struct {
	mu      sync.Mutex
	store   bool   // store-only: total and percentage are known
	total   int64  // bytes to archive; -1 while scanning or when unknown
	output  string // private work folder of the archive being written
	started time.Time

	written    int64
	rate       float64 // bytes per second, from the last two samples
	sampledAt  time.Time
	sampledLen int64
}

func newOpProgress(store bool) *opProgress {
	return &opProgress{store: store, total: -1, started: time.Now()}
}

// setTotal records the size to archive. A negative size means it is unknown.
func (p *opProgress) setTotal(n int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.total = n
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

// lines returns the text under the spinner: a bar and totals for store-only
// archives, or bytes, speed and elapsed time for compressed ones.
func (p *opProgress) lines(now time.Time) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.store && p.total < 0 {
		return []string{"Scanning files…"}
	}
	speed := humanSize(int64(p.rate)) + "/s"
	if p.store {
		pct := 0.0
		if p.total > 0 {
			pct = float64(p.written) / float64(p.total)
		}
		pct = min(max(pct, 0), 1)
		eta := "--"
		if p.rate > 0 && p.written < p.total {
			eta = formatDuration(time.Duration(float64(p.total-p.written) / p.rate * float64(time.Second)))
		} else if p.written >= p.total && p.total > 0 {
			eta = "done"
		}
		bar := progressBar(pct, 24)
		return []string{
			fmt.Sprintf("%s %3.0f%%", bar, pct*100),
			fmt.Sprintf("%s of %s · %s · ETA %s", humanSize(p.written), humanSize(p.total), speed, eta),
		}
	}
	return []string{
		fmt.Sprintf("%s written · %s · %s elapsed", humanSize(p.written), speed, formatDuration(now.Sub(p.started))),
	}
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
