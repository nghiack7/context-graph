package parser

import (
	"regexp"
	"strings"

	"github.com/personal/context-graph/pkg/schema"
)

var (
	goFuncRe    = regexp.MustCompile(`(?m)^func\s+(?:\((\w+)\s+\*?(\w+)\)\s+)?(\w+)\s*\(`)
	goTypeRe    = regexp.MustCompile(`(?m)^type\s+(\w+)\s+(struct|interface)\s*\{`)
	goImportRe  = regexp.MustCompile(`(?m)^\s*"([^"]+)"`)
	goImportBlk = regexp.MustCompile(`(?ms)^import\s*\((.*?)\)`)
	goImportSgl = regexp.MustCompile(`(?m)^import\s+"([^"]+)"`)
	goCallRe    = regexp.MustCompile(`\b(\w+)\s*\(`)
)

func (p *Parser) parseGo(fileID, relPath, content string) {
	lines := strings.Split(content, "\n")

	// Extract functions
	for i, line := range lines {
		if m := goFuncRe.FindStringSubmatch(line); m != nil {
			receiver := m[2]
			name := m[3]
			id := "func:" + relPath + ":" + name
			if receiver != "" {
				id = "func:" + relPath + ":" + receiver + "." + name
				name = receiver + "." + name
			}
			p.graph.AddNode(&schema.Node{
				ID:       id,
				Name:     name,
				Kind:     schema.NodeFunction,
				File:     relPath,
				Line:     i + 1,
				Language: "go",
				Package:  strings.TrimSuffix(relPath, "/"+fileBaseName(relPath)),
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
		}
	}

	// Extract types
	for i, line := range lines {
		if m := goTypeRe.FindStringSubmatch(line); m != nil {
			name := m[1]
			id := "type:" + relPath + ":" + name
			p.graph.AddNode(&schema.Node{
				ID:       id,
				Name:     name,
				Kind:     schema.NodeType,
				File:     relPath,
				Line:     i + 1,
				Language: "go",
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
		}
	}

	// Extract imports
	resolveGoImport := func(importPath string) {
		if !strings.Contains(importPath, ".") {
			return // skip stdlib
		}
		// If import is within our module, strip module prefix to get relative pkg: ID
		if p.cfg.GoModule != "" && strings.HasPrefix(importPath, p.cfg.GoModule) {
			rel := strings.TrimPrefix(importPath, p.cfg.GoModule+"/")
			p.graph.AddEdge(&schema.Edge{From: fileID, To: "pkg:" + rel, Kind: schema.EdgeImports})
		} else {
			p.graph.AddEdge(&schema.Edge{From: fileID, To: "pkg:" + importPath, Kind: schema.EdgeImports})
		}
	}

	if blk := goImportBlk.FindStringSubmatch(content); blk != nil {
		for _, m := range goImportRe.FindAllStringSubmatch(blk[1], -1) {
			resolveGoImport(m[1])
		}
	}
	for _, m := range goImportSgl.FindAllStringSubmatch(content, -1) {
		resolveGoImport(m[1])
	}
}

func fileBaseName(path string) string {
	parts := strings.Split(path, "/")
	if len(parts) == 0 {
		return path
	}
	return parts[len(parts)-1]
}
