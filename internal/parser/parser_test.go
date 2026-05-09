package parser

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/personal/context-graph/pkg/schema"
)

// writeTree creates a temp directory populated with the given files and
// returns its path. Cleanup is registered with t.
func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for rel, content := range files {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// nodeIDs returns all node IDs of a given kind.
func nodeIDs(g interface {
	Nodes() []*schema.Node
}, kind schema.NodeKind) []string {
	var out []string
	for _, n := range g.Nodes() {
		if n.Kind == kind {
			out = append(out, n.ID)
		}
	}
	return out
}

func contains(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}

func TestParseRust(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/lib.rs": `
use std::collections::HashMap;

pub mod utils;

pub struct Counter { count: u64 }
pub enum State { On, Off }

pub trait Reset {
    fn reset(&mut self);
}

pub type Score = u32;

pub fn make_counter() -> Counter { Counter { count: 0 } }

impl Counter {
    pub fn increment(&mut self) {}
}
`,
		"src/utils.rs": `pub fn helper() -> u32 { 42 }`,
	})

	p := New(Config{Root: root})
	g, err := p.Parse()
	if err != nil {
		t.Fatal(err)
	}

	funcs := nodeIDs(g, schema.NodeFunction)
	for _, want := range []string{
		"func:src/lib.rs:make_counter",
		"func:src/lib.rs:increment",
		"func:src/lib.rs:reset",
		"func:src/utils.rs:helper",
	} {
		if !contains(funcs, want) {
			t.Errorf("missing function node %s in %v", want, funcs)
		}
	}

	types := nodeIDs(g, schema.NodeType)
	for _, want := range []string{
		"type:src/lib.rs:Counter",
		"type:src/lib.rs:State",
		"type:src/lib.rs:Reset",
		"type:src/lib.rs:Score",
	} {
		if !contains(types, want) {
			t.Errorf("missing type node %s in %v", want, types)
		}
	}

	// `use std::collections::HashMap;` should produce an import edge.
	hasStdImport := false
	for _, e := range g.Edges() {
		if e.Kind == schema.EdgeImports && strings.Contains(e.To, "std/collections") {
			hasStdImport = true
		}
	}
	if !hasStdImport {
		t.Errorf("expected std import edge, got edges: %v", g.Edges())
	}
}

func TestSupportedExtensionsIncludesRust(t *testing.T) {
	if SupportedExtensions[".rs"] != "rust" {
		t.Errorf(".rs should map to rust, got %q", SupportedExtensions[".rs"])
	}
}

func TestParserRespectsExclude(t *testing.T) {
	root := writeTree(t, map[string]string{
		"src/keep.go":        "package keep\nfunc Keep() {}\n",
		"vendor/skip/dep.go": "package skip\nfunc ShouldSkip() {}\n",
	})

	p := New(Config{Root: root, Exclude: []string{"vendor"}})
	g, err := p.Parse()
	if err != nil {
		t.Fatal(err)
	}

	for _, n := range g.Nodes() {
		if strings.Contains(n.File, "vendor/") {
			t.Errorf("excluded node leaked into graph: %s", n.ID)
		}
	}
}

func TestIsTestFile(t *testing.T) {
	cases := []struct {
		path, lang string
		want       bool
	}{
		{"foo_test.go", "go", true},
		{"foo.go", "go", false},
		{"foo.test.ts", "typescript", true},
		{"foo.spec.js", "javascript", true},
		{"a/__tests__/b.ts", "typescript", true},
		{"test_thing.py", "python", true},
		{"thing_test.py", "python", true},
		{"thing.py", "python", false},
		{"src/tests/foo.rs", "rust", true},
		{"src/foo.rs", "rust", false},
	}
	for _, c := range cases {
		if got := isTestFile(c.path, c.lang); got != c.want {
			t.Errorf("isTestFile(%q, %q) = %v, want %v", c.path, c.lang, got, c.want)
		}
	}
}
