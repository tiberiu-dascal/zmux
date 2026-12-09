package ui

import (
	"testing"

	"zmux/internal/archive"
)

func testTree() *tree {
	return buildTree([]archive.Entry{
		{Path: "a/b/c.txt", Size: 1},
		{Path: "a/README.md", Size: 2},
		{Path: "z.txt", Size: 3},
		{Path: "empty/", IsDir: true},
	})
}

func names(t *tree) []string {
	var out []string
	for _, r := range t.rows {
		out = append(out, r.n.path)
	}
	return out
}

func eq(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTreeSynthesisesFoldersAndExpands(t *testing.T) {
	tr := testTree()
	if got := names(tr); !eq(got, []string{"a", "empty", "z.txt"}) {
		t.Fatalf("collapsed rows %v", got)
	}
	tr.expand() // a
	tr.move(1)  // a/b
	tr.expand()
	if got := names(tr); !eq(got, []string{"a", "a/b", "a/b/c.txt", "a/README.md", "empty", "z.txt"}) {
		t.Fatalf("expanded rows %v", got)
	}
	tr.move(1) // c.txt
	tr.collapse()
	if n := tr.selected(); n.path != "a/b" {
		t.Errorf("collapse on file should go to parent, got %q", n.path)
	}
}

func TestTreeFilter(t *testing.T) {
	tr := testTree()
	tr.setFilter("READ")
	if got := names(tr); !eq(got, []string{"a", "a/README.md"}) {
		t.Fatalf("filter rows %v", got)
	}
	tr.firstMatch()
	if tr.selected().path != "a/README.md" {
		t.Errorf("first match = %q", tr.selected().path)
	}
	tr.setFilter("c.TXT")
	if got := names(tr); !eq(got, []string{"a", "a/b", "a/b/c.txt"}) {
		t.Errorf("nested match rows %v", got)
	}
	tr.setFilter("nothing")
	if len(tr.rows) != 0 || tr.matches() != 0 {
		t.Errorf("expected no rows, got %v", names(tr))
	}
	tr.setFilter("")
	if len(tr.rows) != 3 {
		t.Errorf("clearing the filter should restore the tree: %v", names(tr))
	}
}
