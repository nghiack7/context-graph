package parser

import (
	"regexp"
	"strings"

	"github.com/personal/context-graph/pkg/schema"
)

var (
	tsImportRe   = regexp.MustCompile(`(?m)^import\s+.*?from\s+['"]([^'"]+)['"]`)
	tsExportFunc = regexp.MustCompile(`(?m)^export\s+(?:async\s+)?function\s+(\w+)`)
	tsExportType = regexp.MustCompile(`(?m)^export\s+(?:type|interface)\s+(\w+)`)
	tsExportConst = regexp.MustCompile(`(?m)^export\s+(?:const|let|var)\s+(\w+)`)
	tsFunction   = regexp.MustCompile(`(?m)^(?:async\s+)?function\s+(\w+)`)
	tsArrowFunc  = regexp.MustCompile(`(?m)^(?:export\s+)?const\s+(\w+)\s*=\s*(?:async\s+)?\(`)
	tsClassRe    = regexp.MustCompile(`(?m)^export\s+(?:abstract\s+)?class\s+(\w+)`)
	tsReExport   = regexp.MustCompile(`(?m)^export\s+\{.*?\}\s+from\s+['"]([^'"]+)['"]`)
	tsExportAll  = regexp.MustCompile(`(?m)^export\s+\*\s+from\s+['"]([^'"]+)['"]`)
)

func (p *Parser) parseTypeScript(fileID, relPath, content string) {
	lines := strings.Split(content, "\n")

	// Extract imports
	for _, m := range tsImportRe.FindAllStringSubmatch(content, -1) {
		importPath := m[1]
		resolved := resolveRelativeImport(relPath, importPath)
		targetID := "file:" + resolved
		p.graph.AddEdge(&schema.Edge{From: fileID, To: targetID, Kind: schema.EdgeImports})
	}

	// Re-exports
	for _, m := range tsReExport.FindAllStringSubmatch(content, -1) {
		resolved := resolveRelativeImport(relPath, m[1])
		p.graph.AddEdge(&schema.Edge{From: fileID, To: "file:" + resolved, Kind: schema.EdgeImports})
	}
	for _, m := range tsExportAll.FindAllStringSubmatch(content, -1) {
		resolved := resolveRelativeImport(relPath, m[1])
		p.graph.AddEdge(&schema.Edge{From: fileID, To: "file:" + resolved, Kind: schema.EdgeImports})
	}

	// Extract exported functions
	for i, line := range lines {
		if m := tsExportFunc.FindStringSubmatch(line); m != nil {
			id := "func:" + relPath + ":" + m[1]
			p.graph.AddNode(&schema.Node{
				ID: id, Name: m[1], Kind: schema.NodeFunction,
				File: relPath, Line: i + 1, Language: langFromPath(relPath),
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
		}
		if m := tsArrowFunc.FindStringSubmatch(line); m != nil {
			id := "func:" + relPath + ":" + m[1]
			if p.graph.Node(id) == nil {
				p.graph.AddNode(&schema.Node{
					ID: id, Name: m[1], Kind: schema.NodeFunction,
					File: relPath, Line: i + 1, Language: langFromPath(relPath),
				})
				p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
			}
		}
	}

	// Extract exported types/interfaces
	for i, line := range lines {
		if m := tsExportType.FindStringSubmatch(line); m != nil {
			id := "type:" + relPath + ":" + m[1]
			p.graph.AddNode(&schema.Node{
				ID: id, Name: m[1], Kind: schema.NodeType,
				File: relPath, Line: i + 1, Language: langFromPath(relPath),
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
		}
		if m := tsClassRe.FindStringSubmatch(line); m != nil {
			id := "type:" + relPath + ":" + m[1]
			p.graph.AddNode(&schema.Node{
				ID: id, Name: m[1], Kind: schema.NodeType,
				File: relPath, Line: i + 1, Language: langFromPath(relPath),
			})
			p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
		}
	}

	// Extract exported constants/variables
	for i, line := range lines {
		if m := tsExportConst.FindStringSubmatch(line); m != nil {
			id := "var:" + relPath + ":" + m[1]
			if p.graph.Node(id) == nil {
				p.graph.AddNode(&schema.Node{
					ID: id, Name: m[1], Kind: schema.NodeVariable,
					File: relPath, Line: i + 1, Language: langFromPath(relPath),
				})
				p.graph.AddEdge(&schema.Edge{From: fileID, To: id, Kind: schema.EdgeExports})
			}
		}
	}
}

func resolveRelativeImport(fromFile, importPath string) string {
	if !strings.HasPrefix(importPath, ".") {
		// Package import — use as-is with pkg: prefix concept
		return importPath
	}

	dir := strings.TrimSuffix(fromFile, "/"+fileBaseName(fromFile))
	parts := strings.Split(importPath, "/")
	dirParts := strings.Split(dir, "/")

	for _, part := range parts {
		switch part {
		case ".":
			// stay in same dir
		case "..":
			if len(dirParts) > 0 {
				dirParts = dirParts[:len(dirParts)-1]
			}
		default:
			dirParts = append(dirParts, part)
		}
	}

	resolved := strings.Join(dirParts, "/")
	// Try common extensions
	return resolved
}

func langFromPath(path string) string {
	if strings.HasSuffix(path, ".ts") || strings.HasSuffix(path, ".tsx") {
		return "typescript"
	}
	if strings.HasSuffix(path, ".js") || strings.HasSuffix(path, ".jsx") {
		return "javascript"
	}
	return "unknown"
}
