package parser

import (
	"regexp"
	"strings"

	"github.com/personal/context-graph/pkg/schema"
)

var (
	// `pub fn name(`, `pub(crate) fn name(`, `async fn name(`, etc.
	rustFnRe = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?(?:async\s+)?(?:unsafe\s+)?(?:const\s+)?fn\s+(\w+)`)
	// `pub struct Foo`, `struct Foo`, generics ok (`struct Foo<T>`).
	rustStructRe = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?struct\s+(\w+)`)
	rustEnumRe   = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?enum\s+(\w+)`)
	rustTraitRe  = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?trait\s+(\w+)`)
	rustTypeRe   = regexp.MustCompile(`(?m)^\s*(?:pub(?:\([^)]*\))?\s+)?type\s+(\w+)\s*=`)
	// `use foo::bar;`, `use foo::bar::baz::{a, b};`, `pub use ...`.
	rustUseRe = regexp.MustCompile(`(?m)^\s*(?:pub\s+)?use\s+([\w:]+(?:::\*)?)`)
	// `mod foo;` or `pub mod foo;` (declaration form, not inline).
	rustModRe = regexp.MustCompile(`(?m)^\s*(?:pub\s+)?mod\s+(\w+)\s*;`)
)

// parseRust extracts top-level Rust declarations and use statements.
//
// Limitations: regex-based, like the other MVP parsers. Misses:
//   - `impl` block methods (their span isn't tracked yet)
//   - macro-defined items
//   - re-exports inside use groups: `use foo::{a, b}` only edges to `foo`
//
// These match the precision of the Go/TS/Python parsers.
func (p *Parser) parseRust(fileID, relPath, content string) {
	lines := strings.Split(content, "\n")

	// Functions (top-level + inside impl blocks both get matched, since
	// regex-only sees the line, not the enclosing scope).
	for i, line := range lines {
		if m := rustFnRe.FindStringSubmatch(line); m != nil {
			id := "func:" + relPath + ":" + m[1]
			if p.graph.Node(id) == nil {
				p.graph.AddNode(&schema.Node{
					ID: id, Name: m[1], Kind: schema.NodeFunction,
					File: relPath, Line: i + 1, Language: "rust",
				})
				p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
			}
		}
	}

	// Types: struct, enum, trait, type alias.
	addType := func(name string, line int) {
		id := "type:" + relPath + ":" + name
		if p.graph.Node(id) == nil {
			p.graph.AddNode(&schema.Node{
				ID: id, Name: name, Kind: schema.NodeType,
				File: relPath, Line: line, Language: "rust",
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
		}
	}

	for _, re := range []*regexp.Regexp{rustStructRe, rustEnumRe, rustTraitRe, rustTypeRe} {
		for i, line := range lines {
			if m := re.FindStringSubmatch(line); m != nil {
				addType(m[1], i+1)
			}
		}
	}

	// Imports — `use a::b::c;` becomes an edge to `pkg:a/b/c`.
	for _, m := range rustUseRe.FindAllStringSubmatch(content, -1) {
		mod := strings.TrimSuffix(m[1], "::*")
		mod = strings.ReplaceAll(mod, "::", "/")
		if mod == "" {
			continue
		}
		p.graph.AddEdge(&schema.Edge{From: fileID, To: "pkg:" + mod, Kind: schema.EdgeImports})
	}

	// `mod foo;` declarations point at the sibling `foo.rs` or `foo/mod.rs`.
	for _, m := range rustModRe.FindAllStringSubmatch(content, -1) {
		dir := strings.TrimSuffix(relPath, "/"+fileBaseName(relPath))
		candidates := []string{
			"file:" + dir + "/" + m[1] + ".rs",
			"file:" + dir + "/" + m[1] + "/mod.rs",
		}
		for _, c := range candidates {
			if p.graph.Node(c) != nil {
				p.graph.AddEdge(&schema.Edge{From: fileID, To: c, Kind: schema.EdgeImports})
				break
			}
		}
	}
}
