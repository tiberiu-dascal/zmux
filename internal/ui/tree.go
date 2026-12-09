package ui

import (
	"sort"
	"strings"

	"zmux/internal/archive"
)

type treeNode struct {
	name     string
	path     string
	dir      bool
	size     int64
	open     bool
	parent   *treeNode
	children []*treeNode
	match    bool
}

type treeRow struct {
	n     *treeNode
	depth int
}

// tree is a collapsible view of an archive listing with a name filter.
type tree struct {
	root   *treeNode
	filter string
	rows   []treeRow
	cur    int
}

// buildTree builds a tree from a flat listing, synthesising folders that the
// archive does not list on its own.
func buildTree(entries []archive.Entry) *tree {
	root := &treeNode{dir: true, open: true}
	index := map[string]*treeNode{"": root}
	var folder func(path string) *treeNode
	folder = func(path string) *treeNode {
		if n, ok := index[path]; ok {
			return n
		}
		parent, name := "", path
		if i := strings.LastIndex(path, "/"); i >= 0 {
			parent, name = path[:i], path[i+1:]
		}
		pn := folder(parent)
		n := &treeNode{name: name, path: path, dir: true, parent: pn}
		pn.children = append(pn.children, n)
		index[path] = n
		return n
	}
	for _, e := range entries {
		p := strings.TrimSuffix(strings.TrimPrefix(e.Path, "./"), "/")
		if p == "" || p == "." {
			continue
		}
		if e.IsDir || strings.HasSuffix(e.Path, "/") {
			folder(p).size = 0
			continue
		}
		parent, name := "", p
		if i := strings.LastIndex(p, "/"); i >= 0 {
			parent, name = p[:i], p[i+1:]
		}
		if _, dup := index[p]; dup {
			continue
		}
		pn := folder(parent)
		n := &treeNode{name: name, path: p, size: e.Size, parent: pn}
		pn.children = append(pn.children, n)
		index[p] = n
	}
	var sortKids func(n *treeNode)
	sortKids = func(n *treeNode) {
		sort.SliceStable(n.children, func(i, j int) bool {
			a, b := n.children[i], n.children[j]
			if a.dir != b.dir {
				return a.dir
			}
			return strings.ToLower(a.name) < strings.ToLower(b.name)
		})
		for _, c := range n.children {
			sortKids(c)
		}
	}
	sortKids(root)
	t := &tree{root: root}
	t.rebuild()
	return t
}

// rebuild recomputes the visible rows, keeping the cursor on the same node
// when it is still visible.
func (t *tree) rebuild() {
	var keep *treeNode
	if t.cur >= 0 && t.cur < len(t.rows) {
		keep = t.rows[t.cur].n
	}
	t.rows = t.rows[:0]
	f := strings.ToLower(t.filter)
	var markMatches func(n *treeNode) bool
	markMatches = func(n *treeNode) bool {
		n.match = f != "" && n != t.root && strings.Contains(strings.ToLower(n.name), f)
		any := n.match
		for _, c := range n.children {
			if markMatches(c) {
				any = true
			}
		}
		return any
	}
	markMatches(t.root)
	hasMatch := func(n *treeNode) bool {
		var rec func(n *treeNode) bool
		rec = func(n *treeNode) bool {
			if n.match {
				return true
			}
			for _, c := range n.children {
				if rec(c) {
					return true
				}
			}
			return false
		}
		return rec(n)
	}
	var walk func(n *treeNode, depth int)
	walk = func(n *treeNode, depth int) {
		for _, c := range n.children {
			if f != "" && !hasMatch(c) {
				continue
			}
			t.rows = append(t.rows, treeRow{c, depth})
			// A filter shows folders open down to their matches.
			if c.dir && (c.open || f != "") {
				walk(c, depth+1)
			}
		}
	}
	walk(t.root, 0)
	t.cur = 0
	for i, r := range t.rows {
		if r.n == keep {
			t.cur = i
		}
	}
}

func (t *tree) selected() *treeNode {
	if t.cur < 0 || t.cur >= len(t.rows) {
		return nil
	}
	return t.rows[t.cur].n
}

func (t *tree) move(delta int) {
	t.cur += delta
	if t.cur > len(t.rows)-1 {
		t.cur = len(t.rows) - 1
	}
	if t.cur < 0 {
		t.cur = 0
	}
}

// expand opens the selected folder, or does nothing on a file.
func (t *tree) expand() {
	if n := t.selected(); n != nil && n.dir && !n.open {
		n.open = true
		t.rebuild()
	}
}

// collapse closes the selected open folder, or moves to its parent.
func (t *tree) collapse() {
	n := t.selected()
	if n == nil {
		return
	}
	if n.dir && n.open && t.filter == "" {
		n.open = false
		t.rebuild()
		return
	}
	if n.parent == nil || n.parent == t.root {
		return
	}
	for i, r := range t.rows {
		if r.n == n.parent {
			t.cur = i
			return
		}
	}
}

func (t *tree) setFilter(f string) {
	t.filter = f
	t.cur = 0
	t.rebuild()
}

// firstMatch moves the cursor to the first row that matches the filter.
func (t *tree) firstMatch() {
	for i, r := range t.rows {
		if r.n.match {
			t.cur = i
			return
		}
	}
}

func (t *tree) matches() int {
	n := 0
	for _, r := range t.rows {
		if r.n.match {
			n++
		}
	}
	return n
}
