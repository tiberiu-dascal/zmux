// Package ui implements the zmux terminal interface.
package ui

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"

	"zmux/internal/archive"
	"zmux/internal/config"
	"zmux/internal/fs"
	"zmux/internal/keymap"
	"zmux/internal/theme"
)

const (
	minWidth  = 40
	minHeight = 12
)

// Options configures a Model.
type Options struct {
	StartDir string
	Source   fs.Source
	Registry *archive.Registry
	Keys     *keymap.Map
	Theme    theme.Theme
	Opaque   bool
	Warnings []string
	// Config is the loaded settings; the settings menu edits and saves it to ConfigPath.
	Config     config.Config
	ConfigPath string
}

type mode int

const (
	modeNormal mode = iota
	modeCreate
	modeAppend
	modeConfirm
	modeHelp
	modeSettings
	modePassword
	modeNotice
	modeGoto
	modeBookmarks
)

type operation struct {
	kind   string
	label  string
	cancel context.CancelFunc
	prog   *opProgress // archive writes only; nil otherwise
}

// Model is the root Bubble Tea model.
type Model struct {
	src      fs.Source
	reg      *archive.Registry
	keys     *keymap.Map
	th       theme.Theme
	opaque   bool
	cfg      config.Config
	cfgPath  string
	set      settingsState
	notice   notice
	st       styles
	warnings []string

	w, h int
	cwd  string

	all     []fs.Entry // the whole folder; entries is the part matching the search
	entries []fs.Entry
	ex      exSearch
	nav     navState
	cursor  int
	offset  int
	marks   map[string]bool

	mode      mode
	status    string
	statusErr bool

	pvGen    int
	pvCancel context.CancelFunc
	pv       preview
	pvFocus  bool
	pvScroll int

	br         browse
	brGen      int
	brCancel   context.CancelFunc
	wantSearch bool

	op          *operation
	spin        spinner.Model
	lspin       spinner.Model // listing pending in the preview pane
	quitAfterOp bool

	cp   createPrompt
	gt   gotoPrompt
	bm   bookmarkList
	app  appendPrompt
	ap   appendFlow
	pw   pwPrompt
	pvPW pvPassword
	// listAnyway is the large archive whose listing was requested with p or /.
	listAnyway string
	confirm    confirmState
}

// New creates the root model, listing opt.StartDir.
func New(opt Options) *Model {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	m := &Model{
		src: opt.Source, reg: opt.Registry, keys: opt.Keys, th: opt.Theme,
		opaque: opt.Opaque, st: newStyles(opt.Theme, opt.Opaque), warnings: opt.Warnings,
		cfg: opt.Config, cfgPath: opt.ConfigPath,
		cwd: opt.StartDir, marks: map[string]bool{}, spin: sp, lspin: spinner.New(spinner.WithSpinner(spinner.Dot)),
	}
	m.cfg.Opaque = opt.Opaque || opt.Config.Opaque
	m.opaque = m.cfg.Opaque
	if m.src == nil {
		m.src = fs.Local{}
	}
	if err := m.load(m.cwd, ""); err != nil {
		m.setErr(err.Error())
	}
	m.nav.hist = []histEntry{{dir: m.cwd}}
	if len(m.warnings) > 0 && m.status == "" {
		m.setErr(fmt.Sprintf("%d config warning(s) - press %s for details", len(m.warnings), m.keyHint(keymap.Help)))
	}
	return m
}

func (m *Model) keyHint(a keymap.Action) string {
	if ks := m.keys.Keys(a); len(ks) > 0 {
		return ks[0]
	}
	return "(unbound)"
}

// oneLine makes a message fit the single status line: tool errors can span
// several lines, which would push the whole screen out of its layout.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func (m *Model) setStatus(s string) { m.status, m.statusErr = oneLine(s), false }
func (m *Model) setErr(s string)    { m.status, m.statusErr = oneLine(s), true }

// Init schedules the first preview.
func (m *Model) Init() tea.Cmd { return m.cursorChanged() }

type debounceMsg struct{ gen int }

// load lists dir and positions the cursor on selectName when present.
func (m *Model) load(dir, selectName string) error {
	es, err := m.src.List(dir)
	if err != nil {
		return err
	}
	if dir != m.cwd {
		// Marks are not shown outside the folder they were made in, so
		// drop them rather than let a later delete or create act on them.
		clear(m.marks)
	}
	m.cwd, m.all = dir, es
	m.ex = exSearch{}
	m.entries = m.listed("")
	m.cursor, m.offset = 0, 0
	if selectName != "" {
		for i, e := range m.entries {
			if e.Name == selectName {
				m.cursor = i
				break
			}
		}
	}
	m.ensureVisible()
	return nil
}

func (m *Model) current() (fs.Entry, bool) {
	if m.cursor < 0 || m.cursor >= len(m.entries) {
		return fs.Entry{}, false
	}
	return m.entries[m.cursor], true
}

func (m *Model) rows() int {
	_, _, _, _, exH := m.dims()
	r := exH - 2 - 1 - m.exHeader() // borders, header and search lines
	if r < 1 {
		r = 1
	}
	return r
}

func (m *Model) ensureVisible() {
	rows := m.rows()
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	if m.cursor >= m.offset+rows {
		m.offset = m.cursor - rows + 1
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

func (m *Model) moveCursor(delta int) tea.Cmd {
	if len(m.entries) == 0 {
		return nil
	}
	n := m.cursor + delta
	if n < 0 {
		n = 0
	}
	if n > len(m.entries)-1 {
		n = len(m.entries) - 1
	}
	if n == m.cursor {
		return nil
	}
	m.cursor = n
	m.ensureVisible()
	return m.cursorChanged()
}

// Update handles messages. A status message lasts until the next key press.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if km, ok := msg.(tea.KeyMsg); ok {
		m.status, m.statusErr = "", false
		// A terminal may deliver keys typed quickly, or a held key repeating,
		// as one message. Handle each key in turn, as if typed one by one.
		if km.Type == tea.KeyRunes && len(km.Runes) > 1 && m.mode == modeNormal && !m.br.searching && !m.ex.searching {
			var cmds []tea.Cmd
			for _, r := range km.Runes {
				_, cmd := m.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
				cmds = append(cmds, cmd)
			}
			return m, tea.Batch(cmds...)
		}
	}
	return m.update(msg)
}

func (m *Model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.ensureVisible()
		return m, nil

	case debounceMsg:
		return m, m.startPreview(msg.gen)

	case previewMsg:
		if msg.gen != m.pvGen {
			return m, nil
		}
		m.pv = msg.pv
		if m.pv.bad && m.pvPW.path == m.pv.path {
			m.pvPW.pw = ""
			m.pvPW.tries++
		}
		if m.pvFocus {
			return m, m.maybeBrowse()
		}
		return m, nil

	case browseMsg:
		m.browseLoaded(msg)
		return m, nil

	case spinner.TickMsg:
		if msg.ID == m.lspin.ID() {
			// The chain ends as soon as no listing is pending.
			if !m.listingPending() {
				return m, nil
			}
			var cmd tea.Cmd
			m.lspin, cmd = m.lspin.Update(msg)
			return m, cmd
		}
		if m.op == nil {
			return m, nil
		}
		var cmd tea.Cmd
		m.spin, cmd = m.spin.Update(msg)
		return m, cmd

	case opDoneMsg:
		return m, m.finishOp(msg)

	case appendCheckMsg:
		return m, m.appendChecked(msg)

	case progressTickMsg:
		// Ignore ticks from an operation that has finished or been replaced.
		if m.op == nil || m.op != msg.op || m.op.prog == nil {
			return m, nil
		}
		m.op.prog.sample(time.Now())
		return m, progressTick(m.op)

	case tea.KeyMsg:
		switch m.mode {
		case modeCreate:
			return m, m.updateCreate(msg)
		case modeAppend:
			return m, m.updateAppend(msg)
		case modeConfirm:
			return m, m.updateConfirm(msg)
		case modeSettings:
			return m, m.updateSettings(msg)
		case modePassword:
			return m, m.updatePassword(msg)
		case modeNotice:
			return m, m.updateNotice(msg)
		case modeGoto:
			return m, m.updateGoto(msg)
		case modeBookmarks:
			return m, m.updateBookmarks(msg)
		case modeHelp:
			m.mode = modeNormal
			return m, nil
		}
		if m.br.searching && m.pvFocus && m.brActive() {
			return m, m.updateSearch(msg)
		}
		if m.ex.searching && !m.pvFocus {
			return m, m.updateExplorerSearch(msg)
		}
		return m, m.handleKey(msg.String())
	}
	return m, nil
}

func (m *Model) handleKey(key string) tea.Cmd {
	if key == "esc" && !m.pvFocus && m.ex.filter != "" {
		return m.clearExplorerSearch()
	}
	if m.pvFocus && m.brActive() {
		if cmd, ok := m.browseKey(key); ok {
			return cmd
		}
	}
	action, ok := m.keys.Lookup(key)
	if !ok {
		return nil
	}
	switch action {
	case keymap.FocusExplorer:
		m.pvFocus = false
		return nil
	case keymap.FocusPreview:
		if m.pv.kind == pvLarge {
			return m.requestListing()
		}
		m.pvFocus = true
		return m.maybeBrowse()
	case keymap.Search:
		if !m.pvFocus {
			m.startExplorerSearch()
			return nil
		}
		if m.pv.kind == pvLarge {
			m.setStatus("Listing the large archive - press / again to search once it is listed")
			return m.requestListing()
		}
		if m.pv.kind != pvArchive && !m.brActive() {
			m.setStatus("Search works inside an archive - select one first")
			return nil
		}
		m.pvFocus, m.wantSearch = true, true
		return m.maybeBrowse()
	case keymap.MoveDown, keymap.MoveUp, keymap.HalfDown, keymap.HalfUp, keymap.First, keymap.Last:
		if m.pvFocus {
			m.scrollPreview(action)
			return nil
		}
		switch action {
		case keymap.MoveDown:
			return m.moveCursor(1)
		case keymap.MoveUp:
			return m.moveCursor(-1)
		case keymap.HalfDown:
			return m.moveCursor(m.rows() / 2)
		case keymap.HalfUp:
			return m.moveCursor(-m.rows() / 2)
		case keymap.First:
			return m.moveCursor(-len(m.entries))
		}
		return m.moveCursor(len(m.entries))
	case keymap.Parent:
		return m.goParent()
	case keymap.Enter:
		return m.enter()
	case keymap.ToggleMark:
		if e, ok := m.current(); ok {
			if m.marks[e.Path] {
				delete(m.marks, e.Path)
			} else {
				m.marks[e.Path] = true
			}
			return m.moveCursor(1)
		}
	case keymap.Create:
		return m.openCreate()
	case keymap.Append:
		return m.openAppend()
	case keymap.Extract:
		return m.startExtract()
	case keymap.Delete:
		return m.askDelete(false)
	case keymap.DeletePerm:
		return m.askDelete(true)
	case keymap.ToggleHidden, keymap.Sort, keymap.SortReverse:
		if m.pvFocus {
			return nil
		}
		return m.changeListing(action)
	case keymap.Goto:
		m.openGoto()
	case keymap.BookmarkAdd:
		m.addBookmark()
	case keymap.Bookmarks:
		m.openBookmarks()
	case keymap.Back:
		return m.history(-1)
	case keymap.Forward:
		return m.history(1)
	case keymap.Help:
		m.mode = modeHelp
	case keymap.Settings:
		return m.openSettings()
	case keymap.Cancel:
		if m.op != nil {
			m.op.cancel()
			m.setStatus("Cancelling…")
		} else {
			m.setStatus("Nothing to cancel (" + m.keyHint(keymap.Quit) + " quits)")
		}
	case keymap.Quit:
		if m.op != nil {
			m.quitAfterOp = true
			m.op.cancel()
			m.setStatus("Cancelling before exit…")
			return nil
		}
		m.cancelPreview()
		return tea.Quit
	}
	return nil
}

// requestListing lists the large archive under the cursor, now and whenever it
// is selected again, and focuses the preview so that the tree opens once it
// is listed.
func (m *Model) requestListing() tea.Cmd {
	m.listAnyway = m.pv.path
	m.pvFocus = true
	return m.cursorChanged()
}

func (m *Model) scrollPreview(a keymap.Action) {
	_, _, pvH, _, _ := m.dims()
	ih := pvH - 2
	total := len(m.previewContent())
	switch a {
	case keymap.MoveDown:
		m.pvScroll++
	case keymap.MoveUp:
		m.pvScroll--
	case keymap.HalfDown:
		m.pvScroll += ih / 2
	case keymap.HalfUp:
		m.pvScroll -= ih / 2
	case keymap.First:
		m.pvScroll = 0
	case keymap.Last:
		m.pvScroll = total
	}
	m.pvScroll = clampScroll(m.pvScroll, total, ih)
}

func (m *Model) goParent() tea.Cmd {
	parent := m.src.Parent(m.cwd)
	if parent == m.cwd {
		return nil
	}
	from := filepath.Base(m.cwd)
	if err := m.visit(parent, from); err != nil {
		m.showErr("Cannot open folder", err.Error())
		return nil
	}
	m.status = ""
	return m.cursorChanged()
}

func (m *Model) enter() tea.Cmd {
	e, ok := m.current()
	if !ok {
		return nil
	}
	if !e.IsDir && m.pv.path == e.Path && m.pv.kind == pvProtected &&
		(m.pvPW.path != e.Path || m.pvPW.tries < maxPasswordTries) {
		tries := 0
		if m.pvPW.path == e.Path {
			tries = m.pvPW.tries
		}
		return m.openPassword("preview", e.Path, m.pv.format, tries, "")
	}
	if !e.IsDir {
		m.setStatus("Not a directory - use " + m.keyHint(keymap.Extract) + " to extract archives")
		return nil
	}
	if err := m.visit(e.Path, ""); err != nil {
		m.showErr("Cannot open folder", err.Error())
		return nil
	}
	m.status = ""
	return m.cursorChanged()
}

// sources returns the marked entries, or the entry under the cursor.
func (m *Model) sources() []string {
	if len(m.marks) > 0 {
		out := make([]string, 0, len(m.marks))
		for p := range m.marks {
			out = append(out, p)
		}
		sort.Strings(out)
		return out
	}
	if e, ok := m.current(); ok {
		return []string{e.Path}
	}
	return nil
}

func sourceSummary(paths []string) string {
	names := make([]string, len(paths))
	for i, p := range paths {
		names[i] = filepath.Base(p)
	}
	if len(names) <= 3 {
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s, … (%d items)", strings.Join(names[:2], ", "), len(names))
}

var errNotArchive = errors.New("not a recognized archive")

func debounce(gen int) tea.Cmd {
	return tea.Tick(150*time.Millisecond, func(time.Time) tea.Msg { return debounceMsg{gen} })
}
