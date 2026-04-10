package parser

import (
	"regexp"
	"strings"

	"github.com/personal/context-graph/pkg/schema"
)

var (
	pyImportRe     = regexp.MustCompile(`(?m)^import\s+(\S+)`)
	pyFromImportRe = regexp.MustCompile(`(?m)^from\s+(\S+)\s+import`)
	pyFuncRe       = regexp.MustCompile(`(?m)^def\s+(\w+)\s*\(`)
	pyClassRe      = regexp.MustCompile(`(?m)^class\s+(\w+)`)
	pyMethodRe     = regexp.MustCompile(`(?m)^\s{4}def\s+(\w+)\s*\(`)
)

func (p *Parser) parsePython(fileID, relPath, content string) {
	lines := strings.Split(content, "\n")

	// Imports
	for _, m := range pyImportRe.FindAllStringSubmatch(content, -1) {
		p.graph.AddEdge(&schema.Edge{From: fileID, To: "pkg:" + m[1], Kind: schema.EdgeImports})
	}
	for _, m := range pyFromImportRe.FindAllStringSubmatch(content, -1) {
		mod := strings.ReplaceAll(m[1], ".", "/")
		p.graph.AddEdge(&schema.Edge{From: fileID, To: "pkg:" + mod, Kind: schema.EdgeImports})
	}

	// Functions (top-level only, skip methods)
	var currentClass string
	for i, line := range lines {
		if m := pyClassRe.FindStringSubmatch(line); m != nil {
			currentClass = m[1]
			id := "type:" + relPath + ":" + m[1]
			p.graph.AddNode(&schema.Node{
				ID: id, Name: m[1], Kind: schema.NodeType,
				File: relPath, Line: i + 1, Language: "python",
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
			continue
		}
		if m := pyMethodRe.FindStringSubmatch(line); m != nil && currentClass != "" {
			name := currentClass + "." + m[1]
			id := "func:" + relPath + ":" + name
			p.graph.AddNode(&schema.Node{
				ID: id, Name: name, Kind: schema.NodeFunction,
				File: relPath, Line: i + 1, Language: "python",
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
			continue
		}
		if m := pyFuncRe.FindStringSubmatch(line); m != nil {
			currentClass = ""
			id := "func:" + relPath + ":" + m[1]
			p.graph.AddNode(&schema.Node{
				ID: id, Name: m[1], Kind: schema.NodeFunction,
				File: relPath, Line: i + 1, Language: "python",
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
		}
	}
}
